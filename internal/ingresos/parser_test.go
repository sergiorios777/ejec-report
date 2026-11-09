package ingresos

import (
	"archive/zip"
	"bytes"
	"math"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestNormalizaciones(t *testing.T) {
	// Tipo de ingreso
	if NormalizarTipoIngreso("Asignación") != "A" || NormalizarTipoIngreso("A") != "A" {
		t.Errorf("NormalizarTipoIngreso('Asignación') falló")
	}
	if NormalizarTipoIngreso("Intereses") != "I" || NormalizarTipoIngreso("I") != "I" {
		t.Errorf("NormalizarTipoIngreso('Intereses') falló")
	}
	if NormalizarTipoIngreso("Saldo de balance") != "S" || NormalizarTipoIngreso("S") != "S" {
		t.Errorf("NormalizarTipoIngreso('Saldo de balance') falló")
	}

	// Origen
	if NormalizarOrigen("Cuenta Única del Tesoro") != "CUT" {
		t.Errorf("NormalizarOrigen('Cuenta Única del Tesoro') falló")
	}
	if NormalizarOrigen("Banco de la Nación") != "BN" {
		t.Errorf("NormalizarOrigen('Banco de la Nación') falló")
	}
	if NormalizarOrigen("Banco de Crédito BCP") != "BP" {
		t.Errorf("NormalizarOrigen('Banco de Crédito BCP') falló")
	}

	// Meses
	if NormalizarMes("1") != 1 || NormalizarMes("12") != 12 {
		t.Errorf("NormalizarMes número falló")
	}
	if NormalizarMes("Febrero") != 2 || NormalizarMes("dic") != 12 {
		t.Errorf("NormalizarMes texto falló")
	}

	// Rubro
	if NormalizarRubro("7") != "07" || NormalizarRubro("07") != "07" {
		t.Errorf("NormalizarRubro falló")
	}
}

func TestLimpiarMonto(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"1,234.56", 1234.56},
		{"S/. 50,000.00", 50000.00},
		{"-300.25", -300.25},
		{"(150.00)", -150.00},
		{"", 0.0},
	}
	for _, tt := range tests {
		got := LimpiarMonto(tt.input)
		if got != tt.expected {
			t.Errorf("LimpiarMonto(%q) = %f; esperaba %f", tt.input, got, tt.expected)
		}
	}
}

