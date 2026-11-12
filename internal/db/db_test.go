package db

import (
	"context"
	"path/filepath"
	"testing"

	"ejec-report/internal/ingresos"
	"ejec-report/internal/parser"
)

func TestDatabaseYRepositorio(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_siaf.db")
	database, err := Conectar(tempDB)
	if err != nil {
		t.Fatalf("error al conectar con SQLite: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// 1. Verificar base de datos inicialmente vacía
	tiene, err := repo.TieneDatos(ctx)
	if err != nil {
		t.Fatalf("error verificando datos: %v", err)
	}
	if tiene {
		t.Errorf("la base de datos nueva no debería tener datos")
	}

	// 2. Guardar resumen mockeado
	resumenMock := &parser.ResumenSIAF{
		NombreArchivo:      "ejecucion_2026.xlsx",
		TotalFilasLeidas:   100,
		FilasDescartadasDR: 5,
		ConEstadoV:         1,
		Items: []*parser.OperacionSIAF{
			{
				AnoEje:                 "2026",
				Expediente:             "101",
				Rubro:                  "07",
				TipoRecurso:            "00",
				Generica:               "2.3",
				Compromiso:             1000,
				Devengado:              600,
				Girado:                 400,
				SaldoCompDev:           400,
				SaldoDevGir:            200,
				TieneDiferenciaCompDev: true,
				TieneDiferenciaDevGir:  true,
				TieneEstadoV:           true,
				EstadoVF:               "V",
			},
			{
				AnoEje:                 "2026",
				Expediente:             "202",
				Rubro:                  "08",
				TipoRecurso:            "01",
				Generica:               "2.6",
				Compromiso:             500,
				Devengado:              500,
				Girado:                 500,
				SaldoCompDev:           0,
				SaldoDevGir:            0,
				TieneDiferenciaCompDev: false,
				TieneDiferenciaDevGir:  false,
				TieneEstadoV:           false,
				EstadoVF:               "",
			},
		},
	}

	if err := repo.GuardarResumen(ctx, resumenMock); err != nil {
		t.Fatalf("error guardando resumen en SQLite: %v", err)
	}

	// 3. Verificar que ahora tiene datos
	tiene, err = repo.TieneDatos(ctx)
	if err != nil || !tiene {
		t.Fatalf("se esperaban datos tras GuardarResumen")
	}

	// 4. Obtener resumen y verificar métricas agregadas
	resumenRecuperado, err := repo.ObtenerResumen(ctx)
	if err != nil {
		t.Fatalf("error al obtener resumen: %v", err)
	}

	if resumenRecuperado.TotalExpedientes != 2 {
		t.Errorf("TotalExpedientes = %d; esperaba 2", resumenRecuperado.TotalExpedientes)
	}
	if resumenRecuperado.TotalCompromiso != 1500.0 {
		t.Errorf("TotalCompromiso = %f; esperaba 1500.0", resumenRecuperado.TotalCompromiso)
	}
	if resumenRecuperado.ConDiferenciaCompDev != 1 {
		t.Errorf("ConDiferenciaCompDev = %d; esperaba 1", resumenRecuperado.ConDiferenciaCompDev)
	}
	if resumenRecuperado.ConEstadoV != 1 {
		t.Errorf("ConEstadoV = %d; esperaba 1", resumenRecuperado.ConEstadoV)
	}
	if len(resumenRecuperado.RubrosDisponibles) != 2 {
		t.Errorf("RubrosDisponibles len = %d; esperaba 2", len(resumenRecuperado.RubrosDisponibles))
	}
	if len(resumenRecuperado.GenericasDisponibles) != 2 {
		t.Errorf("GenericasDisponibles len = %d; esperaba 2", len(resumenRecuperado.GenericasDisponibles))
	}

	// 5. Consultar operaciones con filtros
	// Filtro 1: con saldo pendiente
	ops, err := repo.ConsultarOperaciones(ctx, parser.FiltroConsulta{TipoSaldo: "con_diferencia"})
	if err != nil {
		t.Fatalf("error consultando con saldo: %v", err)
	}
	if len(ops) != 1 || ops[0].Expediente != "101" {
		t.Errorf("esperaba 1 operación (101) con saldo, obtuvo %d", len(ops))
	}

	// Filtro 2: por EstadoEnvio 'con_v' y 'con_vf'
	opsV, err := repo.ConsultarOperaciones(ctx, parser.FiltroConsulta{EstadoEnvio: "con_v"})
	if err != nil || len(opsV) != 1 || !opsV[0].TieneEstadoV || opsV[0].EstadoVF != "V" {
		t.Errorf("filtro con_v falló: %+v", opsV)
	}
	opsVF, err := repo.ConsultarOperaciones(ctx, parser.FiltroConsulta{EstadoEnvio: "con_vf"})
	if err != nil || len(opsVF) != 1 || !opsVF[0].TieneEstadoV {
		t.Errorf("filtro con_vf falló: %+v", opsVF)
	}

	// Filtro 3: por Generica '2.6'
	opsGen, err := repo.ConsultarOperaciones(ctx, parser.FiltroConsulta{Generica: "2.6"})
	if err != nil || len(opsGen) != 1 || opsGen[0].Expediente != "202" {
		t.Errorf("filtro generica falló")
	}

	// Filtro 4: Paginación y Totales con ConsultarOperacionesPaginadas
	resPag1, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		TipoSaldo: "todos",
		Pagina:    1,
		PorPagina: 1,
	})
	if err != nil {
		t.Fatalf("error en ConsultarOperacionesPaginadas: %v", err)
	}
	if len(resPag1.Items) != 1 || resPag1.Items[0].Expediente != "101" {
		t.Errorf("página 1 esperaba expediente 101, obtuvo %+v", resPag1.Items)
	}
	if resPag1.Paginacion.TotalRegistros != 2 || resPag1.Paginacion.TotalPaginas != 2 {
		t.Errorf("paginación incorrecta: %+v", resPag1.Paginacion)
	}
	if resPag1.Totales.Compromiso != 1500.00 || resPag1.Totales.Devengado != 1100.00 || resPag1.Totales.Girado != 900.00 {
		t.Errorf("totales incorrectos: %+v", resPag1.Totales)
	}
	if resPag1.Totales.SaldoCompDev != 400.00 || resPag1.Totales.SaldoDevGir != 200.00 {
		t.Errorf("saldos incorrectos: %+v", resPag1.Totales)
	}

	// Página 2
	resPag2, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		TipoSaldo: "todos",
		Pagina:    2,
		PorPagina: 1,
	})
	if err != nil || len(resPag2.Items) != 1 || resPag2.Items[0].Expediente != "202" {
		t.Errorf("página 2 esperaba expediente 202, obtuvo %+v", resPag2)
	}
	if !resPag2.Paginacion.TienePrev || resPag2.Paginacion.TieneNext {
		t.Errorf("banderas de paginación incorrectas en pág 2: %+v", resPag2.Paginacion)
	}

	// 6. Limpiar base de datos
	if err := repo.LimpiarBD(ctx); err != nil {
		t.Fatalf("error limpiando base de datos: %v", err)
	}

	tieneDespues, err := repo.TieneDatos(ctx)
	if err != nil || tieneDespues {
		t.Errorf("se esperaba base de datos vacía tras LimpiarBD")
	}
}

