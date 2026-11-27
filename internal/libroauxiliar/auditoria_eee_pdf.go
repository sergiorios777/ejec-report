package libroauxiliar

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// GenerarAuditoriaEEEPDF genera un informe PDF A4 Horizontal con escritura multilínea en
// "Estado Auditoría" y "Observación / Diagnóstico", cubriendo tanto la conciliación EEE BN vs. SIAF
// como el resumen de auditoría integral de traslados 'YG' (BN <-> CUT).
func GenerarAuditoriaEEEPDF(data *ReporteAuditoriaEEEData) ([]byte, error) {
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
		pdf.CellFormat(165, 5, tr("App: Ejec-Report | Auditoría Estados Bancarios Electrónicos BN & Puente YG (Rubros 08 y 09)"), "", 0, "L", false, 0, "")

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
		pdf.CellFormat(137, 5, tr("SURB - Auditoría Libro Auxiliar SIAF (Estados Bancarios BN)"), "", 0, "R", false, 0, "")
	})

	trunc := func(s string, maxLen int) string {
		s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
		runes := []rune(s)
		if len(runes) > maxLen {
			return string(runes[:maxLen-3]) + "..."
		}
		return s
	}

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

	// =========================================================================
	// SECCIÓN 1: CONCILIACIÓN EEE BN vs. LIBRO AUXILIAR SIAF
	// =========================================================================
	// Anchos (Total = 277 mm)
	colW := []float64{
		7,  // 0: N°
		25, // 1: Estado Auditoría (multilínea)
		12, // 2: Sentido
		8,  // 3: RB
		19, // 4: Cuenta SIAF
		15, // 5: Fecha EEE
		24, // 6: Transacción / Cod. EEE (multilínea)
		20, // 7: Monto EEE
		15, // 8: Fecha SIAF
		16, // 9: Exp. SIAF
		19, // 10: Op. / Doc.B
		20, // 11: Monto SIAF
		18, // 12: Diferencia
		59, // 13: Observación / Diagnóstico (multilínea)
	}
	headers1 := []string{
		"N°", "Estado Auditoría", "Sentido", "RB", "Cuenta SIAF",
		"Fecha EEE", "Transacción / Cód.", "Monto EEE (S/.)",
		"Fecha SIAF", "Exp. SIAF", "Op. / Doc.B", "Monto SIAF (S/.)",
		"Diferencia", "Observación / Diagnóstico",
	}

	dibujarCabecera1 := func() {
		pdf.SetFont("Arial", "B", 6.4)
		pdf.SetFillColor(255, 255, 255)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.35)
		for i, h := range headers1 {
			align := "C"
			if i == 6 || i == 13 {
				align = "L"
			} else if i == 7 || i == 11 || i == 12 {
				align = "R"
			}
			pdf.CellFormat(colW[i], 6, tr(h), "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetLineWidth(0.2)
	}

	pageLimitY := 194.0
	asegurarEspacio1 := func(h float64) {
		if pdf.GetY()+h > pageLimitY {
			pdf.AddPage()
			pdf.SetY(14)
			dibujarCabecera1()
		}
	}

	pdf.AddPage()
	pdf.SetY(14)
	pdf.SetFont("Arial", "B", 10.5)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(277, 5.5, tr("INFORME DE AUDITORÍA: ESTADOS BANCARIOS ELECTRÓNICOS (BN) vs. LIBRO AUXILIAR SIAF"), "", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "", 7.5)
	sub := fmt.Sprintf("Año Fiscal: %s | Periodo: %s", data.AnoEje, data.NombreMes)
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	pdf.CellFormat(277, 4.2, tr(sub), "", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "B", 7.1)
	kpi1 := fmt.Sprintf(
		"Abonos EEE: S/. %s vs Ingresos SIAF: S/. %s (Dif: S/. %s)  |  Cargos EEE: S/. %s vs Salidas SIAF: S/. %s (Dif: S/. %s)  |  Coinc: %d | Desaj: %d | Falt.SIAF: %d | Falt.EEE: %d",
		formatoMonedaPDF(data.TotalAbonosEEEGlobal), formatoMonedaPDF(data.TotalIngresosSIAFGlobal), formatoMonedaPDF(data.DifAbonosGlobal),
		formatoMonedaPDF(data.TotalCargosEEEGlobal), formatoMonedaPDF(data.TotalSalidasSIAFGlobal), formatoMonedaPDF(data.DifCargosGlobal),
		data.CountCoincidentes, data.CountDesajustes, data.CountFaltantesSIAF, data.CountFaltantesEEE,
	)
	pdf.CellFormat(277, 5.2, tr(kpi1), "1", 1, "C", false, 0, "")
	pdf.Ln(1.5)

	dibujarCabecera1()
	lineH := 3.2

	for _, it := range data.Items {
		fontStyle := ""
		if it.EsDiscrepancia {
			fontStyle = "B"
		}
		pdf.SetFont("Arial", fontStyle, 6.1)

		lineasEst := partirMultilinea(it.EtiquetaEstado, colW[1]-2.4)
		transTxt := "-"
		if it.TieneEEE {
			transTxt = it.TransaccionEEE
			if it.CodificacionEEE != "" {
				transTxt += "\n" + it.CodificacionEEE
			}
		}
		lineasTrans := partirMultilinea(transTxt, colW[6]-2.4)
		lineasObs := partirMultilinea(it.Observacion, colW[13]-2.4)

		maxL := len(lineasEst)
		if len(lineasTrans) > maxL {
			maxL = len(lineasTrans)
		}
		if len(lineasObs) > maxL {
			maxL = len(lineasObs)
		}
		rowH := float64(maxL)*lineH + 1.4
		if rowH < 5.0 {
			rowH = 5.0
		}

		asegurarEspacio1(rowH)
		pdf.SetFont("Arial", fontStyle, 6.1)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)

		startX, startY := pdf.GetX(), pdf.GetY()

		// 0: N°
		pdf.CellFormat(colW[0], rowH, tr(fmt.Sprintf("%d", it.NumeroOrden)), "1", 0, "C", false, 0, "")

		// 1: Estado (multilínea)
		x1 := pdf.GetX()
		pdf.Rect(x1, startY, colW[1], rowH, "D")
		offY1 := startY + (rowH-float64(len(lineasEst))*lineH)/2.0
		for lIdx, ln := range lineasEst {
			pdf.SetXY(x1, offY1+float64(lIdx)*lineH)
			pdf.CellFormat(colW[1], lineH, ln, "", 0, "C", false, 0, "")
		}

		// 2..5
		pdf.SetXY(x1+colW[1], startY)
		pdf.CellFormat(colW[2], rowH, tr(it.Sentido), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[3], rowH, tr(it.Rubro), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[4], rowH, tr(trunc(it.CuentaSIAF, 14)), "1", 0, "C", false, 0, "")
		fEEE := "-"
		if it.TieneEEE {
			fEEE = it.FechaEEE
		}
		pdf.CellFormat(colW[5], rowH, tr(fEEE), "1", 0, "C", false, 0, "")

		// 6: Transacción / Cod. EEE (multilínea)
		x6 := pdf.GetX()
		pdf.Rect(x6, startY, colW[6], rowH, "D")
		offY6 := startY + (rowH-float64(len(lineasTrans))*lineH)/2.0
		for lIdx, ln := range lineasTrans {
			pdf.SetXY(x6, offY6+float64(lIdx)*lineH)
			pdf.CellFormat(colW[6], lineH, ln, "", 0, "L", false, 0, "")
		}

		// 7..12
		pdf.SetXY(x6+colW[6], startY)
		pdf.CellFormat(colW[7], rowH, tr(formatoMonedaPDF(it.MontoEEE)), "1", 0, "R", false, 0, "")
		fSIAF, expSIAF, opDoc := "-", "-", "-"
		if it.TieneSIAF {
			fSIAF = it.FechaSIAF
			expSIAF = it.ExpedienteSIAF
			opDoc = strings.TrimSpace(it.TipoOpSIAF + " " + it.DocumentoBSIAF)
		}
		pdf.CellFormat(colW[8], rowH, tr(fSIAF), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[9], rowH, tr(trunc(expSIAF, 11)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[10], rowH, tr(trunc(opDoc, 15)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colW[11], rowH, tr(formatoMonedaPDF(it.MontoSIAF)), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colW[12], rowH, tr(formatoMonedaPDF(it.Diferencia)), "1", 0, "R", false, 0, "")

		// 13: Observación / Diagnóstico (multilínea)
		x13 := pdf.GetX()
		pdf.Rect(x13, startY, colW[13], rowH, "D")
		offY13 := startY + (rowH-float64(len(lineasObs))*lineH)/2.0
		for lIdx, ln := range lineasObs {
			pdf.SetXY(x13, offY13+float64(lIdx)*lineH)
			pdf.CellFormat(colW[13], lineH, ln, "", 0, "L", false, 0, "")
		}

		pdf.SetXY(startX, startY+rowH)
	}

	asegurarEspacio1(6.5)
	pdf.SetFont("Arial", "B", 6.6)
	pdf.SetLineWidth(0.35)
	preEEE := colW[0] + colW[1] + colW[2] + colW[3] + colW[4] + colW[5] + colW[6]
	pdf.CellFormat(preEEE, 6, tr("TOTAL FILTRO ACTUAL EEE BN (S/.)"), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[7], 6, tr(formatoMonedaPDF(data.TotalMontoEEEFiltro)), "1", 0, "R", false, 0, "")
	preSIAF := colW[8] + colW[9] + colW[10]
	pdf.CellFormat(preSIAF, 6, tr("TOTAL SIAF (S/.)"), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[11], 6, tr(formatoMonedaPDF(data.TotalMontoSIAFFiltro)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[12], 6, tr(formatoMonedaPDF(data.DiferenciaNetaFiltro)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colW[13], 6, tr(""), "1", 1, "L", false, 0, "")

	// =========================================================================
	// SECCIÓN 2: AUDITORÍA INTEGRAL DEL PUENTE YG (TRASLADOS BN <-> CUT)
	// =========================================================================
	if len(data.ItemsYG) > 0 {
		// Anchos (Total = 277 mm)
		colYG := []float64{
			7,  // 0: N°
			26, // 1: Estado Puente YG (multilínea)
			15, // 2: Fecha
			16, // 3: Expediente
			8,  // 4: RB G
			19, // 5: Cta Salida BN
			20, // 6: Salida BN (S/.)
			8,  // 7: RB I
			19, // 8: Cta Ingreso CUT
			20, // 9: Ingreso CUT (S/.)
			17, // 10: Dif. SIAF
			28, // 11: Cruce EEE / Techo CUT (multilínea)
			74, // 12: Observación / Diagnóstico (multilínea)
		}
		headersYG := []string{
			"N°", "Estado Puente YG", "Fecha", "Exp. SIAF",
			"RBG", "Cta Salida (Fmt.A)", "Salida BN (S/.)",
			"RBI", "Cta Ingreso (Fmt.B)", "Ingreso CUT (S/.)",
			"Dif. SIAF", "Confirmación EEE / CUT", "Observación / Diagnóstico",
		}

		dibujarCabeceraYG := func() {
			pdf.SetFont("Arial", "B", 6.4)
			pdf.SetFillColor(255, 255, 255)
			pdf.SetTextColor(0, 0, 0)
			pdf.SetDrawColor(0, 0, 0)
			pdf.SetLineWidth(0.35)
			for i, h := range headersYG {
				align := "C"
				if i == 11 || i == 12 {
					align = "L"
				} else if i == 6 || i == 9 || i == 10 {
					align = "R"
				}
				pdf.CellFormat(colYG[i], 6, tr(h), "1", 0, align, false, 0, "")
			}
			pdf.Ln(-1)
			pdf.SetLineWidth(0.2)
		}

		asegurarEspacioYG := func(h float64) {
			if pdf.GetY()+h > pageLimitY {
				pdf.AddPage()
				pdf.SetY(14)
				dibujarCabeceraYG()
			}
		}

		pdf.AddPage()
		pdf.SetY(14)
		pdf.SetFont("Arial", "B", 10.5)
		pdf.CellFormat(277, 5.5, tr("AUDITORÍA DE OPERACIONES 'YG' — PUENTE CUENTAS BN ↔ SUBCUENTAS CUT (RUBROS 08 Y 09)"), "", 1, "C", false, 0, "")

		pdf.SetFont("Arial", "B", 7.3)
		kpiYG := fmt.Sprintf(
			"Total Salida YG BN: S/. %s  |  Total Ingreso YG CUT (2013-999-999): S/. %s  |  Diferencia Neta YG: S/. %s  |  Coincidentes: %d  |  Discrepancias: %d",
			formatoMonedaPDF(data.TotalYGGastoBN), formatoMonedaPDF(data.TotalYGIngresoCUT),
			formatoMonedaPDF(data.DiferenciaYGGlobal), data.CountYGCoincidentes, data.CountYGDiscrepancias,
		)
		pdf.CellFormat(277, 5.2, tr(kpiYG), "1", 1, "C", false, 0, "")
		pdf.Ln(1.5)

		dibujarCabeceraYG()

		for _, yg := range data.ItemsYG {
			fontStyle := ""
			if yg.EsDiscrepancia {
				fontStyle = "B"
			}
			pdf.SetFont("Arial", fontStyle, 6.1)

			lineasEst := partirMultilinea(yg.EtiquetaEstado, colYG[1]-2.4)
			cruceStr := "EEE: Sin cruce"
			if yg.TieneChequeEEE {
				cruceStr = "EEE: " + yg.FechaChequeEEE
			}
			if yg.TieneTechoCUT {
				cruceStr += "\nCUT: " + yg.FechaTechoCUT
			} else {
				cruceStr += "\nCUT: Sin cruce"
			}
			lineasCruce := partirMultilinea(cruceStr, colYG[11]-2.4)
			lineasObs := partirMultilinea(yg.Observacion, colYG[12]-2.4)

			maxL := len(lineasEst)
			if len(lineasCruce) > maxL {
				maxL = len(lineasCruce)
			}
			if len(lineasObs) > maxL {
				maxL = len(lineasObs)
			}
			rowH := float64(maxL)*lineH + 1.4
			if rowH < 5.0 {
				rowH = 5.0
			}

			asegurarEspacioYG(rowH)
			pdf.SetFont("Arial", fontStyle, 6.1)
			pdf.SetTextColor(0, 0, 0)
			pdf.SetDrawColor(0, 0, 0)
			pdf.SetLineWidth(0.2)

			startX, startY := pdf.GetX(), pdf.GetY()
			pdf.CellFormat(colYG[0], rowH, tr(fmt.Sprintf("%d", yg.NumeroOrden)), "1", 0, "C", false, 0, "")

			x1 := pdf.GetX()
			pdf.Rect(x1, startY, colYG[1], rowH, "D")
			offY1 := startY + (rowH-float64(len(lineasEst))*lineH)/2.0
			for lIdx, ln := range lineasEst {
				pdf.SetXY(x1, offY1+float64(lIdx)*lineH)
				pdf.CellFormat(colYG[1], lineH, ln, "", 0, "C", false, 0, "")
			}

			pdf.SetXY(x1+colYG[1], startY)
			pdf.CellFormat(colYG[2], rowH, tr(yg.FechaVisual), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colYG[3], rowH, tr(trunc(yg.Expediente, 11)), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colYG[4], rowH, tr(yg.RubroGasto), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colYG[5], rowH, tr(trunc(yg.CuentaGasto, 14)), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colYG[6], rowH, tr(formatoMonedaPDF(yg.MontoGastoBN)), "1", 0, "R", false, 0, "")
			pdf.CellFormat(colYG[7], rowH, tr(yg.RubroIngreso), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colYG[8], rowH, tr(trunc(yg.CuentaIngreso, 14)), "1", 0, "C", false, 0, "")
			pdf.CellFormat(colYG[9], rowH, tr(formatoMonedaPDF(yg.MontoIngresoCUT)), "1", 0, "R", false, 0, "")
			pdf.CellFormat(colYG[10], rowH, tr(formatoMonedaPDF(yg.DiferenciaSIAF)), "1", 0, "R", false, 0, "")

			x11 := pdf.GetX()
			pdf.Rect(x11, startY, colYG[11], rowH, "D")
			offY11 := startY + (rowH-float64(len(lineasCruce))*lineH)/2.0
			for lIdx, ln := range lineasCruce {
				pdf.SetXY(x11, offY11+float64(lIdx)*lineH)
				pdf.CellFormat(colYG[11], lineH, ln, "", 0, "L", false, 0, "")
			}

			x12 := x11 + colYG[11]
			pdf.Rect(x12, startY, colYG[12], rowH, "D")
			offY12 := startY + (rowH-float64(len(lineasObs))*lineH)/2.0
			for lIdx, ln := range lineasObs {
				pdf.SetXY(x12, offY12+float64(lIdx)*lineH)
				pdf.CellFormat(colYG[12], lineH, ln, "", 0, "L", false, 0, "")
			}

			pdf.SetXY(startX, startY+rowH)
		}

		asegurarEspacioYG(6.5)
		pdf.SetFont("Arial", "B", 6.6)
		pdf.SetLineWidth(0.35)
		preG := colYG[0] + colYG[1] + colYG[2] + colYG[3] + colYG[4] + colYG[5]
		pdf.CellFormat(preG, 6, tr("TOTAL SALIDAS YG BN (S/.)"), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colYG[6], 6, tr(formatoMonedaPDF(data.TotalYGGastoBN)), "1", 0, "R", false, 0, "")
		preI := colYG[7] + colYG[8]
		pdf.CellFormat(preI, 6, tr("INGRESO CUT"), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colYG[9], 6, tr(formatoMonedaPDF(data.TotalYGIngresoCUT)), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colYG[10], 6, tr(formatoMonedaPDF(data.DiferenciaYGGlobal)), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colYG[11]+colYG[12], 6, tr(""), "1", 1, "L", false, 0, "")
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando PDF de Auditoría EEE BN: %w", err)
	}
	return buf.Bytes(), nil
}
