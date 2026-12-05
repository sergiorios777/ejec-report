package libroauxiliar

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

func strPtr(s string) *string {
	return &s
}

// FormatearDetalleConEtiquetas construye el texto multilínea del detalle agregando etiquetas y fecha SIAF original cuando corresponde
func FormatearDetalleConEtiquetas(f *FilaLibroAuxiliar) string {
	if f.EsSaldoInicial {
		return f.Detalle
	}
	if f.FuenteSaldoInicial == FuenteSaldoInicialOficialCUT || f.FuenteSaldoInicial == FuenteSaldoInicialManual {
		return f.Detalle
	}

	var badges []string
	if f.EsEstadoDistintoA {
		badges = append(badges, fmt.Sprintf("[EST. REG: %s]", f.EstRegistro))
	}
	if f.EsSaldoBalance {
		if f.FechaSIAFOriginal != "" {
			badges = append(badges, fmt.Sprintf("[SALDO BALANCE 1.9 - Fecha SIAF: %s]", f.FechaSIAFOriginal))
		} else {
			badges = append(badges, "[SALDO BALANCE 1.9]")
		}
		if f.FuenteSaldoInicial == FuenteSaldoInicialFormatoB {
			badges = append(badges, "[FORMATO B]")
		}
	}
	if f.EsSinClasificador {
		badges = append(badges, "[SIN CLASIF.]")
	}

	detBase := strings.ReplaceAll(f.Detalle, " | ", "\n")
	if len(badges) == 0 {
		return detBase
	}
	if detBase == "" {
		return strings.Join(badges, " ")
	}
	return strings.Join(badges, " ") + "\n" + detBase
}

