package libroauxiliar

import (
	"fmt"
	"io"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExportarAuditoriaGiradosExcel genera un libro Excel (.xlsx) con el reporte de verificación y auditoría
// del Reporte Total Girados de la CUT vs. Libro Auxiliar SIAF (Formato A - Fase G).
func ExportarAuditoriaGiradosExcel(data *ReporteAuditoriaGiradosData, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Auditoria Girados CUT"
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

	f.SetCellValue(sheet, "A1", "AUDITORÍA DE CONSISTENCIA: REPORTE TOTAL GIRADOS CUT vs. LIBRO AUXILIAR SIAF (FORMATO A - FASE G)")
	f.SetCellStyle(sheet, "A1", "A1", styleTitulo)

	sub := fmt.Sprintf("Año Fiscal: %s | Periodo: %s | Emitido: %s",
		anoDesc, mesDesc, time.Now().Format("02/01/2006 15:04:05"))
	if data.FiltroDesc != "" {
		sub += " | Filtros: " + data.FiltroDesc
	}
	f.SetCellValue(sheet, "A2", sub)
	f.SetCellStyle(sheet, "A2", "A2", styleSubtitulo)

	resumenKPI := fmt.Sprintf(
		"RESUMEN DE AUDITORÍA -> Total Girados CUT: S/. %.2f (%d reg.) | Total SIAF (Formato A - Fase G): S/. %.2f (%d giros) | Diferencia Neta: S/. %.2f | Coincidentes: %d | Desajustes: %d | Faltantes en SIAF: %d | Faltantes en CUT: %d",
		data.TotalMontoCUT, data.TotalRegistrosCUT,
		data.TotalMontoSIAF, data.TotalRegistrosSIAF,
		data.DiferenciaNeta,
		data.CountCoincidentes, data.CountDesajustes, data.CountFaltantesSIAF, data.CountFaltantesCUT,
	)
	f.MergeCell(sheet, "A4", "Q4")
	f.SetCellValue(sheet, "A4", resumenKPI)
	f.SetCellStyle(sheet, "A4", "Q4", styleKPIBox)
	f.SetRowHeight(sheet, 4, 20)

	headers := []string{
		"N°",
		"Estado Auditoría",
		"RB / TR",
		"Cuenta SIAF",
		"Fecha CUT",
		"Exp. CUT",
		"Cód. Girado CUT",
		"Estado CUT",
		"Monto CUT (S/.)",
		"Fecha SIAF (Doc.B)",
		"Exp. SIAF",
		"Sec. Giro SIAF",
		"Doc. B SIAF",
		"Beneficiario SIAF",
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

		fechaCUT := "-"
		expCUT := "-"
		giradoCUT := "-"
		estadoCUT := "-"
		if it.TieneCUT {
			fechaCUT = it.FechaCUT
			expCUT = it.ExpedienteCUT
			if it.CodigoGiradoCUT != "" {
				giradoCUT = it.CodigoGiradoCUT
			}
			if it.EstadoCUT != "" {
				estadoCUT = it.EstadoCUT
			}
		}

		fechaSIAF := "-"
		expSIAF := "-"
		secSIAF := "-"
		docBSIAF := "-"
		benefSIAF := "-"
		if it.TieneSIAF {
			fechaSIAF = it.FechaSIAF
			expSIAF = it.ExpedienteSIAF
			if it.SecuenciaSIAF != "" {
				secSIAF = it.SecuenciaSIAF
			}
			if it.DocumentoBSIAF != "" {
				docBSIAF = it.DocumentoBSIAF
			}
			if it.BeneficiarioSIAF != "" {
				benefSIAF = it.BeneficiarioSIAF
			}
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
		f.SetCellValue(sheet, fmt.Sprintf("F%d", rowIdx), expCUT)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), giradoCUT)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", rowIdx), estadoCUT)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", rowIdx), it.MontoCUT)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", rowIdx), fechaSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", rowIdx), expSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("L%d", rowIdx), secSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("M%d", rowIdx), docBSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("N%d", rowIdx), benefSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("O%d", rowIdx), it.MontoSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("P%d", rowIdx), it.Diferencia)
		f.SetCellValue(sheet, fmt.Sprintf("Q%d", rowIdx), it.Observacion)

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("H%d", rowIdx), stCenter)
		f.SetCellStyle(sheet, fmt.Sprintf("I%d", rowIdx), fmt.Sprintf("I%d", rowIdx), stMonto)
		f.SetCellStyle(sheet, fmt.Sprintf("J%d", rowIdx), fmt.Sprintf("M%d", rowIdx), stCenter)
		f.SetCellStyle(sheet, fmt.Sprintf("N%d", rowIdx), fmt.Sprintf("N%d", rowIdx), stLeft)
		f.SetCellStyle(sheet, fmt.Sprintf("O%d", rowIdx), fmt.Sprintf("P%d", rowIdx), stMonto)
		f.SetCellStyle(sheet, fmt.Sprintf("Q%d", rowIdx), fmt.Sprintf("Q%d", rowIdx), stLeft)

		f.SetRowHeight(sheet, rowIdx, 20)
		rowIdx++
	}

	// Fila de Totales
	f.MergeCell(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("H%d", rowIdx))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), "TOTAL GIRADOS CUT (S/.)")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("H%d", rowIdx), styleTotalLabel)

	f.SetCellValue(sheet, fmt.Sprintf("I%d", rowIdx), data.TotalMontoCUT)
	f.SetCellStyle(sheet, fmt.Sprintf("I%d", rowIdx), fmt.Sprintf("I%d", rowIdx), styleTotalMonto)

	f.MergeCell(sheet, fmt.Sprintf("J%d", rowIdx), fmt.Sprintf("N%d", rowIdx))
	f.SetCellValue(sheet, fmt.Sprintf("J%d", rowIdx), "TOTAL LIBRO AUXILIAR SIAF (S/.)")
	f.SetCellStyle(sheet, fmt.Sprintf("J%d", rowIdx), fmt.Sprintf("N%d", rowIdx), styleTotalLabel)

	f.SetCellValue(sheet, fmt.Sprintf("O%d", rowIdx), data.TotalMontoSIAF)
	f.SetCellValue(sheet, fmt.Sprintf("P%d", rowIdx), data.DiferenciaNeta)
	f.SetCellStyle(sheet, fmt.Sprintf("O%d", rowIdx), fmt.Sprintf("P%d", rowIdx), styleTotalMonto)
	f.SetCellStyle(sheet, fmt.Sprintf("Q%d", rowIdx), fmt.Sprintf("Q%d", rowIdx), styleTotalEmpty)
	f.SetRowHeight(sheet, rowIdx, 22)

	widths := map[string]float64{
		"A": 7,
		"B": 22,
		"C": 10,
		"D": 15,
		"E": 13,
		"F": 14,
		"G": 12,
		"H": 14,
		"I": 16,
		"J": 14,
		"K": 14,
		"L": 12,
		"M": 16,
		"N": 28,
		"O": 16,
		"P": 16,
		"Q": 46,
	}
	for col, width := range widths {
		f.SetColWidth(sheet, col, col, width)
	}

	return f.Write(w)
}
