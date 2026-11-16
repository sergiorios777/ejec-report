package presupuesto

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

func strPtr(s string) *string {
	return &s
}

// ExportarPresupuestoExcel genera un archivo Excel (.xlsx) con el resultado del módulo Presupuesto según el modo de agrupación
func ExportarPresupuestoExcel(res *ResultadoConsultaPresupuesto, filtro FiltroPresupuesto, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Presupuesto MEF"
	f.SetSheetName(f.GetSheetName(0), sheet)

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
	styleHeaderLibreDisp, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"047857"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	styleTexto, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 9, Color: "0F172A"},
	})
	styleMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "0F172A"},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleLibreDisp, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Color: "065F46"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"ECFDF5"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleTotal, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 10, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	ano := filtro.AnoEje
	if ano == "" {
		ano = "Todos"
	}

	modoDesc := "Detalle por Clasificador"
	if res.ModoAgrupacion == "meta" {
		modoDesc = "Agrupado por Meta Presupuestal (Sec. Func.)"
	} else if res.ModoAgrupacion == "programa" {
		modoDesc = "Agrupado por Programa y Producto/Proyecto"
	}

	f.SetCellValue(sheet, "A1", fmt.Sprintf("REPORTE DE PRESUPUESTO Y EJECUCIÓN SIAF-MEF (%s) — %s", ano, modoDesc))
	f.SetCellStyle(sheet, "A1", "A1", styleTitulo)

	subt := fmt.Sprintf("PIM Total: S/. %.2f | Presupuesto de Libre Disponibilidad (Saldo PIM - CE): S/. %.2f (%.2f%%) | Nota: Libre disponibilidad presupuestal expresada a nivel de Rubro.",
		res.Totales.PIM, res.Totales.SaldoPIM_CE, res.Totales.PorcentajeLibreDisp)
	f.SetCellValue(sheet, "A2", subt)
	f.SetCellStyle(sheet, "A2", "A2", styleSubtitulo)

	fila := 4

	switch res.ModoAgrupacion {
	case "meta":
		headers := []string{
			"Sec. Func.", "Meta", "Programa Presupuestal", "Producto / Proyecto",
			"Actividad / Obra / Acc. Inv.", "Función", "Finalidad", "Rubros",
			"PIA", "Modif.", "PIM", "Certificado (CE)", "Saldo PIM - CE (Libre Disp.)",
			"Comp. Anual (CA)", "Saldo CE - CA", "Compromiso (C)", "Saldo CA - C",
			"Devengado (D)", "Saldo C - D", "Girado (G)", "Saldo D - G", "Pagado (P)", "% Avance (D/PIM)",
		}
		for i, h := range headers {
			c, _ := excelize.CoordinatesToCellName(i+1, fila)
			f.SetCellValue(sheet, c, h)
			if i == 12 {
				f.SetCellStyle(sheet, c, c, styleHeaderLibreDisp)
			} else {
				f.SetCellStyle(sheet, c, c, styleHeader)
			}
		}
		for _, it := range res.ItemsMeta {
			fila++
			vals := []interface{}{
				it.SecFunc, it.Meta,
				it.CodPrograma + "." + it.DescPrograma,
				it.CodProdProy + "." + it.DescProdProy,
				it.CodActObra + "." + it.DescActObra,
				it.CodFuncion + "." + it.DescFuncion,
				it.CodFinalidad + "." + it.DescFinalidad,
				it.RubrosTexto,
				it.PIA, it.Modificaciones, it.PIM, it.Certificado, it.SaldoPIM_CE,
				it.CompromisoAnual, it.SaldoCE_CA, it.Compromiso, it.SaldoCA_C,
				it.Devengado, it.SaldoC_D, it.Girado, it.SaldoD_G, it.Pagado, it.AvancePIM,
			}
			for i, v := range vals {
				c, _ := excelize.CoordinatesToCellName(i+1, fila)
				f.SetCellValue(sheet, c, v)
				if i == 12 {
					f.SetCellStyle(sheet, c, c, styleLibreDisp)
				} else if i >= 8 {
					f.SetCellStyle(sheet, c, c, styleMonto)
				} else {
					f.SetCellStyle(sheet, c, c, styleTexto)
				}
			}
		}
		// Totales
		fila++
		totVals := []interface{}{
			"TOTAL", "", "", "", "", "", "", fmt.Sprintf("%d metas", len(res.ItemsMeta)),
			res.Totales.PIA, res.Totales.Modificaciones, res.Totales.PIM, res.Totales.Certificado, res.Totales.SaldoPIM_CE,
			res.Totales.CompromisoAnual, res.Totales.SaldoCE_CA, res.Totales.Compromiso, res.Totales.SaldoCA_C,
			res.Totales.Devengado, res.Totales.SaldoC_D, res.Totales.Girado, res.Totales.SaldoD_G, res.Totales.Pagado, res.Totales.AvancePIM,
		}
		for i, v := range totVals {
			c, _ := excelize.CoordinatesToCellName(i+1, fila)
			f.SetCellValue(sheet, c, v)
			f.SetCellStyle(sheet, c, c, styleTotal)
		}

	case "programa":
		headers := []string{
			"Cod. Prog.", "Programa Presupuestal", "Tipo Prod/Proy", "Producto / Proyecto",
			"Tipo Act/Obra", "Actividad / Obra / Acc. Inv.", "N° Metas", "N° Clasif.",
			"PIA", "Modif.", "PIM", "Certificado (CE)", "Saldo PIM - CE (Libre Disp.)",
			"Comp. Anual (CA)", "Saldo CE - CA", "Compromiso (C)", "Saldo CA - C",
			"Devengado (D)", "Saldo C - D", "Girado (G)", "Saldo D - G", "Pagado (P)", "% Avance (D/PIM)",
		}
		for i, h := range headers {
			c, _ := excelize.CoordinatesToCellName(i+1, fila)
			f.SetCellValue(sheet, c, h)
			if i == 12 {
				f.SetCellStyle(sheet, c, c, styleHeaderLibreDisp)
			} else {
				f.SetCellStyle(sheet, c, c, styleHeader)
			}
		}
		for _, it := range res.ItemsPrograma {
			fila++
			vals := []interface{}{
				it.CodPrograma, it.DescPrograma,
				it.CodTipoProd + "." + it.DescTipoProd,
				it.CodProdProy + "." + it.DescProdProy,
				it.CodTipoAct + "." + it.DescTipoAct,
				it.CodActObra + "." + it.DescActObra,
				it.TotalMetas, it.TotalClasificadores,
				it.PIA, it.Modificaciones, it.PIM, it.Certificado, it.SaldoPIM_CE,
				it.CompromisoAnual, it.SaldoCE_CA, it.Compromiso, it.SaldoCA_C,
				it.Devengado, it.SaldoC_D, it.Girado, it.SaldoD_G, it.Pagado, it.AvancePIM,
			}
			for i, v := range vals {
				c, _ := excelize.CoordinatesToCellName(i+1, fila)
				f.SetCellValue(sheet, c, v)
				if i == 12 {
					f.SetCellStyle(sheet, c, c, styleLibreDisp)
				} else if i >= 8 {
					f.SetCellStyle(sheet, c, c, styleMonto)
				} else {
					f.SetCellStyle(sheet, c, c, styleTexto)
				}
			}
		}
		fila++
		totVals := []interface{}{
			"TOTAL", "", "", "", "", "", res.Totales.TotalMetas, res.Totales.TotalRegistros,
			res.Totales.PIA, res.Totales.Modificaciones, res.Totales.PIM, res.Totales.Certificado, res.Totales.SaldoPIM_CE,
			res.Totales.CompromisoAnual, res.Totales.SaldoCE_CA, res.Totales.Compromiso, res.Totales.SaldoCA_C,
			res.Totales.Devengado, res.Totales.SaldoC_D, res.Totales.Girado, res.Totales.SaldoD_G, res.Totales.Pagado, res.Totales.AvancePIM,
		}
		for i, v := range totVals {
			c, _ := excelize.CoordinatesToCellName(i+1, fila)
			f.SetCellValue(sheet, c, v)
			f.SetCellStyle(sheet, c, c, styleTotal)
		}

	default: // "detalle"
		headers := []string{
			"Año", "Sec. Func.", "Rubro", "Nombre Rubro", "Categoría", "Genérica",
			"Clasificador", "Descripción Específica Det.", "Programa Presupuestal",
			"Producto / Proyecto", "Actividad / Obra / Acc. Inv.", "Función", "División Fn.", "Grupo Fn.", "Finalidad",
			"PIA", "Modif.", "PIM", "Certificado (CE)", "Saldo PIM - CE (Libre Disp.)",
			"Comp. Anual (CA)", "Saldo CE - CA", "Compromiso (C)", "Saldo CA - C",
			"Devengado (D)", "Saldo C - D", "Girado (G)", "Saldo D - G", "Pagado (P)", "% Avance (D/PIM)",
		}
		for i, h := range headers {
			c, _ := excelize.CoordinatesToCellName(i+1, fila)
			f.SetCellValue(sheet, c, h)
			if i == 19 {
				f.SetCellStyle(sheet, c, c, styleHeaderLibreDisp)
			} else {
				f.SetCellStyle(sheet, c, c, styleHeader)
			}
		}
		for _, it := range res.ItemsDetalle {
			fila++
			vals := []interface{}{
				it.AnoEje, it.SecFunc, it.Rubro, it.NombreRubro,
				it.CodCategoria + "." + it.DescCategoria,
				it.Generica + " " + it.NombreGenerica,
				it.Clasificador, it.DescEspecificaDet,
				it.CodPrograma + "." + it.DescPrograma,
				it.CodProdProy + "." + it.DescProdProy,
				it.CodActObra + "." + it.DescActObra,
				it.CodFuncion + "." + it.DescFuncion,
				it.CodDivisionFn + "." + it.DescDivisionFn,
				it.CodGrupoFn + "." + it.DescGrupoFn,
				it.CodFinalidad + "." + it.DescFinalidad,
				it.PIA, it.Modificaciones, it.PIM, it.Certificado, it.SaldoPIM_CE,
				it.CompromisoAnual, it.SaldoCE_CA, it.Compromiso, it.SaldoCA_C,
				it.Devengado, it.SaldoC_D, it.Girado, it.SaldoD_G, it.Pagado, it.AvancePIM,
			}
			for i, v := range vals {
				c, _ := excelize.CoordinatesToCellName(i+1, fila)
				f.SetCellValue(sheet, c, v)
				if i == 19 {
					f.SetCellStyle(sheet, c, c, styleLibreDisp)
				} else if i >= 15 {
					f.SetCellStyle(sheet, c, c, styleMonto)
				} else {
					f.SetCellStyle(sheet, c, c, styleTexto)
				}
			}
		}
		fila++
		totVals := []interface{}{
			"TOTAL", "", "", "", "", "", "", fmt.Sprintf("%d registros", len(res.ItemsDetalle)),
			"", "", "", "", "", "", "",
			res.Totales.PIA, res.Totales.Modificaciones, res.Totales.PIM, res.Totales.Certificado, res.Totales.SaldoPIM_CE,
			res.Totales.CompromisoAnual, res.Totales.SaldoCE_CA, res.Totales.Compromiso, res.Totales.SaldoCA_C,
			res.Totales.Devengado, res.Totales.SaldoC_D, res.Totales.Girado, res.Totales.SaldoD_G, res.Totales.Pagado, res.Totales.AvancePIM,
		}
		for i, v := range totVals {
			c, _ := excelize.CoordinatesToCellName(i+1, fila)
			f.SetCellValue(sheet, c, v)
			f.SetCellStyle(sheet, c, c, styleTotal)
		}
	}

	return f.Write(w)
}