func TestProcesarFilasYDistribucion(t *testing.T) {
	catMapa := map[string]string{
		"07_458": "A",
		"18_090": "H",
		"18_353": "K",
	}

	reglasMapa := map[string]*ReglaDistribucion{
		"07_A": {Rubro: "07", TipoRecurso: "A", PorcentajeCorriente: 95.0, PorcentajeCapital: 5.0},
		"18_H": {Rubro: "18", TipoRecurso: "H", PorcentajeCorriente: 0.0, PorcentajeCapital: 100.0},
		"18_K": {Rubro: "18", TipoRecurso: "K", PorcentajeCorriente: 20.0, PorcentajeCapital: 80.0},
	}

	filas := [][]string{
		{"Tipo Ingreso", "Año", "Rubro", "Recurso", "Origen", "Mes", "Monto Autorizado", "Monto Acreditado"},
		// 1. Foncomun: Acreditado 10,000.55 -> Cte: 9,500.52, Cap: 500.03
		{"A", "2026", "07", "458", "CUT", "1", "10,000.55", "10,000.55"},
		// 2. Canon Minero: Acreditado 50,000.00 -> Cte: 0, Cap: 50,000.00
		{"A", "2026", "18", "090", "CUT", "3", "50,000.00", "50,000.00"},
		// 3. Canon Petrolero: Acreditado 1,000.00 -> Cte: 200.00, Cap: 800.00
		{"I", "2026", "18", "353", "BN", "5", "1,000.00", "1,000.00"},
	}

	items, err := ProcesarFilas(filas, catMapa, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarFilas falló: %v", err)
	}

	if len(items) != 3 {
		t.Fatalf("esperaba 3 items, obtuvo %d", len(items))
	}

	// Ítem 1 (Foncomun)
	it1 := items[0]
	if it1.TipoRecurso != "A" {
		t.Errorf("it1.TipoRecurso = %q; esperaba 'A'", it1.TipoRecurso)
	}
	if math.Abs((it1.MontoCorriente+it1.MontoCapital)-it1.MontoAcreditado) > 0.001 {
		t.Errorf("it1 descuadre de céntimos: Cte=%f, Cap=%f, Tot=%f", it1.MontoCorriente, it1.MontoCapital, it1.MontoAcreditado)
	}
	if it1.MontoCorriente != 9500.52 || it1.MontoCapital != 500.03 {
		t.Errorf("it1 montos calculados incorrectos: Cte=%f, Cap=%f", it1.MontoCorriente, it1.MontoCapital)
	}

	// Ítem 2 (Canon Minero)
	it2 := items[1]
	if it2.TipoRecurso != "H" {
		t.Errorf("it2.TipoRecurso = %q; esperaba 'H'", it2.TipoRecurso)
	}
	if it2.MontoCorriente != 0.0 || it2.MontoCapital != 50000.0 {
		t.Errorf("it2 montos incorrectos: Cte=%f, Cap=%f", it2.MontoCorriente, it2.MontoCapital)
	}

	// Ítem 3 (Interés Canon Petrolero)
	it3 := items[2]
	if it3.TipoIngreso != "I" || it3.Origen != "BN" {
		t.Errorf("it3 tipo u origen incorrecto: tipo=%s, origen=%s", it3.TipoIngreso, it3.Origen)
	}
	if it3.MontoCorriente != 200.0 || it3.MontoCapital != 800.0 {
		t.Errorf("it3 montos incorrectos: Cte=%f, Cap=%f", it3.MontoCorriente, it3.MontoCapital)
	}
}

func TestParserXLSXEnMemoria(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Cabeceras en A1..H1
	f.SetCellValue(sheet, "A1", "Tipo Ingreso")
	f.SetCellValue(sheet, "B1", "Año")
	f.SetCellValue(sheet, "C1", "Rubro")
	f.SetCellValue(sheet, "D1", "Recurso")
	f.SetCellValue(sheet, "E1", "Origen")
	f.SetCellValue(sheet, "F1", "Mes")
	f.SetCellValue(sheet, "G1", "Monto Autorizado")
	f.SetCellValue(sheet, "H1", "Monto Acreditado")

	// Fila 2
	f.SetCellValue(sheet, "A2", "A")
	f.SetCellValue(sheet, "B2", "2026")
	f.SetCellValue(sheet, "C2", "07")
	f.SetCellValue(sheet, "D2", "458")
	f.SetCellValue(sheet, "E2", "CUT")
	f.SetCellValue(sheet, "F2", "1")
	f.SetCellValue(sheet, "G2", "25000.00")
	f.SetCellValue(sheet, "H2", "25000.00")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo xlsx: %v", err)
	}

	catMapa := map[string]string{"07_458": "A"}
	reglasMapa := map[string]*ReglaDistribucion{
		"07_A": {Rubro: "07", TipoRecurso: "A", PorcentajeCorriente: 95.0, PorcentajeCapital: 5.0},
	}

	items, err := ProcesarArchivoIngresos(&buf, "reporte_ingresos.xlsx", catMapa, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarArchivoIngresos XLSX falló: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("esperaba 1 item, obtuvo %d", len(items))
	}
	if items[0].MontoAcreditado != 25000.00 || items[0].TipoRecurso != "A" {
		t.Errorf("item procesado incorrecto: %+v", items[0])
	}
}

