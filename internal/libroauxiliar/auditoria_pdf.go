package libroauxiliar

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// GenerarAuditoriaTechosPDF genera un documento PDF A4 Horizontal con el informe de auditoría
// de Techos Financieros CUT vs. Libro Auxiliar SIAF (Formato B).
func GenerarAuditoriaTechosPDF(data *ReporteAuditoriaTechosData) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(false, 12)
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	pdf.SetHeaderFunc(func() {
		pdf.SetY(6)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(150, 5, tr("App: Ejec-Report | Auditoría Libro Auxiliar SIAF - Techos Financieros CUT"), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pageStr := fmt.Sprintf("Página %d de {nb}", pdf.PageNo())
		pdf.CellFormat(127, 5, tr(pageStr), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.25)
		pdf.Line(10, 12, 287, 12)
	})

	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.25)
		pdf.Line(10, 198, 287, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(140, 5, tr(fechaEmision), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 8)
		pdf.CellFormat(137, 5, tr("SURB - Auditoría Libro Auxiliar SIAF"), "", 0, "R", false, 0, "")
	})

	// Anchos de columnas (Total = 277 mm útiles)
	colWidths := []float64{
		8,  // 0: N°
		26, // 1: Estado Auditoría (multilínea)
		11, // 2: RB/TR
		20, // 3: Cuenta SIAF
		16, // 4: Fecha CUT
		19, // 5: Concepto CUT
		22, // 6: Monto CUT
		16, // 7: Fecha SIAF
		16, // 8: Exp. SIAF
		20, // 9: Clasificador SIAF
		22, // 10: Monto SIAF
		20, // 11: Diferencia
		61, // 12: Observación / Diagnóstico (multilínea)
	}

	headers := []string{
		"N°",
		"Estado Auditoría",
		"RB/TR",
		"Cuenta SIAF",
		"Fecha CUT",
		"Concepto CUT",
		"Monto CUT (S/.)",
		"Fecha SIAF",
		"Exp. SIAF",
		"Clasif. SIAF",
		"Monto SIAF (S/.)",
		"Diferencia",
		"Observación / Diagnóstico",
	}

	dibujarCabecera := func() {
		pdf.SetFont("Arial", "B", 6.8)
		pdf.SetFillColor(255, 255, 255)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.35)

		for i, h := range headers {
			align := "C"
			if i == 12 {
				align = "L"
			} else if i == 6 || i == 10 || i == 11 {
				align = "R"
			}
			pdf.CellFormat(colWidths[i], 6, tr(h), "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetLineWidth(0.2)
	}

	pdf.AddPage()

	pdf.SetY(14)
	pdf.SetFont("Arial", "B", 11)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(277, 5.5, tr("INFORME DE VERIFICACIÓN Y AUDITORÍA: TECHOS FINANCIEROS CUT vs. LIBRO AUXILIAR SIAF"), "", 1, "C", false, 0, "")

	anoDesc := data.AnoEje
	if anoDesc == "" || anoDesc == "todos" {
		anoDesc = "Todos"
	}
	mesDesc := data.NombreMes
	if mesDesc == "" {
		mesDesc = NombreMesEspanol(data.Mes)
	}

	pdf.SetFont("Arial", "", 7.5)
	sub := fmt.Sprintf("Año Fiscal: %s | Periodo: %s", anoDesc, mesDesc)
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	pdf.CellFormat(277, 4.5, tr(sub), "", 1, "C", false, 0, "")

	// Resumen KPI
	pdf.SetFont("Arial", "B", 7.5)
	resumenKPI := fmt.Sprintf(
		"Total CUT: S/. %s (%d reg.)  |  Total Libro Auxiliar SIAF: S/. %s (%d reg.)  |  Diferencia Neta: S/. %s  |  Coincidentes: %d  |  Desajustes: %d  |  Faltantes SIAF: %d  |  Faltantes CUT: %d",
		formatoMonedaPDF(data.TotalMontoCUT), data.TotalRegistrosCUT,
		formatoMonedaPDF(data.TotalMontoSIAF), data.TotalRegistrosSIAF,
		formatoMonedaPDF(data.DiferenciaNeta),
		data.CountCoincidentes, data.CountDesajustes, data.CountFaltantesSIAF, data.CountFaltantesCUT,
	)
	pdf.CellFormat(277, 5.5, tr(resumenKPI), "1", 1, "C", false, 0, "")
	pdf.Ln(1.5)

	dibujarCabecera()

	trunc := func(s string, maxLen int) string {
		s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
		runes := []rune(s)
		if len(runes) > maxLen {
			return string(runes[:maxLen-3]) + "..."
		}
		return s
	}

	// partirMultilinea divide el texto por saltos de línea '\n' y ajusta cada párrafo al ancho disponible
	partirMultilinea := func(texto string, anchoMax float64) []string {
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
			return []string{""}
		}
		return resultado
	}

	pageLimitY := 194.0
	asegurarEspacio := func(alturaNecesaria float64) {
		if pdf.GetY()+alturaNecesaria > pageLimitY {
			pdf.AddPage()
			pdf.SetY(14)
			dibujarCabecera()
		}
	}

	lineH := 3.4

	for _, it := range data.Items {
		fontStyle := ""
		if it.EsDiscrepancia {
			fontStyle = "B"
		}
		// Configurar fuente antes de SplitLines para medir el ajuste exacto con negrita/regular
		pdf.SetFont("Arial", fontStyle, 6.5)

		lineasEstado := partirMultilinea(it.EtiquetaEstado, colWidths[1]-2.4)
		lineasObs := partirMultilinea(strings.TrimSpace(it.Observacion), colWidths[12]-2.4)

		maxLineas := len(lineasEstado)
		if len(lineasObs) > maxLineas {
			maxLineas = len(lineasObs)
		}
		rowH := float64(maxLineas)*lineH + 1.4
		if rowH < 5.0 {
			rowH = 5.0
		}

		asegurarEspacio(rowH)

		// Reaplicar fuente y colores tras un posible salto de página en asegurarEspacio
		pdf.SetFont("Arial", fontStyle, 6.5)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)

		fechaCUT := it.FechaCUT
		if !it.TieneCUT {
			fechaCUT = "-"
		}
		conceptoCUT := it.ConceptoCUT
		if !it.TieneCUT {
			conceptoCUT = "-"
		}
		fechaSIAF := it.FechaSIAF
		if !it.TieneSIAF {
			fechaSIAF = "-"
		}
		expSIAF := it.ExpedienteSIAF
		if !it.TieneSIAF || expSIAF == "" {
			expSIAF = "-"
		}
		clasifSIAF := it.ClasificadorSIAF
		if !it.TieneSIAF || clasifSIAF == "" {
			clasifSIAF = "-"
		}
		if it.TieneSIAF && it.EstRegistroSIAF != "" && it.EstRegistroSIAF != "A" {
			clasifSIAF += " (" + it.EstRegistroSIAF + ")"
		}
		ctaSIAF := it.CuentaSIAF
		if ctaSIAF == "" {
			ctaSIAF = "-"
		}

		startX := pdf.GetX()
		startY := pdf.GetY()

		// Columna 0: N°
		pdf.CellFormat(colWidths[0], rowH, tr(fmt.Sprintf("%d", it.NumeroOrden)), "1", 0, "C", false, 0, "")

		// Columna 1: Estado Auditoría (Multilínea centrada vertical y horizontalmente)
		estX := pdf.GetX()
		pdf.Rect(estX, startY, colWidths[1], rowH, "D")
		offsetYEst := startY + (rowH-float64(len(lineasEstado))*lineH)/2.0
		for lIdx, lineaTR := range lineasEstado {
			pdf.SetXY(estX, offsetYEst+float64(lIdx)*lineH)
			pdf.CellFormat(colWidths[1], lineH, lineaTR, "", 0, "C", false, 0, "")
		}

		// Columnas 2..11 (una sola línea centradas verticalmente dentro de rowH)
		pdf.SetXY(estX+colWidths[1], startY)
		valsMedias := []struct {
			colIdx int
			val    string
			align  string
		}{
			{2, trunc(it.RubroTR, 8), "C"},
			{3, trunc(ctaSIAF, 14), "C"},
			{4, trunc(fechaCUT, 10), "C"},
			{5, trunc(conceptoCUT, 13), "C"},
			{6, formatoMonedaPDF(it.MontoCUT), "R"},
			{7, trunc(fechaSIAF, 10), "C"},
			{8, trunc(expSIAF, 11), "C"},
			{9, trunc(clasifSIAF, 15), "C"},
			{10, formatoMonedaPDF(it.MontoSIAF), "R"},
			{11, formatoMonedaPDF(it.Diferencia), "R"},
		}
		for _, vm := range valsMedias {
			pdf.CellFormat(colWidths[vm.colIdx], rowH, tr(vm.val), "1", 0, vm.align, false, 0, "")
		}

		// Columna 12: Observación / Diagnóstico (Multilínea alineada a la izquierda y centrada verticalmente)
		obsX := pdf.GetX()
		pdf.Rect(obsX, startY, colWidths[12], rowH, "D")
		offsetYObs := startY + (rowH-float64(len(lineasObs))*lineH)/2.0
		for lIdx, lineaTR := range lineasObs {
			pdf.SetXY(obsX, offsetYObs+float64(lIdx)*lineH)
			pdf.CellFormat(colWidths[12], lineH, lineaTR, "", 0, "L", false, 0, "")
		}

		pdf.SetXY(startX, startY+rowH)
	}

	// Fila de Totales
	asegurarEspacio(6.5)

	pdf.SetFont("Arial", "B", 7)
	pdf.SetLineWidth(0.35)
	anchoPreCUT := colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3] + colWidths[4] + colWidths[5]
	pdf.CellFormat(anchoPreCUT, 6, tr("TOTAL CUT (S/.)"), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colWidths[6], 6, tr(formatoMonedaPDF(data.TotalMontoCUT)), "1", 0, "R", false, 0, "")

	anchoPreSIAF := colWidths[7] + colWidths[8] + colWidths[9]
	pdf.CellFormat(anchoPreSIAF, 6, tr("TOTAL SIAF (S/.)"), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colWidths[10], 6, tr(formatoMonedaPDF(data.TotalMontoSIAF)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colWidths[11], 6, tr(formatoMonedaPDF(data.DiferenciaNeta)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colWidths[12], 6, tr(""), "1", 1, "L", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando PDF de Auditoría Techos CUT: %w", err)
	}
	return buf.Bytes(), nil
}
