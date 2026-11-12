package parser

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExtraerGenerica(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"2.3. 1 5. 1 2", "2.3"},
		{"2.3.1.5.1.2", "2.3"},
		{"2.6. 2 2. 2 3", "2.6"},
		{"2.1. 1 1. 1 1", "2.1"},
		{"231512", "2.3"},
		{"", "S/G"},
	}

	for _, tt := range tests {
		got := ExtraerGenerica(tt.input)
		if got != tt.expected {
			t.Errorf("ExtraerGenerica(%q) = %q; esperaba %q", tt.input, got, tt.expected)
		}
	}
}

func TestLimpiarMonto(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"1,234.56", 1234.56},
		{"(123.45)", -123.45},
		{"-450.00", -450.00},
		{"7,955-", -7955.00},
		{"7,955.00-", -7955.00},
		{"S/. 5,000.00", 5000.00},
		{"S/ 300.50", 300.50},
		{"", 0.0},
		{"-", 0.0},
	}

	for _, tt := range tests {
		got := LimpiarMonto(tt.input)
		if got != tt.expected {
			t.Errorf("LimpiarMonto(%q) = %f; esperaba %f", tt.input, got, tt.expected)
		}
	}
}

func TestProcesarFormatoA(t *testing.T) {
	// Crear archivo Excel mockeado en memoria que simula el Formato A real
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Filas 1-7: Títulos y metadatos
	f.SetCellValue(sheet, "A1", "MUNICIPALIDAD DISTRITAL")
	f.SetCellValue(sheet, "A2", "FORMATO A - EJECUCION DE GASTOS")

	// Fila 8: Encabezados reales en columnas correspondientes
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AI8", "Sec. Func.")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "AV8", "Est Registro")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	// Filas 9+: Datos
	// Expediente 100: Compromiso 1000 - 100 (rebaja) = 900, Devengado 600, Girado 400
	// La fila 9 tiene Estado Envío 'V' (Verificado/Vigente)
	f.SetCellValue(sheet, "A9", "100")
	f.SetCellValue(sheet, "B9", "2026")
	f.SetCellValue(sheet, "L9", "COMPROMISO")
	f.SetCellValue(sheet, "R9", "07")
	f.SetCellValue(sheet, "Y9", "00")
	f.SetCellValue(sheet, "AH9", "2.3. 1 5. 1 2")
	f.SetCellValue(sheet, "AI9", "0010")
	f.SetCellValue(sheet, "AR9", "1,000.00")
	f.SetCellValue(sheet, "AV9", "A")
	f.SetCellValue(sheet, "BN9", "V")

	f.SetCellValue(sheet, "A10", "100")
	f.SetCellValue(sheet, "B10", "2026")
	f.SetCellValue(sheet, "L10", "C") // Rebaja negativa
	f.SetCellValue(sheet, "R10", "07")
	f.SetCellValue(sheet, "Y10", "00")
	f.SetCellValue(sheet, "AH10", "2.3. 1 5. 1 2")
	f.SetCellValue(sheet, "AI10", "0010")
	f.SetCellValue(sheet, "AR10", "-100.00")
	f.SetCellValue(sheet, "AV10", "A")
	f.SetCellValue(sheet, "BN10", "A")

	f.SetCellValue(sheet, "A11", "100")
	f.SetCellValue(sheet, "B11", "2026")
	f.SetCellValue(sheet, "L11", "DEVENGADO")
	f.SetCellValue(sheet, "R11", "07")
	f.SetCellValue(sheet, "Y11", "00")
	f.SetCellValue(sheet, "AH11", "2.3. 1 5. 1 2")
	f.SetCellValue(sheet, "AI11", "0010")
	f.SetCellValue(sheet, "AR11", "600.00")
	f.SetCellValue(sheet, "AV11", "A")
	f.SetCellValue(sheet, "BN11", "A")

	f.SetCellValue(sheet, "A12", "100")
	f.SetCellValue(sheet, "B12", "2026")
	f.SetCellValue(sheet, "L12", "GIRADO")
	f.SetCellValue(sheet, "R12", "07")
	f.SetCellValue(sheet, "Y12", "00")
	f.SetCellValue(sheet, "AH12", "2.3. 1 5. 1 2")
	f.SetCellValue(sheet, "AI12", "0010")
	f.SetCellValue(sheet, "AR12", "400.00")
	f.SetCellValue(sheet, "AV12", "A")
	f.SetCellValue(sheet, "BN12", "A")

	// Expediente 200: C = 500, D = 500, G = 500 (sin saldos pendientes, sin estado V)
	f.SetCellValue(sheet, "A13", "200")
	f.SetCellValue(sheet, "B13", "2026")
	f.SetCellValue(sheet, "L13", "C")
	f.SetCellValue(sheet, "R13", "08")
	f.SetCellValue(sheet, "Y13", "01")
	f.SetCellValue(sheet, "AH13", "2.6. 2 2. 2 3")
	f.SetCellValue(sheet, "AI13", "0025")
	f.SetCellValue(sheet, "AR13", "500.00")
	f.SetCellValue(sheet, "AV13", "A")
	f.SetCellValue(sheet, "BN13", "A")

	f.SetCellValue(sheet, "A14", "200")
	f.SetCellValue(sheet, "B14", "2026")
	f.SetCellValue(sheet, "L14", "D")
	f.SetCellValue(sheet, "R14", "08")
	f.SetCellValue(sheet, "Y14", "01")
	f.SetCellValue(sheet, "AH14", "2.6. 2 2. 2 3")
	f.SetCellValue(sheet, "AI14", "0025")
	f.SetCellValue(sheet, "AR14", "500.00")
	f.SetCellValue(sheet, "AV14", "A")
	f.SetCellValue(sheet, "BN14", "A")

	f.SetCellValue(sheet, "A15", "200")
	f.SetCellValue(sheet, "B15", "2026")
	f.SetCellValue(sheet, "L15", "G")
	f.SetCellValue(sheet, "R15", "08")
	f.SetCellValue(sheet, "Y15", "01")
	f.SetCellValue(sheet, "AH15", "2.6. 2 2. 2 3")
	f.SetCellValue(sheet, "AI15", "0025")
	f.SetCellValue(sheet, "AR15", "500.00")
	f.SetCellValue(sheet, "AV15", "A")
	f.SetCellValue(sheet, "BN15", "A")

	// Filas descartadas (Regla 2 Ampliada):
	// 1. Estado Envío 'D' (Descartado)
	f.SetCellValue(sheet, "A16", "100")
	f.SetCellValue(sheet, "B16", "2026")
	f.SetCellValue(sheet, "L16", "C")
	f.SetCellValue(sheet, "R16", "07")
	f.SetCellValue(sheet, "Y16", "00")
	f.SetCellValue(sheet, "AH16", "2.3. 1 5. 1 2")
	f.SetCellValue(sheet, "AR16", "9,999.00")
	f.SetCellValue(sheet, "AV16", "A")
	f.SetCellValue(sheet, "BN16", "D") // Descartado por Estado Envío

	// 2. Estado Envío 'R' (Rechazado)
	f.SetCellValue(sheet, "A17", "200")
	f.SetCellValue(sheet, "B17", "2026")
	f.SetCellValue(sheet, "L17", "C")
	f.SetCellValue(sheet, "R17", "08")
	f.SetCellValue(sheet, "Y17", "01")
	f.SetCellValue(sheet, "AH17", "2.6. 2 2. 2 3")
	f.SetCellValue(sheet, "AR17", "8,888.00")
	f.SetCellValue(sheet, "AV17", "R")
	f.SetCellValue(sheet, "BN17", "R") // Rechazado por Estado Envío y Est Registro

	// 3. Est Registro 'D' con Estado Envío vacío
	f.SetCellValue(sheet, "A18", "100")
	f.SetCellValue(sheet, "B18", "2026")
	f.SetCellValue(sheet, "L18", "C")
	f.SetCellValue(sheet, "R18", "07")
	f.SetCellValue(sheet, "Y18", "00")
	f.SetCellValue(sheet, "AH18", "2.3. 1 5. 1 2")
	f.SetCellValue(sheet, "AR18", "7,777.00")
	f.SetCellValue(sheet, "AV18", "D") // Descartado por Est Registro
	f.SetCellValue(sheet, "BN18", "")  // Estado Envío vacío

	// Fila final de totales (celda combinada AO:AQ con "Total" y valor en AR)
	f.SetCellValue(sheet, "AO19", "Total")
	f.SetCellValue(sheet, "AR19", "30,064.00")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo buffer Excel: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}

	if resumen.TotalExpedientes != 2 {
		t.Fatalf("esperaba 2 operaciones consolidadas, obtuvo %d", resumen.TotalExpedientes)
	}

	if resumen.FilasDescartadasDR != 3 {
		t.Errorf("esperaba 3 filas descartadas con D/R, obtuvo %d", resumen.FilasDescartadasDR)
	}

	if resumen.ConEstadoV != 1 {
		t.Errorf("esperaba 1 expediente con estado V, obtuvo %d", resumen.ConEstadoV)
	}

	// Verificar Expediente 100
	item100 := resumen.Items[0]
	if item100.Expediente != "100" {
		t.Errorf("esperaba primer expediente 100, obtuvo %s", item100.Expediente)
	}
	if item100.Compromiso != 900.00 {
		t.Errorf("exp 100: compromiso = %f; esperaba 900.00", item100.Compromiso)
	}
	if item100.Devengado != 600.00 {
		t.Errorf("exp 100: devengado = %f; esperaba 600.00", item100.Devengado)
	}
	if item100.Girado != 400.00 {
		t.Errorf("exp 100: girado = %f; esperaba 400.00", item100.Girado)
	}
	if item100.SaldoCompDev != 300.00 || !item100.TieneDiferenciaCompDev {
		t.Errorf("exp 100: SaldoCompDev = %f; esperaba 300.00 y bandera true", item100.SaldoCompDev)
	}
	if item100.SaldoDevGir != 200.00 || !item100.TieneDiferenciaDevGir {
		t.Errorf("exp 100: SaldoDevGir = %f; esperaba 200.00 y bandera true", item100.SaldoDevGir)
	}

	// Verificar Expediente 200
	item200 := resumen.Items[1]
	if item200.Expediente != "200" {
		t.Errorf("esperaba segundo expediente 200, obtuvo %s", item200.Expediente)
	}
	if item200.TieneDiferenciaCompDev || item200.TieneDiferenciaDevGir {
		t.Errorf("exp 200 no debería tener diferencias pendientes")
	}

	// Verificar Detalles por Clasificador y Meta
	if len(resumen.Detalles) != 2 {
		t.Fatalf("esperaba 2 registros de detalle, obtuvo %d", len(resumen.Detalles))
	}
	det100 := resumen.Detalles[0]
	if det100.Expediente != "100" || det100.Clasificador != "2.3. 1 5. 1 2" || det100.SecFunc != "0010" {
		t.Errorf("detalle 100 incorrecto: %+v", det100)
	}
	if det100.Monto != 900.00 || det100.Compromiso != 900.00 || det100.Devengado != 600.00 || det100.Girado != 400.00 {
		t.Errorf("montos de detalle 100 incorrectos: %+v", det100)
	}
	if det100.SaldoCompDev != 300.00 || det100.SaldoDevGir != 200.00 {
		t.Errorf("saldos de detalle 100 incorrectos: %+v", det100)
	}

	// Verificar Genéricas detectadas
	if len(resumen.GenericasDisponibles) != 2 {
		t.Errorf("esperaba 2 genéricas disponibles, obtuvo %d", len(resumen.GenericasDisponibles))
	} else {
		if resumen.GenericasDisponibles[0] != "2.3" || resumen.GenericasDisponibles[1] != "2.6" {
			t.Errorf("genéricas detectadas incorrectas: %v", resumen.GenericasDisponibles)
		}
	}

	// Probar FiltrarItems por Genérica
	filtradosGen := FiltrarItems(resumen.Items, FiltroConsulta{Generica: "2.3"})
	if len(filtradosGen) != 1 || filtradosGen[0].Expediente != "100" {
		t.Errorf("FiltrarItems con Generica=2.3 falló: obtuvo %d elementos", len(filtradosGen))
	}

	if !item100.TieneEstadoV {
		t.Errorf("exp 100 debería tener TieneEstadoV=true")
	}
	if item200.TieneEstadoV {
		t.Errorf("exp 200 no debería tener TieneEstadoV=true")
	}

	// Probar FiltrarItems por EstadoEnvio
	filtradosV := FiltrarItems(resumen.Items, FiltroConsulta{EstadoEnvio: "con_v"})
	if len(filtradosV) != 1 || filtradosV[0].Expediente != "100" {
		t.Errorf("FiltrarItems con EstadoEnvio=con_v falló: obtuvo %d elementos", len(filtradosV))
	}

	filtradosSinV := FiltrarItems(resumen.Items, FiltroConsulta{EstadoEnvio: "sin_v"})
	if len(filtradosSinV) != 1 || filtradosSinV[0].Expediente != "200" {
		t.Errorf("FiltrarItems con EstadoEnvio=sin_v falló: obtuvo %d elementos", len(filtradosSinV))
	}

	// Probar ExportarResultadosExcel
	var outBuf bytes.Buffer
	if err := ExportarResultadosExcel(resumen.Items, &outBuf); err != nil {
		t.Errorf("ExportarResultadosExcel falló: %v", err)
	}
	if outBuf.Len() == 0 {
		t.Errorf("el buffer de salida de exportación está vacío")
	}
}