func TestParserODSEnMemoria(t *testing.T) {
	// Crear un archivo zip en memoria simulando un ODS básico con mimetype y content.xml
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	wm, err := zw.Create("mimetype")
	if err != nil {
		t.Fatalf("error creando mimetype: %v", err)
	}
	if _, err := wm.Write([]byte("application/vnd.oasis.opendocument.spreadsheet")); err != nil {
		t.Fatalf("error escribiendo mimetype: %v", err)
	}

	contentXML := `<?xml version="1.0" encoding="UTF-8"?>
<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0">
  <office:body>
    <office:spreadsheet>
      <table:table table:name="Hoja1">
        <table:table-row>
          <table:table-cell><text:p>Tipo Ingreso</text:p></table:table-cell>
          <table:table-cell><text:p>Año</text:p></table:table-cell>
          <table:table-cell><text:p>Rubro</text:p></table:table-cell>
          <table:table-cell><text:p>Recurso</text:p></table:table-cell>
          <table:table-cell><text:p>Origen</text:p></table:table-cell>
          <table:table-cell><text:p>Mes</text:p></table:table-cell>
          <table:table-cell><text:p>Monto Autorizado</text:p></table:table-cell>
          <table:table-cell><text:p>Monto Acreditado</text:p></table:table-cell>
        </table:table-row>
        <table:table-row>
          <table:table-cell><text:p>A</text:p></table:table-cell>
          <table:table-cell><text:p>2026</text:p></table:table-cell>
          <table:table-cell><text:p>18</text:p></table:table-cell>
          <table:table-cell><text:p>090</text:p></table:table-cell>
          <table:table-cell><text:p>CUT</text:p></table:table-cell>
          <table:table-cell><text:p>3</text:p></table:table-cell>
          <table:table-cell><text:p>45000.00</text:p></table:table-cell>
          <table:table-cell><text:p>45000.00</text:p></table:table-cell>
        </table:table-row>
      </table:table>
    </office:spreadsheet>
  </office:body>
</office:document-content>`

	w, err := zw.Create("content.xml")
	if err != nil {
		t.Fatalf("error creando content.xml en zip: %v", err)
	}
	if _, err := w.Write([]byte(contentXML)); err != nil {
		t.Fatalf("error escribiendo content.xml: %v", err)
	}
	zw.Close()

	catMapa := map[string]string{"18_090": "H"}
	reglasMapa := map[string]*ReglaDistribucion{
		"18_H": {Rubro: "18", TipoRecurso: "H", PorcentajeCorriente: 0.0, PorcentajeCapital: 100.0},
	}

	items, err := ProcesarArchivoIngresos(&buf, "reporte_ingresos.ods", catMapa, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarArchivoIngresos ODS falló: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("esperaba 1 item desde ODS, obtuvo %d", len(items))
	}
	if items[0].Rubro != "18" || items[0].TipoRecurso != "H" || items[0].MontoAcreditado != 45000.00 {
		t.Errorf("item procesado desde ODS incorrecto: %+v", items[0])
	}
}

