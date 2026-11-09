package ingresos

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

// ExportarIngresosExcel genera un archivo Excel (.xlsx) completo con todos los campos y banderas
func ExportarIngresosExcel(items []*IngresoItem, anoEje string, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Ingresos"
	f.SetSheetName(f.GetSheetName(0), sheet)

	// Estilos generales
	styleHeader, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1E293B"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	styleHeaderMonto, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"0F172A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center", WrapText: true},
	})
	styleHeaderMeta, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"0369A1"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	styleHeaderDist, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"047857"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center", WrapText: true},
	})

	numFmtMonto := "#,##0.00"
	numFmtPct := "0.00"

	styleMonto, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "0F172A"},
		CustomNumFmt: &numFmtMonto,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	styleMontoEmbargado, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "B91C1C", Bold: true},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"FEE2E2"}, Pattern: 1},
		CustomNumFmt: &numFmtMonto,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	styleMontoProyectado, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "B45309", Italic: true},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"FEF3C7"}, Pattern: 1},
		CustomNumFmt: &numFmtMonto,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})

	stylePct, _ := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Color: "334155"},
		CustomNumFmt: &numFmtPct,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	styleTexto, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "0F172A"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	styleCentro, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "0F172A"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleFlagSi, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "B91C1C", Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"FEE2E2"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleFlagProy, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Color: "B45309", Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"FEF3C7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	// Encabezados canónicos (incluyendo Fuente y datos SIAF Año Cta / Bnc / Cta)
	cabeceras := []struct {
		nombre string
		estilo int
		ancho  float64
	}{
		{"Tipo Ingreso", styleHeader, 13},
		{"Año", styleHeader, 10},
		{"Rubro", styleHeader, 10},
		{"Recurso", styleHeader, 12},
		{"TR", styleHeader, 8},
		{"Origen", styleHeader, 10},
		{"Mes", styleHeader, 8},
		{"Monto Autorizado", styleHeaderMonto, 18},
		{"Monto Acreditado", styleHeaderMonto, 18},
		{"Nombre Cuenta", styleHeaderMeta, 30},
		{"Embargado", styleHeaderMeta, 13},
		{"Proyectado", styleHeaderMeta, 13},
		{"% Corriente", styleHeaderDist, 13},
		{"% Capital", styleHeaderDist, 13},
		{"% Deuda", styleHeaderDist, 13},
		{"Ajuste Manual", styleHeaderDist, 14},
		{"Monto Corriente", styleHeaderDist, 18},
		{"Monto Capital", styleHeaderDist, 18},
		{"Monto Deuda", styleHeaderDist, 18},
		{"Fuente", styleHeaderMeta, 14},
		{"Año Cta", styleHeaderMeta, 10},
		{"Bnc", styleHeaderMeta, 10},
		{"Cta", styleHeaderMeta, 10},
	}

	// Configurar ancho de columnas y escribir fila 1 (cabeceras)
	for i, col := range cabeceras {
		colName, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, colName, colName, col.ancho)

		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, col.nombre)
		_ = f.SetCellStyle(sheet, cell, cell, col.estilo)
	}
	_ = f.SetRowHeight(sheet, 1, 26)

	// Llenar registros
	for rIdx, it := range items {
		row := rIdx + 2

		// Formato de banderas
		txtEmb := "NO"
		if it.EstaEmbargado {
			txtEmb = "SI"
		}
		txtProy := "NO"
		if it.EsProyectado {
			txtProy = "SI"
		}
		txtAjuste := "NO"
		if it.EsAjusteManual {
			txtAjuste = "SI"
		}

		// Seleccionar estilo de monto según banderas
		curMontoStyle := styleMonto
		if it.EstaEmbargado {
			curMontoStyle = styleMontoEmbargado
		} else if it.EsProyectado {
			curMontoStyle = styleMontoProyectado
		}

		fuente := it.Fuente
		if fuente == "" {
			fuente = "propia"
		}

		// Col A (1): Tipo Ingreso
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), it.TipoIngreso)
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), styleCentro)

		// Col B (2): Año
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), it.AnoEje)
		f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), styleCentro)

		// Col C (3): Rubro
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), it.Rubro)
		f.SetCellStyle(sheet, fmt.Sprintf("C%d", row), fmt.Sprintf("C%d", row), styleCentro)

		// Col D (4): Recurso MEF
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), it.RecursoMEF)
		f.SetCellStyle(sheet, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), styleCentro)

		// Col E (5): TR
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), it.TipoRecurso)
		f.SetCellStyle(sheet, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), styleCentro)

		// Col F (6): Origen
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), it.Origen)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), styleCentro)

		// Col G (7): Mes
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), it.Mes)
		f.SetCellStyle(sheet, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), styleCentro)

		// Col H (8): Monto Autorizado
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), it.MontoAutorizado)
		f.SetCellStyle(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), curMontoStyle)

		// Col I (9): Monto Acreditado
		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), it.MontoAcreditado)
		f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), curMontoStyle)

		// Col J (10): Nombre Cuenta
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), it.NombreCuenta)
		f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), styleTexto)

		// Col K (11): Embargado
		f.SetCellValue(sheet, fmt.Sprintf("K%d", row), txtEmb)
		if it.EstaEmbargado {
			f.SetCellStyle(sheet, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), styleFlagSi)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), styleCentro)
		}

		// Col L (12): Proyectado
		f.SetCellValue(sheet, fmt.Sprintf("L%d", row), txtProy)
		if it.EsProyectado {
			f.SetCellStyle(sheet, fmt.Sprintf("L%d", row), fmt.Sprintf("L%d", row), styleFlagProy)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("L%d", row), fmt.Sprintf("L%d", row), styleCentro)
		}

		// Col M (13): % Corriente
		f.SetCellValue(sheet, fmt.Sprintf("M%d", row), it.PorcentajeCorriente)
		f.SetCellStyle(sheet, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), stylePct)

		// Col N (14): % Capital
		f.SetCellValue(sheet, fmt.Sprintf("N%d", row), it.PorcentajeCapital)
		f.SetCellStyle(sheet, fmt.Sprintf("N%d", row), fmt.Sprintf("N%d", row), stylePct)

		// Col O (15): % Deuda
		f.SetCellValue(sheet, fmt.Sprintf("O%d", row), it.PorcentajeDeuda)
		f.SetCellStyle(sheet, fmt.Sprintf("O%d", row), fmt.Sprintf("O%d", row), stylePct)

		// Col P (16): Ajuste Manual
		f.SetCellValue(sheet, fmt.Sprintf("P%d", row), txtAjuste)
		f.SetCellStyle(sheet, fmt.Sprintf("P%d", row), fmt.Sprintf("P%d", row), styleCentro)

		// Col Q (17): Monto Corriente
		f.SetCellValue(sheet, fmt.Sprintf("Q%d", row), it.MontoCorriente)
		f.SetCellStyle(sheet, fmt.Sprintf("Q%d", row), fmt.Sprintf("Q%d", row), styleMonto)

		// Col R (18): Monto Capital
		f.SetCellValue(sheet, fmt.Sprintf("R%d", row), it.MontoCapital)
		f.SetCellStyle(sheet, fmt.Sprintf("R%d", row), fmt.Sprintf("R%d", row), styleMonto)

		// Col S (19): Monto Deuda
		f.SetCellValue(sheet, fmt.Sprintf("S%d", row), it.MontoDeuda)
		f.SetCellStyle(sheet, fmt.Sprintf("S%d", row), fmt.Sprintf("S%d", row), styleMonto)

		// Col T (20): Fuente
		f.SetCellValue(sheet, fmt.Sprintf("T%d", row), fuente)
		f.SetCellStyle(sheet, fmt.Sprintf("T%d", row), fmt.Sprintf("T%d", row), styleCentro)

		// Col U (21): Año Cta
		f.SetCellValue(sheet, fmt.Sprintf("U%d", row), it.AnoCta)
		f.SetCellStyle(sheet, fmt.Sprintf("U%d", row), fmt.Sprintf("U%d", row), styleCentro)

		// Col V (22): Bnc
		f.SetCellValue(sheet, fmt.Sprintf("V%d", row), it.Bnc)
		f.SetCellStyle(sheet, fmt.Sprintf("V%d", row), fmt.Sprintf("V%d", row), styleCentro)

		// Col W (23): Cta
		f.SetCellValue(sheet, fmt.Sprintf("W%d", row), it.Cta)
		f.SetCellStyle(sheet, fmt.Sprintf("W%d", row), fmt.Sprintf("W%d", row), styleCentro)

		_ = f.SetRowHeight(sheet, row, 19)
	}

	return f.Write(w)
}
