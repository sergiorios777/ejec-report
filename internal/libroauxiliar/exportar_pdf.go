package libroauxiliar

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

func formatoMonedaPDF(val float64) string {
	if math.Abs(val) < 0.005 {
		return "0.00"
	}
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

// GenerarLibroAuxiliarPDF construye el documento PDF A4 horizontal monocromático con columna Detalle multilínea y resaltado en negrita
func GenerarLibroAuxiliarPDF(data *ReporteLibroAuxiliarData) ([]byte, error) {
	// A4 Landscape: 297 mm x 210 mm
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(false, 10)
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	// Encabezado repetitivo monocromático
	pdf.SetHeaderFunc(func() {
		pdf.SetY(6)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(120, 5, tr("App: Ejec-Report | Libro Auxiliar SIAF"), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.SetTextColor(0, 0, 0)
		pageStr := fmt.Sprintf("Página %d de {nb}", pdf.PageNo())
		pdf.CellFormat(157, 5, tr(pageStr), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.25)
		pdf.Line(10, 12, 287, 12)
	})

	// Pie de página repetitivo monocromático
	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)
		pdf.Line(10, 198, 287, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(120, 5, tr(fechaEmision), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 8)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(157, 5, tr("SURB - Libro Auxiliar SIAF"), "", 0, "R", false, 0, "")
	})

	// Anchos de las 11 columnas sumando 277 mm útiles
	colWidths := []float64{
		11, // 0: N° Orden
		18, // 1: Fecha
		18, // 2: Exp. SIAF
		23, // 3: Cuenta SIAF
		13, // 4: RB/TR
		22, // 5: Clasificador
		15, // 6: Tipo Giro
		91, // 7: Detalle (Multilínea)
		22, // 8: Ingreso
		22, // 9: Salida
		22, // 10: Saldo
	}

	headers := []string{
		"N° Ord.",
		"Fecha",
		"Exp. SIAF",
		"Cuenta SIAF",
		"RB/TR",
		"Clasificador",
		"T. Giro",
		"Detalle (Doc. B / Proveedor / Beneficiario)",
		"Ingreso (S/.)",
		"Salida (S/.)",
		"Saldo (S/.)",
	}

	dibujarCabecera := func() {
		pdf.SetFont("Arial", "B", 6.5)
		pdf.SetFillColor(255, 255, 255)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.3)

		for i, h := range headers {
			align := "C"
			if i == 7 {
				align = "L"
			} else if i >= 8 {
				align = "R"
			}
			pdf.CellFormat(colWidths[i], 6, tr(h), "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetLineWidth(0.15)
	}

	pdf.AddPage()

	// Título principal monocromático
	pdf.SetY(14)
	pdf.SetFont("Arial", "B", 11.5)
	pdf.SetTextColor(0, 0, 0)
	pdf.CellFormat(277, 5.5, tr("LIBRO AUXILIAR SIAF - MOVIMIENTOS CRONOLÓGICOS DE INGRESOS Y GASTOS"), "", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "", 7.5)
	pdf.SetTextColor(0, 0, 0)
	anoDesc := data.AnoEje
	if anoDesc == "" {
		anoDesc = "Todos"
	}
	modoDesc := "Detallado por Clasificador"
	if data.ModoVista == "consolidado" {
		modoDesc = "Consolidado por Documento B"
	}
	sub := fmt.Sprintf("Ejercicio Fiscal: %s | Mes: %s | Vista: %s", anoDesc, data.NombreMes, modoDesc)
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	pdf.CellFormat(277, 4.5, tr(sub), "", 1, "C", false, 0, "")
	pdf.Ln(1.5)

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

	asegurarEspacio := func(alturaNecesaria float64) {
		if pdf.GetY()+alturaNecesaria > 194 {
			pdf.AddPage()
			pdf.SetY(14)
			dibujarCabecera()
		}
	}

	// partirDetalleMultilinea divide el texto por saltos de línea '\n' y envuelve cada línea al ancho de la columna Detalle
	partirDetalleMultilinea := func(texto string, anchoMax float64) []string {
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

	lineH := 3.4
	for _, it := range data.Items {
		// Estilo monocromático: negrita ("B") para Saldo Inicial, Saldo de Balance 1.9 y Est Registro != 'A'; regular ("") para el resto
		fontStyle := ""
		if it.DebeResaltarNegrita() {
			fontStyle = "B"
		}
		pdf.SetFont("Arial", fontStyle, 6.3)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetFillColor(255, 255, 255)
		pdf.SetDrawColor(80, 80, 80)

		detTexto := FormatearDetalleConEtiquetas(it)
		lineasDetalle := partirDetalleMultilinea(detTexto, colWidths[7]-2.0)

		rowH := float64(len(lineasDetalle))*lineH + 1.4
		if rowH < 5.0 {
			rowH = 5.0
		}

		asegurarEspacio(rowH)

		// Reaplicar fuente tras posible salto de página en asegurarEspacio
		pdf.SetFont("Arial", fontStyle, 6.3)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetDrawColor(80, 80, 80)

		tipoGiroStr := it.TipoGiro
		if it.EsEstadoDistintoA {
			tipoGiroStr = fmt.Sprintf("%s (%s)", it.TipoGiro, it.EstRegistro)
		}

		startX := pdf.GetX()
		startY := pdf.GetY()

		// Columnas 0..6
		pdf.CellFormat(colWidths[0], rowH, tr(fmt.Sprintf("%d", it.NumeroOrden)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[1], rowH, tr(it.Fecha), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[2], rowH, tr(trunc(it.Expediente, 12)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[3], rowH, tr(trunc(it.CuentaSIAF, 16)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[4], rowH, tr(trunc(it.RubroTR, 9)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[5], rowH, tr(trunc(it.Clasificador, 15)), "1", 0, "C", false, 0, "")
		pdf.CellFormat(colWidths[6], rowH, tr(trunc(tipoGiroStr, 10)), "1", 0, "C", false, 0, "")

		// Columna 7: Detalle Multilínea (dibujar marco completo y luego cada línea de texto)
		detX := pdf.GetX()
		pdf.Rect(detX, startY, colWidths[7], rowH, "D")
		offsetY := startY + (rowH-float64(len(lineasDetalle))*lineH)/2.0
		for lIdx, lineaTR := range lineasDetalle {
			pdf.SetXY(detX+1.0, offsetY+float64(lIdx)*lineH)
			pdf.CellFormat(colWidths[7]-2.0, lineH, lineaTR, "", 0, "L", false, 0, "")
		}

		// Posicionar en Columna 8..10
		pdf.SetXY(detX+colWidths[7], startY)
		pdf.CellFormat(colWidths[8], rowH, tr(formatoMonedaPDF(it.Ingreso)), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[9], rowH, tr(formatoMonedaPDF(it.Salida)), "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[10], rowH, tr(formatoMonedaPDF(it.Saldo)), "1", 0, "R", false, 0, "")

		pdf.SetXY(startX, startY+rowH)
	}

	// Fila de TOTAL GENERAL (Monocromático en Negrita)
	asegurarEspacio(6.5)
	pdf.SetFont("Arial", "B", 7)
	pdf.SetFillColor(255, 255, 255)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.3)

	anchoLabelTotal := colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3] + colWidths[4] + colWidths[5] + colWidths[6] + colWidths[7]
	pdf.CellFormat(anchoLabelTotal, 6, tr("TOTAL GENERAL DEL PERIODO"), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colWidths[8], 6, tr(formatoMonedaPDF(data.TotalIngresos)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colWidths[9], 6, tr(formatoMonedaPDF(data.TotalSalidas)), "1", 0, "R", false, 0, "")
	pdf.CellFormat(colWidths[10], 6, tr(formatoMonedaPDF(data.SaldoFinal)), "1", 1, "R", false, 0, "")
	pdf.SetLineWidth(0.15)

	// Cuadro de Resumen Analítico Monocromático
	asegurarEspacio(48)
	pdf.Ln(3)

	anchoResumenLabel := 105.0
	anchoResumenValor := 35.0
	xOffset := 287.0 - (anchoResumenLabel + anchoResumenValor)

	pdf.SetX(xOffset)
	pdf.SetFont("Arial", "B", 7.5)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.25)
	pdf.CellFormat(anchoResumenLabel+anchoResumenValor, 5.5, tr("RESUMEN ANALÍTICO DEL LIBRO AUXILIAR SIAF"), "1", 1, "C", false, 0, "")
	pdf.SetLineWidth(0.15)

	type resumenItem struct {
		label string
		valor string
		bold  bool
	}
	var resumenItems []resumenItem
	if data.TieneSaldoInicial {
		resumenItems = append(resumenItems, resumenItem{
			label: "(+) Saldo Final Acumulado del Mes Anterior (Saldo Inicial)",
			valor: "S/. " + formatoMonedaPDF(data.SaldoInicialMesAnterior),
			bold:  true,
		})
	}
	labelSBPDF := fmt.Sprintf("(+) Ingresos por Saldo de Balance - Genérica 1.9 (%d reg.)", data.CountSaldoBalance)
	if data.FuenteSaldoInicialDesc != "" && data.FuenteSaldoInicialDesc != "Formato B 1.9" {
		labelSBPDF = fmt.Sprintf("(+) Saldo Inicial de Apertura - %s (%d reg.)", data.FuenteSaldoInicialDesc, data.CountSaldoBalance)
	}
	resumenItems = append(resumenItems,
		resumenItem{"(+) Ingresos Operativos y Financieros del Periodo (Sin Saldo Inicial/Balance)", "S/. " + formatoMonedaPDF(data.TotalIngresosOperativos), false},
		resumenItem{labelSBPDF, "S/. " + formatoMonedaPDF(data.TotalIngresosSaldoBalance), true},
		resumenItem{"(=) Total General de Ingresos del Periodo (Formato B - Fase R / Apertura)", "S/. " + formatoMonedaPDF(data.TotalIngresos), true},
		resumenItem{"(-) Total General de Salidas / Giros del Periodo (Formato A - Fase G)", "S/. " + formatoMonedaPDF(data.TotalSalidas), true},
		resumenItem{"(=) Saldo Final Acumulado (Con Saldo Inicial / Balance)", "S/. " + formatoMonedaPDF(data.SaldoFinal), true},
		resumenItem{"(=) Saldo Operativo Neto (Sin Saldo Inicial / Balance)", "S/. " + formatoMonedaPDF(data.SaldoOperativo), false},
		resumenItem{"Registros con Est. Registro diferente de 'A' (En negrita)", fmt.Sprintf("%d registro(s)", data.CountEstadoDistintoA), true},
	)

	for _, ri := range resumenItems {
		pdf.SetX(xOffset)
		fStyle := ""
		if ri.bold {
			fStyle = "B"
		}
		pdf.SetFont("Arial", fStyle, 6.8)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(anchoResumenLabel, 5, tr(ri.label), "1", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "B", 6.8)
		pdf.CellFormat(anchoResumenValor, 5, tr(ri.valor), "1", 1, "R", false, 0, "")
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando PDF del Libro Auxiliar SIAF: %w", err)
	}
	return buf.Bytes(), nil
}