func TestProcesarFilasFormato9ColumnasYPrioridadTR(t *testing.T) {
	catMapa := map[string]string{
		"07_458": "A",
		"18_090": "H",
	}
	reglasMapa := map[string]*ReglaDistribucion{
		"07_A": {Rubro: "07", TipoRecurso: "A", PorcentajeCorriente: 95.0, PorcentajeCapital: 5.0},
		"18_H": {Rubro: "18", TipoRecurso: "H", PorcentajeCorriente: 0.0, PorcentajeCapital: 100.0},
		"09_7": {Rubro: "09", TipoRecurso: "7", PorcentajeCorriente: 100.0, PorcentajeCapital: 0.0},
	}

	filas := [][]string{
		{"Tipo Ingreso", "Año", "Rubro", "Recurso", "TR", "Origen", "Mes", "Monto Autorizado", "Monto Acreditado", "Nombre Cuenta", "Embargado"},
		// 1. Recurso presente ("458"), TR vacío -> Mapea por catálogo a TR="A", RecursoMEF="458", cuenta normal
		{"A", "2026", "07", "458", "", "CUT", "1", "10,000.00", "10,000.00", "Cta Cte Foncomun", "0"},
		// 2. Recurso vacío (""), TR presente ("7") -> Toma TR="7", RecursoMEF="", cuenta embargada ("sí")
		{"A", "2026", "09", "", "7", "BN", "2", "5,000.00", "5,000.00", "Cta Operativa RDR", "sí"},
		// 3. Recurso vacío (""), TR presente en minúscula ("h") -> Normaliza a TR="H", RecursoMEF="", embargada ("1")
		{"A", "2026", "18", "", "h", "CUT", "3", "20,000.00", "20,000.00", "Cta Canon Minero", "1"},
		// 4. Recurso ("090") y TR ("Z") ambos presentes -> Catálogo manda sobre raw TR -> TR="H", RecursoMEF="090"
		{"A", "2026", "18", "090", "Z", "CUT", "4", "30,000.00", "30,000.00", "Cta Otra", "false"},
	}

	items, err := ProcesarFilas(filas, catMapa, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarFilas falló: %v", err)
	}

	if len(items) != 4 {
		t.Fatalf("esperaba 4 items, obtuvo %d", len(items))
	}

	// Caso 1: Recurso lleno, TR vacío
	it1 := items[0]
	if it1.RecursoMEF != "458" || it1.TipoRecurso != "A" {
		t.Errorf("it1 esperado RecursoMEF='458' y TipoRecurso='A', obtuvo RecursoMEF=%q, TipoRecurso=%q", it1.RecursoMEF, it1.TipoRecurso)
	}
	if it1.NombreCuenta != "Cta Cte Foncomun" || it1.EstaEmbargado != false {
		t.Errorf("it1 cuenta/embargo incorrecto: Cuenta=%q, Embargado=%v", it1.NombreCuenta, it1.EstaEmbargado)
	}

	// Caso 2: Recurso vacío, TR="7"
	it2 := items[1]
	if it2.RecursoMEF != "" || it2.TipoRecurso != "7" {
		t.Errorf("it2 esperado RecursoMEF='' y TipoRecurso='7', obtuvo RecursoMEF=%q, TipoRecurso=%q", it2.RecursoMEF, it2.TipoRecurso)
	}
	if it2.NombreCuenta != "Cta Operativa RDR" || it2.EstaEmbargado != true {
		t.Errorf("it2 cuenta/embargo incorrecto: Cuenta=%q, Embargado=%v", it2.NombreCuenta, it2.EstaEmbargado)
	}

	// Caso 3: Recurso vacío, TR="h" -> "H"
	it3 := items[2]
	if it3.RecursoMEF != "" || it3.TipoRecurso != "H" {
		t.Errorf("it3 esperado RecursoMEF='' y TipoRecurso='H', obtuvo RecursoMEF=%q, TipoRecurso=%q", it3.RecursoMEF, it3.TipoRecurso)
	}
	if it3.EstaEmbargado != true {
		t.Errorf("it3 esperado EstaEmbargado=true por '1', obtuvo %v", it3.EstaEmbargado)
	}

	// Caso 4: Recurso tiene prioridad mediante catálogo
	it4 := items[3]
	if it4.RecursoMEF != "090" || it4.TipoRecurso != "H" {
		t.Errorf("it4 esperado RecursoMEF='090' y TipoRecurso='H' (vía catálogo), obtuvo RecursoMEF=%q, TipoRecurso=%q", it4.RecursoMEF, it4.TipoRecurso)
	}
	if it4.EstaEmbargado != false {
		t.Errorf("it4 esperado EstaEmbargado=false por 'false', obtuvo %v", it4.EstaEmbargado)
	}
}

