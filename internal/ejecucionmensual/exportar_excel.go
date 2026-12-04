package ejecucionmensual

import (
	"fmt"
	"io"
	"math"
	"time"

	"github.com/xuri/excelize/v2"
)

func strPtr(s string) *string {
	return &s
}

// ExportarEjecucionMensualExcel genera el archivo Excel (.xlsx) con un sub-cuadro por cada Producto/Proyecto
func ExportarEjecucionMensualExcel(data *ReporteEjecucionMensualData, w io.Writer) error {
	if data == nil {
		return fmt.Errorf("datos del reporte son nulos")
	}

	f := excelize.NewFile()
	defer f.Close()

	sheet := "Ejecución Mensual TR"
	f.SetSheetName(f.GetSheetName(0), sheet)

	bordeFino := []excelize.Border{
		{Type: "left", Color: "CBD5E1", Style: 1},
		{Type: "right", Color: "CBD5E1", Style: 1},
		{Type: "top", Color: "CBD5E1", Style: 1},
		{Type: "bottom", Color: "CBD5E1", Style: 1},
	}

	styleTitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 13, Color: "0F172A"},
	})
	styleSubtitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Italic: true, Size: 9.5, Color: "475569"},
	})
	styleGrupoBanner, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E0F2FE"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    bordeFino,
	})
	styleHeaderID, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1E293B"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    bordeFino,
	})
	styleHeaderMonto, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"0F172A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    bordeFino,
	})
	styleCellCenter, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "1E293B"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    bordeFino,
	})
	styleCellClasif, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "1E293B"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    bordeFino,
	})
	styleCellMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "1E293B"},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
		Border:       bordeFino,
	})
	styleCellTotalFila, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F8FAFC"}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
		Border:       bordeFino,
	})
	styleSubtotalLabel, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9.5, Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    bordeFino,
	})
	styleSubtotalMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9.5, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
		Border:       bordeFino,
	})
	styleTotalGenLabel, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"0284C7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    bordeFino,
	})
	styleTotalGenMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"0284C7"}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
		Border:       bordeFino,
	})

	nombreFase := data.NombreFase
	if nombreFase == "" {
		nombreFase = NombreFaseLegible(data.Fase)
	}
	tituloTotalCol := data.TituloTotalFase
	if tituloTotalCol == "" {
		tituloTotalCol = "Total " + nombreFase
	}

	// Cabecera principal del documento
	f.SetCellValue(sheet, "A1", fmt.Sprintf("REPORTE DE EJECUCIÓN MENSUAL (%s) POR TIPO DE RECURSO", toUpperASCII(nombreFase)))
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

	headers := []string{
		"RB", "TR", "Sec. Func.", "Clasificador",
		"Certificado", "Compromiso Anual",
		"Ene", "Feb", "Mar", "Abr", "May", "Jun",
		"Jul", "Ago", "Set", "Oct", "Nov", "Dic",
		tituloTotalCol,
	}

	row := 4
	if len(data.Grupos) == 0 {
		f.SetCellValue(sheet, "A4", "No se encontraron registros para los criterios seleccionados.")
		return f.Write(w)
	}

	for _, grupo := range data.Grupos {
		// Banner del Producto / Proyecto (A..S)
		startBanner, _ := excelize.CoordinatesToCellName(1, row)
		endBanner, _ := excelize.CoordinatesToCellName(19, row)
		_ = f.MergeCell(sheet, startBanner, endBanner)
		f.SetCellValue(sheet, startBanner, grupo.Titulo)
		f.SetCellStyle(sheet, startBanner, endBanner, styleGrupoBanner)
		f.SetRowHeight(sheet, row, 22)
		row++

		// Encabezados del sub-cuadro
		for colIdx, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, row)
			f.SetCellValue(sheet, cell, h)
			if colIdx < 4 {
				f.SetCellStyle(sheet, cell, cell, styleHeaderID)
			} else {
				f.SetCellStyle(sheet, cell, cell, styleHeaderMonto)
			}
		}
		f.SetRowHeight(sheet, row, 24)
		row++

		// Filas de datos
		for _, fila := range grupo.Filas {
			cRB, _ := excelize.CoordinatesToCellName(1, row)
			cTR, _ := excelize.CoordinatesToCellName(2, row)
			cSF, _ := excelize.CoordinatesToCellName(3, row)
			cCL, _ := excelize.CoordinatesToCellName(4, row)
			cCE, _ := excelize.CoordinatesToCellName(5, row)
			cCA, _ := excelize.CoordinatesToCellName(6, row)

			f.SetCellValue(sheet, cRB, fila.Rubro)
			f.SetCellValue(sheet, cTR, fila.TipoRecurso)
			f.SetCellValue(sheet, cSF, fila.SecFunc)
			f.SetCellValue(sheet, cCL, fila.Clasificador)

			f.SetCellStyle(sheet, cRB, cSF, styleCellCenter)
			f.SetCellStyle(sheet, cCL, cCL, styleCellClasif)

			if fila.MostrarCECA {
				f.SetCellValue(sheet, cCE, fila.Certificado)
				f.SetCellValue(sheet, cCA, fila.CompromisoAnual)
			}
			f.SetCellStyle(sheet, cCE, cCA, styleCellMonto)

			for m := 0; m < 12; m++ {
				cMes, _ := excelize.CoordinatesToCellName(7+m, row)
				if math.Abs(fila.Meses[m]) > 0.004 {
					f.SetCellValue(sheet, cMes, fila.Meses[m])
				}
				f.SetCellStyle(sheet, cMes, cMes, styleCellMonto)
			}

			cTot, _ := excelize.CoordinatesToCellName(19, row)
			f.SetCellValue(sheet, cTot, fila.TotalFase)
			f.SetCellStyle(sheet, cTot, cTot, styleCellTotalFila)

			row++
		}

		// Fila TOTALES del sub-cuadro
		escribirFilaTotalesExcel(f, sheet, row, "TOTALES", grupo.Totales, styleSubtotalLabel, styleSubtotalMonto)
		f.SetRowHeight(sheet, row, 20)
		row += 2 // Línea en blanco entre cuadros
	}

	// Si existen múltiples Productos/Proyectos, incluir fila final de TOTAL GENERAL
	if len(data.Grupos) > 1 {
		escribirFilaTotalesExcel(f, sheet, row, "TOTAL GENERAL DEL REPORTE", data.TotalesGenerales, styleTotalGenLabel, styleTotalGenMonto)
		f.SetRowHeight(sheet, row, 22)
	}

	// Anchos de columnas calibrados
	f.SetColWidth(sheet, "A", "B", 8)
	f.SetColWidth(sheet, "C", "C", 11)
	f.SetColWidth(sheet, "D", "D", 16)
	f.SetColWidth(sheet, "E", "F", 18)
	f.SetColWidth(sheet, "G", "R", 14.5)
	f.SetColWidth(sheet, "S", "S", 18.5)

	return f.Write(w)
}

