package libroauxiliar

import (
	"bytes"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"
)

// GenerarFlujoIntegradoBNCUTPDF genera el informe PDF A4 Horizontal del Flujo Integrado de Ingresos
// y Traslados 'YG' entre la Cuenta BN y la Subcuenta CUT (incluyendo Saldos de Balance 1.9).
func GenerarFlujoIntegradoBNCUTPDF(data *ReporteFlujoIntegradoBNCUTData) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(8, 10, 8)
	pdf.SetAutoPageBreak(false, 12)
	pdf.AliasNbPages("{nb}")

	tr := pdf.UnicodeTranslatorFromDescriptor("")
	fechaEmision := "Emitido: " + time.Now().Format("02/01/2006 15:04:05")

	pdf.SetHeaderFunc(func() {
		pdf.SetY(6)
		pdf.SetFont("Arial", "B", 8)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(180, 5, tr("App: Ejec-Report | Flujo Integrado de Ingresos y Traslados 'YG' (Cuenta BN ↔ Subcuenta CUT)"), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "", 8)
		pdf.CellFormat(101, 5, tr(fmt.Sprintf("Página %d de {nb}", pdf.PageNo())), "", 0, "R", false, 0, "")

		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.25)
		pdf.Line(8, 12, 289, 12)
	})

	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.25)
		pdf.Line(8, 198, 289, 198)

		pdf.SetY(199)
		pdf.SetFont("Arial", "", 7)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(140, 5, tr(fechaEmision), "", 0, "L", false, 0, "")

		pdf.SetFont("Arial", "I", 7.5)
		pdf.CellFormat(141, 5, tr("SURB - Trazabilidad de Ingresos y Operaciones YG (Rubros 08 y 09)"), "", 0, "R", false, 0, "")
	})

	// 15 columnas -> Total = 281 mm útiles (márgenes izq/der = 8 mm)
	colW := []float64{
		25, // 0: Periodo / Mes
		18, // 1: Ref. Abonos EEE BN
		19, // 2: (+) Ingresos BN (Y/YC)
		19, // 3: (-) Salida YG BN
		16, // 4: (-) Otros Gastos BN
		19, // 5: (=) Saldo Acum. BN
		17, // 6: Puente YG (+CUT-BN)
		19, // 7: (+) Entrada YG CUT
		18, // 8: (+) Dep. Dir. CUT
		16, // 9: (+) Intereses CUT
		19, // 10: (=) Ing. CUT SIAF
		19, // 11: Ref. Techos CUT
		19, // 12: (-) Gastos CUT
		19, // 13: (=) Saldo Acum. CUT
		19, // 14: Recaudación Neta Real
	}

	headers := []string{
		"Mes / Concepto",
		"Abonos EEE",
		"(+) Ing. BN",
		"(-) YG BN",
		"(-) Gasto BN",
		"Saldo BN",
		"Dif. YG",
		"(+) YG CUT",
		"(+) Dep.CUT",
		"(+) Int.CUT",
		"Ing. CUT",
		"Techos CUT",
		"(-) Gir.CUT",
		"Saldo CUT",
		"Recaud. Neta",
	}

	for _, rf := range data.Rubros {
		pdf.AddPage()
		pdf.SetY(14)

		pdf.SetFont("Arial", "B", 10.5)
		pdf.SetTextColor(0, 0, 0)
		titulo := fmt.Sprintf("FLUJO INTEGRADO CUENTA BN ↔ PUENTE 'YG' ↔ SUBCUENTA CUT — RUBRO %s (%s)", rf.Rubro, rf.NombreRubro)
		pdf.CellFormat(281, 5.5, tr(titulo), "", 1, "C", false, 0, "")

		pdf.SetFont("Arial", "", 7.3)
		fuenteCUTDesc := rf.EtiquetaFuenteSaldoCUT
		if fuenteCUTDesc == "" {
			fuenteCUTDesc = "Saldo de Balance (Formato B)"
		}
		sub := fmt.Sprintf("Año Fiscal: %s  |  Cuenta BN: %s (SIAF %s, TR=0)  ↔  Subcuenta CUT: 2013-999-999 + %s (TR=7)  |  Apertura CUT: %s",
			rf.AnoEje, rf.NumeroCuentaBN, rf.CuentaSIAFBN, rf.CuentaSIAFCUT, fuenteCUTDesc)
		pdf.CellFormat(281, 4.3, tr(sub), "", 1, "C", false, 0, "")

		// Banda explicativa de la operación YG y Síntesis
		pdf.SetFont("Arial", "B", 6.9)
		notaYG := fmt.Sprintf(
			"Función YG: Disminuye Cuenta BN (-S/. %s) e Ingresa a Subcuenta CUT (+S/. %s) | Dif. Tránsito YG: S/. %s | Recaudación Real (sin duplicar YG): S/. %s | Saldo Total Final (BN+CUT): S/. %s",
			formatoMonedaPDF(rf.TotalSalidaTrasladoYGBN),
			formatoMonedaPDF(rf.TotalEntradaTrasladoYGCUT),
			formatoMonedaPDF(rf.TotalDiferenciaPuenteYG),
			formatoMonedaPDF(rf.TotalRecaudacionNeta),
			formatoMonedaPDF(rf.SaldoFinalConsolidado),
		)
		pdf.CellFormat(281, 5.2, tr(notaYG), "1", 1, "C", false, 0, "")
		pdf.Ln(1.5)

		// Fila de Grupos Superiores
		pdf.SetFont("Arial", "B", 6.5)
		pdf.SetFillColor(241, 245, 249)
		pdf.SetLineWidth(0.3)
		wBN := colW[1] + colW[2] + colW[3] + colW[4] + colW[5]
		wCUT := colW[7] + colW[8] + colW[9] + colW[10] + colW[11] + colW[12] + colW[13]
		pdf.CellFormat(colW[0], 5.5, tr("PERIODO"), "1", 0, "C", true, 0, "")
		pdf.CellFormat(wBN, 5.5, tr("1. CUENTA RECAUDADORA BN (TR = 0)"), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colW[6], 5.5, tr("2. PUENTE"), "1", 0, "C", true, 0, "")
		pdf.CellFormat(wCUT, 5.5, tr("3. SUBCUENTA CUT (TR = 7)"), "1", 0, "C", true, 0, "")
		pdf.CellFormat(colW[14], 5.5, tr("4. SIN YG"), "1", 1, "C", true, 0, "")

		// Cabeceras individuales
		pdf.SetFont("Arial", "B", 6.0)
		pdf.SetFillColor(248, 250, 252)
		for i, h := range headers {
			pdf.CellFormat(colW[i], 5.5, tr(h), "1", 0, "C", true, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetLineWidth(0.2)

		dibujarFila := func(label string, vals [14]float64, esNegrita, conFondo bool) {
			st := ""
			if esNegrita {
				st = "B"
			}
			pdf.SetFont("Arial", st, 6.0)
			if conFondo {
				pdf.SetFillColor(248, 250, 252)
			} else {
				pdf.SetFillColor(255, 255, 255)
			}
			pdf.CellFormat(colW[0], 5.3, tr(label), "1", 0, "L", conFondo, 0, "")
			for i := 0; i < 14; i++ {
				// Resaltar en negrita las columnas clave de saldo/puente/recaudación neta
				if !esNegrita && (i == 4 || i == 5 || i == 9 || i == 12 || i == 13) {
					pdf.SetFont("Arial", "B", 6.0)
				} else {
					pdf.SetFont("Arial", st, 6.0)
				}
				pdf.CellFormat(colW[i+1], 5.3, tr(formatoMonedaPDF(vals[i])), "1", 0, "R", conFondo, 0, "")
			}
			pdf.Ln(-1)
		}

		// Fila Apertura Saldo de Balance (1.9)
		dibujarFila("Saldo Balance 1.9", [14]float64{
			rf.SaldoInicialEEEBN,
			rf.SaldoBalanceBN,
			0,
			0,
			rf.SaldoBalanceBN,
			0,
			0,
			0,
			rf.SaldoBalanceCUT,
			rf.SaldoBalanceCUT,
			0,
			0,
			rf.SaldoBalanceCUT,
			rf.SaldoBalanceTotal,
		}, true, true)

		// 12 Meses
		for _, fm := range rf.Meses {
			dibujarFila(fmt.Sprintf("%02d - %s", fm.Mes, fm.NombreMes), [14]float64{
				fm.RefAbonosEEEBN,
				fm.IngresosBN,
				-fm.SalidaTrasladoYGBN,
				-fm.OtrosGastosDirectosBN,
				fm.SaldoAcumuladoBN,
				fm.DiferenciaPuenteYG,
				fm.EntradaTrasladoYGCUT,
				fm.DepositosDirectosCUT,
				fm.InteresesAjustesCUT,
				fm.TotalIngresosCUTSIAF,
				fm.RefTechosCUT,
				-fm.GastosGiradosCUT,
				fm.SaldoAcumuladoCUT,
				fm.RecaudacionNetaMes,
			}, false, false)
		}

		// Fila Total Ejercicio (sin Saldo de Balance en flujos)
		pdf.SetLineWidth(0.3)
		dibujarFila("TOTAL EJERCICIO", [14]float64{
			rf.TotalRefAbonosEEEBN,
			rf.TotalIngresosBN,
			-rf.TotalSalidaTrasladoYGBN,
			-rf.TotalOtrosGastosDirectosBN,
			rf.SaldoFinalBN,
			rf.TotalDiferenciaPuenteYG,
			rf.TotalEntradaTrasladoYGCUT,
			rf.TotalDepositosDirectosCUT,
			rf.TotalInteresesAjustesCUT,
			rf.TotalIngresosCUTSIAF,
			rf.TotalRefTechosCUT,
			-rf.TotalGastosGiradosCUT,
			rf.SaldoFinalCUT,
			rf.TotalRecaudacionNeta,
		}, true, true)

		// Fila Total con Saldo de Balance 1.9
		dibujarFila("TOTAL C/ SALDO BAL.", [14]float64{
			rf.SaldoInicialEEEBN + rf.TotalRefAbonosEEEBN,
			rf.SaldoBalanceBN + rf.TotalIngresosBN,
			-rf.TotalSalidaTrasladoYGBN,
			-rf.TotalOtrosGastosDirectosBN,
			rf.SaldoFinalBN,
			rf.TotalDiferenciaPuenteYG,
			rf.TotalEntradaTrasladoYGCUT,
			rf.TotalDepositosDirectosCUT,
			rf.SaldoBalanceCUT + rf.TotalInteresesAjustesCUT,
			rf.SaldoBalanceCUT + rf.TotalIngresosCUTSIAF,
			rf.TotalRefTechosCUT,
			-rf.TotalGastosGiradosCUT,
			rf.SaldoFinalCUT,
			rf.TotalRecursosConSaldoBal,
		}, true, true)

		// Nota metodológica inferior
		pdf.Ln(2)
		pdf.SetFont("Arial", "", 6.8)
		leyenda := "Lectura contable: (1) Los ingresos recaudados en BN (Op. Y/YC) incrementan la Cuenta BN. (2) La operación YG resta fondos en la Cuenta BN (-) y los acredita en la Subcuenta CUT 2013-999-999 (+), siendo su efecto neto consolidado igual a 0.00. (3) La columna 'Recaud. Neta' suma Ingresos BN + Depósitos Directos CUT + Intereses CUT sin duplicar los traslados YG."
		pdf.MultiCell(281, 3.6, tr(leyenda), "", "L", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando PDF de Flujo Integrado BN-CUT: %w", err)
	}
	return buf.Bytes(), nil
}
