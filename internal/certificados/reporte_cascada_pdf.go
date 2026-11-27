package certificados

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// ajustarTextoUnaLineaPDF ajusta un texto de una sola línea al ancho útil real de la celda
// según las métricas de la fuente actualmente activa en pdf. Si cabe completo lo devuelve tal cual;
// si excede el borde derecho, lo recorta al máximo que quepa con sufijo "...".
func ajustarTextoUnaLineaPDF(pdf *fpdf.Fpdf, tr func(string) string, texto string, anchoCelda float64) string {
	texto = strings.ReplaceAll(texto, "\r\n", " ")
	texto = strings.ReplaceAll(texto, "\n", " ")
	texto = strings.ReplaceAll(texto, "\r", " ")

	anchoUtil := anchoCelda - 2*pdf.GetCellMargin()
	if anchoUtil <= 0 {
		return ""
	}
	if pdf.GetStringWidth(tr(texto)) <= anchoUtil {
		return texto
	}

	const sufijo = "..."
	if pdf.GetStringWidth(tr(sufijo)) > anchoUtil {
		return ""
	}

	runes := []rune(texto)
	lo, hi := 0, len(runes)
	best := 0
	for lo <= hi {
		mid := lo + (hi-lo)/2
		candidato := strings.TrimRight(string(runes[:mid]), " ") + sufijo
		if pdf.GetStringWidth(tr(candidato)) <= anchoUtil {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return strings.TrimRight(string(runes[:best]), " ") + sufijo
}

// GenerarReporteCascadaPDF construye el documento PDF A4 horizontal con el detalle en cascada
func GenerarReporteCascadaPDF(data *ReporteCascadaData) ([]byte, error) {
	// A4 Landscape: 297 mm x 210 mm
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(false, 10)
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	// Configuración de Encabezado repetitivo
	pdf.SetHeaderFunc(func() {
		pdf.SetY(6)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(30, 41, 59)
		pdf.CellFormat(120, 5, tr("App: Ejec-Report | Reporte Cascada Detallado"), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.SetTextColor(100, 116, 139)
		pageStr := fmt.Sprintf("Página %d de {nb}", pdf.PageNo())
		pdf.CellFormat(157, 5, tr(pageStr), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(10, 12, 287, 12)
	})

	// Configuración de Pie de Página repetitivo
	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(10, 198, 287, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(148, 163, 184)
		pdf.CellFormat(120, 5, tr(fechaEmision), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 8)
		pdf.SetTextColor(71, 85, 105)
		pdf.CellFormat(157, 5, tr("SURB"), "", 0, "R", false, 0, "")
	})

	// Anchos de columnas calibrados para 276 mm (de 277 mm útiles)
	colWidths := []float64{
		23, // 0: Nivel / Identificador (reducido en 15 mm: 38 -> 23)
		61, // 1: Detalle / Glosa / Proveedor (incrementado en 15 mm: 46 -> 61)
		22, // 2: Fechas
		17, // 3: RB / TR
		17, // 4: CE
		17, // 5: CA
		17, // 6: C
		17, // 7: D
		17, // 8: G
		17, // 9: Saldo CE-CA
		17, // 10: Saldo CA-C
		17, // 11: Saldo C-D
		17, // 12: Saldo D-G
	}

	headers := []string{
		"Nivel / ID",
		"Detalle / Glosa / Documento",
		"Últ. Fecha",
		"RB/TR",
		"CE",
		"CA",
		"C",
		"D",
		"G",
		"Saldo CE-CA",
		"Saldo CA-C",
		"Saldo C-D",
		"Saldo D-G",
	}

	dibujarCabecera := func() {
		pdf.SetFont("Arial", "B", 6.5)
		pdf.SetFillColor(30, 41, 59)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)

		for i, h := range headers {
			align := "C"
			if i == 1 {
				align = "L"
			} else if i >= 4 {
				align = "R"
			}
			pdf.CellFormat(colWidths[i], 5.5, tr(h), "1", 0, align, true, 0, "")
		}
		pdf.Ln(-1)
	}

	pdf.AddPage()

	// Título principal
	pdf.SetY(14)
	pdf.SetFont("Arial", "B", 12)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(276, 5.5, tr("REPORTE DETALLADO EN CASCADA: CERTIFICADO, COMPROMISO ANUAL Y EXPEDIENTES SIAF"), "", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "", 7.5)
	pdf.SetTextColor(71, 85, 105)
	anoDesc := data.AnoEje
	if anoDesc == "" {
		anoDesc = "Todos"
	}
	filtroDesc := "Ejercicio Fiscal: " + anoDesc
	if data.FiltroDesc != "" {
		filtroDesc += " | " + data.FiltroDesc
	}
	pdf.CellFormat(276, 4.5, tr(filtroDesc), "", 1, "C", false, 0, "")
	pdf.Ln(2)

	dibujarCabecera()

	trunc := func(s string, maxLen int) string {
		s = strings.ReplaceAll(s, "\r\n", " ")
		s = strings.ReplaceAll(s, "\n", " ")
		s = strings.ReplaceAll(s, "\r", " ")
		s = strings.TrimSpace(s)
		runes := []rune(s)
		if len(runes) > maxLen {
			return string(runes[:maxLen-3]) + "..."
		}
		return s
	}

	formatoMesDia := func(val string) string {
		val = strings.TrimSpace(val)
		if val == "" {
			return ""
		}
		if idx := strings.Index(val, " "); idx != -1 {
			val = strings.TrimSpace(val[:idx])
		}
		formatos := []string{
			"2006-01-02",
			"02/01/2006",
			"02-01-2006",
			"2/1/2006",
			"02/1/2006",
			"2/01/2006",
			"2006/01/02",
		}
		for _, f := range formatos {
			if t, err := time.Parse(f, val); err == nil {
				return t.Format("01/02")
			}
		}
		return val
	}

	rowHeight := 4.5
	anchoTotal := 0.0
	for _, w := range colWidths {
		anchoTotal += w
	}

	for _, cert := range data.Items {
		// Nivel 1: Certificado (2 líneas: 1.ª datos/montos, 2.ª glosa del certificado)
		if pdf.GetY()+(rowHeight*2) > 190 {
			pdf.AddPage()
			pdf.SetY(15)
			dibujarCabecera()
		}

		pdf.SetFont("Arial", "B", 6.5)
		pdf.SetFillColor(224, 242, 254) // #E0F2FE
		pdf.SetTextColor(15, 23, 42)
		pdf.SetDrawColor(186, 230, 253)

		fecCert := formatoMesDia(cert.FechaAprobacion)
		if cert.UltimaFechaCA != "" {
			fecUlt := formatoMesDia(cert.UltimaFechaCA)
			if fecCert != "" {
				fecCert += " | " + fecUlt
			} else {
				fecCert = fecUlt
			}
		}

		docCert := "-"
		if strings.TrimSpace(cert.Documento) != "" {
			docCert = "Doc: " + trunc(cert.Documento, 48)
		}

		pdf.CellFormat(colWidths[0], rowHeight, tr(fmt.Sprintf("CERT. %d", cert.Certificado)), "1", 0, "L", true, 0, "")
		pdf.CellFormat(colWidths[1], rowHeight, tr(docCert), "1", 0, "L", true, 0, "")
		pdf.CellFormat(colWidths[2], rowHeight, tr(fecCert), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[3], rowHeight, tr("RB "+cert.Rubro), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[4], rowHeight, formatoMontoPDF(cert.MontoCE), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[5], rowHeight, formatoMontoPDF(cert.MontoCA), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[6], rowHeight, formatoMontoPDF(cert.Compromiso), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[7], rowHeight, formatoMontoPDF(cert.Devengado), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[8], rowHeight, formatoMontoPDF(cert.Girado), "1", 0, "R", true, 0, "")

		if cert.SaldoCE_CA > 0.009 {
			pdf.SetTextColor(180, 83, 9)
		}
		pdf.CellFormat(colWidths[9], rowHeight, formatoMontoPDF(cert.SaldoCE_CA), "1", 0, "R", true, 0, "")
		pdf.SetTextColor(15, 23, 42)

		if cert.SaldoCA_C > 0.009 {
			pdf.SetTextColor(180, 83, 9)
		}
		pdf.CellFormat(colWidths[10], rowHeight, formatoMontoPDF(cert.SaldoCA_C), "1", 0, "R", true, 0, "")
		pdf.SetTextColor(15, 23, 42)

		if cert.SaldoC_D > 0.009 {
			pdf.SetTextColor(220, 38, 38)
		}
		pdf.CellFormat(colWidths[11], rowHeight, formatoMontoPDF(cert.SaldoC_D), "1", 0, "R", true, 0, "")
		pdf.SetTextColor(15, 23, 42)

		if cert.SaldoD_G > 0.009 {
			pdf.SetTextColor(234, 88, 12)
		}
		pdf.CellFormat(colWidths[12], rowHeight, formatoMontoPDF(cert.SaldoD_G), "1", 0, "R", true, 0, "")
		pdf.SetTextColor(15, 23, 42)
		pdf.Ln(-1)

		// Segunda línea del Nivel 1: Exclusiva para la glosa del certificado
		glosaCert := strings.TrimSpace(cert.Glosa)
		if glosaCert == "" {
			glosaCert = "-"
		}
		pdf.SetFont("Arial", "B", 6)
		pdf.SetFillColor(224, 242, 254) // #E0F2FE
		pdf.SetTextColor(15, 23, 42)
		pdf.SetDrawColor(186, 230, 253)
		pdf.CellFormat(anchoTotal, rowHeight, tr("GLOSA: "+trunc(glosaCert, 180)), "1", 0, "L", true, 0, "")
		pdf.Ln(-1)

		for _, ca := range cert.Compromisos {
			// Nivel 2: Compromiso Anual (2 líneas: 1.ª proveedor/montos, 2.ª T.Op, Doc y Glosa)
			if pdf.GetY()+(rowHeight*2) > 190 {
				pdf.AddPage()
				pdf.SetY(15)
				dibujarCabecera()
			}

			pdf.SetFont("Arial", "B", 6)
			pdf.SetFillColor(241, 245, 249) // #F1F5F9
			pdf.SetTextColor(30, 41, 59)
			pdf.SetDrawColor(226, 232, 240)

			descCA := strings.TrimSpace(ca.RUCProveedor)
			if strings.TrimSpace(ca.NombreProveedor) != "" {
				if descCA != "" {
					descCA += " "
				}
				descCA += strings.TrimSpace(ca.NombreProveedor)
			}
			if descCA == "" {
				descCA = "-"
			} else {
				descCA = trunc(descCA, 50)
			}

			fecCA := formatoMesDia(ca.FechaAprobacion)
			if ca.UltimaFechaCompromiso != "" {
				fecUlt := formatoMesDia(ca.UltimaFechaCompromiso)
				if fecCA != "" {
					fecCA += " | " + fecUlt
				} else {
					fecCA = fecUlt
				}
			}

			pdf.CellFormat(colWidths[0], rowHeight, tr(fmt.Sprintf("  CA %s", ca.CANum)), "1", 0, "L", true, 0, "")
			pdf.CellFormat(colWidths[1], rowHeight, tr(descCA), "1", 0, "L", true, 0, "")
			pdf.CellFormat(colWidths[2], rowHeight, tr(fecCA), "1", 0, "C", true, 0, "")
			pdf.CellFormat(colWidths[3], rowHeight, tr("RB "+ca.Rubro), "1", 0, "C", true, 0, "")
			pdf.CellFormat(colWidths[4], rowHeight, "-", "1", 0, "C", true, 0, "")
			pdf.CellFormat(colWidths[5], rowHeight, formatoMontoPDF(ca.MontoCA), "1", 0, "R", true, 0, "")
			pdf.CellFormat(colWidths[6], rowHeight, formatoMontoPDF(ca.Compromiso), "1", 0, "R", true, 0, "")
			pdf.CellFormat(colWidths[7], rowHeight, formatoMontoPDF(ca.Devengado), "1", 0, "R", true, 0, "")
			pdf.CellFormat(colWidths[8], rowHeight, formatoMontoPDF(ca.Girado), "1", 0, "R", true, 0, "")
			pdf.CellFormat(colWidths[9], rowHeight, "-", "1", 0, "C", true, 0, "")

			if ca.SaldoCA_C > 0.009 {
				pdf.SetTextColor(180, 83, 9)
			}
			pdf.CellFormat(colWidths[10], rowHeight, formatoMontoPDF(ca.SaldoCA_C), "1", 0, "R", true, 0, "")
			pdf.SetTextColor(30, 41, 59)

			if ca.SaldoC_D > 0.009 {
				pdf.SetTextColor(220, 38, 38)
			}
			pdf.CellFormat(colWidths[11], rowHeight, formatoMontoPDF(ca.SaldoC_D), "1", 0, "R", true, 0, "")
			pdf.SetTextColor(30, 41, 59)

			if ca.SaldoD_G > 0.009 {
				pdf.SetTextColor(234, 88, 12)
			}
			pdf.CellFormat(colWidths[12], rowHeight, formatoMontoPDF(ca.SaldoD_G), "1", 0, "R", true, 0, "")
			pdf.SetTextColor(30, 41, 59)
			pdf.Ln(-1)

			// Segunda línea del Nivel 2: Tipo de Operación, Documento y Glosa del CA
			var partesLinea2CA []string
			if strings.TrimSpace(ca.TipoOperacion) != "" {
				partesLinea2CA = append(partesLinea2CA, "T.Op: "+strings.TrimSpace(ca.TipoOperacion))
			}
			if strings.TrimSpace(ca.Documento) != "" {
				partesLinea2CA = append(partesLinea2CA, "Doc: "+trunc(ca.Documento, 35))
			}
			glosaCA := strings.TrimSpace(ca.Glosa)
			if glosaCA == "" {
				glosaCA = "-"
			}
			partesLinea2CA = append(partesLinea2CA, "GLOSA: "+glosaCA)

			// Configurar fuente regular antes de medir el ancho real disponible hasta el borde derecho
			pdf.SetFont("Arial", "", 6)
			pdf.SetFillColor(241, 245, 249) // #F1F5F9
			pdf.SetTextColor(30, 41, 59)
			pdf.SetDrawColor(226, 232, 240)
			linea2CA := ajustarTextoUnaLineaPDF(pdf, tr, "  "+strings.Join(partesLinea2CA, " | "), anchoTotal)
			pdf.CellFormat(anchoTotal, rowHeight, tr(linea2CA), "1", 0, "L", true, 0, "")
			pdf.Ln(-1)

			for idxExp, exp := range ca.Expedientes {
				if math.Abs(exp.SaldoC_D) <= 0.009 && math.Abs(exp.SaldoD_G) <= 0.009 {
					continue
				}

				if pdf.GetY()+rowHeight > 190 {
					pdf.AddPage()
					pdf.SetY(15)
					dibujarCabecera()
				}

				// Nivel 3: Expedientes SIAF
				pdf.SetFont("Arial", "", 5.5)
				if idxExp%2 == 0 {
					pdf.SetFillColor(255, 255, 255)
				} else {
					pdf.SetFillColor(248, 250, 252)
				}
				pdf.SetTextColor(51, 65, 85)
				pdf.SetDrawColor(241, 245, 249)

				descExp := ""
				if exp.DocFaseC != "" {
					descExp += "C:" + exp.DocFaseC
				}
				if exp.DocFaseD != "" {
					if descExp != "" {
						descExp += " | "
					}
					descExp += "D:" + exp.DocFaseD
				}
				if descExp == "" {
					descExp = "-"
				}

				fecExp := formatoMesDia(exp.FechaAprobacion)
				if exp.FechaMasReciente != "" && exp.FechaMasReciente != exp.FechaAprobacion {
					fecUlt := formatoMesDia(exp.FechaMasReciente)
					if fecExp != "" {
						fecExp += " | " + fecUlt
					} else {
						fecExp = fecUlt
					}
				}

				pdf.CellFormat(colWidths[0], rowHeight, tr(fmt.Sprintf("    Exp. %s", exp.Expediente)), "1", 0, "L", true, 0, "")
				pdf.CellFormat(colWidths[1], rowHeight, tr(descExp), "1", 0, "L", true, 0, "")
				pdf.CellFormat(colWidths[2], rowHeight, tr(fecExp), "1", 0, "C", true, 0, "")
				pdf.CellFormat(colWidths[3], rowHeight, tr(fmt.Sprintf("%s/%s", exp.Rubro, exp.TipoRecurso)), "1", 0, "C", true, 0, "")
				pdf.CellFormat(colWidths[4], rowHeight, "-", "1", 0, "C", true, 0, "")
				pdf.CellFormat(colWidths[5], rowHeight, "-", "1", 0, "C", true, 0, "")
				pdf.CellFormat(colWidths[6], rowHeight, formatoMontoPDF(exp.Compromiso), "1", 0, "R", true, 0, "")
				pdf.CellFormat(colWidths[7], rowHeight, formatoMontoPDF(exp.Devengado), "1", 0, "R", true, 0, "")
				pdf.CellFormat(colWidths[8], rowHeight, formatoMontoPDF(exp.Girado), "1", 0, "R", true, 0, "")
				pdf.CellFormat(colWidths[9], rowHeight, "-", "1", 0, "C", true, 0, "")
				pdf.CellFormat(colWidths[10], rowHeight, "-", "1", 0, "C", true, 0, "")

				if exp.SaldoC_D > 0.009 {
					pdf.SetTextColor(220, 38, 38)
				}
				pdf.CellFormat(colWidths[11], rowHeight, formatoMontoPDF(exp.SaldoC_D), "1", 0, "R", true, 0, "")
				pdf.SetTextColor(51, 65, 85)

				if exp.SaldoD_G > 0.009 {
					pdf.SetTextColor(234, 88, 12)
				}
				pdf.CellFormat(colWidths[12], rowHeight, formatoMontoPDF(exp.SaldoD_G), "1", 0, "R", true, 0, "")
				pdf.SetTextColor(51, 65, 85)

				pdf.Ln(-1)
			}
		}
	}

	// Fila final de Totales
	if pdf.GetY()+18 > 190 {
		pdf.AddPage()
		pdf.SetY(15)
		dibujarCabecera()
	}

	pdf.SetFont("Arial", "B", 6.5)
	pdf.SetFillColor(30, 41, 59) // #1E293B
	pdf.SetTextColor(255, 255, 255)
	pdf.SetDrawColor(71, 85, 105)

	anchoDescTotales := colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3]
	pdf.CellFormat(anchoDescTotales, 5.5, tr("TOTALES S/."), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[4], 5.5, formatoMontoPDF(data.Totales.CE), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[5], 5.5, formatoMontoPDF(data.Totales.CA), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[6], 5.5, formatoMontoPDF(data.Totales.C), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[7], 5.5, formatoMontoPDF(data.Totales.D), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[8], 5.5, formatoMontoPDF(data.Totales.G), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[9], 5.5, formatoMontoPDF(data.Totales.SaldoCE_CA), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[10], 5.5, formatoMontoPDF(data.Totales.SaldoCA_C), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[11], 5.5, formatoMontoPDF(data.Totales.SaldoC_D), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[12], 5.5, formatoMontoPDF(data.Totales.SaldoD_G), "1", 0, "R", true, 0, "")
	pdf.Ln(7)

	// Cuadro resumen de saldos de cierre
	pdf.SetFont("Arial", "B", 7)
	pdf.SetFillColor(241, 245, 249)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetDrawColor(203, 213, 225)

	pdf.CellFormat(190, 4.5, tr("CONSOLIDADO DE SALDOS DE CONTROL:"), "1", 1, "L", true, 0, "")

	lineasResumen := []struct {
		Titulo string
		Monto  float64
	}{
		{"Saldo CE - CA (Total no comprometido anualmente):", data.Resumen.SaldoCE_CA},
		{"Saldo CE - C (Suma 'Saldo CE - CA' + 'Saldo CA - C'):", data.Resumen.SaldoCE_C},
		{"Saldo CE - D (Suma 'Saldo CE - CA' + 'Saldo CA - C' + 'Saldo C - D'):", data.Resumen.SaldoCE_D},
		{"Saldo CE - G (Suma 'Saldo CE - CA' + 'Saldo CA - C' + 'Saldo C - D' + 'Saldo D - G'):", data.Resumen.SaldoCE_G},
	}

	for _, lr := range lineasResumen {
		pdf.SetFont("Arial", "", 6.5)
		pdf.SetFillColor(255, 255, 255)
		pdf.CellFormat(140, 4.2, tr(lr.Titulo), "1", 0, "L", false, 0, "")
		pdf.SetFont("Arial", "B", 6.5)
		pdf.CellFormat(50, 4.2, tr("S/. "+formatoMontoPDF(lr.Monto)), "1", 1, "R", false, 0, "")
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error al generar PDF en cascada: %w", err)
	}

	return buf.Bytes(), nil
}