// ExportarLibroAuxiliarExcel genera un archivo Excel (.xlsx) monocromático con negritas para resaltar y columna Detalle multilínea
func ExportarLibroAuxiliarExcel(data *ReporteLibroAuxiliarData, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Libro Auxiliar SIAF"
	f.SetSheetName(f.GetSheetName(0), sheet)

	bordeDelgado := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	bordeCabecera := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 2},
		{Type: "bottom", Color: "000000", Style: 2},
	}
	bordeTotales := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 2},
		{Type: "bottom", Color: "000000", Style: 6}, // Doble línea inferior contable
	}

	// Estilos monocromáticos (solo negro #000000 sobre blanco, diferenciando con negritas)
	styleTitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 13, Color: "000000"},
	})
	styleSubtitulo, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Italic: true, Size: 9, Color: "000000"},
	})
	styleHeader, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Border:    bordeCabecera,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})

	// Filas regulares (sin negrita)
	styleNormalCenter, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleNormalLeftMulti, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	styleNormalMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: false, Size: 8.5, Color: "000000"},
		Border:       bordeDelgado,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	// Filas resaltadas en NEGRITA (Saldo Inicial, Saldo de Balance 1.9, Est Registro != 'A')
	styleBoldCenter, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleBoldLeftMulti, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	styleBoldMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 8.5, Color: "000000"},
		Border:       bordeDelgado,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	// Estilos de Totales y Resumen Analítico (Monocromático en Negrita)
	styleTotalesLabel, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9.5, Color: "000000"},
		Border:    bordeTotales,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	styleTotalesMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9.5, Color: "000000"},
		Border:       bordeTotales,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})
	styleResumenBanner, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9.5, Color: "000000"},
		Border:    bordeCabecera,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	styleResumenLabel, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 9, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	styleResumenLabelBold, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Border:    bordeDelgado,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	styleResumenMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Color: "000000"},
		Border:       bordeDelgado,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00"),
	})

	// Títulos principales
	f.SetCellValue(sheet, "A1", "LIBRO AUXILIAR SIAF - MOVIMIENTOS CRONOLÓGICOS DE INGRESOS (FASE R) Y GASTOS (FASE G)")
	f.SetCellStyle(sheet, "A1", "A1", styleTitulo)

	anoDesc := data.AnoEje
	if anoDesc == "" {
		anoDesc = "Todos"
	}
	modoDesc := "Detallado por Clasificador"
	if data.ModoVista == "consolidado" {
		modoDesc = "Consolidado por Documento B"
	}
	sub := fmt.Sprintf("Ejercicio Fiscal: %s | Mes: %s | Vista: %s | Emitido: %s",
		anoDesc, data.NombreMes, modoDesc, time.Now().Format("02/01/2006 15:04:05"))
	if data.FiltroDesc != "" {
		sub += " | " + data.FiltroDesc
	}
	f.SetCellValue(sheet, "A2", sub)
	f.SetCellStyle(sheet, "A2", "A2", styleSubtitulo)

	// Encabezados en fila 4
	headers := []string{
		"N° Orden",
		"Fecha",
		"Exp. SIAF",
		"Cuenta SIAF",
		"RB / TR",
		"Clasificador",
		"Tipo de Giro",
		"Detalle (Doc. B / Proveedor / Beneficiario)",
		"Ingreso (S/.)",
		"Salida (S/.)",
		"Saldo (S/.)",
	}

	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 4)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, styleHeader)
	}
	f.SetRowHeight(sheet, 4, 24)

	row := 5
	for _, it := range data.Items {
		tipoGiroStr := it.TipoGiro
		if it.EsEstadoDistintoA {
			tipoGiroStr = fmt.Sprintf("%s (Est:%s)", it.TipoGiro, it.EstRegistro)
		}

		detTexto := FormatearDetalleConEtiquetas(it)

		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), it.NumeroOrden)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), it.Fecha)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), it.Expediente)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), it.CuentaSIAF)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), it.RubroTR)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), it.Clasificador)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), tipoGiroStr)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), detTexto)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), it.Ingreso)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), it.Salida)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", row), it.Saldo)

		stCenter := styleNormalCenter
		stLeft := styleNormalLeftMulti
		stMonto := styleNormalMonto

		if it.DebeResaltarNegrita() {
			stCenter = styleBoldCenter
			stLeft = styleBoldLeftMulti
			stMonto = styleBoldMonto
		}

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), stCenter)
		f.SetCellStyle(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), stLeft)
		f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("K%d", row), stMonto)

		// Ajustar alto de la fila según cantidad de líneas en Detalle
		numLineas := strings.Count(detTexto, "\n") + 1
		f.SetRowHeight(sheet, row, float64(numLineas)*14.5+4)

		row++
	}

	// Fila de TOTAL GENERAL
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "TOTAL GENERAL DEL PERIODO")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), styleTotalesLabel)

	f.SetCellValue(sheet, fmt.Sprintf("I%d", row), data.TotalIngresos)
	f.SetCellValue(sheet, fmt.Sprintf("J%d", row), data.TotalSalidas)
	f.SetCellValue(sheet, fmt.Sprintf("K%d", row), data.SaldoFinal)
	f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("K%d", row), styleTotalesMonto)
	f.SetRowHeight(sheet, row, 22)

	// Bloque de Resumen Analítico
	row += 2
	f.MergeCell(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("K%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "RESUMEN ANALÍTICO Y CONTROL DEL LIBRO AUXILIAR SIAF")
	f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("K%d", row), styleResumenBanner)
	f.SetRowHeight(sheet, row, 20)
	row++

	type resumenFila struct {
		label string
		monto float64
		bold  bool
	}
	var resumenFilas []resumenFila
	if data.TieneSaldoInicial {
		resumenFilas = append(resumenFilas, resumenFila{
			label: "(+) Saldo Final Acumulado del Mes Anterior (Saldo Inicial)",
			monto: data.SaldoInicialMesAnterior,
			bold:  true,
		})
	}
	labelSB := fmt.Sprintf("(+) Ingresos por Saldo de Balance - Genérica 1.9 (%d reg.)", data.CountSaldoBalance)
	if data.FuenteSaldoInicialDesc != "" && data.FuenteSaldoInicialDesc != "Formato B 1.9" {
		labelSB = fmt.Sprintf("(+) Saldo Inicial de Apertura — %s (%d reg.)", data.FuenteSaldoInicialDesc, data.CountSaldoBalance)
	}
	resumenFilas = append(resumenFilas,
		resumenFila{"(+) Ingresos Operativos y Financieros del Periodo (Excluye Saldo Inicial / Balance)", data.TotalIngresosOperativos, false},
		resumenFila{labelSB, data.TotalIngresosSaldoBalance, true},
		resumenFila{"(=) Total General de Ingresos del Periodo (Formato B - Fase R / Apertura)", data.TotalIngresos, true},
		resumenFila{"(-) Total General de Salidas / Giros del Periodo (Formato A - Fase G)", data.TotalSalidas, true},
		resumenFila{"(=) Saldo Final Acumulado (Con Saldo Inicial / Balance)", data.SaldoFinal, true},
		resumenFila{"(=) Saldo Operativo Neto (Sin Saldo Inicial / Balance)", data.SaldoOperativo, false},
	)

	for _, rf := range resumenFilas {
		f.MergeCell(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("I%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), rf.label)
		if rf.bold {
			f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("I%d", row), styleResumenLabelBold)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("I%d", row), styleResumenLabel)
		}

		f.MergeCell(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("K%d", row))
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), rf.monto)
		f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("K%d", row), styleResumenMonto)
		row++
	}

	// Nota de control de estados != A
	f.MergeCell(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("I%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "Registros con Estado de Registro diferente de 'A' (Resaltados en negrita)")
	f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("I%d", row), styleResumenLabelBold)
	f.MergeCell(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("K%d", row))
	f.SetCellValue(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("%d registro(s)", data.CountEstadoDistintoA))
	f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("K%d", row), styleBoldCenter)

	// Configurar anchos de columnas
	anchos := map[string]float64{
		"A": 10, // N° Orden
		"B": 13, // Fecha
		"C": 14, // Exp. SIAF
		"D": 16, // Cuenta SIAF
		"E": 11, // RB / TR
		"F": 16, // Clasificador
		"G": 14, // Tipo de Giro
		"H": 58, // Detalle (Multilínea)
		"I": 16, // Ingreso
		"J": 16, // Salida
		"K": 16, // Saldo
	}
	for col, wCol := range anchos {
		f.SetColWidth(sheet, col, col, wCol)
	}

	return f.Write(w)
}