func TestLimpiarMontoDetallado(t *testing.T) {
	casos := []struct {
		nombre   string
		entrada  string
		esperado float64
	}{
		{"Negativo estándar", "-125.00", -125.00},
		{"Negativo entero", "-100", -100.00},
		{"Negativo con espacio tras guión", "- 125.00", -125.00},
		{"Negativo sufijo (SIAF)", "7,955-", -7955.00},
		{"Negativo sufijo con decimales", "7,955.00-", -7955.00},
		{"Negativo sufijo con moneda", "S/. 7,955.00-", -7955.00},
		{"Negativo con moneda S/.", "-S/. 125.00", -125.00},
		{"Moneda S/. antes de guión", "S/. -125.00", -125.00},
		{"Paréntesis contable simple", "(125.00)", -125.00},
		{"Paréntesis con espacios", " (125.00) ", -125.00},
		{"Paréntesis con moneda dentro", "(S/. 125.00)", -125.00},
		{"Positivo estándar", "125.00", 125.00},
		{"Positivo con moneda", "S/. 125.00", 125.00},
		{"Guión solo", "-", 0.0},
		{"Vacío", "", 0.0},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			resultado := LimpiarMonto(c.entrada)
			if resultado != c.esperado {
				t.Errorf("LimpiarMonto(%q) = %f; esperado %f", c.entrada, resultado, c.esperado)
			}
		})
	}
}

