package flujo

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// ExportarMatrizFlujoPDF escribe el reporte de flujo de caja en formato PDF (A4 Horizontal) en w
func ExportarMatrizFlujoPDF(matriz *MatrizFlujoResponse, filtro FiltroFlujo, w io.Writer) error {
	pdfBytes, err := GenerarMatrizFlujoPDF(matriz, filtro)
	if err != nil {
		return err
	}
	_, err = w.Write(pdfBytes)
	return err
}

// GenerarMatrizFlujoPDF construye el documento PDF A4 horizontal con diseño ejecutivo monocromático
// y un único color de acento sobrio (#B91C1C) reservado exclusivamente para déficits y saldos negativos.
func GenerarMatrizFlujoPDF(matriz *MatrizFlujoResponse, filtro FiltroFlujo) ([]byte, error) {
	if matriz == nil {
		return nil, fmt.Errorf("matriz de flujo de caja es nula")
	}

	// Paleta sobria (escala de grises + acento rojo sobrio para negativos)
	const (
		// Tinta principal y cabeceras (escala monocromática)
		inkDarkR, inkDarkG, inkDarkB       = 15, 23, 42    // #0F172A
		headerR, headerG, headerB          = 30, 41, 59    // #1E293B
		bannerR, bannerG, bannerB          = 51, 65, 85    // #334155
		mutedR, mutedG, mutedB             = 100, 116, 139 // #64748B
		borderR, borderG, borderB          = 203, 213, 225 // #CBD5E1
		bgSubtotR, bgSubtotG, bgSubtotB    = 248, 250, 252 // #F8FAFC
		bgTotalR, bgTotalG, bgTotalB       = 226, 232, 240 // #E2E8F0

		// Único color de acento semántico (solo para saldos negativos y déficits)
		negR, negG, negB = 185, 28, 28 // #B91C1C
	)

	// A4 Landscape: 297 mm x 210 mm (márgenes de 10 mm -> 277 mm útiles)
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(false, 12)
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	fuenteDesc := matriz.FuenteDescripcion
	if fuenteDesc == "" {
		if matriz.FuenteIngreso == "formato_b" {
			fuenteDesc = "Formato B (SIAF)"
		} else {
			fuenteDesc = "Propia (Modelo / MEF)"
		}
	}

	// Encabezado repetitivo en cada página
	pdf.SetHeaderFunc(func() {
		pdf.SetY(6)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(headerR, headerG, headerB)
		pdf.CellFormat(140, 5, tr(fmt.Sprintf("App: Ejec-Report | Flujo de Caja Municipal (%s) - Fuente: %s", matriz.AnoEje, fuenteDesc)), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.SetTextColor(mutedR, mutedG, mutedB)
		pageStr := fmt.Sprintf("Página %d de {nb}", pdf.PageNo())
		pdf.CellFormat(136, 5, tr(pageStr), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(borderR, borderG, borderB)
		pdf.SetLineWidth(0.2)
		pdf.Line(10, 11.5, 286, 11.5)
	})

	// Pie de página repetitivo
	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(borderR, borderG, borderB)
		pdf.SetLineWidth(0.2)
		pdf.Line(10, 198, 286, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(mutedR, mutedG, mutedB)
		pdf.CellFormat(140, 5, tr(fechaEmision), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 8)
		pdf.SetTextColor(bannerR, bannerG, bannerB)
		pdf.CellFormat(136, 5, tr("SURB - Módulo de Flujo de Caja"), "", 0, "R", false, 0, "")
	})

	// Anchos de las 14 columnas de la tabla matricial (Total = 276 mm)
	colWidths := []float64{
		56.0, // Clasificador / Rubro / TR
		16.5, // Ene
		16.5, // Feb
		16.5, // Mar
		16.5, // Abr
		16.5, // May
		16.5, // Jun
		16.5, // Jul
		16.5, // Ago
		16.5, // Set
		16.5, // Oct
		16.5, // Nov
		16.5, // Dic
		22.0, // Total / Saldo
	}

	headers := []string{
		"Clasificador / Rubro / Tipo Recurso",
		"Ene", "Feb", "Mar", "Abr", "May", "Jun",
		"Jul", "Ago", "Set", "Oct", "Nov", "Dic",
		"Total / Saldo",
	}

	dibujarCabeceraTabla := func() {
		pdf.SetFont("Arial", "B", 6.8)
		pdf.SetFillColor(headerR, headerG, headerB)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetDrawColor(borderR, borderG, borderB)
		pdf.SetLineWidth(0.2)

		for i, h := range headers {
			align := "R"
			if i == 0 {
				align = "L"
			}
			pdf.CellFormat(colWidths[i], 5.5, tr(h), "1", 0, align, true, 0, "")
		}
		pdf.Ln(-1)
	}

	asegurarEspacio := func(altoRequerido float64, repetirCabecera bool) {
		if pdf.GetY()+altoRequerido > 195 {
			pdf.AddPage()
			pdf.SetY(14)
			if repetirCabecera {
				dibujarCabeceraTabla()
			}
		}
	}

	pdf.AddPage()

	// Título principal
	pdf.SetY(13.5)
	pdf.SetFont("Arial", "B", 11.5)
	pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
	pdf.CellFormat(276, 5.5, tr(fmt.Sprintf("REPORTE DE FLUJO DE CAJA MUNICIPAL - EJERCICIO FISCAL %s", matriz.AnoEje)), "", 1, "C", false, 0, "")

	// Subtítulo con parámetros de evaluación activos
	rubroFiltro := filtro.Rubro
	if rubroFiltro == "" || rubroFiltro == "todos" {
		rubroFiltro = "Todos"
	}
	trFiltro := filtro.TipoRecurso
	if trFiltro == "" || trFiltro == "todos" {
		trFiltro = "Todos"
	}
	catFiltro := descripcionCategoriaFiltro(filtro.Categoria)

	subt := fmt.Sprintf("Fuente de Ingresos: %s  |  Fase de Gasto: %s  |  Corte: Mes %d  |  Rubro: %s  |  TR: %s  |  Categoría: %s",
		fuenteDesc, matriz.FaseDescripcion, matriz.MesLimite, rubroFiltro, trFiltro, catFiltro)
	pdf.SetFont("Arial", "", 7.5)
	pdf.SetTextColor(bannerR, bannerG, bannerB)
	pdf.CellFormat(276, 4.5, tr(subt), "", 1, "C", false, 0, "")
	pdf.Ln(1.5)

	// Tarjetas de Resumen Ejecutivo (KPIs) en formato monocromático
	totIng := 0.0
	if matriz.Ingresos != nil {
		totIng = matriz.Ingresos.TotalGeneral
	}
	totGas := 0.0
	if matriz.Gastos != nil {
		totGas = matriz.Gastos.TotalGeneral
	}
	totFlujo := 0.0
	if matriz.FlujoAcumulado != nil {
		totFlujo = matriz.FlujoAcumulado.TotalGeneral
	}

	kpiW := 55.2 // 5 tarjetas * 55.2 = 276 mm
	startX := 10.0
	startY := pdf.GetY()
	kpiH := 12.5

	type kpiCard struct {
		label      string
		value      string
		sub        string
		esNegativo bool
	}

	alertaVal := "0 (Sin déficit)"
	if len(matriz.Alertas) > 0 {
		alertaVal = fmt.Sprintf("%d alerta(s)", len(matriz.Alertas))
	}

	kpis := []kpiCard{
		{
			label:      "LIQUIDEZ INICIAL (SALDO BALANCE)",
			value:      "S/ " + formatoMonedaPDF(matriz.LiquidezInicial),
			sub:        "Saldo tipo 'S' al 01/01",
			esNegativo: matriz.LiquidezInicial < -0.009,
		},
		{
			label:      "TOTAL INGRESOS OPERATIVOS",
			value:      "S/ " + formatoMonedaPDF(totIng),
			sub:        "Fuente: " + fuenteDesc,
			esNegativo: false,
		},
		{
			label:      fmt.Sprintf("TOTAL GASTOS (%s)", strings.ToUpper(matriz.FaseDescripcion)),
			value:      "S/ " + formatoMonedaPDF(totGas),
			sub:        "Ejecución SIAF procesada",
			esNegativo: false,
		},
		{
			label:      fmt.Sprintf("FLUJO ACUMULADO (MES %d)", matriz.MesLimite),
			value:      "S/ " + formatoMonedaPDF(totFlujo),
			sub:        "Posición de liquidez neta",
			esNegativo: totFlujo < -0.009,
		},
		{
			label:      "ALERTAS DE DÉFICIT",
			value:      alertaVal,
			sub:        "Gasto acum. > Ingreso acum.",
			esNegativo: len(matriz.Alertas) > 0,
		},
	}

	for i, k := range kpis {
		x := startX + float64(i)*kpiW
		pdf.SetFillColor(bgSubtotR, bgSubtotG, bgSubtotB)
		pdf.SetDrawColor(borderR, borderG, borderB)
		pdf.Rect(x, startY, kpiW, kpiH, "FD")

		pdf.SetXY(x+1.5, startY+1.0)
		pdf.SetFont("Arial", "B", 5.8)
		pdf.SetTextColor(mutedR, mutedG, mutedB)
		pdf.CellFormat(kpiW-3, 3.2, tr(k.label), "", 0, "L", false, 0, "")

		pdf.SetXY(x+1.5, startY+4.3)
		pdf.SetFont("Arial", "B", 8.5)
		if k.esNegativo {
			pdf.SetTextColor(negR, negG, negB)
		} else {
			pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
		}
		pdf.CellFormat(kpiW-3, 4.2, tr(k.value), "", 0, "L", false, 0, "")

		pdf.SetXY(x+1.5, startY+8.6)
		pdf.SetFont("Arial", "", 5.8)
		pdf.SetTextColor(mutedR, mutedG, mutedB)
		pdf.CellFormat(kpiW-3, 3.0, tr(truncarTextoPDF(k.sub, 38)), "", 0, "L", false, 0, "")
	}

	pdf.SetY(startY + kpiH + 2.5)

	// Cabecera de la tabla matricial
	dibujarCabeceraTabla()

	// Función para renderizar cada uno de los 4 bloques de la matriz con estilo monocromático uniforme
	renderBloque := func(b *BloqueFlujo, bannerTitre string, mostrarProy bool) {
		if b == nil {
			return
		}

		asegurarEspacio(11.0, true)

		// Banner de sección en tono pizarra uniforme
		pdf.SetFont("Arial", "B", 7.2)
		pdf.SetFillColor(bannerR, bannerG, bannerB)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetDrawColor(borderR, borderG, borderB)
		pdf.CellFormat(276, 5.2, tr("  "+bannerTitre), "1", 1, "L", true, 0, "")

		for _, fila := range b.Filas {
			asegurarEspacio(5.0, true)

			if fila.EsSubtotal {
				// Fila de Subtotal por Categoría (fondo gris tenue)
				pdf.SetFont("Arial", "B", 6.5)
				pdf.SetFillColor(bgSubtotR, bgSubtotG, bgSubtotB)
				pdf.SetTextColor(headerR, headerG, headerB)
				pdf.CellFormat(colWidths[0], 4.6, tr("  "+truncarTextoPDF(fila.TituloFila, 42)), "1", 0, "L", true, 0, "")

				for m := 0; m < 12; m++ {
					val := fila.Meses[m]
					if val < -0.009 {
						pdf.SetTextColor(negR, negG, negB)
					} else {
						pdf.SetTextColor(headerR, headerG, headerB)
					}
					pdf.CellFormat(colWidths[m+1], 4.6, tr(formatoMonedaPDF(val)), "1", 0, "R", true, 0, "")
				}

				if fila.Total < -0.009 {
					pdf.SetTextColor(negR, negG, negB)
				} else {
					pdf.SetTextColor(headerR, headerG, headerB)
				}
				pdf.CellFormat(colWidths[13], 4.6, tr(formatoMonedaPDF(fila.Total)), "1", 1, "R", true, 0, "")
			} else {
				// Fila de Detalle Rubro + TR (fondo blanco limpio)
				descFila := fmt.Sprintf("    R.%s TR %s - %s", fila.Rubro, fila.TipoRecurso, fila.NombreRubro)
				pdf.SetFont("Arial", "", 6.2)
				pdf.SetFillColor(255, 255, 255)
				pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
				pdf.CellFormat(colWidths[0], 4.4, tr(truncarTextoPDF(descFila, 44)), "1", 0, "L", true, 0, "")

				for m := 0; m < 12; m++ {
					val := fila.Meses[m]
					esProy := mostrarProy && fila.EsProyectado[m]
					txtVal := formatoMonedaPDF(val)

					if val < -0.009 {
						pdf.SetFont("Arial", "B", 6.2)
						pdf.SetTextColor(negR, negG, negB)
					} else if esProy {
						pdf.SetFont("Arial", "I", 6.0)
						pdf.SetTextColor(bannerR, bannerG, bannerB)
						txtVal += " P"
					} else {
						pdf.SetFont("Arial", "", 6.2)
						pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
					}
					pdf.CellFormat(colWidths[m+1], 4.4, tr(txtVal), "1", 0, "R", true, 0, "")
				}

				pdf.SetFont("Arial", "B", 6.3)
				pdf.SetFillColor(bgSubtotR, bgSubtotG, bgSubtotB)
				if fila.Total < -0.009 {
					pdf.SetTextColor(negR, negG, negB)
				} else {
					pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
				}
				pdf.CellFormat(colWidths[13], 4.4, tr(formatoMonedaPDF(fila.Total)), "1", 1, "R", true, 0, "")
			}
		}

		// Fila de Total General del Bloque (fondo gris suave)
		asegurarEspacio(5.2, true)
		pdf.SetFont("Arial", "B", 6.6)
		pdf.SetFillColor(bgTotalR, bgTotalG, bgTotalB)
		pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
		pdf.CellFormat(colWidths[0], 5.0, tr("TOTAL "+strings.ToUpper(b.Titulo)), "1", 0, "L", true, 0, "")

		for m := 0; m < 12; m++ {
			val := b.Totales[m]
			if val < -0.009 {
				pdf.SetTextColor(negR, negG, negB)
			} else {
				pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
			}
			pdf.CellFormat(colWidths[m+1], 5.0, tr(formatoMonedaPDF(val)), "1", 0, "R", true, 0, "")
		}

		if b.TotalGeneral < -0.009 {
			pdf.SetTextColor(negR, negG, negB)
		} else {
			pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
		}
		pdf.CellFormat(colWidths[13], 5.0, tr(formatoMonedaPDF(b.TotalGeneral)), "1", 1, "R", true, 0, "")
	}

	renderBloque(
		matriz.Ingresos,
		fmt.Sprintf("SECCIÓN 1. INGRESOS (Operacionales y Proyectados - Fuente: %s)", fuenteDesc),
		true,
	)
	renderBloque(
		matriz.Gastos,
		fmt.Sprintf("SECCIÓN 2. GASTOS (Fase %s)", matriz.FaseDescripcion),
		false,
	)
	renderBloque(
		matriz.Saldos,
		"SECCIÓN 3. SALDOS MENSUALES (Ingresos menos Gastos)",
		false,
	)
	renderBloque(
		matriz.FlujoAcumulado,
		fmt.Sprintf("SECCIÓN 4. FLUJO ACUMULADO (Liquidez Progresiva con Saldo Inicial: S/ %s)", formatoMonedaPDF(matriz.LiquidezInicial)),
		false,
	)

	// Sección de Alertas de Flujo de Caja
	pdf.Ln(3)
	asegurarEspacio(16.0, false)

	if len(matriz.Alertas) == 0 {
		pdf.SetFont("Arial", "B", 7.2)
		pdf.SetFillColor(bgSubtotR, bgSubtotG, bgSubtotB)
		pdf.SetTextColor(bannerR, bannerG, bannerB)
		pdf.SetDrawColor(borderR, borderG, borderB)
		pdf.CellFormat(276, 6.0, tr(fmt.Sprintf("  SIN ALERTAS DE DÉFICIT: Ningún rubro o categoría registra Gasto Acumulado superior al Ingreso Acumulado (%s) hasta el Mes %d.", fuenteDesc, matriz.MesLimite)), "1", 1, "L", true, 0, "")
	} else {
		pdf.SetFont("Arial", "B", 7.2)
		pdf.SetFillColor(headerR, headerG, headerB)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetDrawColor(borderR, borderG, borderB)
		pdf.CellFormat(276, 5.5, tr(fmt.Sprintf("  ALERTAS DE FLUJO DE CAJA: %d DESBALANCE(S) IDENTIFICADO(S) (Gasto Acumulado > Ingreso Acumulado - Corte Mes %d)", len(matriz.Alertas), matriz.MesLimite)), "1", 1, "L", true, 0, "")

		alWidths := []float64{28, 32, 60, 52, 52, 52} // Total = 276 mm
		alHeaders := []string{"Mes", "Rubro / TR", "Categoría Presupuestaria", "Ingreso Acumulado", "Gasto Acumulado", "Déficit Identificado"}

		dibujarCabeceraAlertas := func() {
			pdf.SetFont("Arial", "B", 6.8)
			pdf.SetFillColor(bgTotalR, bgTotalG, bgTotalB)
			pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
			for i, h := range alHeaders {
				align := "L"
				if i >= 3 {
					align = "R"
				}
				pdf.CellFormat(alWidths[i], 5.0, tr(h), "1", 0, align, true, 0, "")
			}
			pdf.Ln(-1)
		}

		dibujarCabeceraAlertas()

		for _, al := range matriz.Alertas {
			if pdf.GetY()+5.0 > 195 {
				pdf.AddPage()
				pdf.SetY(14)
				dibujarCabeceraAlertas()
			}
			pdf.SetFont("Arial", "", 6.5)
			pdf.SetFillColor(255, 255, 255)
			pdf.SetTextColor(inkDarkR, inkDarkG, inkDarkB)
			pdf.CellFormat(alWidths[0], 4.6, tr(fmt.Sprintf("Mes %d (%s)", al.Mes, al.NombreMes)), "1", 0, "L", true, 0, "")
			pdf.CellFormat(alWidths[1], 4.6, tr(fmt.Sprintf("R.%s | TR %s", al.Rubro, al.TipoRecurso)), "1", 0, "L", true, 0, "")
			pdf.CellFormat(alWidths[2], 4.6, tr(al.Categoria), "1", 0, "L", true, 0, "")
			pdf.CellFormat(alWidths[3], 4.6, tr("S/ "+formatoMonedaPDF(al.IngresoAcumulado)), "1", 0, "R", true, 0, "")
			pdf.CellFormat(alWidths[4], 4.6, tr("S/ "+formatoMonedaPDF(al.GastoAcumulado)), "1", 0, "R", true, 0, "")

			pdf.SetFont("Arial", "B", 6.5)
			pdf.SetTextColor(negR, negG, negB)
			pdf.CellFormat(alWidths[5], 4.6, tr("- S/ "+formatoMonedaPDF(al.Deficit)), "1", 1, "R", true, 0, "")
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando salida PDF de flujo de caja: %w", err)
	}
	return buf.Bytes(), nil
}

func formatoMonedaPDF(val float64) string {
	sign := ""
	if val < -0.004 {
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

func truncarTextoPDF(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) > maxLen {
		return string(runes[:maxLen-3]) + "..."
	}
	return s
}

func descripcionCategoriaFiltro(cat string) string {
	switch strings.ToLower(strings.TrimSpace(cat)) {
	case "corriente":
		return "Gasto Corriente"
	case "capital":
		return "Gasto de Capital"
	case "deuda":
		return "Servicio de la Deuda"
	default:
		return "Todas las categorías"
	}
}