func TestMultiRubroExpediente(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_multirubro.db")
	database, err := Conectar(tempDB)
	if err != nil {
		t.Fatalf("error conectando SQLite: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// Simular Expediente 1524 con 2 rubros:
	// - Rubro 07: C=15000, D=5000, G=5000, Saldo C-D=10000 (Diferencia = true)
	// - Rubro 08: C=5000, D=5000, G=5000, Saldo C-D=0 (Diferencia = false)
	// Y Expediente 999 con 0 diferencias
	resumen := &parser.ResumenSIAF{
		NombreArchivo:    "test.xlsx",
		TotalFilasLeidas: 20,
		Items: []*parser.OperacionSIAF{
			{
				AnoEje:                 "2026",
				Expediente:             "0000001524",
				Rubro:                  "07",
				TipoRecurso:            "A",
				Generica:               "2.3",
				Compromiso:             15000,
				Devengado:              5000,
				Girado:                 5000,
				SaldoCompDev:           10000,
				SaldoDevGir:            0,
				TieneDiferenciaCompDev: true,
			},
			{
				AnoEje:                 "2026",
				Expediente:             "0000001524",
				Rubro:                  "08",
				TipoRecurso:            "7",
				Generica:               "2.3",
				Compromiso:             5000,
				Devengado:              5000,
				Girado:                 5000,
				SaldoCompDev:           0,
				SaldoDevGir:            0,
				TieneDiferenciaCompDev: false,
			},
			{
				AnoEje:                 "2026",
				Expediente:             "0000000999",
				Rubro:                  "07",
				TipoRecurso:            "00",
				Generica:               "2.3",
				Compromiso:             100,
				Devengado:              100,
				Girado:                 100,
				SaldoCompDev:           0,
				SaldoDevGir:            0,
				TieneDiferenciaCompDev: false,
			},
		},
	}

	if err := repo.GuardarResumen(ctx, resumen); err != nil {
		t.Fatalf("error guardando resumen: %v", err)
	}

	// Caso 1: Filtro "con_diferencia" (sin búsqueda de texto)
	// Debe devolver AMBOS rubros del expediente 1524 porque al menos uno tiene saldo pendiente (Opción 2)
	ops, err := repo.ConsultarOperaciones(ctx, parser.FiltroConsulta{TipoSaldo: "con_diferencia"})
	if err != nil {
		t.Fatalf("error consultando con saldo: %v", err)
	}
	if len(ops) != 2 {
		t.Fatalf("esperaba 2 operaciones para el expediente 1524 (rubros 07 y 08), obtuvo %d", len(ops))
	}
	if ops[0].Rubro != "07" || ops[1].Rubro != "08" {
		t.Errorf("orden o rubros incorrectos: ops[0].Rubro=%s, ops[1].Rubro=%s", ops[0].Rubro, ops[1].Rubro)
	}

	// Caso 2: Búsqueda rápida por "1524" con filtro "con_diferencia"
	// Debe devolver ambos rubros (Opción 1 + Opción 2)
	resBusq, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		TipoSaldo: "con_diferencia",
		Busqueda:  "1524",
	})
	if err != nil {
		t.Fatalf("error buscando 1524: %v", err)
	}
	if resBusq.Paginacion.TotalRegistros != 2 {
		t.Errorf("búsqueda de 1524 esperaba 2 registros, obtuvo %d", resBusq.Paginacion.TotalRegistros)
	}
	if resBusq.Totales.Compromiso != 20000.00 || resBusq.Totales.Devengado != 10000.00 {
		t.Errorf("totales de búsqueda incorrectos: C=%.2f, D=%.2f", resBusq.Totales.Compromiso, resBusq.Totales.Devengado)
	}

	// Caso 3: Búsqueda rápida por expediente "999" (cuyos saldos están en cero)
	// Debe encontrarse gracias a la Búsqueda Integral (Opción 1)
	res999, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		TipoSaldo: "con_diferencia",
		Busqueda:  "999",
	})
	if err != nil {
		t.Fatalf("error buscando 999: %v", err)
	}
	if res999.Paginacion.TotalRegistros != 1 {
		t.Errorf("búsqueda de 999 esperaba 1 registro, obtuvo %d", res999.Paginacion.TotalRegistros)
	}
}