func TestExpediente276(t *testing.T) {
	// Simular exactamente las 11 filas del Expediente 276
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Encabezados fila 8
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	filas := []struct {
		fase   string
		monto  string
		estado string
	}{
		// 5 filas Fase C
		{"C", "100", "A"},
		{"C", "-100", "A"},
		{"C", "100", "A"},
		{"C", "-100", ""},
		{"C", "100", ""},
		// 3 filas Fase D
		{"D", "100", "A"},
		{"D", "-100", "A"},
		{"D", "100", "A"},
		// 3 filas Fase G
		{"G", "100", "A"},
		{"G", "-100", "A"},
		{"G", "100", "A"},
	}

	for i, fila := range filas {
		rowIdx := 9 + i
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), "276")
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), "2026")
		f.SetCellValue(sheet, fmt.Sprintf("L%d", rowIdx), fila.fase)
		f.SetCellValue(sheet, fmt.Sprintf("R%d", rowIdx), "07")
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", rowIdx), "A")
		f.SetCellValue(sheet, fmt.Sprintf("AH%d", rowIdx), "2.3.2.1.2.2")
		f.SetCellValue(sheet, fmt.Sprintf("AR%d", rowIdx), fila.monto)
		f.SetCellValue(sheet, fmt.Sprintf("BN%d", rowIdx), fila.estado)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo excel: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test_276.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA error: %v", err)
	}

	if len(resumen.Items) != 1 {
		t.Fatalf("esperaba 1 operación consolidada para el expediente 276, obtuvo %d", len(resumen.Items))
	}

	op := resumen.Items[0]
	t.Logf("Resultado Expediente 276 -> Compromiso: %.2f, Devengado: %.2f, Girado: %.2f, Saldo C-D: %.2f, Saldo D-G: %.2f",
		op.Compromiso, op.Devengado, op.Girado, op.SaldoCompDev, op.SaldoDevGir)

	if op.Compromiso != 100.00 {
		t.Errorf("Compromiso = %.2f; se esperaba 100.00 (5 filas: 100 - 100 + 100 - 100 + 100)", op.Compromiso)
	}
	if op.Devengado != 100.00 {
		t.Errorf("Devengado = %.2f; se esperaba 100.00 (3 filas: 100 - 100 + 100)", op.Devengado)
	}
	if op.Girado != 100.00 {
		t.Errorf("Girado = %.2f; se esperaba 100.00 (3 filas: 100 - 100 + 100)", op.Girado)
	}
	if op.SaldoCompDev != 0.00 || op.TieneDiferenciaCompDev {
		t.Errorf("SaldoCompDev = %.2f, TieneDiferenciaCompDev = %v; se esperaba 0.00 y false", op.SaldoCompDev, op.TieneDiferenciaCompDev)
	}
	if op.SaldoDevGir != 0.00 || op.TieneDiferenciaDevGir {
		t.Errorf("SaldoDevGir = %.2f, TieneDiferenciaDevGir = %v; se esperaba 0.00 y false", op.SaldoDevGir, op.TieneDiferenciaDevGir)
	}
}

