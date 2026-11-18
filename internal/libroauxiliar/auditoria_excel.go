package libroauxiliar

import (
	"fmt"
	"io"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExportarAuditoriaTechosExcel genera un libro Excel (.xlsx) con el reporte de verificación y auditoría
// de Techos Financieros de la CUT vs. Libro Auxiliar SIAF (Formato B).
func ExportarAuditoriaTechosExcel(data *ReporteAuditoriaTechosData, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Auditoria Techos CUT"
	f.SetSheetName(f.GetSheetName(0), sheet)

	bordeDelgado := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	bordeCabecera := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 2},
		{Type: "bottom", Color: "000000", Style: 2},
	}
	bordeTotales := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 2},
		{Type: "bottom", Color: "000000", Style: 6},
	}

	styleTitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12, Color: "000000"},
	})
	styleSubtitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Italic: true, Size: 9, Color: "000000"},
	})
	styleKPIBox, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	styleHeader, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeCabecera,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})

	styleNormalCenter, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleNormalLeft, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	styleNormalMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:       bordeDelgado,
		NumFmt:       4,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	styleBoldCenter, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleBoldLeft, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	styleBoldMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:       bordeDelgado,
		NumFmt:       4,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	styleTotalLabel, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Border:    bordeTotales,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	styleTotalMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Border:       bordeTotales,
		NumFmt:       4,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleTotalEmpty, _ := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Border: bordeTotales,
	})

	anoDesc := data.AnoEje
	if anoDesc == "" || anoDesc == "todos" {
		anoDesc = "Todos"
	}
	mesDesc := data.NombreMes
	if mesDesc == "" {
		mesDesc = NombreMesEspanol(data.Mes)
	}

	// Encabezados del documento
	f.SetCellValue(sheet, "A1", "AUDITORÍA DE CONSISTENCIA: TECHOS FINANCIEROS CUT vs. LIBRO AUXILIAR SIAF (FORMATO B)")
	f.SetCellStyle(sheet, "A1", "A1", styleTitulo)

	sub := fmt.Sprintf("Año Fiscal: %s | Periodo: %s | Emitido: %s",
		anoDesc, mesDesc, time.Now().Format("02/01/2006 15:04:05"))
	if data.FiltroDesc != "" {
		sub += " | Filtros: " + data.FiltroDesc
	}
	f.SetCellValue(sheet, "A2", sub)
	f.SetCellStyle(sheet, "A2", "A2", styleSubtitulo)

	// Resumen de KPIs en fila 4
	resumenKPI := fmt.Sprintf(
		"RESUMEN DE AUDITORÍA -> Total CUT: S/. %.2f (%d reg.) | Total SIAF (Formato B): S/. %.2f (%d reg.) | Diferencia Neta: S/. %.2f | Coincidentes: %d | Desajustes: %d | Faltantes en SIAF: %d | Faltantes en CUT: %d",
		data.TotalMontoCUT, data.TotalRegistrosCUT,
		data.TotalMontoSIAF, data.TotalRegistrosSIAF,
		data.DiferenciaNeta,
		data.CountCoincidentes, data.CountDesajustes, data.CountFaltantesSIAF, data.CountFaltantesCUT,
	)
	f.MergeCell(sheet, "A4", "N4")
	f.SetCellValue(sheet, "A4", resumenKPI)
	f.SetCellStyle(sheet, "A4", "N4", styleKPIBox)
	f.SetRowHeight(sheet, 4, 20)

	// Cabecera de Tabla en fila 6
	headers := []string{
		"N°",
		"Estado Auditoría",
		"RB / TR",
		"Cuenta SIAF",
		"Fecha CUT",
		"Concepto CUT",
		"Monto CUT (S/.)",
		"Fecha SIAF (Doc.B)",
		"Exp. SIAF",
		"Clasificador SIAF",
		"Concepto SIAF",
		"Est. Reg.",
		"Monto SIAF (S/.)",
		"Diferencia (S/.)",
		"Observación / Diagnóstico de Auditoría",
	}

	headerRow := 6
	for i, h := range headers {
		colName, _ := excelize.ColumnNumberToName(i + 1)
		cell := fmt.Sprintf("%s%d", colName, headerRow)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, styleHeader)
	}
	f.SetRowHeight(sheet, headerRow, 24)

	rowIdx := headerRow + 1
	for _, it := range data.Items {
		stCenter := styleNormalCenter
		stLeft := styleNormalLeft
		stMonto := styleNormalMonto
		if it.EsDiscrepancia {
			stCenter = styleBoldCenter
			stLeft = styleBoldLeft
			stMonto = styleBoldMonto
		}

		fechaCUT := it.FechaCUT
		if !it.TieneCUT {
			fechaCUT = "-"
		}
		conceptoCUT := it.ConceptoCUT
		if !it.TieneCUT {
			conceptoCUT = "-"
		}

		fechaSIAF := it.FechaSIAF
		if !it.TieneSIAF {
			fechaSIAF = "-"
		}
		expSIAF := it.ExpedienteSIAF
		if !it.TieneSIAF || expSIAF == "" {
			expSIAF = "-"
		}
		clasifSIAF := it.ClasificadorSIAF
		if !it.TieneSIAF || clasifSIAF == "" {
			clasifSIAF = "-"
		}
		conceptoSIAF := it.ConceptoSIAF
		if !it.TieneSIAF || conceptoSIAF == "" {
			conceptoSIAF = "-"
		}
		estSIAF := it.EstRegistroSIAF
		if !it.TieneSIAF || estSIAF == "" {
			estSIAF = "-"
		}
		ctaSIAF := it.CuentaSIAF
		if ctaSIAF == "" {
			ctaSIAF = "-"
		}

		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), it.NumeroOrden)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), it.EtiquetaEstado)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), it.RubroTR)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", rowIdx), ctaSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", rowIdx), fechaCUT)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", rowIdx), conceptoCUT)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), it.MontoCUT)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", rowIdx), fechaSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", rowIdx), expSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", rowIdx), clasifSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", rowIdx), conceptoSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("L%d", rowIdx), estSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("M%d", rowIdx), it.MontoSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("N%d", rowIdx), it.Diferencia)
		f.SetCellValue(sheet, fmt.Sprintf("O%d", rowIdx), it.Observacion)

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("F%d", rowIdx), stCenter)
		f.SetCellStyle(sheet, fmt.Sprintf("G%d", rowIdx), fmt.Sprintf("G%d", rowIdx), stMonto)
		f.SetCellStyle(sheet, fmt.Sprintf("H%d", rowIdx), fmt.Sprintf("L%d", rowIdx), stCenter)
		f.SetCellStyle(sheet, fmt.Sprintf("M%d", rowIdx), fmt.Sprintf("N%d", rowIdx), stMonto)
		f.SetCellStyle(sheet, fmt.Sprintf("O%d", rowIdx), fmt.Sprintf("O%d", rowIdx), stLeft)

		f.SetRowHeight(sheet, rowIdx, 20)
		rowIdx++
	}

	// Fila de Totales Generales
	f.MergeCell(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("F%d", rowIdx))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), "TOTALES DE CONCILIACIÓN (S/.)")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("F%d", rowIdx), styleTotalLabel)

	f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), data.TotalMontoCUT)
	f.SetCellStyle(sheet, fmt.Sprintf("G%d", rowIdx), fmt.Sprintf("G%d", rowIdx), styleTotalMonto)

	f.MergeCell(sheet, fmt.Sprintf("H%d", rowIdx), fmt.Sprintf("L%d", rowIdx))
	f.SetCellValue(sheet, fmt.Sprintf("H%d", rowIdx), "TOTAL LIBRO AUXILIAR SIAF (S/.)")
	f.SetCellStyle(sheet, fmt.Sprintf("H%d", rowIdx), fmt.Sprintf("L%d", rowIdx), styleTotalLabel)

	f.SetCellValue(sheet, fmt.Sprintf("M%d", rowIdx), data.TotalMontoSIAF)
	f.SetCellValue(sheet, fmt.Sprintf("N%d", rowIdx), data.DiferenciaNeta)
	f.SetCellStyle(sheet, fmt.Sprintf("M%d", rowIdx), fmt.Sprintf("N%d", rowIdx), styleTotalMonto)
	f.SetCellStyle(sheet, fmt.Sprintf("O%d", rowIdx), fmt.Sprintf("O%d", rowIdx), styleTotalEmpty)
	f.SetRowHeight(sheet, rowIdx, 22)

	// Anchos de columna
	widths := map[string]float64{
		"A": 7,
		"B": 22,
		"C": 10,
		"D": 15,
		"E": 13,
		"F": 15,
		"G": 16,
		"H": 14,
		"I": 14,
		"J": 15,
		"K": 15,
		"L": 10,
		"M": 16,
		"N": 16,
		"O": 48,
	}
	for col, width := range widths {
		f.SetColWidth(sheet, col, col, width)
	}

	return f.Write(w)
}