func TestExpediente1524EnBDReal(t *testing.T) {
	dbPath := "/home/srbonsai/dev/ejec-report/siaf_datos.db"
	database, err := Conectar(dbPath)
	if err != nil {
		t.Skip("Base de datos real no disponible, omitiendo prueba")
		return
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	tiene, err := repo.TieneDatos(ctx)
	if err != nil || !tiene {
		t.Skip("BD real sin datos, omitiendo prueba")
		return
	}

	// Búsqueda de 1524 con filtro por defecto (con_diferencia)
	res, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		TipoSaldo: "con_diferencia",
		Busqueda:  "1524",
	})
	if err != nil {
		t.Fatalf("error consultando 1524 en BD real: %v", err)
	}

	t.Logf("BD Real -> Búsqueda 1524: Registros=%d, C=%.2f, D=%.2f, G=%.2f",
		res.Paginacion.TotalRegistros, res.Totales.Compromiso, res.Totales.Devengado, res.Totales.Girado)

	if res.Paginacion.TotalRegistros != 2 {
		t.Errorf("esperaba 2 registros para 1524 en BD real, obtuvo %d", res.Paginacion.TotalRegistros)
	}

	for i, it := range res.Items {
		t.Logf("  Fila %d: Exp=%s | RB=%s | TR=%s | Gen=%s | C=%.2f | D=%.2f | G=%.2f | Saldo C-D=%.2f",
			i+1, it.Expediente, it.Rubro, it.TipoRecurso, it.Generica, it.Compromiso, it.Devengado, it.Girado, it.SaldoCompDev)
	}
}