func TestExpediente276ArchivoReal(t *testing.T) {
	ruta := "/home/srbonsai/Documentos/temporal/formato_a.xlsx"
	file, err := os.Open(ruta)
	if err != nil {
		t.Skip("Archivo real no disponible, omitiendo prueba de archivo real")
		return
	}
	defer file.Close()

	resumen, err := ProcesarFormatoA(file, "formato_a.xlsx")
	if err != nil {
		t.Fatalf("Error procesando archivo real: %v", err)
	}

	var op276 *OperacionSIAF
	for _, item := range resumen.Items {
		if item.Expediente == "276" || item.Expediente == "0000000276" || strings.TrimLeft(item.Expediente, "0") == "276" {
			op276 = item
			break
		}
	}

	if op276 == nil {
		t.Fatalf("No se encontró el Expediente 276 en el archivo real!")
	}

	t.Logf("Archivo Real -> Exp 276: C=%.2f, D=%.2f, G=%.2f, Saldo C-D=%.2f, Saldo D-G=%.2f",
		op276.Compromiso, op276.Devengado, op276.Girado, op276.SaldoCompDev, op276.SaldoDevGir)

	if op276.Compromiso != 100.00 {
		t.Errorf("Compromiso en archivo real = %.2f; se esperaba 100.00", op276.Compromiso)
	}
	if op276.Devengado != 100.00 {
		t.Errorf("Devengado en archivo real = %.2f; se esperaba 100.00", op276.Devengado)
	}
	if op276.Girado != 100.00 {
		t.Errorf("Girado en archivo real = %.2f; se esperaba 100.00", op276.Girado)
	}
	if op276.SaldoCompDev != 0.00 {
		t.Errorf("Saldo C-D en archivo real = %.2f; se esperaba 0.00", op276.SaldoCompDev)
	}
	if op276.SaldoDevGir != 0.00 {
		t.Errorf("Saldo D-G en archivo real = %.2f; se esperaba 0.00", op276.SaldoDevGir)
	}
}

func TestExpediente754(t *testing.T) {
	// Simular el caso específico del Expediente 754:
	// Fila 1: Fase C, Monto "44,000.00", Estado Envío "A", Sec Est "N"
	// Fila 2: Fase C, Monto "7,955.00-", Estado Envío "A", Sec Est "R"
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Encabezados fila 8
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	// Fila 9: Compromiso 44,000.00
	f.SetCellValue(sheet, "A9", "0000000754")
	f.SetCellValue(sheet, "B9", "2026")
	f.SetCellValue(sheet, "L9", "C")
	f.SetCellValue(sheet, "R9", "07")
	f.SetCellValue(sheet, "Y9", "A")
	f.SetCellValue(sheet, "AH9", "2.3. 2 8. 1 1")
	f.SetCellValue(sheet, "AR9", "44,000.00")
	f.SetCellValue(sheet, "BN9", "A")

	// Fila 10: Rebaja de Compromiso 7,955.00- (Sec Est = R, Estado Envío = A)
	f.SetCellValue(sheet, "A10", "0000000754")
	f.SetCellValue(sheet, "B10", "2026")
	f.SetCellValue(sheet, "L10", "C")
	f.SetCellValue(sheet, "R10", "07")
	f.SetCellValue(sheet, "Y10", "A")
	f.SetCellValue(sheet, "AH10", "2.3. 2 8. 1 1")
	f.SetCellValue(sheet, "AR10", "7,955.00-")
	f.SetCellValue(sheet, "BN10", "A")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo excel: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test_754.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA error: %v", err)
	}

	if len(resumen.Items) != 1 {
		t.Fatalf("esperaba 1 operación consolidada para el expediente 754, obtuvo %d", len(resumen.Items))
	}

	op := resumen.Items[0]
	t.Logf("Resultado Expediente 754 -> Compromiso: %.2f", op.Compromiso)

	if op.Compromiso != 36045.00 {
		t.Errorf("Compromiso = %.2f; se esperaba 36,045.00 (44,000 - 7,955)", op.Compromiso)
	}
}

