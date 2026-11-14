package flujo

import (
	"bytes"
	"testing"

	"ejec-report/internal/db"
)

func TestConstruirMatrizFlujo(t *testing.T) {
	// 1. Datos mock de ingresos:
	// - Saldo de balance inicial 'S' de 50000 para Rubro 08, TR 0, corriente
	// - Ingreso operacional en Enero: 10000 (corriente)
	// - Ingreso operacional en Febrero: 15000 (capital, proyectado)
	// - Ingreso operacional en Marzo: 5000 (deuda)
	ingresos := []*db.ItemIngresoFlujo{
		{
			Mes:          0, // Saldo balance no tiene mes o mes 0/1
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "S",
			EsProyectado: false,
			Categoria:    "corriente",
			Monto:        50000.0,
		},
		{
			Mes:          1,
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "I",
			EsProyectado: false,
			Categoria:    "corriente",
			Monto:        10000.0,
		},
		{
			Mes:          2,
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "I",
			EsProyectado: true,
			Categoria:    "capital",
			Monto:        15000.0,
		},
		{
			Mes:          3,
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "I",
			EsProyectado: false,
			Categoria:    "deuda",
			Monto:        5000.0,
		},
	}

	// 2. Datos mock de gastos:
	// - Enero: 8000 en corriente
	// - Febrero: 12000 en capital
	// - Marzo: 6000 en deuda (aquí gasto marzo 6000 > ingreso marzo 5000, pero acumulado no hay déficit)
	gastos := []*db.ItemGastoFlujo{
		{
			Mes:         1,
			Rubro:       "08",
			TipoRecurso: "0",
			NombreRubro: "IMPUESTOS MUNICIPALES",
			Categoria:   "corriente",
			Fase:        "G",
			Monto:       8000.0,
		},
		{
			Mes:         2,
			Rubro:       "08",
			TipoRecurso: "0",
			NombreRubro: "IMPUESTOS MUNICIPALES",
			Categoria:   "capital",
			Fase:        "G",
			Monto:       12000.0,
		},
		{
			Mes:         3,
			Rubro:       "08",
			TipoRecurso: "0",
			NombreRubro: "IMPUESTOS MUNICIPALES",
			Categoria:   "deuda",
			Fase:        "G",
			Monto:       6000.0,
		},
	}

	filtro := FiltroFlujo{
		AnoEje:    "2026",
		MesLimite: 12,
		FaseGasto: "G",
	}

	matriz := ConstruirMatrizFlujo(ingresos, gastos, filtro)

	if matriz == nil {
		t.Fatalf("Esperaba matriz no nula")
	}

	// Verificación de Liquidez Inicial (Saldo de balance 'S')
	if matriz.LiquidezInicial != 50000.0 {
		t.Errorf("Liquidez inicial esperada 50000.0, obtenida: %.2f", matriz.LiquidezInicial)
	}

	// Verificación de Ingresos: total general debe ser 10000 + 15000 + 5000 = 30000 (el saldo de balance no se suma a ingresos operativos)
	if matriz.Ingresos.TotalGeneral != 30000.0 {
		t.Errorf("Total ingresos esperado 30000.0, obtenido: %.2f", matriz.Ingresos.TotalGeneral)
	}

	// Verificación de Gastos: total general debe ser 8000 + 12000 + 6000 = 26000
	if matriz.Gastos.TotalGeneral != 26000.0 {
		t.Errorf("Total gastos esperado 26000.0, obtenido: %.2f", matriz.Gastos.TotalGeneral)
	}

	// Verificación de Saldos mensuales:
	// Mes 1 (Ene): 10000 - 8000 = +2000
	// Mes 2 (Feb): 15000 - 12000 = +3000
	// Mes 3 (Mar): 5000 - 6000 = -1000
	if matriz.Saldos.Totales[0] != 2000.0 {
		t.Errorf("Saldo Enero esperado 2000.0, obtenido: %.2f", matriz.Saldos.Totales[0])
	}
	if matriz.Saldos.Totales[1] != 3000.0 {
		t.Errorf("Saldo Febrero esperado 3000.0, obtenido: %.2f", matriz.Saldos.Totales[1])
	}
	if matriz.Saldos.Totales[2] != -1000.0 {
		t.Errorf("Saldo Marzo esperado -1000.0, obtenido: %.2f", matriz.Saldos.Totales[2])
	}

	// Verificación de Flujo Acumulado (con Liquidez Inicial = 50000):
	// Ene: 50000 + 2000 = 52000
	// Feb: 52000 + 3000 = 55000
	// Mar: 55000 - 1000 = 54000
	if matriz.FlujoAcumulado.Totales[0] != 52000.0 {
		t.Errorf("Flujo Acumulado Enero esperado 52000.0, obtenido: %.2f", matriz.FlujoAcumulado.Totales[0])
	}
	if matriz.FlujoAcumulado.Totales[1] != 55000.0 {
		t.Errorf("Flujo Acumulado Febrero esperado 55000.0, obtenido: %.2f", matriz.FlujoAcumulado.Totales[1])
	}
	if matriz.FlujoAcumulado.Totales[2] != 54000.0 {
		t.Errorf("Flujo Acumulado Marzo esperado 54000.0, obtenido: %.2f", matriz.FlujoAcumulado.Totales[2])
	}
	if matriz.FlujoAcumulado.TotalGeneral != 54000.0 {
		t.Errorf("Flujo Acumulado TotalGeneral esperado 54000.0, obtenido: %.2f", matriz.FlujoAcumulado.TotalGeneral)
	}

	// Verificación de bandera proyectado en la fila de capital (Mes 2)
	var foundCapital bool
	for _, f := range matriz.Ingresos.Filas {
		if f.Categoria == "capital" && !f.EsSubtotal {
			foundCapital = true
			if !f.EsProyectado[1] {
				t.Errorf("Esperaba que Mes 2 en capital tuviera EsProyectado=true")
			}
			if f.EsProyectado[0] {
				t.Errorf("Esperaba que Mes 1 en capital tuviera EsProyectado=false")
			}
		}
	}
	if !foundCapital {
		t.Errorf("No se encontró fila de categoría capital en Ingresos")
	}
}

