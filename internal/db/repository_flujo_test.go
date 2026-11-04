package db

import (
	"context"
	"path/filepath"
	"testing"

	"ejec-report/internal/ingresos"
	"ejec-report/internal/parser"
)

func TestRepositoryFlujo(t *testing.T) {
	tempPath := filepath.Join(t.TempDir(), "test_repo_flujo.db")
	database, err := Conectar(tempPath)
	if err != nil {
		t.Fatalf("error conectando a bd de prueba: %v", err)
	}
	defer database.Close()
	repo := NewRepository(database)
	ctx := context.Background()

	// 1. Guardar ingresos municipales de prueba
	itemsIngresos := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			Rubro:               "08",
			TipoRecurso:         "0",
			RecursoMEF:          "000",
			Origen:              "CUT",
			TipoIngreso:         "S", // Saldo de balance
			MontoAcreditado:     50000.0,
			PorcentajeCorriente: 100.0,
			MontoCorriente:      50000.0,
			EsProyectado:        false,
		},
		{
			AnoEje:              "2026",
			Mes:                 1,
			Rubro:               "08",
			TipoRecurso:         "0",
			RecursoMEF:          "001",
			Origen:              "CUT",
			TipoIngreso:         "I",
			MontoAcreditado:     10000.0,
			PorcentajeCorriente: 60.0,
			PorcentajeCapital:   30.0,
			PorcentajeDeuda:     10.0,
			MontoCorriente:      6000.0,
			MontoCapital:        3000.0,
			MontoDeuda:          1000.0,
			EsProyectado:        false,
		},
		{
			AnoEje:              "2026",
			Mes:                 2,
			Rubro:               "08",
			TipoRecurso:         "0",
			RecursoMEF:          "002",
			Origen:              "CUT",
			TipoIngreso:         "I",
			MontoAcreditado:     20000.0,
			PorcentajeCapital:   100.0,
			MontoCapital:        20000.0,
			EsProyectado:        true,
		},
	}
	if _, err := repo.GuardarOReemplazarIngresos(ctx, itemsIngresos, "reemplazar"); err != nil {
		t.Fatalf("error al guardar ingresos: %v", err)
	}

	// 2. Guardar gastos mensuales de prueba en formato A
	resumenSIAF := &parser.ResumenSIAF{
		NombreArchivo: "prueba_flujo.xlsx",
		GastosMensuales: []*parser.GastoMensualItem{
			{
				AnoEje:      "2026",
				Mes:         1,
				Rubro:       "08",
				TipoRecurso: "0",
				Generica:    "2.3",
				Categoria:   "corriente",
				Fase:        "G",
				Monto:       4000.0,
			},
			{
				AnoEje:      "2026",
				Mes:         1,
				Rubro:       "08",
				TipoRecurso: "0",
				Generica:    "2.6",
				Categoria:   "capital",
				Fase:        "G",
				Monto:       2000.0,
			},
			{
				AnoEje:      "2026",
				Mes:         1,
				Rubro:       "08",
				TipoRecurso: "0",
				Generica:    "2.6",
				Categoria:   "capital",
				Fase:        "D",
				Monto:       3500.0,
			},
		},
	}
	if err := repo.GuardarResumen(ctx, resumenSIAF); err != nil {
		t.Fatalf("error al guardar resumen de gastos: %v", err)
	}

	// 3. Consultar Ingresos para Flujo (todos)
	ingFlujo, err := repo.ConsultarIngresosParaFlujo(ctx, "2026", "todos", "todos", "todos")
	if err != nil {
		t.Fatalf("ConsultarIngresosParaFlujo falló: %v", err)
	}
	// Esperamos:
	// - Saldo balance 'S' (corriente: 50000)
	// - Mes 1: corriente (6000), capital (3000), deuda (1000)
	// - Mes 2: capital (20000, proyectado)
	if len(ingFlujo) != 5 {
		t.Fatalf("Esperaba 5 registros desagregados de ingreso, obtuvo %d", len(ingFlujo))
	}

	// 4. Consultar Gastos para Flujo en Fase 'G' (Girado)
	gastosFlujoG, err := repo.ConsultarGastosParaFlujo(ctx, "2026", "todos", "todos", "todos", "G")
	if err != nil {
		t.Fatalf("ConsultarGastosParaFlujo G falló: %v", err)
	}
	// Deben venir 2 registros: 2.3 -> corriente (4000), 2.6 -> capital (2000)
	if len(gastosFlujoG) != 2 {
		t.Fatalf("Esperaba 2 registros de gasto girado, obtuvo %d", len(gastosFlujoG))
	}

	// 5. Consultar Gastos para Flujo en Fase 'D' (Devengado)
	gastosFlujoD, err := repo.ConsultarGastosParaFlujo(ctx, "2026", "todos", "todos", "todos", "D")
	if err != nil {
		t.Fatalf("ConsultarGastosParaFlujo D falló: %v", err)
	}
	// Deben venir 1 registro: 2.6 -> capital (3500)
	if len(gastosFlujoD) != 1 {
		t.Fatalf("Esperaba 1 registro de gasto devengado, obtuvo %d", len(gastosFlujoD))
	}

	// 6. Consultar Años y Rubros/TiposRecurso
	anos, err := repo.ObtenerAnosFlujo(ctx)
	if err != nil {
		t.Fatalf("ObtenerAnosFlujo falló: %v", err)
	}
	if len(anos) != 1 || anos[0] != "2026" {
		t.Errorf("Años inesperados: %v", anos)
	}

	rubros, trs, err := repo.ObtenerRubrosYTiposRecursoFlujo(ctx, "2026")
	if err != nil {
		t.Fatalf("ObtenerRubrosYTiposRecursoFlujo falló: %v", err)
	}
	if len(rubros) != 1 || rubros[0] != "08" {
		t.Errorf("Rubros inesperados: %v", rubros)
	}
	if len(trs) != 1 || trs[0] != "0" {
		t.Errorf("TRs inesperados: %v", trs)
	}
}
