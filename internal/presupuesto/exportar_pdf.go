package presupuesto

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

func fmtMonedaPDF(val float64) string {
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	val = math.Round(val*100) / 100
	parts := strings.Split(fmt.Sprintf("%.2f", val), ".")
	intPart := parts[0]
	decPart := parts[1]

	var result []byte
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(c))
	}
	return sign + string(result) + "." + decPart
}

func truncarPDF(s string, maxLen int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxLen {
		return string(r)
	}
	return string(r[:maxLen-1]) + "…"
}

// GenerarPresupuestoPDF genera un documento PDF en formato A4 Horizontal con el reporte presupuestal
func GenerarPresupuestoPDF(res *ResultadoConsultaPresupuesto, filtro FiltroPresupuesto) ([]byte, error) {
	if res == nil {
		return nil, fmt.Errorf("resultado de presupuesto es nulo")
	}

	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(8, 10, 8)
	pdf.SetAutoPageBreak(true, 12)
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	ano := filtro.AnoEje
	if ano == "" {
		ano = "Todos"
	}

	modoDesc := "Detalle por Clasificador"
	if res.ModoAgrupacion == "meta" {
		modoDesc = "Agrupado por Meta (Sec. Func.)"
	} else if res.ModoAgrupacion == "programa" {
		modoDesc = "Agrupado por Programa / Producto-Proyecto"
	}

	pdf.SetHeaderFunc(func() {
		pdf.SetY(5)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(15, 23, 42)
		pdf.CellFormat(180, 5, tr(fmt.Sprintf("Ejec-Report SIAF | Módulo de Presupuesto (%s) — %s", ano, modoDesc)), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(101, 5, tr(fmt.Sprintf("Página %d de {nb}", pdf.PageNo())), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(8, 10.5, 289, 10.5)
		pdf.SetY(12)
	})

	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(8, 198, 289, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(180, 5, tr(fechaEmision+" | Nota: Libre disponibilidad presupuestal (Saldo PIM - CE) expresada a nivel de Rubro."), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 7)
		pdf.CellFormat(101, 5, tr("SURB - Módulo de Presupuesto SIAF-MEF"), "", 0, "R", false, 0, "")
	})

	pdf.AddPage()

	// Bloque Resumen KPI
	pdf.SetFillColor(240, 253, 244)
	pdf.SetDrawColor(134, 239, 172)
	pdf.SetFont("Arial", "B", 8)
	pdf.SetTextColor(6, 95, 70)
	resumenBanner := fmt.Sprintf(
		"PIM: S/ %s   |   Certificado (CE): S/ %s   |   LIBRE DISPONIBILIDAD (Saldo PIM - CE): S/ %s (%.2f%%)   |   Devengado (D): S/ %s (%.2f%%)",
		fmtMonedaPDF(res.Totales.PIM),
		fmtMonedaPDF(res.Totales.Certificado),
		fmtMonedaPDF(res.Totales.SaldoPIM_CE),
		res.Totales.PorcentajeLibreDisp,
		fmtMonedaPDF(res.Totales.Devengado),
		res.Totales.AvancePIM,
	)
	pdf.CellFormat(281, 6.5, tr(resumenBanner), "1", 1, "C", true, 0, "")
	pdf.Ln(2)

	// Anchos de columnas (total = 281 mm)
	colWidths := []float64{
		12, // Col 1: SecFunc / CodProg
		10, // Col 2: RB / Metas
		43, // Col 3: Cadena / Actividad / Programa
		42, // Col 4: Clasificador / Finalidad / Producto
		20, // PIA
		20, // PIM
		20, // CE
		22, // Saldo PIM-CE (Libre Disp.)
		20, // CA
		18, // Saldo CE-CA
		20, // C
		20, // D
		14, // % Av
	}

	var colHeaders []string
	switch res.ModoAgrupacion {
	case "meta":
		colHeaders = []string{"Sec.F", "RB", "Programa / Prod-Proy / Act", "Finalidad de la Meta", "PIA", "PIM", "Certif. (CE)", "Libre Disp.", "Comp.Anual", "S. CE-CA", "Comp. (C)", "Deveng. (D)", "% Av."}
	case "programa":
		colHeaders = []string{"Prog.", "Metas", "Programa / Producto-Proyecto", "Actividad / Obra / Acc.Inv.", "PIA", "PIM", "Certif. (CE)", "Libre Disp.", "Comp.Anual", "S. CE-CA", "Comp. (C)", "Deveng. (D)", "% Av."}
	default:
		colHeaders = []string{"Sec.F", "RB", "Meta / Actividad / Finalidad", "Clasificador y Específica", "PIA", "PIM", "Certif. (CE)", "Libre Disp.", "Comp.Anual", "S. CE-CA", "Comp. (C)", "Deveng. (D)", "% Av."}
	}

	drawTableHeader := func() {
		pdf.SetFont("Arial", "B", 6.5)
		for i, h := range colHeaders {
			if i == 7 {
				pdf.SetFillColor(4, 120, 87)
			} else {
				pdf.SetFillColor(30, 41, 59)
			}
			pdf.SetTextColor(255, 255, 255)
			align := "C"
			if i >= 4 {
				align = "R"
			}
			pdf.CellFormat(colWidths[i], 6, tr(h), "1", 0, align, true, 0, "")
		}
		pdf.Ln(-1)
	}

	drawTableHeader()

	printRow := func(c1, c2, c3, c4 string, pia, pim, ce, pimCe, ca, ceCa, comp, dev, av float64) {
		if pdf.GetY() > 186 {
			pdf.AddPage()
			drawTableHeader()
		}
		pdf.SetFont("Arial", "", 6.2)
		pdf.SetTextColor(15, 23, 42)
		pdf.SetDrawColor(226, 232, 240)

		pdf.CellFormat(colWidths[0], 5, tr(c1), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[1], 5, tr(c2), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[2], 5, tr(truncarPDF(c3, 34)), "1", 0, "L", false, 0, "")
		pdf.CellFormat(colWidths[3], 5, tr(truncarPDF(c4, 33)), "1", 0, "L", false, 0, "")
		pdf.CellFormat(colWidths[4], 5, fmtMonedaPDF(pia), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[5], 5, fmtMonedaPDF(pim), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[6], 5, fmtMonedaPDF(ce), "1", 0, "R", false, 0, "")

		// Destacar Libre Disponibilidad (Saldo PIM - CE)
		pdf.SetFont("Arial", "B", 6.2)
		if pimCe > 0.009 {
			pdf.SetFillColor(236, 253, 245)
			pdf.SetTextColor(6, 95, 70)
		} else if pimCe < -0.009 {
			pdf.SetFillColor(254, 226, 226)
			pdf.SetTextColor(185, 28, 28)
		} else {
			pdf.SetFillColor(248, 250, 252)
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[7], 5, fmtMonedaPDF(pimCe), "1", 0, "R", true, 0, "")

		pdf.SetFont("Arial", "", 6.2)
		pdf.SetTextColor(15, 23, 42)
		pdf.CellFormat(colWidths[8], 5, fmtMonedaPDF(ca), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[9], 5, fmtMonedaPDF(ceCa), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[10], 5, fmtMonedaPDF(comp), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[11], 5, fmtMonedaPDF(dev), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[12], 5, fmt.Sprintf("%.1f%%", av), "1", 1, "R", false, 0, "")
	}

	switch res.ModoAgrupacion {
	case "meta":
		for _, it := range res.ItemsMeta {
			printRow(
				it.SecFunc,
				it.RubrosTexto,
				it.CodPrograma+" "+it.DescActObra,
				it.CodFinalidad+" "+it.DescFinalidad,
				it.PIA, it.PIM, it.Certificado, it.SaldoPIM_CE,
				it.CompromisoAnual, it.SaldoCE_CA, it.Compromiso, it.Devengado, it.AvancePIM,
			)
		}
	case "programa":
		for _, it := range res.ItemsPrograma {
			printRow(
				it.CodPrograma,
				fmt.Sprintf("%d", it.TotalMetas),
				it.CodProdProy+" "+it.DescProdProy,
				it.CodActObra+" "+it.DescActObra,
				it.PIA, it.PIM, it.Certificado, it.SaldoPIM_CE,
				it.CompromisoAnual, it.SaldoCE_CA, it.Compromiso, it.Devengado, it.AvancePIM,
			)
		}
	default:
		for _, it := range res.ItemsDetalle {
			printRow(
				it.SecFunc,
				it.Rubro,
				it.DescFinalidad,
				it.Clasificador+" "+it.DescEspecificaDet,
				it.PIA, it.PIM, it.Certificado, it.SaldoPIM_CE,
				it.CompromisoAnual, it.SaldoCE_CA, it.Compromiso, it.Devengado, it.AvancePIM,
			)
		}
	}

	// Fila de Totales
	pdf.SetFont("Arial", "B", 6.5)
	pdf.SetFillColor(226, 232, 240)
	pdf.SetTextColor(15, 23, 42)
	anchoEtiqueta := colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3]
	pdf.CellFormat(anchoEtiqueta, 6, tr("TOTAL CONSOLIDADO DEL FILTRO"), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[4], 6, fmtMonedaPDF(res.Totales.PIA), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[5], 6, fmtMonedaPDF(res.Totales.PIM), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[6], 6, fmtMonedaPDF(res.Totales.Certificado), "1", 0, "R", true, 0, "")
	pdf.SetTextColor(6, 95, 70)
	pdf.CellFormat(colWidths[7], 6, fmtMonedaPDF(res.Totales.SaldoPIM_CE), "1", 0, "R", true, 0, "")
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(colWidths[8], 6, fmtMonedaPDF(res.Totales.CompromisoAnual), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[9], 6, fmtMonedaPDF(res.Totales.SaldoCE_CA), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[10], 6, fmtMonedaPDF(res.Totales.Compromiso), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[11], 6, fmtMonedaPDF(res.Totales.Devengado), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[12], 6, fmt.Sprintf("%.1f%%", res.Totales.AvancePIM), "1", 1, "R", true, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
