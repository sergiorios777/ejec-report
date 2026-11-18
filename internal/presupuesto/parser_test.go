package presupuesto

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestProcesarReporteGastoExcel_ArchivoModelo(t *testing.T) {
	ruta := filepath.Join("..", "..", "apuntes", "ReporteGasto_2026.xlsx")
	f, err := os.Open(ruta)
	if err != nil {
		t.Skipf("No se encontró el archivo modelo en %s: %v", ruta, err)
	}
	defer f.Close()

	registros, resumen, err := ProcesarReporteGastoExcel(f, "ReporteGasto_2026.xlsx")
	if err != nil {
		t.Fatalf("Error inesperado procesando ReporteGasto_2026.xlsx: %v", err)
	}

	if len(registros) != 1031 {
		t.Errorf("Se esperaban 1031 registros, se obtuvieron %d", len(registros))
	}
	if resumen.AnoEje != "2026" {
		t.Errorf("Se esperaba AnoEje '2026', se obtuvo %q", resumen.AnoEje)
	}
	if resumen.TotalMetas != 87 {
		t.Errorf("Se esperaban 87 metas únicas (sec_func), se obtuvieron %d", resumen.TotalMetas)
	}

	// Verificar primer registro (fila 2 del Excel)
	r0 := registros[0]
	if r0.CodPrograma != "0002" || r0.DescPrograma != "SALUD MATERNO NEONATAL" {
		t.Errorf("Programa incorrecto: %q - %q", r0.CodPrograma, r0.DescPrograma)
	}
	if r0.SecFunc != "0001" {
		t.Errorf("SecFunc esperada '0001', obtenida %q", r0.SecFunc)
	}
	if r0.Rubro != "18" {
		t.Errorf("Rubro esperado '18', obtenido %q", r0.Rubro)
	}
	if r0.Generica != "2.3" {
		t.Errorf("Genérica esperada '2.3', obtenida %q", r0.Generica)
	}
	if r0.Clasificador != "2.3.2.7.11.6" {
		t.Errorf("Clasificador esperado '2.3.2.7.11.6', obtenido %q", r0.Clasificador)
	}
	if r0.PIM != 44760 || r0.Certificado != 44200 || r0.SaldoPIM_CE != 560 {
		t.Errorf("Montos de fila 1 incorrectos: PIM=%.2f, CE=%.2f, SaldoPIM_CE=%.2f", r0.PIM, r0.Certificado, r0.SaldoPIM_CE)
	}
	if r0.Compromiso != 44200 || r0.Devengado != 44200 || r0.Girado != 44200 {
		t.Errorf("Consolidación mensual incorrecta en fila 1: C=%.2f, D=%.2f, G=%.2f", r0.Compromiso, r0.Devengado, r0.Girado)
	}

	// Verificar totales generales del archivo
	if resumen.TotalPIA != 53120752.00 {
		t.Errorf("TotalPIA esperado 53120752.00, obtenido %.2f", resumen.TotalPIA)
	}
	if resumen.TotalPIM != 81455866.00 {
		t.Errorf("TotalPIM esperado 81455866.00, obtenido %.2f", resumen.TotalPIM)
	}
	if resumen.TotalSaldoPIM_CE != 3659843.95 {
		t.Errorf("TotalSaldoPIM_CE esperado 3659843.95, obtenido %.2f", resumen.TotalSaldoPIM_CE)
	}
}

func TestLeerHojasXLS_ArchivosRealesOLE2(t *testing.T) {
	archivos := []string{
		filepath.Join("..", "..", "apuntes", "reporte_techos_financieros_cut.xls"),
		filepath.Join("..", "..", "apuntes", "reporte_total_girados_cut.xls"),
	}

	for _, ruta := range archivos {
		data, err := os.ReadFile(ruta)
		if err != nil {
			t.Skipf("Archivo .xls no disponible (%s): %v", ruta, err)
		}
		hojas, err := leerHojasXLS(data)
		if err != nil {
			t.Fatalf("Error leyendo OLE2 .xls (%s): %v", ruta, err)
		}
		if len(hojas) == 0 || len(hojas[0].Filas) == 0 {
			t.Fatalf("No se extrajeron filas del archivo .xls (%s)", ruta)
		}
	}
}

func writeBIFFRec(buf *bytes.Buffer, id uint16, payload []byte) {
	var hdr [4]byte
	binary.LittleEndian.PutUint16(hdr[0:2], id)
	binary.LittleEndian.PutUint16(hdr[2:4], uint16(len(payload)))
	buf.Write(hdr[:])
	buf.Write(payload)
}

