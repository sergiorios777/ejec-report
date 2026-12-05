package libroauxiliar

import (
	"fmt"
	"io"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExportarAuditoriaSaldosCUTExcel genera un libro Excel (.xlsx) monocromático con el comparativo
// de Saldos Iniciales CUT (Oficial / Manual) frente al Saldo de Balance 1.9 del Formato B.
func ExportarAuditoriaSaldosCUTExcel(data *ReporteAuditoriaSaldosCUTData, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Saldos Iniciales CUT"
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
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	styleNormalLeft, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	styleNormalMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:       bordeDelgado,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleBoldCenter, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	styleBoldLeft, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	styleBoldMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:       bordeDelgado,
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

	_ = f.SetCellValue(sheet, "A1", "AUDITORÍA DE SALDOS INICIALES CUT (OFICIAL / MANUAL) vs. SALDO DE BALANCE 1.9 (FORMATO B)")
	_ = f.SetCellStyle(sheet, "A1", "A1", styleTitulo)

	sub := fmt.Sprintf("Año Fiscal Analizado: %s | Prioridad: Oficial CUT (Dic Año Ant.) > Manual > Formato B 1.9 | Emitido: %s",
		anoDesc, time.Now().Format("02/01/2006 15:04:05"))
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	_ = f.SetCellValue(sheet, "A2", sub)
	_ = f.SetCellStyle(sheet, "A2", "A2", styleSubtitulo)

	// Banda resumen KPI en fila 4
	_ = f.MergeCell(sheet, "A4", "M4")
	resumenKPI := fmt.Sprintf(
		"Rubros/TR evaluados: %d   |   Con Oficial CUT: %d   |   Con Manual: %d   |   Solo Formato B: %d   |   Coincidentes: %d   |   Discrepancias: %d   |   Diferencia Neta (Aplicado - Fmt. B): S/. %s",
		data.TotalRegistros, data.CountOficialCUT, data.CountManual, data.CountSoloFormatoB,
		data.CountCoincidentes, data.CountDiscrepancias, formatoMonedaPDF(data.DiferenciaNeta),
	)
	_ = f.SetCellValue(sheet, "A4", resumenKPI)
	_ = f.SetCellStyle(sheet, "A4", "M4", styleKPIBox)
	_ = f.SetRowHeight(sheet, 4, 20)

	headers := []string{
		"N°",
		"Año",
		"RB / TR",
		"Descripción Rubro / Tipo Recurso",
		"Cuenta SIAF",
		"Saldo Oficial CUT (S/.)",
		"Cierre / Emisión CUT",
		"Saldo Manual (S/.)",
		"Saldo Bal. 1.9 Fmt. B (S/.)",
		"Fuente Aplicada",
		"Saldo Aplicado (S/.)",
		"Diferencia (Aplic. - Fmt. B)",
		"Estado / Diagnóstico",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 6)
		_ = f.SetCellValue(sheet, cell, h)
		_ = f.SetCellStyle(sheet, cell, cell, styleHeader)
	}
	_ = f.SetRowHeight(sheet, 6, 26)

	row := 7
	for _, it := range data.Items {
		desc := it.NombreRubro
		if it.NombreTipoRecurso != "" {
			if desc != "" {
				desc += " — " + it.NombreTipoRecurso
			} else {
				desc = it.NombreTipoRecurso
			}
		}
		cierreInfo := "-"
		if it.TieneSaldoOficial {
			cierreInfo = fmt.Sprintf("Dic %s", it.AnoProceso)
			if it.FechaGeneracion != "" {
				cierreInfo += fmt.Sprintf(" (%s %s)", it.FechaGeneracion, it.HoraGeneracion)
			}
			if it.NombreArchivo != "" {
				cierreInfo += "\n" + it.NombreArchivo
			}
		}
		estadoDiag := fmt.Sprintf("[%s] %s", it.EtiquetaEstado, it.Observacion)
		if it.ObservacionManual != "" {
			estadoDiag += "\nObs. Manual: " + it.ObservacionManual
		}

		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), it.NumeroOrden)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", row), it.AnoEje)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", row), it.RubroTR)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", row), desc)
		_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", row), it.CuentaSIAF)
		if it.TieneSaldoOficial {
			_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", row), it.SaldoOficial)
		} else {
			_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "-")
		}
		_ = f.SetCellValue(sheet, fmt.Sprintf("G%d", row), cierreInfo)
		if it.TieneSaldoManual {
			_ = f.SetCellValue(sheet, fmt.Sprintf("H%d", row), it.SaldoManual)
		} else {
			_ = f.SetCellValue(sheet, fmt.Sprintf("H%d", row), "-")
		}
		_ = f.SetCellValue(sheet, fmt.Sprintf("I%d", row), it.SaldoFormatoB)
		_ = f.SetCellValue(sheet, fmt.Sprintf("J%d", row), it.EtiquetaFuente)
		_ = f.SetCellValue(sheet, fmt.Sprintf("K%d", row), it.SaldoAplicado)
		_ = f.SetCellValue(sheet, fmt.Sprintf("L%d", row), it.Diferencia)
		_ = f.SetCellValue(sheet, fmt.Sprintf("M%d", row), estadoDiag)

		stCenter, stLeft, stMonto := styleNormalCenter, styleNormalLeft, styleNormalMonto
		if it.EsDiscrepancia {
			stCenter, stLeft, stMonto = styleBoldCenter, styleBoldLeft, styleBoldMonto
		}

		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), stCenter)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), stLeft)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), stCenter)
		if it.TieneSaldoOficial {
			_ = f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), stMonto)
		} else {
			_ = f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), stCenter)
		}
		_ = f.SetCellStyle(sheet, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), stLeft)
		if it.TieneSaldoManual {
			_ = f.SetCellStyle(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), stMonto)
		} else {
			_ = f.SetCellStyle(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), stCenter)
		}
		_ = f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), stMonto)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), styleBoldCenter)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("K%d", row), fmt.Sprintf("L%d", row), styleBoldMonto)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), stLeft)
		_ = f.SetRowHeight(sheet, row, 28)
		row++
	}

	// Fila de totales
	_ = f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row))
	_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "TOTALES CONSOLIDADOS (S/.)")
	_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), styleTotalLabel)

	_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", row), data.TotalSaldoOficial)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), styleTotalMonto)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), styleTotalEmpty)
	_ = f.SetCellValue(sheet, fmt.Sprintf("H%d", row), data.TotalSaldoManual)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), styleTotalMonto)
	_ = f.SetCellValue(sheet, fmt.Sprintf("I%d", row), data.TotalSaldoFormatoB)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), styleTotalMonto)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), styleTotalEmpty)
	_ = f.SetCellValue(sheet, fmt.Sprintf("K%d", row), data.TotalSaldoAplicado)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), styleTotalMonto)
	_ = f.SetCellValue(sheet, fmt.Sprintf("L%d", row), data.DiferenciaNeta)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("L%d", row), fmt.Sprintf("L%d", row), styleTotalMonto)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), styleTotalEmpty)
	_ = f.SetRowHeight(sheet, row, 22)

	anchos := map[string]float64{
		"A": 6,
		"B": 8,
		"C": 10,
		"D": 32,
		"E": 15,
		"F": 17,
		"G": 24,
		"H": 16,
		"I": 17,
		"J": 20,
		"K": 17,
		"L": 17,
		"M": 42,
	}
	for col, wCol := range anchos {
		_ = f.SetColWidth(sheet, col, col, wCol)
	}

	return f.Write(w)
}