func TestParserXLSX9Columnas(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Cabeceras de 9 columnas estándar
	f.SetCellValue(sheet, "A1", "Tipo Ingreso")
	f.SetCellValue(sheet, "B1", "Año")
	f.SetCellValue(sheet, "C1", "Rubro")
	f.SetCellValue(sheet, "D1", "Recurso")
	f.SetCellValue(sheet, "E1", "TR")
	f.SetCellValue(sheet, "F1", "Origen")
	f.SetCellValue(sheet, "G1", "Mes")
	f.SetCellValue(sheet, "H1", "Monto Autorizado")
	f.SetCellValue(sheet, "I1", "Monto Acreditado")

	// Fila 2: Con Recurso vacío y TR especificado directamente
	f.SetCellValue(sheet, "A2", "A")
	f.SetCellValue(sheet, "B2", "2026")
	f.SetCellValue(sheet, "C2", "09")
	f.SetCellValue(sheet, "D2", "") // Vacío
	f.SetCellValue(sheet, "E2", "7")
	f.SetCellValue(sheet, "F2", "BN")
	f.SetCellValue(sheet, "G2", "1")
	f.SetCellValue(sheet, "H2", "8000.00")
	f.SetCellValue(sheet, "I2", "8000.00")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo xlsx: %v", err)
	}

	catMapa := map[string]string{}
	reglasMapa := map[string]*ReglaDistribucion{
		"09_7": {Rubro: "09", TipoRecurso: "7", PorcentajeCorriente: 100.0, PorcentajeCapital: 0.0},
	}

	items, err := ProcesarArchivoIngresos(&buf, "reporte_9cols.xlsx", catMapa, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarArchivoIngresos XLSX 9 columnas falló: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("esperaba 1 item, obtuvo %d", len(items))
	}
	it := items[0]
	if it.Rubro != "09" || it.TipoRecurso != "7" || it.RecursoMEF != "" || it.MontoAcreditado != 8000.00 {
		t.Errorf("item 9 columnas procesado incorrectamente: %+v", it)
	}
}

func TestProcesarFilasConPorcentajesYAjusteManual(t *testing.T) {
	catMapa := map[string]string{
		"07_458": "A",
	}
	reglasMapa := map[string]*ReglaDistribucion{
		"07_A": {Rubro: "07", TipoRecurso: "A", PorcentajeCorriente: 95.0, PorcentajeCapital: 5.0, PorcentajeDeuda: 0.0},
	}

	filas := [][]string{
		{"Tipo Ingreso", "Año", "Rubro", "Recurso", "TR", "Origen", "Mes", "Monto Autorizado", "Monto Acreditado", "% Corriente", "% Capital", "% Deuda", "Ajuste Manual"},
		// Fila con porcentajes personalizados 70/20/10 y Ajuste Manual "SI"
		{"A", "2026", "07", "458", "A", "CUT", "1", "10000.00", "10000.00", "70%", "20%", "10%", "SI"},
	}

	items, err := ProcesarFilas(filas, catMapa, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarFilas falló: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("esperaba 1 item, obtuvo %d", len(items))
	}

	it := items[0]
	if !it.EsAjusteManual {
		t.Errorf("esperaba EsAjusteManual=true")
	}
	if it.PorcentajeCorriente != 70.0 || it.PorcentajeCapital != 20.0 || it.PorcentajeDeuda != 10.0 {
		t.Errorf("porcentajes leídos incorrectos: Cte=%f, Cap=%f, Deuda=%f", it.PorcentajeCorriente, it.PorcentajeCapital, it.PorcentajeDeuda)
	}
	if it.MontoCorriente != 7000.0 || it.MontoCapital != 2000.0 || it.MontoDeuda != 1000.0 {
		t.Errorf("montos calculados incorrectos: Cte=%f, Cap=%f, Deuda=%f", it.MontoCorriente, it.MontoCapital, it.MontoDeuda)
	}
}



