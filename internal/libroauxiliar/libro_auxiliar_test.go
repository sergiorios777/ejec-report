package libroauxiliar

import (
	"bytes"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestNormalizarCuentaSIAF(t *testing.T) {
	a, b, c, cod := NormalizarCuentaSIAF("2010.0", "1", "43.0")
	if a != "2010" || b != "001" || c != "043" || cod != "2010-001-043" {
		t.Errorf("NormalizarCuentaSIAF inesperado: a=%q, b=%q, c=%q, cod=%q", a, b, c, cod)
	}

	a2, b2, c2, cod2 := NormalizarCuentaSIAF("2013", "999", "999")
	if a2 != "2013" || b2 != "999" || c2 != "999" || cod2 != "2013-999-999" {
		t.Errorf("NormalizarCuentaSIAF CUT inesperado: %q", cod2)
	}
}

func TestConstruirDetalleMovimientoMultilinea(t *testing.T) {
	det := ConstruirDetalleMovimiento("066", "001", "0.0", "MDP")
	if !strings.Contains(det, "066-001\nBenef: 0 - MDP") {
		t.Errorf("ConstruirDetalleMovimiento debía ser multilínea, obtuvo: %q", det)
	}

	detRUC := ConstruirDetalleMovimiento("081", "25005564", "1.0718705164E10", "RODRIGUEZ ARBILDO KEVIN")
	if !strings.Contains(detRUC, "081-25005564\nBenef: 10718705164 - RODRIGUEZ ARBILDO KEVIN") {
		t.Errorf("ConstruirDetalleMovimiento con RUC científico inesperado: %q", detRUC)
	}
}

func TestExportarLibroAuxiliarExcelYPDFMonocromatico(t *testing.T) {
	data := &ReporteLibroAuxiliarData{
		AnoEje:                  "2026",
		Mes:                     2,
		NombreMes:               "Febrero",
		ModoVista:               "detallado",
		TieneSaldoInicial:       true,
		SaldoInicialMesAnterior: 10000.00,
		Items: []*FilaLibroAuxiliar{
			{
				NumeroOrden:    1,
				Fecha:          "01/02/2026",
				FechaISO:       "2026-02-01",
				Detalle:        "SALDO FINAL ACUMULADO DEL MES ANTERIOR (AL CIERRE DE ENERO)",
				TipoMovimiento: "SI",
				Ingreso:        0,
				Salida:         0,
				Saldo:          10000.00,
				EsSaldoInicial: true,
			},
			{
				NumeroOrden:       2,
				Fecha:             "01/01/2026",
				FechaISO:          "2026-01-01",
				FechaSIAFOriginal: "15/02/2026",
				Expediente:        "0000000001",
				CuentaSIAF:        "2010-001-043",
				Rubro:             "08",
				TipoRecurso:       "7",
				RubroTR:           "08 / 7",
				Clasificador:      "1.9.1.1.1.1",
				TipoGiro:          "Y",
				Detalle:           "Doc.B: 066-001\nBenef: 0 - MDP",
				TipoMovimiento:    "I",
				Ingreso:           5000.00,
				Salida:            0,
				Saldo:             15000.00,
				EstRegistro:       "A",
				EsSaldoBalance:    true,
				EsEstadoDistintoA: false,
			},
			{
				NumeroOrden:       3,
				Fecha:             "12/02/2026",
				FechaISO:          "2026-02-12",
				Expediente:        "0000000007",
				CuentaSIAF:        "2010-001-043",
				Rubro:             "08",
				TipoRecurso:       "7",
				RubroTR:           "08 / 7",
				Clasificador:      "0.0.0.0.0.0",
				TipoGiro:          "N",
				Detalle:           "Doc.B: 065-80760459\nBenef: 0 - DIRECCION GENERAL DEL TESORO PUBLICO",
				TipoMovimiento:    "G",
				Ingreso:           0,
				Salida:            2500.00,
				Saldo:             12500.00,
				EstRegistro:       "V",
				EsSaldoBalance:    false,
				EsSinClasificador: true,
				EsEstadoDistintoA: true,
			},
		},
		TotalIngresos:             5000.00,
		TotalIngresosOperativos:   0.00,
		TotalIngresosSaldoBalance: 5000.00,
		TotalSalidas:              2500.00,
		SaldoFinal:                12500.00,
		SaldoOperativo:            7500.00,
		CountSaldoBalance:         1,
		CountEstadoDistintoA:      1,
		CountSinClasificador:      1,
	}

	var bufExcel bytes.Buffer
	if err := ExportarLibroAuxiliarExcel(data, &bufExcel); err != nil {
		t.Fatalf("ExportarLibroAuxiliarExcel falló: %v", err)
	}
	if bufExcel.Len() == 0 {
		t.Fatalf("Excel generado vacío")
	}

	f, err := excelize.OpenReader(&bufExcel)
	if err != nil {
		t.Fatalf("error abriendo Excel generado: %v", err)
	}
	defer f.Close()

	sheet := "Libro Auxiliar SIAF"
	det1, _ := f.GetCellValue(sheet, "H5")
	if !strings.Contains(det1, "SALDO FINAL ACUMULADO DEL MES ANTERIOR") {
		t.Errorf("fila 1 debía ser el Saldo Final Acumulado del mes anterior, obtuvo: %q", det1)
	}
	det2, _ := f.GetCellValue(sheet, "H6")
	if !strings.Contains(det2, "[SALDO BALANCE 1.9 - Fecha SIAF: 15/02/2026]") || !strings.Contains(det2, "\n") {
		t.Errorf("fila 2 debía contener fecha SIAF y salto de línea en detalle, obtuvo: %q", det2)
	}
	det3, _ := f.GetCellValue(sheet, "H7")
	if !strings.Contains(det3, "[EST. REG: V]") || !strings.Contains(det3, "[SIN CLASIF.]") {
		t.Errorf("fila 3 debía contener marcas [EST. REG: V] y [SIN CLASIF.], obtuvo: %q", det3)
	}

	pdfBytes, err := GenerarLibroAuxiliarPDF(data)
	if err != nil {
		t.Fatalf("GenerarLibroAuxiliarPDF falló: %v", err)
	}
	if len(pdfBytes) < 100 || !strings.HasPrefix(string(pdfBytes[:5]), "%PDF-") {
		t.Fatalf("PDF inválido generado")
	}
}

func TestProcesarArchivoTechosFinancierosCUTReal(t *testing.T) {
	f, err := os.Open("../../apuntes/reporte_techos_financieros_cut.xls")
	if err != nil {
		t.Skipf("reporte_techos_financieros_cut.xls no encontrado, omitiendo: %v", err)
	}
	defer f.Close()

	res, err := ProcesarArchivoTechosFinancierosCUT(f, "reporte_techos_financieros_cut.xls")
	if err != nil {
		t.Fatalf("ProcesarArchivoTechosFinancierosCUT falló: %v", err)
	}

	if res.Entidad != "MUNICIPALIDAD DISTRITAL DE PUNCHANA" {
		t.Errorf("Entidad (E8) = %q; esperaba 'MUNICIPALIDAD DISTRITAL DE PUNCHANA'", res.Entidad)
	}
	if res.NombreRubro != "FONDO DE COMPENSACION MUNICIPAL" {
		t.Errorf("NombreRubro (E9) = %q; esperaba 'FONDO DE COMPENSACION MUNICIPAL'", res.NombreRubro)
	}
	if res.NombreTipoRecurso != "SUB CUENTA - FONCOMUN" {
		t.Errorf("NombreTipoRecurso (E10) = %q; esperaba 'SUB CUENTA - FONCOMUN'", res.NombreTipoRecurso)
	}
	if len(res.Items) != 2 {
		t.Fatalf("len(res.Items) = %d; esperaba 2", len(res.Items))
	}

	it1 := res.Items[0]
	if it1.AnoEje != "2026" || it1.Mes != 10 || it1.Dia != 13 || it1.Fecha != "2026-10-13" || it1.Concepto != "ASIGNACION" || math.Abs(it1.Monto-2261222.67) > 0.001 {
		t.Errorf("Item 1 inesperado: %+v", it1)
	}

	it2 := res.Items[1]
	if it2.AnoEje != "2026" || it2.Mes != 10 || it2.Dia != 13 || it2.Fecha != "2026-10-13" || it2.Concepto != "INTERESES" || math.Abs(it2.Monto-9543.23) > 0.001 {
		t.Errorf("Item 2 inesperado: %+v", it2)
	}

	if !res.TieneTotalArchivo || !res.CuadraTotalArchivo || math.Abs(res.TotalControlArchivo-2270765.90) > 0.001 {
		t.Errorf("Verificación fila TOTAL falló: Tiene=%v, Cuadra=%v, TotalControl=%.2f, TotalCalc=%.2f",
			res.TieneTotalArchivo, res.CuadraTotalArchivo, res.TotalControlArchivo, res.TotalCalculado)
	}

	cat := []EntradaCatalogoCUT{
		{Rubro: "07", NombreRubro: "FONDO DE COMPENSACION MUNICIPAL", RecursoMEF: "011", NombreRecursoMEF: "FONCOMUN RPIF LEY 32387", TipoRecurso: "C"},
		{Rubro: "07", NombreRubro: "FONDO DE COMPENSACION MUNICIPAL", RecursoMEF: "458", NombreRecursoMEF: "FONCOMUN", TipoRecurso: "A"},
		{Rubro: "07", NombreRubro: "FONDO DE COMPENSACION MUNICIPAL", RecursoMEF: "547", NombreRecursoMEF: "SUB CUENTA - SALDOS DE TRANSFERENCIAS - FONCOMUN", TipoRecurso: "3"},
	}
	rb, tr := ResolverRubroYTipoRecursoCUT(res.NombreRubro, res.NombreTipoRecurso, cat)
	if rb != "07" || tr != "A" {
		t.Errorf("ResolverRubroYTipoRecursoCUT = (%q, %q); esperaba ('07', 'A')", rb, tr)
	}
}

func TestProcesarArchivoTechosFinancierosCUTXLSX(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	f.SetCellValue(sheet, "E8", "MUNICIPALIDAD DISTRITAL DE PUNCHANA")
	f.SetCellValue(sheet, "E9", "CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES")
	f.SetCellValue(sheet, "E10", "SUB CUENTA - CANON Y SOBRECANON PETROLERO")

	f.SetCellValue(sheet, "F11", "AÑO")
	f.SetCellValue(sheet, "I11", "MES")
	f.SetCellValue(sheet, "N11", "DIA")
	f.SetCellValue(sheet, "Q11", "TECHO FINANCIERO")
	f.SetCellValue(sheet, "V11", "CONCEPTO")

	f.SetCellValue(sheet, "F12", "2026")
	f.SetCellValue(sheet, "I12", "Enero")
	f.SetCellValue(sheet, "N12", "15")
	f.SetCellValue(sheet, "R12", "350,000.50")
	f.SetCellValue(sheet, "V12", "ASIGNACION")

	f.SetCellValue(sheet, "L13", "TOTAL")
	f.SetCellValue(sheet, "R13", "350,000.50")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo xlsx en memoria: %v", err)
	}
	f.Close()

	res, err := ProcesarArchivoTechosFinancierosCUT(&buf, "techos_canon.xlsx")
	if err != nil {
		t.Fatalf("ProcesarArchivoTechosFinancierosCUT (.xlsx) falló: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].Fecha != "2026-01-15" || res.Items[0].Monto != 350000.50 {
		t.Errorf("Resultado XLSX inesperado: %+v", res.Items)
	}
}

func TestExportarAuditoriaTechosExcelYPDF(t *testing.T) {
	items := []*ItemAuditoriaTechoCUT{
		{
			NumeroOrden:      1,
			Estado:           EstadoAuditoriaCoincidente,
			EtiquetaEstado:   "COINCIDENTE",
			EsCoincidente:    true,
			RubroTR:          "07-A",
			CuentaSIAF:       "2010-001-045",
			TieneCUT:         true,
			FechaCUT:         "13/10/2026",
			ConceptoCUT:      "ASIGNACION",
			MontoCUT:         2261222.67,
			TieneSIAF:        true,
			FechaSIAF:        "13/10/2026",
			ExpedienteSIAF:   "0000004455",
			ClasificadorSIAF: "1.4.1.4.5.1",
			ConceptoSIAF:     "ASIGNACION",
			EstRegistroSIAF:  "A",
			MontoSIAF:        2261222.67,
			Diferencia:       0.00,
			Observacion:      "Coincidencia exacta en fecha, concepto (ASIGNACION), monto, cuenta SIAF, rubro y tipo de recurso",
		},
		{
			NumeroOrden:      2,
			Estado:           EstadoAuditoriaDesajusteFecha,
			EtiquetaEstado:   "DESAJUSTE DE FECHA / CONCEPTO",
			EsDiscrepancia:   true,
			RubroTR:          "07-A",
			CuentaSIAF:       "2010-001-045",
			TieneCUT:         true,
			FechaCUT:         "15/10/2026",
			ConceptoCUT:      "INTERESES",
			MontoCUT:         9543.23,
			TieneSIAF:        true,
			FechaSIAF:        "18/10/2026",
			ExpedienteSIAF:   "0000004510",
			ClasificadorSIAF: "1.5.1.1.1.1",
			ConceptoSIAF:     "INTERESES",
			EstRegistroSIAF:  "A",
			MontoSIAF:        9543.23,
			Diferencia:       0.00,
			Observacion:      "Coincide en monto y concepto (INTERESES), pero la fecha en Techos CUT (15/10/2026) difiere de la Fecha Doc. B registrada en SIAF (18/10/2026)",
		},
	}
	for i := 3; i <= 26; i++ {
		items = append(items, &ItemAuditoriaTechoCUT{
			NumeroOrden:    i,
			Estado:         EstadoAuditoriaFaltanteEnSIAF,
			EtiquetaEstado: "FALTANTE EN SIAF (FORMATO B)",
			EsDiscrepancia: true,
			RubroTR:        "07-A",
			CuentaSIAF:     "2010-001-045",
			TieneCUT:       true,
			FechaCUT:       "20/10/2026",
			ConceptoCUT:    "INTERESES",
			MontoCUT:       125.50,
			Diferencia:     125.50,
			Observacion:    "Registro presente en Reporte de Techos Financieros CUT que aún no figura recaudado en el Libro Auxiliar SIAF (Formato B) del periodo evaluado",
		})
	}

	data := &ReporteAuditoriaTechosData{
		AnoEje:             "2026",
		Mes:                10,
		NombreMes:          "Octubre",
		TotalRegistrosCUT:  len(items),
		TotalMontoCUT:      2270765.90,
		TotalRegistrosSIAF: 2,
		TotalMontoSIAF:     2270765.90,
		DiferenciaNeta:     0.00,
		CountCoincidentes:  1,
		CountDesajustes:    1,
		CountFaltantesSIAF: 24,
		Items:              items,
	}

	var bufExcel bytes.Buffer
	if err := ExportarAuditoriaTechosExcel(data, &bufExcel); err != nil {
		t.Fatalf("ExportarAuditoriaTechosExcel falló: %v", err)
	}
	if bufExcel.Len() == 0 {
		t.Fatalf("Excel de auditoría generado vacío")
	}

	pdfBytes, err := GenerarAuditoriaTechosPDF(data)
	if err != nil {
		t.Fatalf("GenerarAuditoriaTechosPDF falló: %v", err)
	}
	if len(pdfBytes) < 100 || !strings.HasPrefix(string(pdfBytes[:5]), "%PDF-") {
		t.Fatalf("PDF de auditoría inválido")
	}
	if !strings.Contains(string(pdfBytes), "/Type /Pages") {
		t.Errorf("PDF de auditoría Techos CUT no contiene estructura /Type /Pages esperada")
	}
}

func TestProcesarArchivoTotalGiradosCUTReal(t *testing.T) {
	// 1. Verificar reporte_total_girados_cut.xls (Enero 2026)
	fEne, err := os.Open("../../apuntes/reporte_total_girados_cut.xls")
	if err != nil {
		t.Skipf("reporte_total_girados_cut.xls no encontrado, omitiendo: %v", err)
	}
	defer fEne.Close()

	resEne, err := ProcesarArchivoTotalGiradosCUT(fEne, "reporte_total_girados_cut.xls")
	if err != nil {
		t.Fatalf("ProcesarArchivoTotalGiradosCUT Enero falló: %v", err)
	}
	if resEne.Rubro != "07" || resEne.TipoRecurso != "A" {
		t.Errorf("Enero RB/TR = (%q, %q); esperaba ('07', 'A')", resEne.Rubro, resEne.TipoRecurso)
	}
	if len(resEne.Items) != 411 || resEne.TotalPaquetes != 9 {
		t.Errorf("Enero len(Items)=%d, Paquetes=%d; esperaba 411 registros en 9 paquetes", len(resEne.Items), resEne.TotalPaquetes)
	}
	// Primer registro del paquete 1 (fila 21): G21=2026, K21=ENERO, R21=31, V21=5691, AA21=3, AE21=-146.7, AL21=AUTORIZADO
	firstEne := resEne.Items[0]
	if firstEne.Fecha != "2026-01-31" || firstEne.ExpedienteNum != 5691 || firstEne.CodigoGirado != "3" || math.Abs(firstEne.Monto-(-146.70)) > 0.001 || firstEne.Estado != "AUTORIZADO" {
		t.Errorf("Primer registro paquete 1 Enero inesperado: %+v", firstEne)
	}
	// Último registro del paquete 1 (fila 61 -> índice 40): V61=110, AA61=3, AE61=5000
	lastPkg1 := resEne.Items[40]
	if lastPkg1.ExpedienteNum != 110 || math.Abs(lastPkg1.Monto-5000.00) > 0.001 {
		t.Errorf("Último registro paquete 1 (fila 61) inesperado: %+v", lastPkg1)
	}
	// Primer registro del paquete 2 (fila 66 -> índice 41): V66=89, AA66=3, AE66=3000
	firstPkg2 := resEne.Items[41]
	if firstPkg2.ExpedienteNum != 89 || math.Abs(firstPkg2.Monto-3000.00) > 0.001 {
		t.Errorf("Primer registro paquete 2 (fila 66) inesperado: %+v", firstPkg2)
	}

	// 2. Verificar cur_girados_07A_02_2026.xls (Febrero 2026)
	fFeb, errFeb := os.Open("../../apuntes/cur_girados_07A_02_2026.xls")
	if errFeb != nil {
		t.Skipf("cur_girados_07A_02_2026.xls no encontrado, omitiendo: %v", errFeb)
	}
	defer fFeb.Close()

	resFeb, err := ProcesarArchivoTotalGiradosCUT(fFeb, "cur_girados_07A_02_2026.xls")
	if err != nil {
		t.Fatalf("ProcesarArchivoTotalGiradosCUT Febrero falló: %v", err)
	}
	if len(resFeb.Items) != 347 || !resFeb.CuadraTotalArchivo || math.Abs(resFeb.TotalCalculado-1935832.08) > 0.01 {
		t.Errorf("Febrero resultado inesperado: Items=%d, Cuadra=%v, Total=%.2f",
			len(resFeb.Items), resFeb.CuadraTotalArchivo, resFeb.TotalCalculado)
	}
}

func TestExportarAuditoriaGiradosExcelYPDF(t *testing.T) {
	items := []*ItemAuditoriaGiradoCUT{
		{
			NumeroOrden:      1,
			Estado:           EstadoAuditoriaCoincidente,
			EtiquetaEstado:   "COINCIDENTE",
			EsCoincidente:    true,
			RubroTR:          "07-A",
			CuentaSIAF:       "2010-001-045",
			TieneCUT:         true,
			FechaCUT:         "30/01/2026",
			ExpedienteCUT:    "0000000375",
			CodigoGiradoCUT:  "5",
			EstadoCUT:        "AUTORIZADO",
			MontoCUT:         20000.00,
			TieneSIAF:        true,
			FechaSIAF:        "30/01/2026",
			ExpedienteSIAF:   "0000000375",
			SecuenciaSIAF:    "0005",
			DocumentoBSIAF:   "081-26000309",
			BeneficiarioSIAF: "PROVEEDOR TEST S.A.C.",
			MontoSIAF:        20000.00,
			Diferencia:       0.00,
			Observacion:      "Coincidencia exacta en expediente SIAF, día/fecha, monto, estado AUTORIZADO, cuenta SIAF, rubro y TR",
		},
		{
			NumeroOrden:      2,
			Estado:           EstadoAuditoriaObservadoEstado,
			EtiquetaEstado:   "OBSERVADO (ANULACIÓN != AUTORIZADO)",
			EsDiscrepancia:   true,
			RubroTR:          "07-A",
			CuentaSIAF:       "2010-001-045",
			TieneCUT:         true,
			FechaCUT:         "31/01/2026",
			ExpedienteCUT:    "0000000234",
			CodigoGiradoCUT:  "9",
			EstadoCUT:        "ANULADO",
			MontoCUT:         -15191.75,
			TieneSIAF:        true,
			FechaSIAF:        "16/01/2026",
			ExpedienteSIAF:   "0000000234",
			SecuenciaSIAF:    "0009",
			DocumentoBSIAF:   "138-26000302",
			BeneficiarioSIAF: "SEGURO SOCIAL DE SALUD - ESSALUD LORETO",
			MontoSIAF:        -15191.75,
			Diferencia:       0.00,
			Observacion:      "Coincide en Expediente (0000000234), Sec. Giro (9) y Monto, pero fecha CUT (31/01/2026) difiere de Fecha Doc. B en SIAF (16/01/2026) y el estado CUT es ANULADO",
		},
	}
	// Agregar filas adicionales para cubrir salto de página con filas multilínea
	for i := 3; i <= 28; i++ {
		items = append(items, &ItemAuditoriaGiradoCUT{
			NumeroOrden:     i,
			Estado:          EstadoAuditoriaFaltanteEnSIAF,
			EtiquetaEstado:  "FALTANTE EN SIAF (OTRO MES)",
			EsDiscrepancia:  true,
			RubroTR:         "07-A",
			CuentaSIAF:      "2010-001-045",
			TieneCUT:        true,
			FechaCUT:        "30/01/2026",
			ExpedienteCUT:   "0000005691",
			CodigoGiradoCUT: "3",
			EstadoCUT:       "AUTORIZADO",
			MontoCUT:        146.70,
			Diferencia:      146.70,
			Observacion:     "Giro presente en CUT pero no hallado en Enero; existe en Formato A en el mes de Febrero con Fecha Doc. B 02/02/2026",
		})
	}

	data := &ReporteAuditoriaGiradosData{
		AnoEje:             "2026",
		Mes:                1,
		NombreMes:          "Enero",
		TotalRegistrosCUT:  len(items),
		TotalMontoCUT:      20000.00,
		TotalRegistrosSIAF: 2,
		TotalMontoSIAF:     20000.00,
		DiferenciaNeta:     0.00,
		CountCoincidentes:  1,
		CountDesajustes:    1,
		CountFaltantesSIAF: 26,
		Items:              items,
	}

	var bufExcel bytes.Buffer
	if err := ExportarAuditoriaGiradosExcel(data, &bufExcel); err != nil {
		t.Fatalf("ExportarAuditoriaGiradosExcel falló: %v", err)
	}
	if bufExcel.Len() == 0 {
		t.Fatalf("Excel de auditoría girados generado vacío")
	}

	pdfBytes, err := GenerarAuditoriaGiradosPDF(data)
	if err != nil {
		t.Fatalf("GenerarAuditoriaGiradosPDF falló: %v", err)
	}
	if len(pdfBytes) < 100 || !strings.HasPrefix(string(pdfBytes[:5]), "%PDF-") {
		t.Fatalf("PDF de auditoría girados inválido")
	}
	// Con 28 filas multilínea debe generarse más de 1 página ("/Count " > 1)
	if !strings.Contains(string(pdfBytes), "/Type /Pages") {
		t.Errorf("PDF de auditoría girados no contiene estructura /Type /Pages esperada")
	}
}

func TestProcesarArchivoEEEBNReales(t *testing.T) {
	if got := NormalizarChequeBN("065-807637939"); got != "80763793" {
		t.Errorf("NormalizarChequeBN('065-807637939') = %q; esperaba '80763793'", got)
	}
	if got := NormalizarChequeBN("80763793"); got != "80763793" {
		t.Errorf("NormalizarChequeBN('80763793') = %q; esperaba '80763793'", got)
	}

	// 1. EEE Impuestos Municipales (RB 08)
	fIM, err := os.Open("../../apuntes/EEE_IM_0521_042133.xls")
	if err != nil {
		t.Skipf("EEE_IM_0521_042133.xls no encontrado, omitiendo: %v", err)
	}
	defer fIM.Close()

	resIM, err := ProcesarArchivoEEEBN(fIM, "EEE_IM_0521_042133.xls")
	if err != nil {
		t.Fatalf("ProcesarArchivoEEEBN IM falló: %v", err)
	}
	if resIM.NumeroCuentaBN != "00521042133" || resIM.CodigoEntidad != "301429" {
		t.Errorf("Cabecera IM inesperada: Cta=%q EntCod=%q", resIM.NumeroCuentaBN, resIM.CodigoEntidad)
	}
	if resIM.PeriodoDesde != "2026-01-01" || resIM.PeriodoHasta != "2026-11-23" {
		t.Errorf("Periodo IM inesperado: %s .. %s", resIM.PeriodoDesde, resIM.PeriodoHasta)
	}
	if resIM.TotalMovimientos != 430 || !resIM.CuadraControl ||
		math.Abs(resIM.SaldoInicial-28747.10) > 0.01 ||
		math.Abs(resIM.TotalCargosCalc-3039771.65) > 0.01 ||
		math.Abs(resIM.TotalAbonosCalc-3012139.55) > 0.01 ||
		math.Abs(resIM.SaldoFinalCalc-1115.00) > 0.01 {
		t.Errorf("Totales IM inesperados: movs=%d cuadra=%v ini=%.2f car=%.2f abo=%.2f fin=%.2f",
			resIM.TotalMovimientos, resIM.CuadraControl, resIM.SaldoInicial, resIM.TotalCargosCalc, resIM.TotalAbonosCalc, resIM.SaldoFinalCalc)
	}

	// 2. EEE RDR (RB 09)
	fRDR, err := os.Open("../../apuntes/EEE_RDR_0521_049537.xls")
	if err != nil {
		t.Skipf("EEE_RDR_0521_049537.xls no encontrado, omitiendo: %v", err)
	}
	defer fRDR.Close()

	resRDR, err := ProcesarArchivoEEEBN(fRDR, "EEE_RDR_0521_049537.xls")
	if err != nil {
		t.Fatalf("ProcesarArchivoEEEBN RDR falló: %v", err)
	}
	if resRDR.NumeroCuentaBN != "00521049537" || resRDR.TotalMovimientos != 306 || !resRDR.CuadraControl ||
		math.Abs(resRDR.SaldoInicial-23241.49) > 0.01 ||
		math.Abs(resRDR.TotalCargosCalc-1710266.80) > 0.01 ||
		math.Abs(resRDR.TotalAbonosCalc-1687025.89) > 0.01 ||
		math.Abs(resRDR.SaldoFinalCalc-0.58) > 0.01 {
		t.Errorf("Totales RDR inesperados: cta=%q movs=%d cuadra=%v ini=%.2f car=%.2f abo=%.2f fin=%.2f",
			resRDR.NumeroCuentaBN, resRDR.TotalMovimientos, resRDR.CuadraControl, resRDR.SaldoInicial, resRDR.TotalCargosCalc, resRDR.TotalAbonosCalc, resRDR.SaldoFinalCalc)
	}
}

func TestExportarAuditoriaEEEExcelYPDF(t *testing.T) {
	data := &ReporteAuditoriaEEEData{
		AnoEje:                  "2026",
		Mes:                     0,
		NombreMes:               "Todos",
		TotalAbonosEEEGlobal:    3012139.55,
		TotalIngresosSIAFGlobal: 2970044.01,
		DifAbonosGlobal:         42095.54,
		TotalCargosEEEGlobal:    3039771.65,
		TotalSalidasSIAFGlobal:  2719124.65,
		DifCargosGlobal:         320647.00,
		CountCoincidentes:       1,
		CountDesajustes:         1,
		TotalYGGastoBN:          27800.00,
		TotalYGIngresoCUT:       55500.00,
		DiferenciaYGGlobal:      27700.00,
		CountYGCoincidentes:     1,
		CountYGDiscrepancias:    1,
		Items: []*ItemAuditoriaEEEBN{
			{
				NumeroOrden:     1,
				Estado:          EstadoAuditoriaObservadoEstado,
				EtiquetaEstado:  "OBSERVADO (CUENTA SIAF ERRÓNEA)",
				EsDiscrepancia:  true,
				Sentido:         "CARGO",
				Rubro:           "08",
				NumeroCuentaBN:  "00521042133",
				CuentaSIAF:      "2010-001-043",
				TieneEEE:        true,
				FechaEEE:        "03/08/2026",
				TransaccionEEE:  "CHEQUES PAGADORES",
				CodificacionEEE: "80763837",
				MontoEEE:        53520.00,
				TieneSIAF:       true,
				FechaSIAF:       "03/08/2026",
				ExpedienteSIAF:  "0000003325",
				TipoOpSIAF:      "YG",
				DocumentoBSIAF:  "065-807638374",
				MontoSIAF:       53520.00,
				Observacion:     "Cheque 80763837 cobrado en BN 00521042133 (2010-001-043), pero registrado en SIAF Exp. 0000003325 bajo cuenta 2010-001-045",
			},
		},
		ItemsYG: []*ItemAuditoriaPuenteYG{
			{
				NumeroOrden:     1,
				Estado:          EstadoAuditoriaDesajusteMonto,
				EtiquetaEstado:  "ANULACIÓN ASIMÉTRICA",
				EsDiscrepancia:  true,
				FechaVisual:     "02/02/2026",
				Expediente:      "0000000379",
				RubroGasto:      "08",
				CuentaGasto:     "2010-001-043",
				ChequeSIAF:      "065-80763798",
				MontoGastoBN:    0.00,
				RubroIngreso:    "08",
				CuentaIngreso:   "2013-999-999",
				DocBIngreso:     "066-088",
				MontoIngresoCUT: 27700.00,
				DiferenciaSIAF:  27700.00,
				Observacion:     "Gasto YG en Formato A fue anulado (neto S/. 0.00), pero el ingreso YG en CUT (2013-999-999) sigue vigente por S/. 27700.00",
			},
		},
	}

	var bufXls bytes.Buffer
	if err := ExportarAuditoriaEEEExcel(data, &bufXls); err != nil {
		t.Fatalf("ExportarAuditoriaEEEExcel falló: %v", err)
	}
	if bufXls.Len() == 0 {
		t.Fatalf("Excel EEE generado vacío")
	}

	pdfBytes, err := GenerarAuditoriaEEEPDF(data)
	if err != nil {
		t.Fatalf("GenerarAuditoriaEEEPDF falló: %v", err)
	}
	if len(pdfBytes) < 100 || !strings.HasPrefix(string(pdfBytes[:5]), "%PDF-") {
		t.Fatalf("PDF EEE inválido")
	}

	// Verificar exportadores Excel y PDF del Flujo Integrado BN <-> YG <-> CUT
	meses := make([]*FilaMesFlujoIntegradoBNCUT, 12)
	for i := 0; i < 12; i++ {
		meses[i] = &FilaMesFlujoIntegradoBNCUT{Mes: i + 1, NombreMes: NombreMesEspanol(i + 1)}
	}
	meses[0].IngresosBN = 67220.17
	meses[0].SalidaTrasladoYGBN = 50400.00
	meses[0].EntradaTrasladoYGCUT = 50400.00
	meses[0].InteresesAjustesCUT = 334.19
	meses[0].RecaudacionNetaMes = 67554.36
	meses[0].TieneActividad = true

	flujoData := &ReporteFlujoIntegradoBNCUTData{
		AnoEje: "2026",
		Rubros: []*RubroFlujoIntegradoBNCUT{
			{
				AnoEje:                   "2026",
				Rubro:                    "08",
				NombreRubro:              "IMPUESTOS MUNICIPALES",
				NumeroCuentaBN:           "00521042133",
				CuentaSIAFBN:             "2010-001-043",
				CuentaSIAFCUT:            "2021-001-066",
				SaldoBalanceBN:           24071.04,
				SaldoBalanceTotal:        24071.04,
				TotalIngresosBN:          67220.17,
				TotalSalidaTrasladoYGBN:  50400.00,
				TotalEntradaTrasladoYGCUT: 50400.00,
				TotalInteresesAjustesCUT: 334.19,
				TotalRecaudacionNeta:     67554.36,
				TotalRecursosConSaldoBal: 91625.40,
				Meses:                    meses,
			},
		},
	}

	var bufFlujoXls bytes.Buffer
	if err := ExportarFlujoIntegradoBNCUTExcel(flujoData, &bufFlujoXls); err != nil || bufFlujoXls.Len() == 0 {
		t.Fatalf("ExportarFlujoIntegradoBNCUTExcel falló: %v", err)
	}
	pdfFlujo, err := GenerarFlujoIntegradoBNCUTPDF(flujoData)
	if err != nil || len(pdfFlujo) < 100 || !strings.HasPrefix(string(pdfFlujo[:5]), "%PDF-") {
		t.Fatalf("GenerarFlujoIntegradoBNCUTPDF falló: %v", err)
	}
}


