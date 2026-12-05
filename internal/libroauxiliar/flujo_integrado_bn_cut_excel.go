package libroauxiliar

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

// ExportarFlujoIntegradoBNCUTExcel genera un libro Excel con el Flujo Integrado Mensual
// Cuenta BN <-> Operación YG <-> Subcuenta CUT (incluyendo Saldos de Balance 1.9) para Rubros 08 y/o 09.
func ExportarFlujoIntegradoBNCUTExcel(data *ReporteFlujoIntegradoBNCUTData, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	estiloTitulo, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	estiloSub, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "333333"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	estiloGrupo, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	estiloCab, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F8FAFC"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 2},
		},
	})
	estiloMes, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloMon, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "000000"},
		NumFmt:    4,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "CCCCCC", Style: 1},
			{Type: "right", Color: "CCCCCC", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloMonBold, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		NumFmt:    4,
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F8FAFC"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "94A3B8", Style: 1},
			{Type: "right", Color: "94A3B8", Style: 1},
			{Type: "top", Color: "CCCCCC", Style: 1},
			{Type: "bottom", Color: "CCCCCC", Style: 1},
		},
	})
	estiloApertura, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		NumFmt:    4,
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	estiloTot, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		NumFmt:    4,
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 6},
		},
	})

	for idx, rf := range data.Rubros {
		sh := fmt.Sprintf("Flujo_RB_%s", rf.Rubro)
		if idx == 0 {
			f.SetSheetName("Sheet1", sh)
		} else {
			_, _ = f.NewSheet(sh)
		}

		// 16 columnas: A..P
		_ = f.MergeCell(sh, "A1", "P1")
		_ = f.SetCellValue(sh, "A1", fmt.Sprintf("FLUJO INTEGRADO DE INGRESOS Y TRASLADOS 'YG' (CUENTA BN ↔ SUBCUENTA CUT) — RUBRO %s (%s)", rf.Rubro, rf.NombreRubro))
		_ = f.SetCellStyle(sh, "A1", "P1", estiloTitulo)

		_ = f.MergeCell(sh, "A2", "P2")
		fuenteCUTDesc := rf.EtiquetaFuenteSaldoCUT
		if fuenteCUTDesc == "" {
			fuenteCUTDesc = "Saldo de Balance (Formato B)"
		}
		sub := fmt.Sprintf("Año Fiscal: %s | Cuenta BN: %s (SIAF %s, TR=0) ↔ Subcuenta CUT: %s + 2013-999-999 (TR=7) | Apertura CUT: %s",
			rf.AnoEje, rf.NumeroCuentaBN, rf.CuentaSIAFBN, rf.CuentaSIAFCUT, fuenteCUTDesc)
		_ = f.SetCellValue(sh, "A2", sub)
		_ = f.SetCellStyle(sh, "A2", "P2", estiloSub)

		// Fila 4: Grupos superiores
		_ = f.SetCellValue(sh, "A4", "PERIODO")
		_ = f.MergeCell(sh, "B4", "F4")
		_ = f.SetCellValue(sh, "B4", fmt.Sprintf("1. CUENTA CORRIENTE BN (%s / %s — TR 0)", rf.NumeroCuentaBN, rf.CuentaSIAFBN))
		_ = f.SetCellValue(sh, "G4", "2. PUENTE YG")
		_ = f.MergeCell(sh, "H4", "N4")
		_ = f.SetCellValue(sh, "H4", fmt.Sprintf("3. SUBCUENTA CUT (2013-999-999 + %s — TR 7)", rf.CuentaSIAFCUT))
		_ = f.MergeCell(sh, "O4", "P4")
		_ = f.SetCellValue(sh, "O4", "4. CONSOLIDADO RUBRO (SIN DUPLICAR YG)")
		_ = f.SetCellStyle(sh, "A4", "P4", estiloGrupo)
		_ = f.SetRowHeight(sh, 4, 20)

		// Fila 5: Cabeceras de columnas
		headers := []string{
			"Mes / Concepto",
			"Ref. Abonos EEE BN",
			"(+) Ingresos BN (Fmt.B Y/YC)",
			"(-) Salida Traslado YG a CUT",
			"(-) Otros Gastos BN (OG)",
			"(=) Saldo Acum. BN",
			"Tránsito YG (+CUT - BN)",
			"(+) Entrada YG desde BN",
			"(+) Depósitos Directos CUT (Y)",
			"(+) Intereses / Ajustes CUT",
			"(=) Total Ingresos CUT (SIAF)",
			"Ref. Techos CUT",
			"(-) Gastos Girados CUT",
			"(=) Saldo Acum. CUT",
			"Recaudación Real Neta",
			"Saldo Total (BN + CUT)",
		}
		for i, h := range headers {
			col, _ := excelize.ColumnNumberToName(i + 1)
			_ = f.SetCellValue(sh, fmt.Sprintf("%s5", col), h)
		}
		_ = f.SetCellStyle(sh, "A5", "P5", estiloCab)
		_ = f.SetRowHeight(sh, 5, 28)

		// Fila 6: Apertura Saldo de Balance (1.9) al 01/01/<Año>
		row := 6
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("Saldo de Balance 1.9 (01/01/%s)", rf.AnoEje))
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), rf.SaldoInicialEEEBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("C%d", row), rf.SaldoBalanceBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("D%d", row), 0.0)
		_ = f.SetCellValue(sh, fmt.Sprintf("E%d", row), 0.0)
		_ = f.SetCellValue(sh, fmt.Sprintf("F%d", row), rf.SaldoBalanceBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("G%d", row), 0.0)
		_ = f.SetCellValue(sh, fmt.Sprintf("H%d", row), 0.0)
		_ = f.SetCellValue(sh, fmt.Sprintf("I%d", row), 0.0)
		_ = f.SetCellValue(sh, fmt.Sprintf("J%d", row), rf.SaldoBalanceCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("K%d", row), rf.SaldoBalanceCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("L%d", row), 0.0)
		_ = f.SetCellValue(sh, fmt.Sprintf("M%d", row), 0.0)
		_ = f.SetCellValue(sh, fmt.Sprintf("N%d", row), rf.SaldoBalanceCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("O%d", row), rf.SaldoBalanceTotal)
		_ = f.SetCellValue(sh, fmt.Sprintf("P%d", row), rf.SaldoBalanceTotal)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("P%d", row), estiloApertura)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), estiloMes)
		row++

		// Filas 7..18: Meses Enero a Diciembre
		for _, fm := range rf.Meses {
			_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("%02d - %s", fm.Mes, fm.NombreMes))
			_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), fm.RefAbonosEEEBN)
			_ = f.SetCellValue(sh, fmt.Sprintf("C%d", row), fm.IngresosBN)
			_ = f.SetCellValue(sh, fmt.Sprintf("D%d", row), -fm.SalidaTrasladoYGBN)
			_ = f.SetCellValue(sh, fmt.Sprintf("E%d", row), -fm.OtrosGastosDirectosBN)
			_ = f.SetCellValue(sh, fmt.Sprintf("F%d", row), fm.SaldoAcumuladoBN)
			_ = f.SetCellValue(sh, fmt.Sprintf("G%d", row), fm.DiferenciaPuenteYG)
			_ = f.SetCellValue(sh, fmt.Sprintf("H%d", row), fm.EntradaTrasladoYGCUT)
			_ = f.SetCellValue(sh, fmt.Sprintf("I%d", row), fm.DepositosDirectosCUT)
			_ = f.SetCellValue(sh, fmt.Sprintf("J%d", row), fm.InteresesAjustesCUT)
			_ = f.SetCellValue(sh, fmt.Sprintf("K%d", row), fm.TotalIngresosCUTSIAF)
			_ = f.SetCellValue(sh, fmt.Sprintf("L%d", row), fm.RefTechosCUT)
			_ = f.SetCellValue(sh, fmt.Sprintf("M%d", row), -fm.GastosGiradosCUT)
			_ = f.SetCellValue(sh, fmt.Sprintf("N%d", row), fm.SaldoAcumuladoCUT)
			_ = f.SetCellValue(sh, fmt.Sprintf("O%d", row), fm.RecaudacionNetaMes)
			_ = f.SetCellValue(sh, fmt.Sprintf("P%d", row), fm.SaldoTotalConsolidado)

			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), estiloMes)
			_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("P%d", row), estiloMon)
			_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", row), fmt.Sprintf("G%d", row), estiloMonBold)
			_ = f.SetCellStyle(sh, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), estiloMonBold)
			_ = f.SetCellStyle(sh, fmt.Sprintf("N%d", row), fmt.Sprintf("P%d", row), estiloMonBold)
			row++
		}

		// Fila Total Movimientos del Ejercicio (sin Saldo de Balance en ingresos, con Saldos Finales en columnas de saldo)
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), "TOTAL EJERCICIO (SIN SALDO DE BALANCE)")
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), rf.TotalRefAbonosEEEBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("C%d", row), rf.TotalIngresosBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("D%d", row), -rf.TotalSalidaTrasladoYGBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("E%d", row), -rf.TotalOtrosGastosDirectosBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("F%d", row), rf.SaldoFinalBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("G%d", row), rf.TotalDiferenciaPuenteYG)
		_ = f.SetCellValue(sh, fmt.Sprintf("H%d", row), rf.TotalEntradaTrasladoYGCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("I%d", row), rf.TotalDepositosDirectosCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("J%d", row), rf.TotalInteresesAjustesCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("K%d", row), rf.TotalIngresosCUTSIAF)
		_ = f.SetCellValue(sh, fmt.Sprintf("L%d", row), rf.TotalRefTechosCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("M%d", row), -rf.TotalGastosGiradosCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("N%d", row), rf.SaldoFinalCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("O%d", row), rf.TotalRecaudacionNeta)
		_ = f.SetCellValue(sh, fmt.Sprintf("P%d", row), rf.SaldoFinalConsolidado)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("P%d", row), estiloTot)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), estiloMes)
		row++

		// Fila Total Recursos Disponibles (Incluyendo Saldo de Balance 1.9)
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), "TOTAL CON SALDO DE BALANCE 1.9")
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), rf.SaldoInicialEEEBN+rf.TotalRefAbonosEEEBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("C%d", row), rf.SaldoBalanceBN+rf.TotalIngresosBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("D%d", row), -rf.TotalSalidaTrasladoYGBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("E%d", row), -rf.TotalOtrosGastosDirectosBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("F%d", row), rf.SaldoFinalBN)
		_ = f.SetCellValue(sh, fmt.Sprintf("G%d", row), rf.TotalDiferenciaPuenteYG)
		_ = f.SetCellValue(sh, fmt.Sprintf("H%d", row), rf.TotalEntradaTrasladoYGCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("I%d", row), rf.TotalDepositosDirectosCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("J%d", row), rf.SaldoBalanceCUT+rf.TotalInteresesAjustesCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("K%d", row), rf.SaldoBalanceCUT+rf.TotalIngresosCUTSIAF)
		_ = f.SetCellValue(sh, fmt.Sprintf("L%d", row), rf.TotalRefTechosCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("M%d", row), -rf.TotalGastosGiradosCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("N%d", row), rf.SaldoFinalCUT)
		_ = f.SetCellValue(sh, fmt.Sprintf("O%d", row), rf.TotalRecursosConSaldoBal)
		_ = f.SetCellValue(sh, fmt.Sprintf("P%d", row), rf.SaldoFinalConsolidado)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("P%d", row), estiloTot)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), estiloMes)

		widths := map[string]float64{
			"A": 26, "B": 15, "C": 16, "D": 16, "E": 15, "F": 16,
			"G": 15, "H": 16, "I": 16, "J": 15, "K": 16, "L": 15, "M": 16, "N": 16,
			"O": 17, "P": 17,
		}
		for c, wd := range widths {
			_ = f.SetColWidth(sh, c, c, wd)
		}
	}

	return f.Write(w)
}