func TestProcesarFilasFormatoB(t *testing.T) {
	reglasMapa := map[string]*ReglaDistribucion{
		"07_A": {Rubro: "07", TipoRecurso: "A", PorcentajeCorriente: 95.0, PorcentajeCapital: 5.0, PorcentajeDeuda: 0.0},
		"08_7": {Rubro: "08", TipoRecurso: "7", PorcentajeCorriente: 100.0, PorcentajeCapital: 0.0, PorcentajeDeuda: 0.0},
		"09_7": {Rubro: "09", TipoRecurso: "7", PorcentajeCorriente: 100.0, PorcentajeCapital: 0.0, PorcentajeDeuda: 0.0},
		"18_H": {Rubro: "18", TipoRecurso: "H", PorcentajeCorriente: 0.0, PorcentajeCapital: 100.0, PorcentajeDeuda: 0.0},
	}

	// Construir matriz con encabezado en fila 11 (índice 10) y datos desde fila 12 (índice 11)
	filas := make([][]string, 18)
	for i := 0; i < 10; i++ {
		filas[i] = []string{"Título SIAF", ""}
	}

	header := make([]string, 47)
	header[0] = "Expediente\nSIAF"
	header[1] = "Año \nEjec"
	header[2] = "Mes\nEje"
	header[4] = "Tipo\nOp."
	header[6] = "Fase"
	header[7] = "Clasificación"
	header[9] = "RB"
	header[13] = "Fecha \nDoc. A"
	header[15] = "MP\nTR"
	header[17] = "Año"
	header[18] = "Bnc"
	header[19] = "Cta."
	header[32] = "Est\nRegistro"
	header[37] = "Mes\nCtb"
	header[41] = "Monto\nNacional"
	filas[10] = header

	crearFila := func(exp, ano, tipoOp, fase, clasif, rb, fechaDocA, mptr, anoCta, bnc, cta, estReg, montoNac string) []string {
		row := make([]string, 47)
		row[0] = exp
		row[1] = ano
		row[4] = tipoOp
		row[6] = fase
		row[7] = clasif
		row[9] = rb
		row[13] = fechaDocA
		row[15] = mptr
		row[17] = anoCta
		row[18] = bnc
		row[19] = cta
		row[32] = estReg
		row[41] = montoNac
		return row
	}

	// 1. Fase R válida: RB 08, MPTR 0 -> debe convertirse a TR 7, genérica 1.1 -> Tipo A, Bnc 001 -> BN
	filas[11] = crearFila("0001", "2026", "Y", "R", "1.1.2.1.1.1", "08", "15/01/2026", "0", "2016", "001", "036", "A", "1,500.00")
	// 2. Fase R válida: RB 09, MPTR 0 -> TR 7, genérica 1.5 -> Tipo I (Interés), Bnc 002 -> BP
	filas[12] = crearFila("0002", "2026", "Y", "R", "1.5.1.1.1.1", "09", "20/02/2026", "0", "2023", "002", "005", "A", "250.50")
	// 3. Fase R válida: RB 18, MPTR H, genérica 1.9 -> Tipo S (Saldo de Balance), Bnc 999 -> CUT
	filas[13] = crearFila("0003", "2026", "Y", "R", "1.9.1.1.1.1", "18", "05/01/2026", "H", "2017", "999", "001", "A", "10,000.00")
	// 4. Omitir Fase D (Determinado)
	filas[14] = crearFila("0001", "2026", "Y", "D", "1.1.2.1.1.1", "08", "15/01/2026", "0", "2016", "001", "036", "A", "1,500.00")
	// 5. Omitir Tipo Op. YG
	filas[15] = crearFila("0004", "2026", "YG", "R", "1.5.1.1.1.1", "07", "10/01/2026", "A", "2016", "001", "010", "A", "5,000.00")
	// 6. Omitir Tipo Op. YC con clasificador 0.0.0.0.0.0
	filas[16] = crearFila("0005", "2026", "YC", "R", "0.0.0.0.0.0", "09", "12/01/2026", "0", "2008", "001", "001", "A", "800.00")
	// 7. Omitir Est Registro == D
	filas[17] = crearFila("0006", "2026", "Y", "R", "1.1.2.1.1.1", "08", "18/01/2026", "0", "2016", "001", "036", "D", "900.00")

	items, err := ProcesarFilasFormatoB(filas, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarFilasFormatoB falló: %v", err)
	}

	if len(items) != 3 {
		t.Fatalf("esperaba 3 registros consolidados válidos, obtuvo %d", len(items))
	}

	// Verificar Item 1: Mes 1, RB 08, TR 7 (convertido desde 0), Tipo A, BN, Cta 2016-001-036
	it1 := items[0]
	if it1.Rubro != "08" || it1.TipoRecurso != "7" || it1.TipoIngreso != "A" || it1.Origen != "BN" {
		t.Errorf("it1 mapeo incorrecto: %+v", it1)
	}
	if it1.AnoCta != "2016" || it1.Bnc != "001" || it1.Cta != "036" || it1.Fuente != "formato_b" {
		t.Errorf("it1 metadatos cuenta/fuente incorrectos: %+v", it1)
	}
	if it1.MontoAcreditado != 1500.0 || it1.MontoCorriente != 1500.0 {
		t.Errorf("it1 montos incorrectos: Acred=%f, Cte=%f", it1.MontoAcreditado, it1.MontoCorriente)
	}

	// Verificar Item 2: Mes 1, RB 18, TR H, Tipo S (1.9), CUT, 100% Capital
	it2 := items[1]
	if it2.Rubro != "18" || it2.TipoRecurso != "H" || it2.TipoIngreso != "S" || it2.Origen != "CUT" {
		t.Errorf("it2 mapeo incorrecto: %+v", it2)
	}
	if it2.MontoCapital != 10000.0 || it2.MontoCorriente != 0.0 {
		t.Errorf("it2 distribución capital incorrecta: Cap=%f, Cte=%f", it2.MontoCapital, it2.MontoCorriente)
	}

	// Verificar Item 3: Mes 2, RB 09, TR 7 (convertido desde 0), Tipo I (1.5), BP
	it3 := items[2]
	if it3.Mes != 2 || it3.Rubro != "09" || it3.TipoRecurso != "7" || it3.TipoIngreso != "I" || it3.Origen != "BP" {
		t.Errorf("it3 mapeo incorrecto: %+v", it3)
	}
}