func TestParsearStreamBIFF8_ReporteGasto86Columnas(t *testing.T) {
	headers := []string{
		"ano_eje", "departamento", "provincia", "pliego", "sec_ejec",
		"programa_pptal", "tipo_prod_proy", "producto_proyecto", "tipo_act_obra_ac", "activ_obra_accinv",
		"funcion", "division_fn", "grupo_fn", "meta", "finalidad", "unidad_medida",
		"cant_meta_anual", "cant_meta_sem", "avan_fisico_anual", "avan_fisico_sem", "sec_func",
		"departamento_meta", "provincia_meta", "distrito_meta", "fuente_financ", "rubro",
		"categoria_gasto", "tipo_transaccion", "generica", "subgenerica", "subgenerica_det", "especifica", "especifica_det",
		"mto_pia", "mto_modificaciones", "mto_pim", "mto_certificado", "mto_compro_anual",
		"mto_at_comp_01", "mto_at_comp_02", "mto_at_comp_03", "mto_at_comp_04", "mto_at_comp_05", "mto_at_comp_06",
		"mto_at_comp_07", "mto_at_comp_08", "mto_at_comp_09", "mto_at_comp_10", "mto_at_comp_11", "mto_at_comp_12",
		"mto_devenga_01", "mto_devenga_02", "mto_devenga_03", "mto_devenga_04", "mto_devenga_05", "mto_devenga_06",
		"mto_devenga_07", "mto_devenga_08", "mto_devenga_09", "mto_devenga_10", "mto_devenga_11", "mto_devenga_12",
		"mto_girado_01", "mto_girado_02", "mto_girado_03", "mto_girado_04", "mto_girado_05", "mto_girado_06",
		"mto_girado_07", "mto_girado_08", "mto_girado_09", "mto_girado_10", "mto_girado_11", "mto_girado_12",
		"mto_pagado_01", "mto_pagado_02", "mto_pagado_03", "mto_pagado_04", "mto_pagado_05", "mto_pagado_06",
		"mto_pagado_07", "mto_pagado_08", "mto_pagado_09", "mto_pagado_10", "mto_pagado_11", "mto_pagado_12",
	}

	rowTexts := map[int]string{
		0:  "2026",
		1:  "16. LORETO",
		2:  "01. MAYNAS",
		3:  "08. PUNCHANA",
		4:  "301429",
		5:  "0030.REDUCCION DE DELITOS Y FALTAS",
		6:  "3.PRODUCTO",
		7:  "3000355.PATRULLAJE POR SECTOR",
		8:  "5.ACTIVIDAD",
		9:  "5004156.PATRULLAJE MUNICIPAL POR SECTOR - SERENAZGO",
		10: "05.ORDEN PUBLICO Y SEGURIDAD",
		11: "014.ORDEN INTERNO",
		12: "0031.SEGURIDAD VECINAL Y COMUNAL",
		13: "1",
		14: "0105651.PATRULLAJE MUNICIPAL",
		15: "248.SECTOR",
		20: "15",
		21: "16.LORETO",
		22: "01.MAYNAS",
		23: "08.PUNCHANA",
		24: "5.RECURSOS DETERMINADOS",
		25: "07.FONDO DE COMPENSACION MUNICIPAL",
		26: "5.GASTOS CORRIENTES",
		27: "2.GASTOS PRESUPUESTARIOS",
		28: "3.BIENES Y SERVICIOS",
		29: "2.CONTRATACION DE SERVICIOS",
		30: "9.SERVICIOS DIVERSOS",
		31: "1.LOCACION DE SERVICIOS",
		32: "1.LOCACION DE SERVICIOS REALIZADOS POR PERSONA NATURAL",
	}

	var wb bytes.Buffer

	// Workbook Globals BOF (type 0x0005)
	bofGlobals := make([]byte, 16)
	binary.LittleEndian.PutUint16(bofGlobals[0:2], 0x0600)
	binary.LittleEndian.PutUint16(bofGlobals[2:4], 0x0005)
	writeBIFFRec(&wb, biffRecBOF, bofGlobals)

	// BOUNDSHEET "SheetGasto"
	bs := []byte{0, 0, 0, 0, 0, 0, 10, 0}
	bs = append(bs, []byte("SheetGasto")...)
	writeBIFFRec(&wb, biffRecBoundSheet, bs)

	// Construir SST con todos los headers + textos de fila
	var sstStrings []string
	sstStrings = append(sstStrings, headers...)
	colToSST := make(map[int]int)
	for col, txt := range rowTexts {
		colToSST[col] = len(sstStrings)
		sstStrings = append(sstStrings, txt)
	}

	var sstPayload bytes.Buffer
	var sstHdr [8]byte
	binary.LittleEndian.PutUint32(sstHdr[0:4], uint32(len(sstStrings)))
	binary.LittleEndian.PutUint32(sstHdr[4:8], uint32(len(sstStrings)))
	sstPayload.Write(sstHdr[:])
	for _, s := range sstStrings {
		var slen [2]byte
		binary.LittleEndian.PutUint16(slen[:], uint16(len(s)))
		sstPayload.Write(slen[:])
		sstPayload.WriteByte(0x00) // Compressed Latin-1
		sstPayload.WriteString(s)
	}
	writeBIFFRec(&wb, biffRecSST, sstPayload.Bytes())
	writeBIFFRec(&wb, biffRecEOF, nil)

	// Worksheet BOF (type 0x0010)
	bofSheet := make([]byte, 16)
	binary.LittleEndian.PutUint16(bofSheet[0:2], 0x0600)
	binary.LittleEndian.PutUint16(bofSheet[2:4], 0x0010)
	writeBIFFRec(&wb, biffRecBOF, bofSheet)

	// Fila 0: Headers vía LABELSST
	for c := 0; c < len(headers); c++ {
		var p [10]byte
		binary.LittleEndian.PutUint16(p[0:2], 0)
		binary.LittleEndian.PutUint16(p[2:4], uint16(c))
		binary.LittleEndian.PutUint32(p[6:10], uint32(c))
		writeBIFFRec(&wb, biffRecLabelSST, p[:])
	}

	// Fila 1: Textos vía LABELSST
	for col, sstIdx := range colToSST {
		var p [10]byte
		binary.LittleEndian.PutUint16(p[0:2], 1)
		binary.LittleEndian.PutUint16(p[2:4], uint16(col))
		binary.LittleEndian.PutUint32(p[6:10], uint32(sstIdx))
		writeBIFFRec(&wb, biffRecLabelSST, p[:])
	}

	// Fila 1: Montos vía NUMBER (0x0203)
	putNum := func(col int, val float64) {
		var p [14]byte
		binary.LittleEndian.PutUint16(p[0:2], 1)
		binary.LittleEndian.PutUint16(p[2:4], uint16(col))
		binary.LittleEndian.PutUint64(p[6:14], math.Float64bits(val))
		writeBIFFRec(&wb, biffRecNumber, p[:])
	}
	putNum(33, 100000.00) // PIA
	putNum(34, 25000.00)  // Modificaciones
	putNum(35, 125000.00) // PIM
	putNum(36, 95000.00)  // Certificado (CE) -> Saldo PIM - CE = 30000.00
	putNum(37, 80000.00)  // Compromiso Anual (CA)
	putNum(38, 40000.00)  // mto_at_comp_01
	putNum(39, 30000.00)  // mto_at_comp_02 -> Total C = 70000.00
	putNum(50, 60000.00)  // mto_devenga_01 -> Total D = 60000.00
	putNum(62, 58000.00)  // mto_girado_01  -> Total G = 58000.00
	putNum(74, 58000.00)  // mto_pagado_01  -> Total P = 58000.00

	writeBIFFRec(&wb, biffRecEOF, nil)

	hojas, err := parsearStreamBIFF8(wb.Bytes())
	if err != nil {
		t.Fatalf("Error parseando stream BIFF8: %v", err)
	}

	registros, resumen, err := procesarHojasReporteGasto(hojas, "ReporteGasto_2026.xls")
	if err != nil {
		t.Fatalf("Error procesando hojas BIFF8: %v", err)
	}

	if len(registros) != 1 {
		t.Fatalf("Se esperaba 1 registro, se obtuvo %d", len(registros))
	}
	r := registros[0]
	if r.Clasificador != "2.3.2.9.1.1" {
		t.Errorf("Clasificador esperado '2.3.2.9.1.1', obtenido %q", r.Clasificador)
	}
	if r.SecFunc != "0015" {
		t.Errorf("SecFunc esperada '0015', obtenida %q", r.SecFunc)
	}
	if r.SaldoPIM_CE != 30000.00 || r.Compromiso != 70000.00 || resumen.TotalSaldoPIM_CE != 30000.00 {
		t.Errorf("Cálculos en BIFF8 incorrectos: SaldoPIM_CE=%.2f, Comp=%.2f", r.SaldoPIM_CE, r.Compromiso)
	}
}