func TestDetalleExpediente(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_detalle.db")
	database, err := Conectar(tempDB)
	if err != nil {
		t.Fatalf("error conectando SQLite: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	resumen := &parser.ResumenSIAF{
		NombreArchivo:    "test.xlsx",
		TotalFilasLeidas: 10,
		Items: []*parser.OperacionSIAF{
			{
				AnoEje:                 "2026",
				Expediente:             "500",
				Rubro:                  "07",
				TipoRecurso:            "00",
				Generica:               "2.3",
				Compromiso:             1200,
				Devengado:              800,
				Girado:                 500,
				SaldoCompDev:           400,
				SaldoDevGir:            300,
				TieneDiferenciaCompDev: true,
				TieneDiferenciaDevGir:  true,
			},
		},
		Detalles: []*parser.DetalleOperacionSIAF{
			{
				AnoEje:                 "2026",
				Expediente:             "500",
				Rubro:                  "07",
				TipoRecurso:            "00",
				Generica:               "2.3",
				Clasificador:           "2.3.1.5.1.2",
				SecFunc:                "0010",
				Monto:                  700,
				Compromiso:             700,
				Devengado:              500,
				Girado:                 300,
				SaldoCompDev:           200,
				SaldoDevGir:            200,
				TieneDiferenciaCompDev: true,
				TieneDiferenciaDevGir:  true,
			},
			{
				AnoEje:                 "2026",
				Expediente:             "500",
				Rubro:                  "08",
				TipoRecurso:            "01",
				Generica:               "2.3",
				Clasificador:           "2.3.2.1.2.2",
				SecFunc:                "0020",
				Monto:                  500,
				Compromiso:             500,
				Devengado:              300,
				Girado:                 200,
				SaldoCompDev:           200,
				SaldoDevGir:            100,
				TieneDiferenciaCompDev: true,
				TieneDiferenciaDevGir:  true,
			},
		},
	}

	if err := repo.GuardarResumen(ctx, resumen); err != nil {
		t.Fatalf("error guardando resumen con detalles: %v", err)
	}

	// 1. Consultar sin filtro de rubro/TR (todos los items del expediente)
	detRespTodos, err := repo.ConsultarDetalleExpediente(ctx, "500", "", "")
	if err != nil {
		t.Fatalf("error consultando detalle general de 500: %v", err)
	}
	if len(detRespTodos.Items) != 2 {
		t.Fatalf("esperaba 2 items sin filtro de rubro, obtuvo %d", len(detRespTodos.Items))
	}
	if detRespTodos.Totales.Monto != 1200.00 {
		t.Errorf("total monto sin filtro = %.2f; esperaba 1200.00", detRespTodos.Totales.Monto)
	}

	// 2. Consultar filtrando por Rubro 07 y TR 00 (Opción A: filtrado por fila)
	detResp07, err := repo.ConsultarDetalleExpediente(ctx, "500", "07", "00")
	if err != nil {
		t.Fatalf("error consultando detalle de 500 con Rubro 07: %v", err)
	}
	if len(detResp07.Items) != 1 {
		t.Fatalf("esperaba 1 item para Rubro 07, obtuvo %d", len(detResp07.Items))
	}
	if detResp07.Rubro != "07" || detResp07.TipoRecurso != "00" {
		t.Errorf("rubro/tr incorrectos: RB=%s, TR=%s", detResp07.Rubro, detResp07.TipoRecurso)
	}
	if detResp07.Totales.Monto != 700.00 || detResp07.Totales.Compromiso != 700.00 || detResp07.Totales.Devengado != 500.00 {
		t.Errorf("totales de Rubro 07 incorrectos: %+v", detResp07.Totales)
	}

	// 3. Consultar filtrando por Rubro 08 y TR 01
	detResp08, err := repo.ConsultarDetalleExpediente(ctx, "500", "08", "01")
	if err != nil {
		t.Fatalf("error consultando detalle de 500 con Rubro 08: %v", err)
	}
	if len(detResp08.Items) != 1 {
		t.Fatalf("esperaba 1 item para Rubro 08, obtuvo %d", len(detResp08.Items))
	}
	if detResp08.Totales.Monto != 500.00 || detResp08.Totales.Devengado != 300.00 {
		t.Errorf("totales de Rubro 08 incorrectos: %+v", detResp08.Totales)
	}

	// 4. Verificar limpieza
	if err := repo.LimpiarBD(ctx); err != nil {
		t.Fatalf("error al limpiar BD: %v", err)
	}

	detRespVacio, err := repo.ConsultarDetalleExpediente(ctx, "500", "", "")
	if err != nil {
		t.Fatalf("error consultando detalle tras limpiar: %v", err)
	}
	if len(detRespVacio.Items) != 0 {
		t.Errorf("se esperaba 0 items tras limpiar BD, obtuvo %d", len(detRespVacio.Items))
	}
}

func TestConsultarResumenEjecutivo(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_resumen_ejecutivo.db")
	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("error conectando a BD: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	resumenMock := &parser.ResumenSIAF{
		NombreArchivo:    "reporte_ejecutivo_prueba.xlsx",
		TotalFilasLeidas: 10,
		Items: []*parser.OperacionSIAF{
			{
				AnoEje:       "2026",
				Expediente:   "101",
				Rubro:        "07",
				TipoRecurso:  "00",
				Generica:     "2.3",
				Compromiso:   1000.00,
				Devengado:    800.00,
				Girado:       600.00,
				SaldoCompDev: 200.00,
				SaldoDevGir:  200.00,
			},
			{
				AnoEje:       "2026",
				Expediente:   "102",
				Rubro:        "07",
				TipoRecurso:  "00",
				Generica:     "2.3",
				Compromiso:   500.00,
				Devengado:    500.00,
				Girado:       400.00,
				SaldoCompDev: 0.00,
				SaldoDevGir:  100.00,
			},
			{
				AnoEje:       "2026",
				Expediente:   "103",
				Rubro:        "08",
				TipoRecurso:  "01",
				Generica:     "2.6",
				Compromiso:   2000.00,
				Devengado:    1500.00,
				Girado:       1000.00,
				SaldoCompDev: 500.00,
				SaldoDevGir:  500.00,
			},
		},
	}

	if err := repo.GuardarResumen(ctx, resumenMock); err != nil {
		t.Fatalf("error guardando mock: %v", err)
	}

	resEjec, err := repo.ConsultarResumenEjecutivo(ctx)
	if err != nil {
		t.Fatalf("ConsultarResumenEjecutivo falló: %v", err)
	}

	if resEjec.NombreArchivo != "reporte_ejecutivo_prueba.xlsx" {
		t.Errorf("NombreArchivo = %s; esperaba reporte_ejecutivo_prueba.xlsx", resEjec.NombreArchivo)
	}
	if resEjec.TotalLineas != 2 {
		t.Fatalf("TotalLineas = %d; se esperaban 2 combinaciones agrupadas", resEjec.TotalLineas)
	}
	if resEjec.TotalExpedientes != 3 {
		t.Errorf("TotalExpedientes = %d; se esperaban 3", resEjec.TotalExpedientes)
	}

	// Totales generales
	if resEjec.TotalCompromiso != 3500.00 {
		t.Errorf("TotalCompromiso = %.2f; se esperaba 3500.00", resEjec.TotalCompromiso)
	}
	if resEjec.TotalDevengado != 2800.00 {
		t.Errorf("TotalDevengado = %.2f; se esperaba 2800.00", resEjec.TotalDevengado)
	}
	if resEjec.TotalGirado != 2000.00 {
		t.Errorf("TotalGirado = %.2f; se esperaba 2000.00", resEjec.TotalGirado)
	}
	if resEjec.TotalSaldoCompDev != 700.00 {
		t.Errorf("TotalSaldoCompDev = %.2f; se esperaba 700.00", resEjec.TotalSaldoCompDev)
	}
	if resEjec.TotalSaldoDevGir != 800.00 {
		t.Errorf("TotalSaldoDevGir = %.2f; se esperaba 800.00", resEjec.TotalSaldoDevGir)
	}

	// Verificar fila 1 (Rubro 07 / TR 00 / Gen 2.3): suma de exp 101 y 102
	item07 := resEjec.Items[0]
	if item07.Rubro != "07" || item07.TipoRecurso != "00" || item07.Generica != "2.3" {
		t.Errorf("item07 claves incorrectas: %+v", item07)
	}
	if item07.Compromiso != 1500.00 || item07.Devengado != 1300.00 || item07.Girado != 1000.00 {
		t.Errorf("item07 montos incorrectos: %+v", item07)
	}
	if item07.TotalExpedientes != 2 {
		t.Errorf("item07 TotalExpedientes = %d; se esperaba 2", item07.TotalExpedientes)
	}
}

func TestFiltroConsultaEspecial(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_filtro_especial.db")
	database, err := Conectar(tempDB)
	if err != nil {
		t.Fatalf("error al conectar con SQLite: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	resumen := &parser.ResumenSIAF{
		NombreArchivo:    "test_especial.xlsx",
		TotalFilasLeidas: 10,
		Items: []*parser.OperacionSIAF{
			{
				AnoEje:       "2026",
				Expediente:   "1001",
				Rubro:        "07",
				TipoRecurso:  "00",
				Generica:     "2.3",
				Compromiso:   5000,
				Devengado:    4000,
				Girado:       3000,
				SaldoCompDev: 1000,
				SaldoDevGir:  1000,
			},
			{
				AnoEje:       "2026",
				Expediente:   "1002",
				Rubro:        "08",
				TipoRecurso:  "01",
				Generica:     "2.6",
				Compromiso:   8000,
				Devengado:    8000,
				Girado:       8000,
				SaldoCompDev: 0,
				SaldoDevGir:  0,
			},
		},
		Detalles: []*parser.DetalleOperacionSIAF{
			{
				AnoEje:          "2026",
				Expediente:      "1001",
				Rubro:           "07",
				TipoRecurso:     "00",
				Generica:        "2.3",
				Clasificador:    "2.3.1.5.1.2",
				SecFunc:         "0035",
				TipoOperacion:   "N",
				RUCProveedor:    "20123456789",
				NombreProveedor: "DISTRIBUIDORA LIMA SAC",
				ProdPry:         "3000840",
				FechaAprobacion: "2026-01-15",
				Compromiso:      5000,
				Devengado:       4000,
				Girado:          3000,
			},
			{
				AnoEje:          "2026",
				Expediente:      "1002",
				Rubro:           "08",
				TipoRecurso:     "01",
				Generica:        "2.6",
				Clasificador:    "2.6.2.2.2.3",
				SecFunc:         "0083",
				TipoOperacion:   "A",
				RUCProveedor:    "20987654321",
				NombreProveedor: "CONSTRUCTORA SUR SA",
				ProdPry:         "2001621",
				FechaAprobacion: "2026-02-20",
				Compromiso:      8000,
				Devengado:       8000,
				Girado:          8000,
			},
		},
	}

	if err := repo.GuardarResumen(ctx, resumen); err != nil {
		t.Fatalf("error guardando resumen: %v", err)
	}

	// 1. Filtrar por Proveedor (RUC o nombre)
	pag1, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		Proveedor: "DISTRIBUIDORA",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil || pag1.Paginacion.TotalRegistros != 1 || pag1.Items[0].Expediente != "1001" {
		t.Errorf("error filtro Proveedor: %+v, err: %v", pag1, err)
	}

	// 2. Filtrar por Clasificador
	pag2, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		Clasificador: "2.6.2.2.2.3",
		Pagina:       1,
		PorPagina:    10,
	})
	if err != nil || pag2.Paginacion.TotalRegistros != 1 || pag2.Items[0].Expediente != "1002" {
		t.Errorf("error filtro Clasificador: %+v, err: %v", pag2, err)
	}

	// 3. Filtrar por Tipo de Operación
	pag3, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		TipoOperacion: "A",
		Pagina:        1,
		PorPagina:     10,
	})
	if err != nil || pag3.Paginacion.TotalRegistros != 1 || pag3.Items[0].Expediente != "1002" {
		t.Errorf("error filtro TipoOperacion: %+v, err: %v", pag3, err)
	}

	// 4. Filtrar por ProdPry
	pag4, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		ProdPry:   "3000840",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil || pag4.Paginacion.TotalRegistros != 1 || pag4.Items[0].Expediente != "1001" {
		t.Errorf("error filtro ProdPry: %+v, err: %v", pag4, err)
	}

	// 5. Filtrar por Rango de Fechas
	pag5, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		FechaDesde: "2026-02-01",
		FechaHasta: "2026-02-28",
		Pagina:     1,
		PorPagina:  10,
	})
	if err != nil || pag5.Paginacion.TotalRegistros != 1 || pag5.Items[0].Expediente != "1002" {
		t.Errorf("error filtro Rango Fechas: %+v, err: %v", pag5, err)
	}

	// 6. Filtrar por ExpedientesLista
	pag6, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		ExpedientesLista: "1001",
		Pagina:           1,
		PorPagina:        10,
	})
	if err != nil || pag6.Paginacion.TotalRegistros != 1 || pag6.Items[0].Expediente != "1001" {
		t.Errorf("error filtro ExpedientesLista: %+v, err: %v", pag6, err)
	}

	// 7. Filtrar por SecFunc (unpadded "35" normalizado a "0035")
	pag7, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{
		SecFunc:   "35",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil || pag7.Paginacion.TotalRegistros != 1 || pag7.Items[0].Expediente != "1001" {
		t.Errorf("error filtro SecFunc '35': %+v, err: %v", pag7, err)
	}
}

