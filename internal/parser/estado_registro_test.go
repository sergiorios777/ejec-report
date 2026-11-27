package parser

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestEstRegistroOptimizacionYSoloAX(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Encabezados fila 8 (estructura Formato A)
	headers := map[string]string{
		"A8":  "Expediente SIAF",
		"B8":  "Año Ejec",
		"C8":  "Mes Proceso",
		"F8":  "Tipo Operación",
		"L8":  "Fase",
		"R8":  "RB",
		"Y8":  "TR",
		"AH8": "Clasificación",
		"AI8": "Sec. Func.",
		"AR8": "Monto S/.",
		"AV8": "Est Registro",
		"AW8": "Certificado",
		"AX8": "Certificado Secuencia",
		"BN8": "Estado Envío",
	}
	for cell, val := range headers {
		f.SetCellValue(sheet, cell, val)
	}

	type rowDef struct {
		exp, mes, fase, rb, tr, clasif, monto, estReg, estEnv string
	}

	filas := []rowDef{
		// Exp 365 (Mixto A + V): Compromiso 20,000 (A), Devengado 20,000 (A), Girado 18,000 (A) + 2,000 (V)
		{"0000000365", "11", "C", "07", "A", "2.3.1.5.1.2", "20000.00", "A", "A"},
		{"0000000365", "11", "D", "07", "A", "2.3.1.5.1.2", "20000.00", "A", "A"},
		{"0000000365", "11", "G", "07", "A", "2.3.1.5.1.2", "18000.00", "A", "A"},
		{"0000000365", "11", "G", "07", "A", "2.3.1.5.1.2", "2000.00", "V", "T"},

		// Exp 888 (Estado X - Aprobado con anulación en verificación): debe conservarse en A/X
		{"0000000888", "11", "C", "08", "7", "2.3.2.7.11.99", "5000.00", "X", "A"},
		{"0000000888", "11", "D", "08", "7", "2.3.2.7.11.99", "5000.00", "X", "A"},
		{"0000000888", "11", "G", "08", "7", "2.3.2.7.11.99", "5000.00", "X", "A"},

		// Exp 901 (100% en V): presente en prospectivo, excluido en solo_ax
		{"0000000901", "11", "C", "09", "7", "2.3.1.1.1.1", "1500.00", "V", "V"},
		{"0000000901", "11", "D", "09", "7", "2.3.1.1.1.1", "1500.00", "V", "V"},
		{"0000000901", "11", "G", "09", "7", "2.3.1.1.1.1", "1500.00", "V", "V"},

		// Filas que DEBEN rechazarse en seguimiento presupuestal (D, R, I, P, B),
		// mientras que B en Fase G SÍ se conserva en Libro Auxiliar (pero D, R, I, P se rechazan en ambos)
		{"0000000991", "11", "G", "07", "A", "2.3.1.5.1.2", "999.00", "D", ""},
		{"0000000992", "11", "G", "07", "A", "2.3.1.5.1.2", "888.00", "R", "R"},
		{"0000000993", "11", "G", "07", "A", "2.3.1.5.1.2", "777.00", "I", "A"},
		{"0000000994", "11", "G", "07", "A", "2.3.1.5.1.2", "666.00", "P", "P"},
		{"0000000995", "11", "G", "08", "0", "2.3.1.5.1.2", "555.00", "B", "T"},
	}

	for idx, r := range filas {
		row := 9 + idx
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), r.exp)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), "2026")
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), r.mes)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "N")
		f.SetCellValue(sheet, fmt.Sprintf("L%d", row), r.fase)
		f.SetCellValue(sheet, fmt.Sprintf("R%d", row), r.rb)
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", row), r.tr)
		f.SetCellValue(sheet, fmt.Sprintf("AH%d", row), r.clasif)
		f.SetCellValue(sheet, fmt.Sprintf("AI%d", row), "0010")
		f.SetCellValue(sheet, fmt.Sprintf("AR%d", row), r.monto)
		f.SetCellValue(sheet, fmt.Sprintf("AV%d", row), r.estReg)
		f.SetCellValue(sheet, fmt.Sprintf("AW%d", row), "120")
		f.SetCellValue(sheet, fmt.Sprintf("AX%d", row), "1")
		f.SetCellValue(sheet, fmt.Sprintf("BN%d", row), r.estEnv)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error generando Excel de prueba: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test_estados.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}

	// 1. Verificar descartes presupuestales: D, R, I, P y B = 5 filas descartadas
	if resumen.FilasDescartadasDR != 5 {
		t.Errorf("FilasDescartadasDR = %d; se esperaban 5 (D, R, I, P, B)", resumen.FilasDescartadasDR)
	}

	// 2. Verificar Libro Auxiliar (Fase G): debe contener A (18000), V (2000), X (5000), V (1500) y B (555) = 5 movimientos;
	// nunca D, R, I ni P.
	if len(resumen.MovimientosLibro) != 5 {
		t.Fatalf("MovimientosLibro = %d; se esperaban 5 (A, V, X, V, B)", len(resumen.MovimientosLibro))
	}
	foundB := false
	for _, m := range resumen.MovimientosLibro {
		if m.EstRegistro == "D" || m.EstRegistro == "R" || m.EstRegistro == "I" || m.EstRegistro == "P" {
			t.Errorf("Libro Auxiliar no debe contener estado %s (exp %s)", m.EstRegistro, m.Expediente)
		}
		if m.EstRegistro == "B" && math.Abs(m.Monto-555.00) < 0.01 {
			foundB = true
		}
	}
	if !foundB {
		t.Errorf("Libro Auxiliar debía conservar el movimiento con Est Registro = 'B' (S/. 555.00)")
	}

	// 3. Verificar modo Prospectivo ("todos") vs modo "solo_ax" en FiltrarItems
	itemsTodos := FiltrarItems(resumen.Items, FiltroConsulta{TipoSaldo: "todos", EstadoEnvio: "todos"})
	if len(itemsTodos) != 3 {
		t.Fatalf("itemsTodos = %d; se esperaban 3 (365, 888, 901)", len(itemsTodos))
	}

	itemsAX := FiltrarItems(resumen.Items, FiltroConsulta{TipoSaldo: "todos", EstadoEnvio: "solo_ax"})
	if len(itemsAX) != 2 {
		t.Fatalf("itemsAX = %d; se esperaban 2 (365 con montos AX y 888 en X; 901 excluido)", len(itemsAX))
	}

	// En modo "solo_ax", Exp 365 debe mostrar Girado = 18,000 y Saldo D-G = 2,000 (con diferencia D>G = true)
	var exp365AX, exp888AX *OperacionSIAF
	for _, it := range itemsAX {
		if it.Expediente == "0000000365" {
			exp365AX = it
		}
		if it.Expediente == "0000000888" {
			exp888AX = it
		}
	}
	if exp365AX == nil {
		t.Fatalf("Exp 365 no encontrado en itemsAX")
	}
	if exp365AX.Compromiso != 20000 || exp365AX.Devengado != 20000 || exp365AX.Girado != 18000 || exp365AX.SaldoDevGir != 2000 || !exp365AX.TieneDiferenciaDevGir {
		t.Errorf("Exp 365 en solo_ax incorrecto: C=%.2f D=%.2f G=%.2f SaldoDG=%.2f FlagDG=%v",
			exp365AX.Compromiso, exp365AX.Devengado, exp365AX.Girado, exp365AX.SaldoDevGir, exp365AX.TieneDiferenciaDevGir)
	}
	if exp888AX == nil || exp888AX.Girado != 5000 {
		t.Errorf("Exp 888 (Estado X) debía conservarse íntegro en solo_ax: %+v", exp888AX)
	}

	// Filtrando por saldo D>G en modo prospectivo vs solo_ax:
	// En prospectivo 365 ya está girado al 100% (18k A + 2k V = 20k -> saldo 0), en solo_ax tiene saldo D>G de 2,000!
	conSaldoDGProspectivo := FiltrarItems(resumen.Items, FiltroConsulta{TipoSaldo: "d_gt_g", EstadoEnvio: "todos"})
	if len(conSaldoDGProspectivo) != 0 {
		t.Errorf("En prospectivo Exp 365 tiene saldo D-G = 0, pero devolvió %d items", len(conSaldoDGProspectivo))
	}
	conSaldoDGAX := FiltrarItems(resumen.Items, FiltroConsulta{TipoSaldo: "d_gt_g", EstadoEnvio: "solo_ax"})
	if len(conSaldoDGAX) != 1 || conSaldoDGAX[0].Expediente != "0000000365" {
		t.Errorf("En solo_ax Exp 365 debe aparecer con saldo D>G pendiente (S/. 2,000), obtuvo: %+v", conSaldoDGAX)
	}
}
