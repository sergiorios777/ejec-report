package certificados

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// formatoMontoPDF formatea números decimales con separador de miles y dos decimales
func formatoMontoPDF(val float64) string {
	if val == 0 {
		return "0.00"
	}
	signo := ""
	if val < 0 {
		signo = "-"
		val = -val
	}
	intPart := int64(val)
	decPart := int64((val-float64(intPart))*100 + 0.5)
	if decPart >= 100 {
		intPart++
		decPart -= 100
	}

	strInt := fmt.Sprintf("%d", intPart)
	var resultado []byte
	n := len(strInt)
	for i, c := range strInt {
		if i > 0 && (n-i)%3 == 0 {
			resultado = append(resultado, ',')
		}
		resultado = append(resultado, byte(c))
	}
	return fmt.Sprintf("%s%s.%02d", signo, string(resultado), decPart)
}

// GenerarReportePDF construye el documento PDF A4 horizontal con los certificados filtrados y totales
func GenerarReportePDF(anoEje string, filtroDesc string, items []*CertificadoResumen, totales TotalesCertificados) ([]byte, error) {
	// A4 Landscape: 297 mm x 210 mm
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(12, 10, 12)
	pdf.SetAutoPageBreak(false, 10) // Manejamos saltos de página manualmente para controlar thead
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	// Configuración de Encabezado repetitivo
	pdf.SetHeaderFunc(func() {
		pdf.SetY(6)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(30, 41, 59)
		pdf.CellFormat(100, 5, tr("App: Ejec-Report"), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.SetTextColor(100, 116, 139)
		pageStr := fmt.Sprintf("Página %d de {nb}", pdf.PageNo())
		pdf.CellFormat(173, 5, tr(pageStr), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(12, 12, 285, 12)
	})

	// Configuración de Pie de Página repetitivo
	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(12, 198, 285, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(148, 163, 184)
		pdf.CellFormat(120, 5, tr(fechaEmision), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 8)
		pdf.SetTextColor(71, 85, 105)
		pdf.CellFormat(153, 5, tr("SURB"), "", 0, "R", false, 0, "")
	})

	// Anchos de columnas calibrados para exactamente 273 mm útiles:
	// Col 0 (-30%: 15 -> 10.5), Col 1 (-25%: 10 -> 7.5), Col 2 (-25%: 11 -> 8.25);
	// espacio liberado (+9.75 mm) transferido a Col 3 (35 -> 44.75).
	colWidths := []float64{
		10.5,  // 0: Certificado
		7.5,   // 1: Rubro
		8.25,  // 2: Genérica
		44.75, // 3: Glosa de Certificación
		21,    // 4: CE (Certificado)
		21,    // 5: CA (Comp. Anual)
		21,    // 6: C (Compromiso)
		21,    // 7: D (Devengado)
		21,    // 8: G (Girado)
		19,    // 9: Saldo CE-CA
		19,    // 10: Saldo CA-C
		19,    // 11: Saldo C-D
		19,    // 12: Saldo D-G
		21,    // 13: Total Saldo
	}

	headers := []string{
		"Cert.",
		"RB",
		"Gen.",
		"Glosa de Certificación",
		"CE (Certif.)",
		"CA (Anual)",
		"C (Comprom.)",
		"D (Deveng.)",
		"G (Girado)",
		"Saldo CE-CA",
		"Saldo CA-C",
		"Saldo C-D",
		"Saldo D-G",
		"Total Saldo",
	}

	// Función para dibujar la cabecera de la tabla
	dibujarCabeceraTabla := func() {
		pdf.SetFont("Arial", "B", 6.5)
		pdf.SetFillColor(241, 245, 249)
		pdf.SetTextColor(30, 41, 59)
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)

		for i, h := range headers {
			align := "C"
			if i == 3 {
				align = "L"
			} else if i >= 4 {
				align = "R"
			}
			pdf.CellFormat(colWidths[i], 5.5, tr(h), "1", 0, align, true, 0, "")
		}
		pdf.Ln(-1)
	}

	// Iniciar primera página
	pdf.AddPage()

	// Título principal
	pdf.SetY(15)
	pdf.SetFont("Arial", "B", 13)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(273, 6, tr("EJECUCIÓN DE CERTIFICADOS"), "", 1, "C", false, 0, "")

	// Subtítulo con filtros dinámicos
	pdf.SetFont("Arial", "", 8)
	pdf.SetTextColor(71, 85, 105)
	if filtroDesc == "" {
		filtroDesc = "Ejercicio Fiscal: " + anoEje + " | Filtro: Todos los Certificados"
	}
	pdf.CellFormat(273, 4.5, tr(filtroDesc), "", 1, "C", false, 0, "")
	pdf.Ln(2)

	// Dibujar cabecera inicial de la tabla
	dibujarCabeceraTabla()

	// dividirTextoMultilineaPDF divide la glosa en líneas que encajan dentro del ancho útil de la celda
	dividirTextoMultilineaPDF := func(texto string, anchoMax float64) []string {
		texto = strings.ReplaceAll(texto, "\r\n", "\n")
		texto = strings.ReplaceAll(texto, "\r", "\n")
		parrafos := strings.Split(texto, "\n")
		var resultado []string
		for _, p := range parrafos {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			trozos := pdf.SplitLines([]byte(tr(p)), anchoMax)
			if len(trozos) == 0 {
				resultado = append(resultado, tr(p))
			} else {
				for _, t := range trozos {
					resultado = append(resultado, string(t))
				}
			}
		}
		if len(resultado) == 0 {
			return []string{"-"}
		}
		return resultado
	}

	// Filas de datos
	pdf.SetFont("Arial", "", 6.5)
	minRowHeight := 4.5
	lineH := 3.2
	anchoUtilGlosa := colWidths[3] - 2*pdf.GetCellMargin() - 0.4

	for idx, it := range items {
		// Asegurar fuente activa antes de medir las líneas con SplitLines
		pdf.SetFont("Arial", "", 6.5)
		lineasGlosa := dividirTextoMultilineaPDF(it.Glosa, anchoUtilGlosa)

		rowH := float64(len(lineasGlosa))*lineH + 1.3
		if rowH < minRowHeight {
			rowH = minRowHeight
		}

		// Verificar si se alcanza el límite inferior de la página
		if pdf.GetY()+rowH > 192 && pdf.GetY() > 22 {
			pdf.AddPage()
			pdf.SetY(16)
			dibujarCabeceraTabla()
			pdf.SetFont("Arial", "", 6.5)
		}

		// Alternar color de fondo cebra
		if idx%2 == 0 {
			pdf.SetFillColor(255, 255, 255)
		} else {
			pdf.SetFillColor(248, 250, 252)
		}
		pdf.SetTextColor(15, 23, 42)
		pdf.SetDrawColor(226, 232, 240)
		pdf.SetLineWidth(0.2)

		startX := pdf.GetX()
		startY := pdf.GetY()

		pdf.CellFormat(colWidths[0], rowH, fmt.Sprintf("%d", it.Certificado), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[1], rowH, it.Rubro, "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[2], rowH, it.Generica, "1", 0, "C", true, 0, "")

		// Columna 3: Glosa de la certificación en multilínea (fondo cebra + borde + centrado vertical)
		glosaX := pdf.GetX()
		pdf.Rect(glosaX, startY, colWidths[3], rowH, "FD")
		offsetYGlosa := startY + (rowH-float64(len(lineasGlosa))*lineH)/2.0
		for lIdx, lineaTR := range lineasGlosa {
			pdf.SetXY(glosaX, offsetYGlosa+float64(lIdx)*lineH)
			pdf.CellFormat(colWidths[3], lineH, lineaTR, "", 0, "L", false, 0, "")
		}

		pdf.SetXY(glosaX+colWidths[3], startY)
		pdf.CellFormat(colWidths[4], rowH, formatoMontoPDF(it.MontoCertificado), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[5], rowH, formatoMontoPDF(it.CompromisoAnual), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[6], rowH, formatoMontoPDF(it.Compromiso), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[7], rowH, formatoMontoPDF(it.Devengado), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[8], rowH, formatoMontoPDF(it.Girado), "1", 0, "R", true, 0, "")

		// Resaltar saldos con color si son mayores a 0
		if it.SaldoCE_CA > 0 {
			pdf.SetTextColor(180, 83, 9)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[9], rowH, formatoMontoPDF(it.SaldoCE_CA), "1", 0, "R", true, 0, "")

		if it.SaldoCA_C > 0 {
			pdf.SetTextColor(180, 83, 9)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[10], rowH, formatoMontoPDF(it.SaldoCA_C), "1", 0, "R", true, 0, "")

		if it.SaldoC_D > 0 {
			pdf.SetTextColor(220, 38, 38)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[11], rowH, formatoMontoPDF(it.SaldoC_D), "1", 0, "R", true, 0, "")

		if it.SaldoD_G > 0 {
			pdf.SetTextColor(234, 88, 12)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[12], rowH, formatoMontoPDF(it.SaldoD_G), "1", 0, "R", true, 0, "")

		pdf.SetTextColor(15, 23, 42)
		pdf.CellFormat(colWidths[13], rowH, formatoMontoPDF(it.TotalSaldo), "1", 0, "R", true, 0, "")
		pdf.SetXY(startX, startY+rowH)
	}

	// Fila final de Totales
	if pdf.GetY()+5.5 > 192 {
		pdf.AddPage()
		pdf.SetY(16)
		dibujarCabeceraTabla()
	}

	pdf.SetFont("Arial", "B", 6.5)
	pdf.SetFillColor(226, 232, 240) // Gris más oscuro para totales
	pdf.SetTextColor(15, 23, 42)
	pdf.SetDrawColor(148, 163, 184)
	pdf.SetLineWidth(0.25)

	anchoDescTotales := colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3]
	pdf.CellFormat(anchoDescTotales, 5.5, tr("TOTALES S/."), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[4], 5.5, formatoMontoPDF(totales.MontoCertificado), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[5], 5.5, formatoMontoPDF(totales.CompromisoAnual), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[6], 5.5, formatoMontoPDF(totales.Compromiso), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[7], 5.5, formatoMontoPDF(totales.Devengado), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[8], 5.5, formatoMontoPDF(totales.Girado), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[9], 5.5, formatoMontoPDF(totales.SaldoCE_CA), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[10], 5.5, formatoMontoPDF(totales.SaldoCA_C), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[11], 5.5, formatoMontoPDF(totales.SaldoC_D), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[12], 5.5, formatoMontoPDF(totales.SaldoD_G), "1", 0, "R", true, 0, "")
	pdf.CellFormat(colWidths[13], 5.5, formatoMontoPDF(totales.TotalSaldo), "1", 0, "R", true, 0, "")
	pdf.Ln(-1)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error al generar buffer del PDF: %w", err)
	}

	return buf.Bytes(), nil
}
