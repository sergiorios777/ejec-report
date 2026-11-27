package libroauxiliar

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

// ExportarAuditoriaEEEExcel genera un libro Excel con 2 hojas:
// 1) "Conciliacion_EEE_BN": Movimientos bancarios EEE (Abonos y Cargos) vs. Libro Auxiliar SIAF (Formato B y A)
// 2) "Puente_YG_BN_CUT": Auditoría integral de traslados YG (Cheque EEE <-> Salida BN <-> Ingreso 2013-999-999 <-> Techo CUT)
func ExportarAuditoriaEEEExcel(data *ReporteAuditoriaEEEData, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	estiloTitulo, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	estiloSub, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "333333"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	estiloCab, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 2},
		},
	})
	estiloCelda, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloCeldaBold, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloIzq, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloIzqBold, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloMon, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "000000"},
		NumFmt:    4,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloMonBold, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		NumFmt:    4,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloTot, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		NumFmt:    4,
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F8FAFC"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 6},
		},
	})

	// ============================================================
	// HOJA 1: CONCILIACIÓN EEE BN vs. LIBRO AUXILIAR SIAF
	// ============================================================
	sh1 := "Conciliacion_EEE_BN"
	f.SetSheetName("Sheet1", sh1)

	_ = f.MergeCell(sh1, "A1", "O1")
	_ = f.SetCellValue(sh1, "A1", "AUDITORÍA DE ESTADOS BANCARIOS ELECTRÓNICOS (BN) vs. LIBRO AUXILIAR SIAF (RUBROS 08 Y 09)")
	_ = f.SetCellStyle(sh1, "A1", "O1", estiloTitulo)

	_ = f.MergeCell(sh1, "A2", "O2")
	sub1 := fmt.Sprintf("Año Fiscal: %s | Periodo: %s | Abonos EEE: S/. %s vs SIAF: S/. %s | Cargos EEE: S/. %s vs SIAF: S/. %s",
		data.AnoEje, data.NombreMes,
		formatoMonedaPDF(data.TotalAbonosEEEGlobal), formatoMonedaPDF(data.TotalIngresosSIAFGlobal),
		formatoMonedaPDF(data.TotalCargosEEEGlobal), formatoMonedaPDF(data.TotalSalidasSIAFGlobal),
	)
	if data.FiltroDesc != "" {
		sub1 += " | " + data.FiltroDesc
	}
	_ = f.SetCellValue(sh1, "A2", sub1)
	_ = f.SetCellStyle(sh1, "A2", "O2", estiloSub)

	headers1 := []string{
		"N°", "Estado Auditoría", "Sentido", "RB", "Cuenta BN", "Cuenta SIAF",
		"Fecha EEE", "Transacción EEE", "Codificación / Cheque", "Monto EEE (S/.)",
		"Fecha SIAF", "Exp. SIAF", "Op. / Doc.B SIAF", "Monto SIAF (S/.)", "Diferencia (S/.)", "Observación / Diagnóstico",
	}
	// Nota: son 16 columnas (A..P)
	_ = f.UnmergeCell(sh1, "A1", "O1")
	_ = f.UnmergeCell(sh1, "A2", "O2")
	_ = f.MergeCell(sh1, "A1", "P1")
	_ = f.MergeCell(sh1, "A2", "P2")

	for i, h := range headers1 {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetCellValue(sh1, fmt.Sprintf("%s4", col), h)
	}
	_ = f.SetCellStyle(sh1, "A4", "P4", estiloCab)
	_ = f.SetRowHeight(sh1, 4, 24)

	row := 5
	for _, it := range data.Items {
		stC := estiloCelda
		stL := estiloIzq
		stM := estiloMon
		if it.EsDiscrepancia {
			stC = estiloCeldaBold
			stL = estiloIzqBold
			stM = estiloMonBold
		}
		opDoc := it.TipoOpSIAF
		if it.DocumentoBSIAF != "" {
			if opDoc != "" {
				opDoc += " | " + it.DocumentoBSIAF
			} else {
				opDoc = it.DocumentoBSIAF
			}
		}

		_ = f.SetCellValue(sh1, fmt.Sprintf("A%d", row), it.NumeroOrden)
		_ = f.SetCellValue(sh1, fmt.Sprintf("B%d", row), it.EtiquetaEstado)
		_ = f.SetCellValue(sh1, fmt.Sprintf("C%d", row), it.Sentido)
		_ = f.SetCellValue(sh1, fmt.Sprintf("D%d", row), it.Rubro)
		_ = f.SetCellValue(sh1, fmt.Sprintf("E%d", row), it.NumeroCuentaBN)
		_ = f.SetCellValue(sh1, fmt.Sprintf("F%d", row), it.CuentaSIAF)
		_ = f.SetCellValue(sh1, fmt.Sprintf("G%d", row), it.FechaEEE)
		_ = f.SetCellValue(sh1, fmt.Sprintf("H%d", row), it.TransaccionEEE)
		_ = f.SetCellValue(sh1, fmt.Sprintf("I%d", row), it.CodificacionEEE)
		_ = f.SetCellValue(sh1, fmt.Sprintf("J%d", row), it.MontoEEE)
		_ = f.SetCellValue(sh1, fmt.Sprintf("K%d", row), it.FechaSIAF)
		_ = f.SetCellValue(sh1, fmt.Sprintf("L%d", row), it.ExpedienteSIAF)
		_ = f.SetCellValue(sh1, fmt.Sprintf("M%d", row), opDoc)
		_ = f.SetCellValue(sh1, fmt.Sprintf("N%d", row), it.MontoSIAF)
		_ = f.SetCellValue(sh1, fmt.Sprintf("O%d", row), it.Diferencia)
		_ = f.SetCellValue(sh1, fmt.Sprintf("P%d", row), it.Observacion)

		_ = f.SetCellStyle(sh1, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), stC)
		_ = f.SetCellStyle(sh1, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), stL)
		_ = f.SetCellStyle(sh1, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), stC)
		_ = f.SetCellStyle(sh1, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), stM)
		_ = f.SetCellStyle(sh1, fmt.Sprintf("K%d", row), fmt.Sprintf("M%d", row), stC)
		_ = f.SetCellStyle(sh1, fmt.Sprintf("N%d", row), fmt.Sprintf("O%d", row), stM)
		_ = f.SetCellStyle(sh1, fmt.Sprintf("P%d", row), fmt.Sprintf("P%d", row), stL)
		row++
	}

	_ = f.MergeCell(sh1, fmt.Sprintf("A%d", row), fmt.Sprintf("I%d", row))
	_ = f.SetCellValue(sh1, fmt.Sprintf("A%d", row), "TOTAL FILTRO ACTUAL EEE BN (S/.)")
	_ = f.SetCellValue(sh1, fmt.Sprintf("J%d", row), data.TotalMontoEEEFiltro)
	_ = f.MergeCell(sh1, fmt.Sprintf("K%d", row), fmt.Sprintf("M%d", row))
	_ = f.SetCellValue(sh1, fmt.Sprintf("K%d", row), "TOTAL SIAF (S/.)")
	_ = f.SetCellValue(sh1, fmt.Sprintf("N%d", row), data.TotalMontoSIAFFiltro)
	_ = f.SetCellValue(sh1, fmt.Sprintf("O%d", row), data.DiferenciaNetaFiltro)
	_ = f.SetCellValue(sh1, fmt.Sprintf("P%d", row), "")
	_ = f.SetCellStyle(sh1, fmt.Sprintf("A%d", row), fmt.Sprintf("P%d", row), estiloTot)

	widths1 := map[string]float64{
		"A": 6, "B": 26, "C": 10, "D": 6, "E": 15, "F": 15, "G": 12,
		"H": 24, "I": 16, "J": 15, "K": 12, "L": 14, "M": 18, "N": 15, "O": 14, "P": 52,
	}
	for c, w := range widths1 {
		_ = f.SetColWidth(sh1, c, c, w)
	}

	// ============================================================
	// HOJA 2: PUENTE YG (TRASLADOS BN <-> SIAF <-> TECHO CUT)
	// ============================================================
	sh2 := "Puente_YG_BN_CUT"
	_, _ = f.NewSheet(sh2)

	_ = f.MergeCell(sh2, "A1", "O1")
	_ = f.SetCellValue(sh2, "A1", "AUDITORÍA INTEGRAL DE OPERACIONES 'YG' (TRASLADOS CUENTA BN ↔ SUBCUENTA CUT)")
	_ = f.SetCellStyle(sh2, "A1", "O1", estiloTitulo)

	_ = f.MergeCell(sh2, "A2", "O2")
	sub2 := fmt.Sprintf("Total Salida YG BN: S/. %s | Total Ingreso YG CUT (2013-999-999): S/. %s | Diferencia: S/. %s | Coincidentes: %d | Discrepancias: %d",
		formatoMonedaPDF(data.TotalYGGastoBN), formatoMonedaPDF(data.TotalYGIngresoCUT),
		formatoMonedaPDF(data.DiferenciaYGGlobal), data.CountYGCoincidentes, data.CountYGDiscrepancias)
	_ = f.SetCellValue(sh2, "A2", sub2)
	_ = f.SetCellStyle(sh2, "A2", "O2", estiloSub)

	headers2 := []string{
		"N°", "Estado Puente YG", "Fecha SIAF", "Expediente SIAF",
		"RB Gasto", "Cuenta Salida (Fmt.A)", "Cheque SIAF", "Monto Salida BN (S/.)",
		"RB Ingreso", "Cuenta Ingreso (Fmt.B)", "Doc.B Ingreso", "Monto Ingreso CUT (S/.)",
		"Dif. SIAF (S/.)", "Cheque EEE / Techo CUT", "Observación / Diagnóstico",
	}
	for i, h := range headers2 {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetCellValue(sh2, fmt.Sprintf("%s4", col), h)
	}
	_ = f.SetCellStyle(sh2, "A4", "O4", estiloCab)
	_ = f.SetRowHeight(sh2, 4, 24)

	row2 := 5
	for _, yg := range data.ItemsYG {
		stC := estiloCelda
		stL := estiloIzq
		stM := estiloMon
		if yg.EsDiscrepancia {
			stC = estiloCeldaBold
			stL = estiloIzqBold
			stM = estiloMonBold
		}
		ext := ""
		if yg.TieneChequeEEE {
			ext += "EEE: " + yg.FechaChequeEEE
		} else {
			ext += "EEE: Sin cruce"
		}
		if yg.TieneTechoCUT {
			ext += " | CUT: " + yg.FechaTechoCUT
		} else {
			ext += " | CUT: Sin cruce"
		}

		_ = f.SetCellValue(sh2, fmt.Sprintf("A%d", row2), yg.NumeroOrden)
		_ = f.SetCellValue(sh2, fmt.Sprintf("B%d", row2), yg.EtiquetaEstado)
		_ = f.SetCellValue(sh2, fmt.Sprintf("C%d", row2), yg.FechaVisual)
		_ = f.SetCellValue(sh2, fmt.Sprintf("D%d", row2), yg.Expediente)
		_ = f.SetCellValue(sh2, fmt.Sprintf("E%d", row2), yg.RubroGasto)
		_ = f.SetCellValue(sh2, fmt.Sprintf("F%d", row2), yg.CuentaGasto)
		_ = f.SetCellValue(sh2, fmt.Sprintf("G%d", row2), yg.ChequeSIAF)
		_ = f.SetCellValue(sh2, fmt.Sprintf("H%d", row2), yg.MontoGastoBN)
		_ = f.SetCellValue(sh2, fmt.Sprintf("I%d", row2), yg.RubroIngreso)
		_ = f.SetCellValue(sh2, fmt.Sprintf("J%d", row2), yg.CuentaIngreso)
		_ = f.SetCellValue(sh2, fmt.Sprintf("K%d", row2), yg.DocBIngreso)
		_ = f.SetCellValue(sh2, fmt.Sprintf("L%d", row2), yg.MontoIngresoCUT)
		_ = f.SetCellValue(sh2, fmt.Sprintf("M%d", row2), yg.DiferenciaSIAF)
		_ = f.SetCellValue(sh2, fmt.Sprintf("N%d", row2), ext)
		_ = f.SetCellValue(sh2, fmt.Sprintf("O%d", row2), yg.Observacion)

		_ = f.SetCellStyle(sh2, fmt.Sprintf("A%d", row2), fmt.Sprintf("G%d", row2), stC)
		_ = f.SetCellStyle(sh2, fmt.Sprintf("H%d", row2), fmt.Sprintf("H%d", row2), stM)
		_ = f.SetCellStyle(sh2, fmt.Sprintf("I%d", row2), fmt.Sprintf("K%d", row2), stC)
		_ = f.SetCellStyle(sh2, fmt.Sprintf("L%d", row2), fmt.Sprintf("M%d", row2), stM)
		_ = f.SetCellStyle(sh2, fmt.Sprintf("N%d", row2), fmt.Sprintf("N%d", row2), stC)
		_ = f.SetCellStyle(sh2, fmt.Sprintf("O%d", row2), fmt.Sprintf("O%d", row2), stL)
		row2++
	}

	_ = f.MergeCell(sh2, fmt.Sprintf("A%d", row2), fmt.Sprintf("G%d", row2))
	_ = f.SetCellValue(sh2, fmt.Sprintf("A%d", row2), "TOTAL SALIDAS YG BN (S/.)")
	_ = f.SetCellValue(sh2, fmt.Sprintf("H%d", row2), data.TotalYGGastoBN)
	_ = f.MergeCell(sh2, fmt.Sprintf("I%d", row2), fmt.Sprintf("K%d", row2))
	_ = f.SetCellValue(sh2, fmt.Sprintf("I%d", row2), "TOTAL INGRESOS YG CUT (S/.)")
	_ = f.SetCellValue(sh2, fmt.Sprintf("L%d", row2), data.TotalYGIngresoCUT)
	_ = f.SetCellValue(sh2, fmt.Sprintf("M%d", row2), data.DiferenciaYGGlobal)
	_ = f.SetCellValue(sh2, fmt.Sprintf("N%d", row2), "")
	_ = f.SetCellValue(sh2, fmt.Sprintf("O%d", row2), "")
	_ = f.SetCellStyle(sh2, fmt.Sprintf("A%d", row2), fmt.Sprintf("O%d", row2), estiloTot)

	widths2 := map[string]float64{
		"A": 6, "B": 24, "C": 12, "D": 14, "E": 9, "F": 15, "G": 16,
		"H": 16, "I": 10, "J": 15, "K": 14, "L": 16, "M": 14, "N": 28, "O": 52,
	}
	for c, w := range widths2 {
		_ = f.SetColWidth(sh2, c, c, w)
	}

	return f.Write(w)
}