func TestProcesarArchivoFormatoBReal(t *testing.T) {
	f, err := excelize.OpenFile("../../apuntes/FORMATO_B.xlsx")
	if err != nil {
		t.Skipf("FORMATO_B.xlsx no encontrado en ../../apuntes/FORMATO_B.xlsx, omitiendo test: %v", err)
	}
	var buf bytes.Buffer
	_ = f.Write(&buf)
	_ = f.Close()

	reglasMapa := map[string]*ReglaDistribucion{
		"07_A": {Rubro: "07", TipoRecurso: "A", PorcentajeCorriente: 95.0, PorcentajeCapital: 5.0},
		"08_7": {Rubro: "08", TipoRecurso: "7", PorcentajeCorriente: 100.0, PorcentajeCapital: 0.0},
		"09_7": {Rubro: "09", TipoRecurso: "7", PorcentajeCorriente: 100.0, PorcentajeCapital: 0.0},
		"18_H": {Rubro: "18", TipoRecurso: "H", PorcentajeCorriente: 0.0, PorcentajeCapital: 100.0},
	}

	items, err := ProcesarArchivoFormatoB(&buf, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarArchivoFormatoB en archivo real falló: %v", err)
	}

	if len(items) == 0 {
		t.Fatalf("esperaba registros consolidados del archivo FORMATO_B.xlsx, obtuvo 0")
	}

	var total float64
	cuentas := make(map[string]bool)
	for _, it := range items {
		total += it.MontoAcreditado
		if it.Fuente != "formato_b" {
			t.Errorf("esperaba fuente 'formato_b', obtuvo %q", it.Fuente)
		}
		if (it.Rubro == "08" || it.Rubro == "09") && it.TipoRecurso == "0" {
			t.Errorf("el rubro %s mantuvo TR='0' en lugar de convertirse a '7'", it.Rubro)
		}
		if cta := it.CodigoCuentaSIAF(); cta != "" {
			cuentas[cta] = true
		}
	}

	t.Logf("FORMATO_B.xlsx procesado exitosamente: %d registros mensuales consolidados, %d cuentas SIAF únicas, Total Recaudado S/. %.2f",
		len(items), len(cuentas), total)
}
