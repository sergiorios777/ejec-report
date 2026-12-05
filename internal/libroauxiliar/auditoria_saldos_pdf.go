package libroauxiliar

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// GenerarAuditoriaSaldosCUTPDF genera el informe PDF A4 horizontal monocromático comparando
// Saldos Iniciales CUT (Oficial / Manual) frente al Saldo de Balance 1.9 del Formato B.
func GenerarAuditoriaSaldosCUTPDF(data *ReporteAuditoriaSaldosCUTData) ([]byte, error) {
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
		pdf.CellFormat(165, 5, tr("App: Ejec-Report | Auditoría Libro Auxiliar SIAF - Saldos Iniciales CUT"), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.CellFormat(112, 5, tr(fmt.Sprintf("Página %d de {nb}", pdf.PageNo())), "", 0, "R", false, 0, "")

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
		pdf.CellFormat(137, 5, tr("SURB - Conciliación de Saldos Iniciales CUT vs. Formato B 1.9"), "", 0, "R", false, 0, "")
	})

	// 11 columnas sumando 277 mm útiles
	colW := []float64{
		8,  // 0: N°
		14, // 1: RB/TR
		22, // 2: Cuenta SIAF
		24, // 3: Oficial CUT
		22, // 4: Manual
		24, // 5: Fmt. B 1.9
		24, // 6: Fuente Aplicada
		24, // 7: Saldo Aplicado
		22, // 8: Diferencia
		28, // 9: Estado
		65, // 10: Observación / Detalle
	}

	headers := []string{
		"N°",
		"RB/TR",
		"Cuenta SIAF",
		"Oficial CUT",
		"Manual",
		"Fmt. B (1.9)",
		"Fuente Activa",
		"Saldo Aplicado",
		"Diferencia",
		"Estado",
		"Observación / Detalle",
	}

	dibujarCabecera := func() {
		pdf.SetFont("Arial", "B", 6.6)
		pdf.SetFillColor(248, 250, 252)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.35)
		for i, h := range headers {
			align := "C"
			if i == 10 {
				align = "L"
			} else if i == 3 || i == 4 || i == 5 || i == 7 || i == 8 {
				align = "R"
			}
			pdf.CellFormat(colW[i], 6, tr(h), "1", 0, align, true, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetLineWidth(0.2)
	}

	pdf.AddPage()
	pdf.SetY(14)

	pdf.SetFont("Arial", "B", 11)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(277, 5.5, tr("AUDITORÍA DE SALDOS INICIALES CUT (OFICIAL / MANUAL) vs. SALDO DE BALANCE 1.9 (FORMATO B)"), "", 1, "C", false, 0, "")

	anoDesc := data.AnoEje
	if anoDesc == "" || anoDesc == "todos" {
		anoDesc = "Todos"
	}
	sub := fmt.Sprintf("Año Fiscal Analizado: %s | Prioridad: Oficial CUT (Dic Año Ant.) > Manual > Formato B 1.9", anoDesc)
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	pdf.SetFont("Arial", "", 7.5)
	pdf.CellFormat(277, 4.5, tr(sub), "", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "B", 7.0)
	kpiLine := fmt.Sprintf(
		"Evaluados: %d  |  Oficial CUT: %d  |  Manual: %d  |  Solo Formato B: %d  |  Coincidentes: %d  |  Discrepancias: %d  |  Dif. Neta: S/. %s",
		data.TotalRegistros, data.CountOficialCUT, data.CountManual, data.CountSoloFormatoB,
		data.CountCoincidentes, data.CountDiscrepancias, formatoMonedaPDF(data.DiferenciaNeta),
	)
	pdf.CellFormat(277, 5.5, tr(kpiLine), "1", 1, "C", false, 0, "")
	pdf.Ln(1.5)

	dibujarCabecera()

	asegurarEspacio := func(h float64) {
		if pdf.GetY()+h > 194 {
			pdf.AddPage()
			pdf.SetY(14)
			dibujarCabecera()
		}
	}

	envolver := func(texto string, ancho float64) []string {
		var out []string
		for _, p := range strings.Split(texto, "\n") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			trozos := pdf.SplitLines([]byte(tr(p)), ancho)
			if len(trozos) == 0 {
				out = append(out, tr(p))
			} else {
				for _, t := range trozos {
					out = append(out, string(t))
				}
			}
		}
		if len(out) == 0 {
			return []string{""}
		}
		return out
	}

	lineH := 3.4
	for _, it := range data.Items {
		style := ""
		if it.EsDiscrepancia {
			style = "B"
		}
		pdf.SetFont("Arial", style, 6.2)

		obsTxt := it.Observacion
		if it.NombreTipoRecurso != "" {
			obsTxt = it.NombreTipoRecurso + "\n" + obsTxt
		}
		if it.TieneSaldoOficial && it.FechaGeneracion != "" {
			obsTxt += fmt.Sprintf("\nCUT Dic %s (Gen: %s %s)", it.AnoProceso, it.FechaGeneracion, it.HoraGeneracion)
		}
		if it.ObservacionManual != "" {
			obsTxt += "\nObs. Manual: " + it.ObservacionManual
		}

		lineasObs := envolver(obsTxt, colW[10]-2)
		lineasEst := envolver(it.EtiquetaEstado, colW[9]-2)
		maxLineas := len(lineasObs)
		if len(lineasEst) > maxLineas {
			maxLineas = len(lineasEst)
		}
		rowH := float64(maxLineas)*lineH + 1.6
		if rowH < 5.5 {
			rowH = 5.5
		}

		asegurarEspacio(rowH)
		pdf.SetFont("Arial", style, 6.2)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(80, 80, 80)

		startX := pdf.GetX()
		startY := pdf.GetY()

		ofStr := "-"
		if it.TieneSaldoOficial {
			ofStr = formatoMonedaPDF(it.SaldoOficial)
		}
		manStr := "-"
		if it.TieneSaldoManual {
			manStr = formatoMonedaPDF(it.SaldoManual)
		}
		ctaStr := it.CuentaSIAF
		if ctaStr == "" {
			ctaStr = "-"
		}

		pdf.CellFormat(colW[0], rowH, tr(fmt.Sprintf("%d", it.NumeroOrden)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[1], rowH, tr(it.RubroTR), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[2], rowH, tr(ctaStr), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[3], rowH, tr(ofStr), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colW[4], rowH, tr(manStr), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colW[5], rowH, tr(formatoMonedaPDF(it.SaldoFormatoB)), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colW[6], rowH, tr(it.EtiquetaFuente), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[7], rowH, tr(formatoMonedaPDF(it.SaldoAplicado)), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colW[8], rowH, tr(formatoMonedaPDF(it.Diferencia)), "1", 0, "R", false, 0, "")

		// Col 9: Estado multilínea
		estX := pdf.GetX()
		pdf.Rect(estX, startY, colW[9], rowH, "D")
		offEstY := startY + (rowH-float64(len(lineasEst))*lineH)/2.0
		for i, l := range lineasEst {
			pdf.SetXY(estX+1, offEstY+float64(i)*lineH)
			pdf.CellFormat(colW[9]-2, lineH, l, "", 0, "C", false, 0, "")
		}

		// Col 10: Observación multilínea
		obsX := estX + colW[9]
		pdf.Rect(obsX, startY, colW[10], rowH, "D")
		offObsY := startY + (rowH-float64(len(lineasObs))*lineH)/2.0
		for i, l := range lineasObs {
			pdf.SetXY(obsX+1, offObsY+float64(i)*lineH)
			pdf.CellFormat(colW[10]-2, lineH, l, "", 0, "L", false, 0, "")
		}

		pdf.SetXY(startX, startY+rowH)
	}

	// Fila de totales
	asegurarEspacio(7)
	pdf.SetFont("Arial", "B", 6.8)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.3)
	wLbl := colW[0] + colW[1] + colW[2]
	pdf.CellFormat(wLbl, 6, tr("TOTALES (S/.)"), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[3], 6, tr(formatoMonedaPDF(data.TotalSaldoOficial)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[4], 6, tr(formatoMonedaPDF(data.TotalSaldoManual)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[5], 6, tr(formatoMonedaPDF(data.TotalSaldoFormatoB)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[6], 6, "", "1", 0, "C", false, 0, "")
	pdf.CellFormat(colW[7], 6, tr(formatoMonedaPDF(data.TotalSaldoAplicado)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[8], 6, tr(formatoMonedaPDF(data.DiferenciaNeta)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[9]+colW[10], 6, "", "1", 1, "L", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando PDF de Auditoría Saldos Iniciales CUT: %w", err)
	}
	return buf.Bytes(), nil
}
