package ejecucionmensual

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

func ajustarTextoCeldaPDF(pdf *fpdf.Fpdf, tr func(string) string, texto string, anchoCelda float64) string {
	texto = strings.Join(strings.Fields(texto), " ")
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
	lo, hi, best := 0, len(runes), 0
	for lo <= hi {
		mid := lo + (hi-lo)/2
		cand := strings.TrimRight(string(runes[:mid]), " ") + sufijo
		if pdf.GetStringWidth(tr(cand)) <= anchoUtil {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return strings.TrimRight(string(runes[:best]), " ") + sufijo
}

func cellMontoAjustadoPDF(pdf *fpdf.Fpdf, w, h float64, texto string, bold bool, fill bool) {
	style := ""
	if bold {
		style = "B"
	}
	baseSize := 5.7
	pdf.SetFont("Arial", style, baseSize)
	anchoUtil := w - 2*pdf.GetCellMargin()
	for baseSize > 4.3 && pdf.GetStringWidth(texto) > anchoUtil {
		baseSize -= 0.3
		pdf.SetFont("Arial", style, baseSize)
	}
	pdf.CellFormat(w, h, texto, "1", 0, "R", fill, 0, "")
}

// GenerarEjecucionMensualPDF construye el documento PDF A4 Horizontal (297 x 210 mm) con sub-cuadros por Producto/Proyecto
func GenerarEjecucionMensualPDF(data *ReporteEjecucionMensualData) ([]byte, error) {
	if data == nil {
		return nil, fmt.Errorf("datos del reporte son nulos")
	}

	// A4 Landscape: 297 mm x 210 mm. Márgenes laterales de 6 mm => 285 mm útiles.
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(6, 10, 6)
	pdf.SetCellMargin(0.8)
	pdf.SetAutoPageBreak(false, 10)
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	nombreFase := data.NombreFase
	if nombreFase == "" {
		nombreFase = NombreFaseLegible(data.Fase)
	}
	tituloTotalCol := "Total " + nombreFase

	// Encabezado repetitivo
	pdf.SetHeaderFunc(func() {
		pdf.SetY(5.5)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(30, 41, 59)
		pdf.CellFormat(160, 4.5, tr(fmt.Sprintf("App: Ejec-Report | Ejecución Mensual (%s) por Tipo de Recurso", nombreFase)), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(125, 4.5, tr(fmt.Sprintf("Página %d de {nb}", pdf.PageNo())), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(6, 11, 291, 11)
	})

	// Pie de página repetitivo
	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)
		pdf.Line(6, 198, 291, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(148, 163, 184)
		pdf.CellFormat(160, 4.5, tr(fechaEmision), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 7.5)
		pdf.SetTextColor(71, 85, 105)
		pdf.CellFormat(125, 4.5, tr("SURB - Reportes Presupuestales SIAF"), "", 0, "R", false, 0, "")
	})

	// 19 columnas sumando exactamente 285.0 mm:
	// IDs: 6.5 + 6.5 + 9.5 + 17.5 = 40.0 mm
	// Montos: 18.0 (CE) + 18.0 (CA) + 12 * 15.8 (Meses = 189.6) + 19.4 (Total) = 245.0 mm
	colWidths := []float64{
		6.5,  // 0: RB
		6.5,  // 1: TR
		9.5,  // 2: Sec. Func.
		17.5, // 3: Clasificador
		18.0, // 4: Certificado
		18.0, // 5: Compromiso Anual
		15.8, // 6: Ene
		15.8, // 7: Feb
		15.8, // 8: Mar
		15.8, // 9: Abr
		15.8, // 10: May
		15.8, // 11: Jun
		15.8, // 12: Jul
		15.8, // 13: Ago
		15.8, // 14: Set
		15.8, // 15: Oct
		15.8, // 16: Nov
		15.8, // 17: Dic
		19.4, // 18: Total Fase
	}
	const anchoTotal = 285.0
	const anchoLabelTotales = 40.0 // Suma de columnas 0..3

	headers := []string{
		"RB", "TR", "Sec.F", "Clasificador",
		"Certificado", "Comp. Anual",
		"Ene", "Feb", "Mar", "Abr", "May", "Jun",
		"Jul", "Ago", "Set", "Oct", "Nov", "Dic",
		tituloTotalCol,
	}

	dibujarBannerGrupo := func(titulo string) {
		pdf.SetFont("Arial", "B", 7.2)
		pdf.SetFillColor(224, 242, 254) // #E0F2FE
		pdf.SetTextColor(15, 23, 42)    // #0F172A
		pdf.SetDrawColor(186, 230, 253)
		textoAjustado := ajustarTextoCeldaPDF(pdf, tr, titulo, anchoTotal)
		pdf.CellFormat(anchoTotal, 5.8, tr(textoAjustado), "1", 1, "L", true, 0, "")
	}

	dibujarCabeceraTabla := func() {
		pdf.SetFont("Arial", "B", 6.0)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetLineWidth(0.2)

		for i, h := range headers {
			if i < 4 {
				pdf.SetFillColor(30, 41, 59)
			} else {
				pdf.SetFillColor(15, 23, 42)
			}
			pdf.CellFormat(colWidths[i], 5.5, tr(h), "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)
	}

	pdf.AddPage()

	// Título principal del documento
	pdf.SetY(13)
	pdf.SetFont("Arial", "B", 11.5)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(anchoTotal, 5.5, tr(fmt.Sprintf("REPORTE DE EJECUCIÓN MENSUAL (%s) POR TIPO DE RECURSO", toUpperASCII(nombreFase))), "", 1, "C", false, 0, "")

	anoDesc := data.AnoEje
	if anoDesc == "" {
		anoDesc = "Todos"
	}
	sub := "Ejercicio Fiscal: " + anoDesc
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	pdf.SetFont("Arial", "", 7.2)
	pdf.SetTextColor(71, 85, 105)
	pdf.CellFormat(anchoTotal, 4.5, tr(ajustarTextoCeldaPDF(pdf, tr, sub, anchoTotal)), "", 1, "C", false, 0, "")
	pdf.Ln(2)

	if len(data.Grupos) == 0 {
		pdf.Ln(8)
		pdf.SetFont("Arial", "I", 9)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(anchoTotal, 8, tr("No se encontraron registros para los criterios de filtrado seleccionados."), "", 1, "C", false, 0, "")

		var out bytes.Buffer
		if err := pdf.Output(&out); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	}

	const limiteY = 194.0

	dibujarFilaTotalesPDF := func(label string, tot TotalesEjecucionMensual, esTotalGeneral bool) {
		rowH := 5.4
		if esTotalGeneral {
			rowH = 6.0
			pdf.SetFillColor(2, 132, 199) // #0284C7
			pdf.SetTextColor(255, 255, 255)
		} else {
			pdf.SetFillColor(226, 232, 240) // #E2E8F0
			pdf.SetTextColor(15, 23, 42)
		}
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetFont("Arial", "B", 6.2)
		pdf.CellFormat(anchoLabelTotales, rowH, tr(label), "1", 0, "L", true, 0, "")

		cellMontoAjustadoPDF(pdf, colWidths[4], rowH, fmtMonedaPDF(tot.Certificado), true, true)
		cellMontoAjustadoPDF(pdf, colWidths[5], rowH, fmtMonedaPDF(tot.CompromisoAnual), true, true)
		for m := 0; m < 12; m++ {
			cellMontoAjustadoPDF(pdf, colWidths[6+m], rowH, fmtMonedaPDF(tot.Meses[m]), true, true)
		}
		cellMontoAjustadoPDF(pdf, colWidths[18], rowH, fmtMonedaPDF(tot.TotalFase), true, true)
		pdf.Ln(-1)
	}

	for gIdx, grupo := range data.Grupos {
		if gIdx > 0 {
			pdf.Ln(3)
		}
		// Garantizar espacio para banner + cabecera + al menos 1 fila de datos
		if pdf.GetY()+17.5 > limiteY {
			pdf.AddPage()
			pdf.SetY(13.5)
		}

		dibujarBannerGrupo(grupo.Titulo)
		dibujarCabeceraTabla()

		for _, fila := range grupo.Filas {
			if pdf.GetY()+5.0 > limiteY {
				pdf.AddPage()
				pdf.SetY(13.5)
				dibujarBannerGrupo(grupo.Titulo + " (continuación)")
				dibujarCabeceraTabla()
			}

			rowH := 4.8
			pdf.SetDrawColor(203, 213, 225)
			pdf.SetTextColor(30, 41, 59)
			pdf.SetFont("Arial", "", 5.8)

			pdf.CellFormat(colWidths[0], rowH, tr(fila.Rubro), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colWidths[1], rowH, tr(fila.TipoRecurso), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colWidths[2], rowH, tr(fila.SecFunc), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colWidths[3], rowH, tr(ajustarTextoCeldaPDF(pdf, tr, fila.Clasificador, colWidths[3])), "1", 0, "L", false, 0, "")

			if fila.MostrarCECA {
				cellMontoAjustadoPDF(pdf, colWidths[4], rowH, fmtMonedaPDF(fila.Certificado), false, false)
				cellMontoAjustadoPDF(pdf, colWidths[5], rowH, fmtMonedaPDF(fila.CompromisoAnual), false, false)
			} else {
				pdf.CellFormat(colWidths[4], rowH, "", "1", 0, "R", false, 0, "")
				pdf.CellFormat(colWidths[5], rowH, "", "1", 0, "R", false, 0, "")
			}

			for m := 0; m < 12; m++ {
				if math.Abs(fila.Meses[m]) > 0.004 {
					cellMontoAjustadoPDF(pdf, colWidths[6+m], rowH, fmtMonedaPDF(fila.Meses[m]), false, false)
				} else {
					pdf.CellFormat(colWidths[6+m], rowH, "", "1", 0, "R", false, 0, "")
				}
			}

			pdf.SetFillColor(248, 250, 252)
			pdf.SetTextColor(15, 23, 42)
			cellMontoAjustadoPDF(pdf, colWidths[18], rowH, fmtMonedaPDF(fila.TotalFase), true, true)
			pdf.Ln(-1)
		}

		if pdf.GetY()+5.6 > limiteY {
			pdf.AddPage()
			pdf.SetY(13.5)
			dibujarBannerGrupo(grupo.Titulo + " (totales)")
			dibujarCabeceraTabla()
		}
		dibujarFilaTotalesPDF("TOTALES", grupo.Totales, false)
	}

	if len(data.Grupos) > 1 {
		pdf.Ln(2.5)
		if pdf.GetY()+6.5 > limiteY {
			pdf.AddPage()
			pdf.SetY(13.5)
			dibujarCabeceraTabla()
		}
		dibujarFilaTotalesPDF("TOTAL GENERAL", data.TotalesGenerales, true)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando salida PDF: %w", err)
	}
	return buf.Bytes(), nil
}