func escribirFilaTotalesExcel(f *excelize.File, sheet string, row int, label string, tot TotalesEjecucionMensual, styleLabel, styleMonto int) {
	cStart, _ := excelize.CoordinatesToCellName(1, row)
	cEndLabel, _ := excelize.CoordinatesToCellName(4, row)
	_ = f.MergeCell(sheet, cStart, cEndLabel)
	f.SetCellValue(sheet, cStart, label)
	f.SetCellStyle(sheet, cStart, cEndLabel, styleLabel)

	cCE, _ := excelize.CoordinatesToCellName(5, row)
	cCA, _ := excelize.CoordinatesToCellName(6, row)
	f.SetCellValue(sheet, cCE, tot.Certificado)
	f.SetCellValue(sheet, cCA, tot.CompromisoAnual)
	f.SetCellStyle(sheet, cCE, cCA, styleMonto)

	for m := 0; m < 12; m++ {
		cMes, _ := excelize.CoordinatesToCellName(7+m, row)
		f.SetCellValue(sheet, cMes, tot.Meses[m])
		f.SetCellStyle(sheet, cMes, cMes, styleMonto)
	}

	cTot, _ := excelize.CoordinatesToCellName(19, row)
	f.SetCellValue(sheet, cTot, tot.TotalFase)
	f.SetCellStyle(sheet, cTot, cTot, styleMonto)
}

func toUpperASCII(s string) string {
	switch s {
	case "Compromiso":
		return "COMPROMISO"
	case "Girado":
		return "GIRADO"
	case "Devengado":
		return "DEVENGADO"
	default:
		return s
	}
}