func TestExpediente754ArchivoReal(t *testing.T) {
	ruta := "/home/srbonsai/Documentos/temporal/formato_a.xlsx"
	file, err := os.Open(ruta)
	if err != nil {
		t.Skip("Archivo real no disponible, omitiendo prueba de archivo real")
		return
	}
	defer file.Close()

	resumen, err := ProcesarFormatoA(file, "formato_a.xlsx")
	if err != nil {
		t.Fatalf("Error procesando archivo real: %v", err)
	}

	var op754 *OperacionSIAF
	for _, item := range resumen.Items {
		if item.Expediente == "754" || item.Expediente == "0000000754" || strings.TrimLeft(item.Expediente, "0") == "754" {
			op754 = item
			break
		}
	}

	if op754 == nil {
		t.Fatalf("No se encontró el Expediente 754 en el archivo real!")
	}

	t.Logf("Archivo Real -> Exp 754: C=%.2f, D=%.2f, G=%.2f, Saldo C-D=%.2f, Saldo D-G=%.2f",
		op754.Compromiso, op754.Devengado, op754.Girado, op754.SaldoCompDev, op754.SaldoDevGir)

	if op754.Compromiso != 36045.00 {
		t.Errorf("Compromiso en archivo real = %.2f; se esperaba 36,045.00 (44,000 - 7,955)", op754.Compromiso)
	}
	if op754.Devengado != 36045.00 {
		t.Errorf("Devengado en archivo real = %.2f; se esperaba 36,045.00", op754.Devengado)
	}
	if op754.Girado != 36045.00 {
		t.Errorf("Girado en archivo real = %.2f; se esperaba 36,045.00", op754.Girado)
	}
	if op754.SaldoCompDev != 0.00 {
		t.Errorf("Saldo C-D en archivo real = %.2f; se esperaba 0.00", op754.SaldoCompDev)
	}
	if op754.SaldoDevGir != 0.00 {
		t.Errorf("Saldo D-G en archivo real = %.2f; se esperaba 0.00", op754.SaldoDevGir)
	}
}

func TestExpedientes4560y112ArchivoReal(t *testing.T) {
	ruta := "/home/srbonsai/Documentos/temporal/formato_a.xlsx"
	file, err := os.Open(ruta)
	if err != nil {
		t.Skip("Archivo real no disponible, omitiendo prueba de archivo real")
		return
	}
	defer file.Close()

	resumen, err := ProcesarFormatoA(file, "formato_a.xlsx")
	if err != nil {
		t.Fatalf("Error procesando archivo real: %v", err)
	}

	var op4560, op112 *OperacionSIAF
	for _, item := range resumen.Items {
		norm := strings.TrimLeft(item.Expediente, "0")
		if norm == "4560" {
			op4560 = item
		}
		if norm == "112" {
			op112 = item
		}
	}

	if op4560 != nil {
		t.Logf("Archivo Real -> Exp 4560: C=%.2f, D=%.2f, G=%.2f, Saldo C-D=%.2f, Saldo D-G=%.2f",
			op4560.Compromiso, op4560.Devengado, op4560.Girado, op4560.SaldoCompDev, op4560.SaldoDevGir)
		if op4560.Girado != -280.00 {
			t.Errorf("Exp 4560 Girado = %.2f; se esperaba -280.00 (descartando fila 71 duplicada con EstReg=D)", op4560.Girado)
		}
	} else {
		t.Errorf("No se encontró el Expediente 4560")
	}

	if op112 != nil {
		t.Logf("Archivo Real -> Exp 112: C=%.2f, D=%.2f, G=%.2f, Saldo C-D=%.2f, Saldo D-G=%.2f",
			op112.Compromiso, op112.Devengado, op112.Girado, op112.SaldoCompDev, op112.SaldoDevGir)
		if op112.Compromiso != 69861.04 || op112.Devengado != 69861.04 || op112.Girado != 69861.04 {
			t.Errorf("Exp 112 valores incorrectos: C=%.2f, D=%.2f, G=%.2f; se esperaba 69861.04", op112.Compromiso, op112.Devengado, op112.Girado)
		}
		if op112.SaldoCompDev != 0.00 || op112.SaldoDevGir != 0.00 {
			t.Errorf("Exp 112 Saldos = C-D: %.2f, D-G: %.2f; se esperaba 0.00", op112.SaldoCompDev, op112.SaldoDevGir)
		}
	} else {
		t.Errorf("No se encontró el Expediente 112")
	}

	if resumen.ConEstadoV != 104 {
		t.Errorf("resumen.ConEstadoV en archivo real = %d; se esperaba 104 (57 con 'V' + 47 con 'F')", resumen.ConEstadoV)
	}

	var op3035 *OperacionSIAF
	for _, item := range resumen.Items {
		norm := strings.TrimLeft(item.Expediente, "0")
		if norm == "3035" {
			op3035 = item
			break
		}
	}
	if op3035 != nil {
		if !op3035.TieneEstadoV || op3035.EstadoVF != "F" {
			t.Errorf("Exp 3035 tiene estado inesperado: TieneEstadoV=%v, EstadoVF=%s; se esperaba true y 'F'", op3035.TieneEstadoV, op3035.EstadoVF)
		}
	} else {
		t.Errorf("No se encontró el Expediente 3035 en el archivo real")
	}
}