func TestConstruirMatrizFlujoAlertasDeficit(t *testing.T) {
	// Sin saldo de balance
	// Ingresos en Rubro 09, TR 1, corriente:
	// Mes 1: 5000
	// Mes 2: 2000
	ingresos := []*db.ItemIngresoFlujo{
		{
			Mes:         1,
			Rubro:       "09",
			TipoRecurso: "1",
			Categoria:   "corriente",
			Monto:       5000.0,
		},
		{
			Mes:         2,
			Rubro:       "09",
			TipoRecurso: "1",
			Categoria:   "corriente",
			Monto:       2000.0,
		},
	}

	// Gastos:
	// Mes 1: 4000 (Ingreso acum 5000 >= Gasto acum 4000 -> OK)
	// Mes 2: 4000 (Ingreso acum 7000 < Gasto acum 8000 -> DÉFICIT de 1000)
	gastos := []*db.ItemGastoFlujo{
		{
			Mes:         1,
			Rubro:       "09",
			TipoRecurso: "1",
			Categoria:   "corriente",
			Fase:        "G",
			Monto:       4000.0,
		},
		{
			Mes:         2,
			Rubro:       "09",
			TipoRecurso: "1",
			Categoria:   "corriente",
			Fase:        "G",
			Monto:       4000.0,
		},
	}

	filtro := FiltroFlujo{
		AnoEje:    "2026",
		MesLimite: 2,
		FaseGasto: "G",
	}

	matriz := ConstruirMatrizFlujo(ingresos, gastos, filtro)

	if len(matriz.Alertas) != 1 {
		t.Fatalf("Esperaba exactamente 1 alerta de déficit, obtenidas: %d", len(matriz.Alertas))
	}

	alerta := matriz.Alertas[0]
	if alerta.Mes != 2 {
		t.Errorf("Mes de alerta esperado 2, obtenido: %d", alerta.Mes)
	}
	if alerta.Deficit != 1000.0 {
		t.Errorf("Déficit esperado 1000.0, obtenido: %.2f", alerta.Deficit)
	}
	if alerta.Rubro != "09" || alerta.TipoRecurso != "1" {
		t.Errorf("Rubro/TR inesperado: %s / %s", alerta.Rubro, alerta.TipoRecurso)
	}
}

func TestExportarMatrizFlujoExcel(t *testing.T) {
	ingresos := []*db.ItemIngresoFlujo{
		{
			Mes:          0,
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "S",
			EsProyectado: false,
			Categoria:    "corriente",
			Monto:        20000.0,
		},
		{
			Mes:          1,
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "I",
			EsProyectado: true,
			Categoria:    "corriente",
			Monto:        10000.0,
		},
	}
	gastos := []*db.ItemGastoFlujo{
		{
			Mes:         1,
			Rubro:       "08",
			TipoRecurso: "0",
			NombreRubro: "IMPUESTOS MUNICIPALES",
			Categoria:   "corriente",
			Fase:        "G",
			Monto:       15000.0,
		},
	}

	filtro := FiltroFlujo{
		AnoEje:    "2026",
		MesLimite: 1,
		FaseGasto: "G",
	}

	matriz := ConstruirMatrizFlujo(ingresos, gastos, filtro)
	var buf bytes.Buffer
	err := ExportarMatrizFlujoExcel(matriz, &buf)
	if err != nil {
		t.Fatalf("Error al exportar matriz a Excel: %v", err)
	}

	if buf.Len() < 1000 {
		t.Fatalf("El archivo Excel generado es demasiado pequeño (%d bytes)", buf.Len())
	}
}

func TestExportarMatrizFlujoPDF(t *testing.T) {
	ingresos := []*db.ItemIngresoFlujo{
		{
			Mes:          0,
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "S",
			EsProyectado: false,
			Categoria:    "corriente",
			Monto:        20000.0,
		},
		{
			Mes:          1,
			Rubro:        "08",
			TipoRecurso:  "0",
			NombreRubro:  "IMPUESTOS MUNICIPALES",
			TipoIngreso:  "A",
			EsProyectado: true,
			Categoria:    "corriente",
			Monto:        10000.0,
		},
	}
	gastos := []*db.ItemGastoFlujo{
		{
			Mes:         1,
			Rubro:       "08",
			TipoRecurso: "0",
			NombreRubro: "IMPUESTOS MUNICIPALES",
			Categoria:   "corriente",
			Fase:        "G",
			Monto:       15000.0,
		},
	}

	filtro := FiltroFlujo{
		AnoEje:        "2026",
		MesLimite:     1,
		FaseGasto:     "G",
		FuenteIngreso: "propia",
	}

	matriz := ConstruirMatrizFlujo(ingresos, gastos, filtro)
	var buf bytes.Buffer
	err := ExportarMatrizFlujoPDF(matriz, filtro, &buf)
	if err != nil {
		t.Fatalf("Error al exportar matriz a PDF: %v", err)
	}

	if buf.Len() < 1000 {
		t.Fatalf("El archivo PDF generado es demasiado pequeño (%d bytes)", buf.Len())
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF-")) {
		t.Fatalf("El contenido generado no tiene cabecera %%PDF- válida")
	}
}
