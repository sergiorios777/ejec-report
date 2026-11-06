package certificados

import (
	"fmt"
	"io"
	"math"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExportarReporteCascadaExcel genera un archivo Excel (.xlsx) con la estructura ordenada en cascada
func ExportarReporteCascadaExcel(data *ReporteCascadaData, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Reporte Cascada"
	f.SetSheetName(f.GetSheetName(0), sheet)

	// Estilos
	styleTitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 13, Color: "0F172A"},
	})
	styleSubtitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Italic: true, Size: 9, Color: "475569"},
	})
	styleHeader, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1E293B"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	styleHeaderMonto, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"0F172A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	styleCertRow, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"E0F2FE"}, Pattern: 1}, // Azul cielo suave
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleCARow, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 8.5, Color: "1E293B"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1}, // Gris suave
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleExpRow, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 8.5, Color: "334155"},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleTotales, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9.5, Color: "FFFFFF"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"0284C7"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleResumenBanner, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"334155"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	styleResumenLabel, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 9, Color: "1E293B"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"F8FAFC"}, Pattern: 1},
	})
	styleResumenMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Color: "0284C7"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F8FAFC"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	// Títulos
	f.SetCellValue(sheet, "A1", "REPORTE DETALLADO EN CASCADA: CERTIFICADO, COMPROMISO ANUAL Y EXPEDIENTES SIAF")
	f.SetCellStyle(sheet, "A1", "A1", styleTitulo)

	anoDesc := data.AnoEje
	if anoDesc == "" {
		anoDesc = "Todos"
	}
	sub := fmt.Sprintf("Ejercicio Fiscal: %s | Emitido: %s", anoDesc, time.Now().Format("02/01/2006 15:04:05"))
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	f.SetCellValue(sheet, "A2", sub)
	f.SetCellStyle(sheet, "A2", "A2", styleSubtitulo)

	// Encabezados en fila 4
	headers := []string{
		"Nivel / Identificador",
		"Detalle / Glosa / Proveedor",
		"Doc. Aprobación",
		"Fecha Aprob.",
		"Última Fecha",
		"Rubro / TR",
		"Certificación (CE)",
		"Compromiso Anual (CA)",
		"Compromiso (C)",
		"Devengado (D)",
		"Girado (G)",
		"Saldo CE - CA",
		"Saldo CA - C",
		"Saldo C - D",
		"Saldo D - G",
	}

	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 4)
		f.SetCellValue(sheet, cell, h)
		if i >= 6 {
			f.SetCellStyle(sheet, cell, cell, styleHeaderMonto)
		} else {
			f.SetCellStyle(sheet, cell, cell, styleHeader)
		}
	}
	f.SetRowHeight(sheet, 4, 26)

	row := 5
	for _, cert := range data.Items {
		// Fila Nivel 1: Certificado
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("CERTIFICADO %d", cert.Certificado))
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), cert.Glosa)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), cert.Documento)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), cert.FechaAprobacion)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), cert.UltimaFechaCA)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("RB %s - %s", cert.Rubro, cert.NombreRubro))
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), cert.MontoCE)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), cert.MontoCA)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), cert.Compromiso)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), cert.Devengado)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", row), cert.Girado)
		f.SetCellValue(sheet, fmt.Sprintf("L%d", row), cert.SaldoCE_CA)
		f.SetCellValue(sheet, fmt.Sprintf("M%d", row), cert.SaldoCA_C)
		f.SetCellValue(sheet, fmt.Sprintf("N%d", row), cert.SaldoC_D)
		f.SetCellValue(sheet, fmt.Sprintf("O%d", row), cert.SaldoD_G)
		f.SetRowStyle(sheet, row, row, styleCertRow)
		row++

		for _, ca := range cert.Compromisos {
			// Fila Nivel 2: Compromiso Anual
			descCA := fmt.Sprintf("Prov: %s %s | Glosa: %s | Top: %s", ca.RUCProveedor, ca.NombreProveedor, ca.Glosa, ca.TipoOperacion)
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("  CA %s", ca.CANum))
			f.SetCellValue(sheet, fmt.Sprintf("B%d", row), descCA)
			f.SetCellValue(sheet, fmt.Sprintf("C%d", row), ca.Documento)
			f.SetCellValue(sheet, fmt.Sprintf("D%d", row), ca.FechaAprobacion)
			f.SetCellValue(sheet, fmt.Sprintf("E%d", row), ca.UltimaFechaCompromiso)
			f.SetCellValue(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("RB %s", ca.Rubro))
			f.SetCellValue(sheet, fmt.Sprintf("H%d", row), ca.MontoCA)
			f.SetCellValue(sheet, fmt.Sprintf("I%d", row), ca.Compromiso)
			f.SetCellValue(sheet, fmt.Sprintf("J%d", row), ca.Devengado)
			f.SetCellValue(sheet, fmt.Sprintf("K%d", row), ca.Girado)
			f.SetCellValue(sheet, fmt.Sprintf("M%d", row), ca.SaldoCA_C)
			f.SetCellValue(sheet, fmt.Sprintf("N%d", row), ca.SaldoC_D)
			f.SetCellValue(sheet, fmt.Sprintf("O%d", row), ca.SaldoD_G)
			f.SetRowStyle(sheet, row, row, styleCARow)
			row++

			for _, exp := range ca.Expedientes {
				if math.Abs(exp.SaldoC_D) <= 0.009 && math.Abs(exp.SaldoD_G) <= 0.009 {
					continue
				}

				// Fila Nivel 3: Expediente SIAF
				descExp := fmt.Sprintf("Doc C: %s | Doc D: %s", exp.DocFaseC, exp.DocFaseD)
				f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("    EXP. %s", exp.Expediente))
				f.SetCellValue(sheet, fmt.Sprintf("B%d", row), descExp)
				f.SetCellValue(sheet, fmt.Sprintf("C%d", row), exp.DocFaseC)
				f.SetCellValue(sheet, fmt.Sprintf("D%d", row), exp.FechaAprobacion)
				f.SetCellValue(sheet, fmt.Sprintf("E%d", row), exp.FechaMasReciente)
				f.SetCellValue(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("RB %s / TR %s", exp.Rubro, exp.TipoRecurso))
				f.SetCellValue(sheet, fmt.Sprintf("I%d", row), exp.Compromiso)
				f.SetCellValue(sheet, fmt.Sprintf("J%d", row), exp.Devengado)
				f.SetCellValue(sheet, fmt.Sprintf("K%d", row), exp.Girado)
				f.SetCellValue(sheet, fmt.Sprintf("N%d", row), exp.SaldoC_D)
				f.SetCellValue(sheet, fmt.Sprintf("O%d", row), exp.SaldoD_G)
				f.SetRowStyle(sheet, row, row, styleExpRow)
				row++
			}
		}
	}

	// Fila de Totales
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "TOTALES S/.")
	f.SetCellValue(sheet, fmt.Sprintf("G%d", row), data.Totales.CE)
	f.SetCellValue(sheet, fmt.Sprintf("H%d", row), data.Totales.CA)
	f.SetCellValue(sheet, fmt.Sprintf("I%d", row), data.Totales.C)
	f.SetCellValue(sheet, fmt.Sprintf("J%d", row), data.Totales.D)
	f.SetCellValue(sheet, fmt.Sprintf("K%d", row), data.Totales.G)
	f.SetCellValue(sheet, fmt.Sprintf("L%d", row), data.Totales.SaldoCE_CA)
	f.SetCellValue(sheet, fmt.Sprintf("M%d", row), data.Totales.SaldoCA_C)
	f.SetCellValue(sheet, fmt.Sprintf("N%d", row), data.Totales.SaldoC_D)
	f.SetCellValue(sheet, fmt.Sprintf("O%d", row), data.Totales.SaldoD_G)
	f.SetRowStyle(sheet, row, row, styleTotales)
	row += 2

	// Resumen Final de Saldos Acumulados
	f.SetCellValue(sheet, fmt.Sprintf("B%d", row), "CONSOLIDADO DE SALDOS DE CONTROL")
	f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row), styleResumenBanner)
	row++

	lineasResumen := []struct {
		Concepto string
		Monto    float64
	}{
		{"Saldo CE - CA (Total no comprometido anualmente):", data.Resumen.SaldoCE_CA},
		{"Saldo CE - C (Suma 'Saldo CE - CA' + 'Saldo CA - C'):", data.Resumen.SaldoCE_C},
		{"Saldo CE - D (Suma 'Saldo CE - CA' + 'Saldo CA - C' + 'Saldo C - D'):", data.Resumen.SaldoCE_D},
		{"Saldo CE - G (Suma 'Saldo CE - CA' + 'Saldo CA - C' + 'Saldo C - D' + 'Saldo D - G'):", data.Resumen.SaldoCE_G},
	}

	for _, lr := range lineasResumen {
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), lr.Concepto)
		f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("C%d", row), styleResumenLabel)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), lr.Monto)
		f.SetCellStyle(sheet, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), styleResumenMonto)
		row++
	}

	// Ajustar anchos de columnas
	anchos := map[string]float64{
		"A": 22,
		"B": 42,
		"C": 18,
		"D": 14,
		"E": 14,
		"F": 16,
		"G": 18,
		"H": 18,
		"I": 16,
		"J": 16,
		"K": 16,
		"L": 16,
		"M": 16,
		"N": 16,
		"O": 16,
	}
	for colName, width := range anchos {
		f.SetColWidth(sheet, colName, colName, width)
	}

	return f.Write(w)
}

func strPtr(s string) *string {
	return &s
}