func TestFiltrarItemsMultiRubro(t *testing.T) {
	items := []*OperacionSIAF{
		{
			Expediente:             "0000001524",
			Rubro:                  "07",
			TieneDiferenciaCompDev: true,
		},
		{
			Expediente:             "0000001524",
			Rubro:                  "08",
			TieneDiferenciaCompDev: false,
		},
		{
			Expediente:             "0000000999",
			Rubro:                  "07",
			TieneDiferenciaCompDev: false,
		},
	}

	// Filtro con_diferencia: debe devolver ambos rubros del expediente 1524
	filtrados := FiltrarItems(items, FiltroConsulta{TipoSaldo: "con_diferencia"})
	if len(filtrados) != 2 {
		t.Fatalf("esperaba 2 items (ambos rubros de 1524), obtuvo %d", len(filtrados))
	}
	if filtrados[0].Rubro != "07" || filtrados[1].Rubro != "08" {
		t.Errorf("rubros inesperados: %s, %s", filtrados[0].Rubro, filtrados[1].Rubro)
	}

	// Búsqueda por 999: debe devolver 999 aun cuando sus saldos están en cero
	filtrados999 := FiltrarItems(items, FiltroConsulta{TipoSaldo: "con_diferencia", Busqueda: "999"})
	if len(filtrados999) != 1 || filtrados999[0].Expediente != "0000000999" {
		t.Errorf("búsqueda de 999 falló: %+v", filtrados999)
	}
}

func TestRegla2Combinaciones(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Encabezados fila 8
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AI8", "Sec. Func.")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "AV8", "Est Registro")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	casos := []struct {
		estReg    string
		estEnv    string
		monto     string
		descartar bool
	}{
		{"D", "", "100.00", true},   // Descartado por Est Registro (Envío vacío)
		{"R", "", "100.00", true},   // Rechazado por Est Registro (Envío vacío)
		{"D", "R", "100.00", true},  // Descartado por ambos
		{"A", "D", "100.00", true},  // Descartado por Estado Envío
		{"A", "R", "100.00", true},  // Rechazado por Estado Envío
		{"D", "T", "100.00", true},  // Descartado por Est Registro (Envío 'T')
		{"A", "A", "100.00", false}, // Válido A/A
		{"A", "", "50.00", false},   // Válido A/vacío
		{"V", "", "25.00", false},   // Válido V/vacío
	}

	fila := 9
	esperadasDescartadas := 0
	esperadoCompromiso := 0.0

	for _, c := range casos {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", fila), "500")
		f.SetCellValue(sheet, fmt.Sprintf("B%d", fila), "2026")
		f.SetCellValue(sheet, fmt.Sprintf("L%d", fila), "C")
		f.SetCellValue(sheet, fmt.Sprintf("R%d", fila), "07")
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", fila), "00")
		f.SetCellValue(sheet, fmt.Sprintf("AH%d", fila), "2.3. 1 5. 1 2")
		f.SetCellValue(sheet, fmt.Sprintf("AI%d", fila), "0001")
		f.SetCellValue(sheet, fmt.Sprintf("AR%d", fila), c.monto)
		f.SetCellValue(sheet, fmt.Sprintf("AV%d", fila), c.estReg)
		f.SetCellValue(sheet, fmt.Sprintf("BN%d", fila), c.estEnv)

		if c.descartar {
			esperadasDescartadas++
		} else {
			esperadoCompromiso += LimpiarMonto(c.monto)
		}
		fila++
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo buffer Excel: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test_regla2.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}

	if resumen.FilasDescartadasDR != esperadasDescartadas {
		t.Errorf("filas descartadas = %d; se esperaban %d", resumen.FilasDescartadasDR, esperadasDescartadas)
	}

	if len(resumen.Items) != 1 {
		t.Fatalf("esperaba 1 expediente consolidado, obtuvo %d", len(resumen.Items))
	}

	item := resumen.Items[0]
	if item.Compromiso != esperadoCompromiso {
		t.Errorf("compromiso acumulado = %.2f; se esperaba %.2f", item.Compromiso, esperadoCompromiso)
	}
}

func TestRegla3AmpliacionVF(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Encabezados fila 8
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AI8", "Sec. Func.")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "AV8", "Est Registro")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	type filaMock struct {
		exp    string
		estReg string
		estEnv string
	}

	filas := []filaMock{
		{"101", "A", "V"},   // Exp 101: 'V' en Estado Envío -> EstadoVF = "V"
		{"102", "A", "F"},   // Exp 102: 'F' en Estado Envío -> EstadoVF = "F"
		{"103", "F", ""},    // Exp 103: 'F' en Est Registro -> EstadoVF = "F"
		{"104", "V", ""},    // Exp 104: 'V' en Est Registro -> EstadoVF = "V"
		{"105", "A", "V"},   // Exp 105: 'V' en una fila...
		{"105", "F", "F"},   // ... y 'F' en otra fila -> EstadoVF = "V/F"
		{"106", "A", "A"},   // Exp 106: normal -> EstadoVF = ""
	}

	for idx, fm := range filas {
		r := 9 + idx
		f.SetCellValue(sheet, fmt.Sprintf("A%d", r), fm.exp)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", r), "2026")
		f.SetCellValue(sheet, fmt.Sprintf("L%d", r), "C")
		f.SetCellValue(sheet, fmt.Sprintf("R%d", r), "07")
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", r), "00")
		f.SetCellValue(sheet, fmt.Sprintf("AH%d", r), "2.3. 1 5. 1 2")
		f.SetCellValue(sheet, fmt.Sprintf("AI%d", r), "0001")
		f.SetCellValue(sheet, fmt.Sprintf("AR%d", r), "100.00")
		f.SetCellValue(sheet, fmt.Sprintf("AV%d", r), fm.estReg)
		f.SetCellValue(sheet, fmt.Sprintf("BN%d", r), fm.estEnv)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo buffer: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test_regla3.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}

	// 5 de los 6 expedientes tienen marca V o F
	if resumen.ConEstadoV != 5 {
		t.Errorf("ConEstadoV = %d; se esperaba 5", resumen.ConEstadoV)
	}

	estadosPorExp := make(map[string]string)
	for _, item := range resumen.Items {
		estadosPorExp[item.Expediente] = item.EstadoVF
	}

	casosEsperados := map[string]struct {
		tieneV   bool
		estadoVF string
	}{
		"101": {true, "V"},
		"102": {true, "F"},
		"103": {true, "F"},
		"104": {true, "V"},
		"105": {true, "V/F"},
		"106": {false, ""},
	}

	for exp, esp := range casosEsperados {
		var item *OperacionSIAF
		for _, it := range resumen.Items {
			if it.Expediente == exp {
				item = it
				break
			}
		}
		if item == nil {
			t.Errorf("expediente %s no encontrado", exp)
			continue
		}
		if item.TieneEstadoV != esp.tieneV {
			t.Errorf("exp %s TieneEstadoV = %v; se esperaba %v", exp, item.TieneEstadoV, esp.tieneV)
		}
		if item.EstadoVF != esp.estadoVF {
			t.Errorf("exp %s EstadoVF = %q; se esperaba %q", exp, item.EstadoVF, esp.estadoVF)
		}
	}

	// Probar filtros
	filtradosVF := FiltrarItems(resumen.Items, FiltroConsulta{EstadoEnvio: "con_vf"})
	if len(filtradosVF) != 5 {
		t.Errorf("Filtrar con_vf obtuvo %d items; se esperaban 5", len(filtradosVF))
	}
	filtradosSinVF := FiltrarItems(resumen.Items, FiltroConsulta{EstadoEnvio: "sin_vf"})
	if len(filtradosSinVF) != 1 || filtradosSinVF[0].Expediente != "106" {
		t.Errorf("Filtrar sin_vf falló: %+v", filtradosSinVF)
	}
}

