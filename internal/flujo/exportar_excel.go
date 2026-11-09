package flujo

import (
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ExportarMatrizFlujoExcel genera un archivo Excel (.xlsx) estructurado con los 4 bloques
func ExportarMatrizFlujoExcel(matriz *MatrizFlujoResponse, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Flujo de Caja"
	f.SetSheetName(f.GetSheetName(0), sheet)

	// Estilos
	styleTitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 14, Color: "0F172A"},
	})
	styleSubtitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Italic: true, Size: 10, Color: "475569"},
	})
	styleHeader, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1E293B"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleHeaderMonto, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1E293B"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	styleSeccionBanner, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"0284C7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	styleSubtotal, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Color: "1E293B"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleNormalMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "0F172A"},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleProyectadoMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "B45309", Italic: true},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"FEF3C7"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleNegativoMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "DC2626", Bold: true},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"FEE2E2"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleTotalGeneral, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 10, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	// Encabezados del Documento
	f.SetCellValue(sheet, "A1", fmt.Sprintf("REPORTE DE FLUJO DE CAJA - AÑO FISCAL %s", matriz.AnoEje))
	f.SetCellStyle(sheet, "A1", "A1", styleTitulo)

	fuenteDesc := matriz.FuenteDescripcion
	if fuenteDesc == "" {
		fuenteDesc = "Propia"
	}
	subt := fmt.Sprintf("Fuente de Ingresos: %s | Fase de Gasto: %s | Mes Límite: Mes %d | Liquidez Inicial (Saldo de Balance): S/. %s",
		fuenteDesc, matriz.FaseDescripcion, matriz.MesLimite, fmt.Sprintf("%.2f", matriz.LiquidezInicial))
	f.SetCellValue(sheet, "A2", subt)
	f.SetCellStyle(sheet, "A2", "A2", styleSubtitulo)

	// Fila de Cabeceras
	cabeceras := []string{"Categoría", "RB", "TR", "Descripción", "Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Set", "Oct", "Nov", "Dic", "Total"}
	filaActual := 4

	for colIdx, colName := range cabeceras {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, filaActual)
		f.SetCellValue(sheet, cell, colName)
		if colIdx >= 4 {
			f.SetCellStyle(sheet, cell, cell, styleHeaderMonto)
		} else {
			f.SetCellStyle(sheet, cell, cell, styleHeader)
		}
	}

	renderBloque := func(b *BloqueFlujo) {
		if b == nil {
			return
		}
		filaActual++
		// Banner de Sección
		cellBannerIni, _ := excelize.CoordinatesToCellName(1, filaActual)
		cellBannerFin, _ := excelize.CoordinatesToCellName(17, filaActual)
		f.MergeCell(sheet, cellBannerIni, cellBannerFin)
		f.SetCellValue(sheet, cellBannerIni, fmt.Sprintf("  %s - %s", strings.ToUpper(b.Titulo), b.Subtitulo))
		f.SetCellStyle(sheet, cellBannerIni, cellBannerFin, styleSeccionBanner)

		for _, fila := range b.Filas {
			filaActual++
			if fila.EsSubtotal {
				cellCat, _ := excelize.CoordinatesToCellName(1, filaActual)
				f.SetCellValue(sheet, cellCat, fila.Categoria)
				cellDesc, _ := excelize.CoordinatesToCellName(4, filaActual)
				f.SetCellValue(sheet, cellDesc, fila.TituloFila)

				for m := 0; m < 12; m++ {
					cMonto, _ := excelize.CoordinatesToCellName(m+5, filaActual)
					f.SetCellValue(sheet, cMonto, fila.Meses[m])
					f.SetCellStyle(sheet, cMonto, cMonto, styleSubtotal)
				}
				cTot, _ := excelize.CoordinatesToCellName(17, filaActual)
				f.SetCellValue(sheet, cTot, fila.Total)
				f.SetCellStyle(sheet, cTot, cTot, styleSubtotal)
			} else {
				cellCat, _ := excelize.CoordinatesToCellName(1, filaActual)
				f.SetCellValue(sheet, cellCat, fila.Categoria)
				cellRb, _ := excelize.CoordinatesToCellName(2, filaActual)
				f.SetCellValue(sheet, cellRb, fila.Rubro)
				cellTr, _ := excelize.CoordinatesToCellName(3, filaActual)
				f.SetCellValue(sheet, cellTr, fila.TipoRecurso)
				cellDesc, _ := excelize.CoordinatesToCellName(4, filaActual)
				f.SetCellValue(sheet, cellDesc, fila.NombreRubro)

				for m := 0; m < 12; m++ {
					cMonto, _ := excelize.CoordinatesToCellName(m+5, filaActual)
					f.SetCellValue(sheet, cMonto, fila.Meses[m])

					if fila.Meses[m] < 0 {
						f.SetCellStyle(sheet, cMonto, cMonto, styleNegativoMonto)
					} else if fila.EsProyectado[m] {
						f.SetCellStyle(sheet, cMonto, cMonto, styleProyectadoMonto)
					} else {
						f.SetCellStyle(sheet, cMonto, cMonto, styleNormalMonto)
					}
				}
				cTot, _ := excelize.CoordinatesToCellName(17, filaActual)
				f.SetCellValue(sheet, cTot, fila.Total)
				if fila.Total < 0 {
					f.SetCellStyle(sheet, cTot, cTot, styleNegativoMonto)
				} else {
					f.SetCellStyle(sheet, cTot, cTot, styleNormalMonto)
				}
			}
		}

		// Fila de Total General del Bloque
		filaActual++
		cellTotTit, _ := excelize.CoordinatesToCellName(1, filaActual)
		cellTotFin, _ := excelize.CoordinatesToCellName(4, filaActual)
		f.MergeCell(sheet, cellTotTit, cellTotFin)
		f.SetCellValue(sheet, cellTotTit, fmt.Sprintf("TOTAL %s (S/.)", strings.ToUpper(b.Titulo)))
		f.SetCellStyle(sheet, cellTotTit, cellTotFin, styleTotalGeneral)

		for m := 0; m < 12; m++ {
			cMonto, _ := excelize.CoordinatesToCellName(m+5, filaActual)
			f.SetCellValue(sheet, cMonto, b.Totales[m])
			if b.Totales[m] < 0 {
				f.SetCellStyle(sheet, cMonto, cMonto, styleNegativoMonto)
			} else {
				f.SetCellStyle(sheet, cMonto, cMonto, styleTotalGeneral)
			}
		}
		cTotGen, _ := excelize.CoordinatesToCellName(17, filaActual)
		f.SetCellValue(sheet, cTotGen, b.TotalGeneral)
		if b.TotalGeneral < 0 {
			f.SetCellStyle(sheet, cTotGen, cTotGen, styleNegativoMonto)
		} else {
			f.SetCellStyle(sheet, cTotGen, cTotGen, styleTotalGeneral)
		}
	}

	renderBloque(matriz.Ingresos)
	renderBloque(matriz.Gastos)
	renderBloque(matriz.Saldos)
	renderBloque(matriz.FlujoAcumulado)

	// Sección de Alertas (si existen)
	if len(matriz.Alertas) > 0 {
		filaActual += 2
		cellAlIni, _ := excelize.CoordinatesToCellName(1, filaActual)
		cellAlFin, _ := excelize.CoordinatesToCellName(17, filaActual)
		f.MergeCell(sheet, cellAlIni, cellAlFin)
		f.SetCellValue(sheet, cellAlIni, "⚠️ SECCIÓN DE ALERTAS: DÉFICIT DE CAJA IDENTIFICADO (GASTO ACUMULADO > INGRESO ACUMULADO)")
		styleAlBanner, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
			Fill: excelize.Fill{Type: "pattern", Color: []string{"DC2626"}, Pattern: 1},
		})
		f.SetCellStyle(sheet, cellAlIni, cellAlFin, styleAlBanner)

		for _, al := range matriz.Alertas {
			filaActual++
			cAl, _ := excelize.CoordinatesToCellName(1, filaActual)
			cAlFin, _ := excelize.CoordinatesToCellName(17, filaActual)
			f.MergeCell(sheet, cAl, cAlFin)
			texto := fmt.Sprintf("Mes %d (%s) | Rubro %s (TR %s) - %s | Ingreso Acum: S/. %.2f | Gasto Acum: S/. %.2f | Déficit: S/. %.2f",
				al.Mes, al.NombreMes, al.Rubro, al.TipoRecurso, al.Categoria, al.IngresoAcumulado, al.GastoAcumulado, al.Deficit)
			f.SetCellValue(sheet, cAl, texto)
			f.SetCellStyle(sheet, cAl, cAlFin, styleNegativoMonto)
		}
	}

	// Ajustar ancho de columnas
	f.SetColWidth(sheet, "A", "A", 14)
	f.SetColWidth(sheet, "B", "B", 6)
	f.SetColWidth(sheet, "C", "C", 6)
	f.SetColWidth(sheet, "D", "D", 28)
	for colR := 'E'; colR <= 'P'; colR++ {
		f.SetColWidth(sheet, string(colR), string(colR), 13)
	}
	f.SetColWidth(sheet, "Q", "Q", 15)

	return f.Write(w)
}

func strPtr(s string) *string {
	return &s
}
