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
		pdf.CellFormat(153, 5, tr("Hecho para CPC Liz Gómez Peña"), "", 0, "R", false, 0, "")
	})

	// Anchos de columnas calibrados para exactamente 273 mm útiles
	colWidths := []float64{
		15, // 0: Certificado
		10, // 1: Rubro
		11, // 2: Genérica
		35, // 3: Nombre Rubro
		21, // 4: CE (Certificado)
		21, // 5: CA (Comp. Anual)
		21, // 6: C (Compromiso)
		21, // 7: D (Devengado)
		21, // 8: G (Girado)
		19, // 9: Saldo CE-CA
		19, // 10: Saldo CA-C
		19, // 11: Saldo C-D
		19, // 12: Saldo D-G
		21, // 13: Total Saldo
	}

	headers := []string{
		"Cert.",
		"RB",
		"Gen.",
		"Nombre del Rubro",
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

	// Filas de datos
	pdf.SetFont("Arial", "", 6.5)
	rowHeight := 4.5

	for idx, it := range items {
		// Verificar si se alcanza el límite inferior de la página
		if pdf.GetY()+rowHeight > 192 {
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

		// Truncar nombre de rubro si es muy extenso
		nombreRubro := it.NombreRubro
		if len(nombreRubro) > 26 {
			nombreRubro = strings.TrimSpace(nombreRubro[:24]) + "..."
		}

		pdf.CellFormat(colWidths[0], rowHeight, fmt.Sprintf("%d", it.Certificado), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[1], rowHeight, it.Rubro, "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[2], rowHeight, it.Generica, "1", 0, "C", true, 0, "")
		pdf.CellFormat(colWidths[3], rowHeight, tr(nombreRubro), "1", 0, "L", true, 0, "")
		pdf.CellFormat(colWidths[4], rowHeight, formatoMontoPDF(it.MontoCertificado), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[5], rowHeight, formatoMontoPDF(it.CompromisoAnual), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[6], rowHeight, formatoMontoPDF(it.Compromiso), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[7], rowHeight, formatoMontoPDF(it.Devengado), "1", 0, "R", true, 0, "")
		pdf.CellFormat(colWidths[8], rowHeight, formatoMontoPDF(it.Girado), "1", 0, "R", true, 0, "")

		// Resaltar saldos con color si son mayores a 0
		if it.SaldoCE_CA > 0 {
			pdf.SetTextColor(180, 83, 9)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[9], rowHeight, formatoMontoPDF(it.SaldoCE_CA), "1", 0, "R", true, 0, "")

		if it.SaldoCA_C > 0 {
			pdf.SetTextColor(180, 83, 9)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[10], rowHeight, formatoMontoPDF(it.SaldoCA_C), "1", 0, "R", true, 0, "")

		if it.SaldoC_D > 0 {
			pdf.SetTextColor(220, 38, 38)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[11], rowHeight, formatoMontoPDF(it.SaldoC_D), "1", 0, "R", true, 0, "")

		if it.SaldoD_G > 0 {
			pdf.SetTextColor(234, 88, 12)
		} else {
			pdf.SetTextColor(100, 116, 139)
		}
		pdf.CellFormat(colWidths[12], rowHeight, formatoMontoPDF(it.SaldoD_G), "1", 0, "R", true, 0, "")

		pdf.SetTextColor(15, 23, 42)
		pdf.CellFormat(colWidths[13], rowHeight, formatoMontoPDF(it.TotalSaldo), "1", 0, "R", true, 0, "")
		pdf.Ln(-1)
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