func TestExportarResumenEjecutivoExcel(t *testing.T) {
	mockRes := &ResumenEjecutivoResponse{
		NombreArchivo:     "reporte_test.xlsx",
		TotalCompromiso:   3000.00,
		TotalDevengado:    2500.00,
		TotalGirado:       2000.00,
		TotalSaldoCompDev: 500.00,
		TotalSaldoDevGir:  500.00,
		TotalExpedientes:  15,
		TotalLineas:       2,
		Items: []*ItemResumenEjecutivo{
			{
				AnoEje:           "2026",
				Rubro:            "07",
				TipoRecurso:      "00",
				Generica:         "2.3",
				Compromiso:       1000.00,
				Devengado:        800.00,
				Girado:           600.00,
				SaldoCompDev:     200.00,
				SaldoDevGir:      200.00,
				TotalExpedientes: 5,
			},
			{
				AnoEje:           "2026",
				Rubro:            "08",
				TipoRecurso:      "01",
				Generica:         "2.6",
				Compromiso:       2000.00,
				Devengado:        1700.00,
				Girado:           1400.00,
				SaldoCompDev:     300.00,
				SaldoDevGir:      300.00,
				TotalExpedientes: 10,
			},
		},
	}

	var buf bytes.Buffer
	if err := ExportarResumenEjecutivoExcel(mockRes, &buf); err != nil {
		t.Fatalf("ExportarResumenEjecutivoExcel falló: %v", err)
	}

	if buf.Len() == 0 {
		t.Fatalf("el buffer de salida Excel está vacío")
	}

	// Verificar lectura del archivo generado
	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatalf("error abriendo Excel exportado: %v", err)
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	valA1, _ := f.GetCellValue(sheet, "A1")
	if valA1 != "Año" {
		t.Errorf("celda A1 = %s; esperaba 'Año'", valA1)
	}
	valB1, _ := f.GetCellValue(sheet, "B1")
	if valB1 != "Rubro (RB)" {
		t.Errorf("celda B1 = %s; esperaba 'Rubro (RB)'", valB1)
	}

	// Fila 2: Datos del primer ítem
	valA2, _ := f.GetCellValue(sheet, "A2")
	valB2, _ := f.GetCellValue(sheet, "B2")
	valD2, _ := f.GetCellValue(sheet, "D2")
	if valA2 != "2026" || valB2 != "07" || valD2 != "2.3" {
		t.Errorf("fila 2 incorrecta: A2=%s, B2=%s, D2=%s", valA2, valB2, valD2)
	}

	// Fila 4: Fila de Totales
	valTotal, _ := f.GetCellValue(sheet, "A4")
	if valTotal != "TOTAL GENERAL" {
		t.Errorf("fila 4 A4 = %s; se esperaba 'TOTAL GENERAL'", valTotal)
	}
}

func TestCapturaCertificadoFormatoA(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Fila 8: Encabezados con Certificado en columna AW (48)
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AI8", "Sec. Func.")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "AV8", "Est Registro")
	f.SetCellValue(sheet, "AW8", "Certificado")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	// Fila 9: Expediente 270 con Certificado "0000000203" -> 203
	f.SetCellValue(sheet, "A9", "270")
	f.SetCellValue(sheet, "B9", "2026")
	f.SetCellValue(sheet, "L9", "C")
	f.SetCellValue(sheet, "R9", "08")
	f.SetCellValue(sheet, "Y9", "07")
	f.SetCellValue(sheet, "AH9", "2.3.1.5.1.2")
	f.SetCellValue(sheet, "AI9", "0035")
	f.SetCellValue(sheet, "AR9", "12000.00")
	f.SetCellValue(sheet, "AV9", "A")
	f.SetCellValue(sheet, "AW9", "0000000203")
	f.SetCellValue(sheet, "BN9", "A")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo buffer Excel: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test_cert.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}

	if len(resumen.Detalles) == 0 {
		t.Fatalf("se esperaba al menos 1 detalle")
	}

	det := resumen.Detalles[0]
	if det.Certificado != 203 {
		t.Errorf("Certificado esperado 203, obtenido %d", det.Certificado)
	}
}