func TestRecalcularDistribucionIngresos(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_recalculo_ingresos.db")
	database, err := Conectar(tempDB)
	if err != nil {
		t.Fatalf("error al conectar con SQLite: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// Insertar tres registros con Rubro 07, TR A:
	// 1. Tipo A (Asignación) - monto 1000.00 (inicialmente 100% capital)
	// 2. Tipo I (Interés)    - monto 200.00  (inicialmente 100% capital)
	// 3. Tipo S (Saldo de balance) - monto 500.00 (100% capital, NO debe modificarse)
	items := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "07",
			TipoRecurso:         "A",
			Origen:              "CUT",
			Fuente:              "propia",
			MontoAutorizado:     1000.00,
			MontoAcreditado:     1000.00,
			PorcentajeCorriente: 0.0,
			PorcentajeCapital:   100.0,
			PorcentajeDeuda:     0.0,
			MontoCorriente:      0.0,
			MontoCapital:        1000.00,
			MontoDeuda:          0.0,
		},
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "I",
			Rubro:               "07",
			TipoRecurso:         "A",
			Origen:              "CUT",
			Fuente:              "propia",
			MontoAutorizado:     200.00,
			MontoAcreditado:     200.00,
			PorcentajeCorriente: 0.0,
			PorcentajeCapital:   100.0,
			PorcentajeDeuda:     0.0,
			MontoCorriente:      0.0,
			MontoCapital:        200.00,
			MontoDeuda:          0.0,
		},
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "S",
			Rubro:               "07",
			TipoRecurso:         "A",
			Origen:              "CUT",
			Fuente:              "propia",
			MontoAutorizado:     500.00,
			MontoAcreditado:     500.00,
			PorcentajeCorriente: 0.0,
			PorcentajeCapital:   100.0,
			PorcentajeDeuda:     0.0,
			MontoCorriente:      0.0,
			MontoCapital:        500.00,
			MontoDeuda:          0.0,
		},
	}

	for _, it := range items {
		if err := repo.GuardarIngresoManual(ctx, it); err != nil {
			t.Fatalf("error guardando ingreso manual: %v", err)
		}
	}

	regla := &ingresos.ReglaDistribucion{
		Rubro:               "07",
		TipoRecurso:         "A",
		PorcentajeCorriente: 80.0,
		PorcentajeCapital:   15.0,
		PorcentajeDeuda:     5.0,
	}

	actualizados, err := repo.RecalcularDistribucionIngresos(ctx, ingresos.FiltroIngresos{
		Rubro:       "07",
		TipoRecurso: "A",
		Fuente:      "propia",
	}, regla)
	if err != nil {
		t.Fatalf("error en RecalcularDistribucionIngresos: %v", err)
	}
	if actualizados != 2 {
		t.Fatalf("se esperaban 2 registros actualizados (A e I), se actualizaron %d", actualizados)
	}

	// Verificar tipo A
	itA, err := repo.ObtenerIngresoPorID(ctx, items[0].ID)
	if err != nil {
		t.Fatalf("error obteniendo itA: %v", err)
	}
	if itA.MontoCorriente != 800.00 || itA.MontoCapital != 150.00 || itA.MontoDeuda != 50.00 {
		t.Errorf("itA montos inesperados: Cte=%.2f, Cap=%.2f, Deuda=%.2f", itA.MontoCorriente, itA.MontoCapital, itA.MontoDeuda)
	}

	// Verificar tipo I
	itI, err := repo.ObtenerIngresoPorID(ctx, items[1].ID)
	if err != nil {
		t.Fatalf("error obteniendo itI: %v", err)
	}
	if itI.MontoCorriente != 160.00 || itI.MontoCapital != 30.00 || itI.MontoDeuda != 10.00 {
		t.Errorf("itI montos inesperados: Cte=%.2f, Cap=%.2f, Deuda=%.2f", itI.MontoCorriente, itI.MontoCapital, itI.MontoDeuda)
	}

	// Verificar que tipo S (Saldo de balance) NO fue alterado
	itS, err := repo.ObtenerIngresoPorID(ctx, items[2].ID)
	if err != nil {
		t.Fatalf("error obteniendo itS: %v", err)
	}
	if itS.PorcentajeCorriente != 0.0 || itS.PorcentajeCapital != 100.0 || itS.MontoCapital != 500.00 || itS.MontoCorriente != 0.0 {
		t.Errorf("el registro de tipo S (Saldo de balance) no debía ser modificado: %+v", itS)
	}
}