func TestParsearListaExpedientes(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		expected []string
	}{
		{"Vacío", "", []string{}},
		{"Espacios", "   ", []string{}},
		{"Un expediente", "270", []string{"270"}},
		{"Varios con espacios", " 270 , 287, 305 ", []string{"270", "287", "305"}},
		{"Duplicados", "270, 287, 270, 305, 287", []string{"270", "287", "305"}},
		{"Más de 10 expedientes", "1,2,3,4,5,6,7,8,9,10,11,12", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParsearListaExpedientes(tt.raw)
			if len(got) != len(tt.expected) {
				t.Fatalf("ParsearListaExpedientes(%q) retornó len %d, esperaba %d: %v", tt.raw, len(got), len(tt.expected), got)
			}
			for i, v := range got {
				if v != tt.expected[i] {
					t.Errorf("índice %d: esperado %q, obtenido %q", i, tt.expected[i], v)
				}
			}
		})
	}
}

func TestNormalizarFecha(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"   ", ""},
		{"15/01/2026", "2026-01-15"},
		{"15/01/2026 10:30:00", "2026-01-15"},
		{"2026-01-15", "2026-01-15"},
		{"15-01-2026", "2026-01-15"},
		{"invalido", ""},
		{"99/99/9999", ""},
	}

	for _, tt := range tests {
		got := NormalizarFecha(tt.input)
		if got != tt.expected {
			t.Errorf("NormalizarFecha(%q) = %q; esperaba %q", tt.input, got, tt.expected)
		}
	}
}

func TestExclusionCerosTCYGS(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Fila 8: Encabezados que incluyen Tipo Op con salto de línea como en SIAF real
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "G8", "Tipo\nOp.")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AI8", "Sec. Func.")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "AV8", "Est Registro")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	casos := []struct {
		exp       string
		tipoOp    string
		clasif    string
		monto     string
		excluir   bool
	}{
		// TC con 0.0.0.0.0.0 -> Excluido
		{"101", "TC", "0.0.0.0.0.0", "500.00", true},
		// YG con 0.0.0.0.0.0 -> Excluido
		{"102", "YG", "0.0.0.0.0.0", "600.00", true},
		// S con 0.0.0.0.0.0 -> Excluido
		{"103", "S", "0.0.0.0.0.0", "700.00", true},
		// S con clasificador presupuestario normal -> Incluido
		{"104", "S", "2.3.1.5.1.2", "800.00", false},
		// N con clasificador presupuestario normal -> Incluido
		{"105", "N", "2.3.1.5.1.2", "900.00", false},
		// N con 0.0.0.0.0.0 (no es TC, YG ni S) -> Incluido
		{"106", "N", "0.0.0.0.0.0", "150.00", false},
	}

	fila := 9
	esperadoCompromiso := 0.0
	for _, c := range casos {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", fila), c.exp)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", fila), "2026")
		f.SetCellValue(sheet, fmt.Sprintf("G%d", fila), c.tipoOp)
		f.SetCellValue(sheet, fmt.Sprintf("L%d", fila), "C")
		f.SetCellValue(sheet, fmt.Sprintf("R%d", fila), "07")
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", fila), "00")
		f.SetCellValue(sheet, fmt.Sprintf("AH%d", fila), c.clasif)
		f.SetCellValue(sheet, fmt.Sprintf("AI%d", fila), "0001")
		f.SetCellValue(sheet, fmt.Sprintf("AR%d", fila), c.monto)
		f.SetCellValue(sheet, fmt.Sprintf("AV%d", fila), "A")
		f.SetCellValue(sheet, fmt.Sprintf("BN%d", fila), "A")

		if !c.excluir {
			esperadoCompromiso += LimpiarMonto(c.monto)
		}
		fila++
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error escribiendo buffer Excel: %v", err)
	}

	resumen, err := ProcesarFormatoA(&buf, "test_exclusion_ceros.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}

	// Verificar que los expedientes excluidos no existan en los ítems
	for _, it := range resumen.Items {
		if it.Expediente == "101" {
			t.Errorf("El expediente 101 (TC, 0.0.0.0.0.0) debía ser excluido pero fue procesado")
		}
		if it.Expediente == "102" {
			t.Errorf("El expediente 102 (YG, 0.0.0.0.0.0) debía ser excluido pero fue procesado")
		}
		if it.Expediente == "103" {
			t.Errorf("El expediente 103 (S, 0.0.0.0.0.0) debía ser excluido pero fue procesado")
		}
	}

	// Verificar detalles
	for _, det := range resumen.Detalles {
		if (det.TipoOperacion == "TC" || det.TipoOperacion == "YG" || det.TipoOperacion == "S") &&
			(det.Clasificador == "0.0.0.0.0.0" || det.Generica == "0.0") {
			t.Errorf("Detalle no debió procesarse: Exp=%s, TipoOp=%s, Clasif=%s", det.Expediente, det.TipoOperacion, det.Clasificador)
		}
	}

	// Verificar total compromiso consolidado
	if resumen.TotalCompromiso != esperadoCompromiso {
		t.Errorf("TotalCompromiso esperado %.2f, obtenido %.2f", esperadoCompromiso, resumen.TotalCompromiso)
	}
}






