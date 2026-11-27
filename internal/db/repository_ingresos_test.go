package db

import (
	"context"
	"path/filepath"
	"testing"

	"ejec-report/internal/ingresos"
)

func setupTestDB(t *testing.T) (*DB, *Repository) {
	tempPath := filepath.Join(t.TempDir(), "test_ingresos.db")
	database, err := Conectar(tempPath)
	if err != nil {
		t.Fatalf("error conectando a bd de prueba: %v", err)
	}
	repo := NewRepository(database)
	return database, repo
}

func TestCatalogoYReglasSeeding(t *testing.T) {
	db, repo := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()

	// 1. Verificar catálogo inicial
	cat, mapa, err := repo.ObtenerCatalogoRecursos(ctx)
	if err != nil {
		t.Fatalf("ObtenerCatalogoRecursos falló: %v", err)
	}
	if len(cat) < 18 {
		t.Errorf("esperaba al menos 18 recursos MEF en el catálogo, obtuvo %d", len(cat))
	}
	// Rubro 07 Recurso 458 debe mapear a TR A (FONCOMUN)
	if mapa["07_458"] != "A" {
		t.Errorf("mapa['07_458'] = %q; esperaba 'A'", mapa["07_458"])
	}
	// Rubro 18 Recurso 090 debe mapear a TR H (Canon Minero)
	if mapa["18_090"] != "H" {
		t.Errorf("mapa['18_090'] = %q; esperaba 'H'", mapa["18_090"])
	}

	// 2. Verificar reglas iniciales
	reglas, mapaReglas, err := repo.ObtenerReglasDistribucion(ctx)
	if err != nil {
		t.Fatalf("ObtenerReglasDistribucion falló: %v", err)
	}
	if len(reglas) < 8 {
		t.Errorf("esperaba al menos 8 reglas de distribución, obtuvo %d", len(reglas))
	}
	regla07A := mapaReglas["07_A"]
	if regla07A == nil || regla07A.PorcentajeCorriente != 95.0 || regla07A.PorcentajeCapital != 5.0 {
		t.Errorf("regla 07_A incorrecta: %+v", regla07A)
	}
	regla18H := mapaReglas["18_H"]
	if regla18H == nil || regla18H.PorcentajeCapital != 100.0 {
		t.Errorf("regla 18_H incorrecta: %+v", regla18H)
	}
}

func TestGuardarOReemplazarIngresos(t *testing.T) {
	db, repo := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()

	items := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "07",
			TipoRecurso:         "A",
			RecursoMEF:          "458",
			Origen:              "CUT",
			MontoAutorizado:     10000.0,
			MontoAcreditado:     10000.0,
			PorcentajeCorriente: 95.0,
			PorcentajeCapital:   5.0,
			MontoCorriente:      9500.0,
			MontoCapital:        500.0,
		},
		{
			AnoEje:              "2026",
			Mes:                 2,
			TipoIngreso:         "A",
			Rubro:               "07",
			TipoRecurso:         "A",
			RecursoMEF:          "458",
			Origen:              "CUT",
			MontoAutorizado:     12000.0,
			MontoAcreditado:     12000.0,
			PorcentajeCorriente: 95.0,
			PorcentajeCapital:   5.0,
			MontoCorriente:      11400.0,
			MontoCapital:        600.0,
		},
	}

	// 1. Inserción inicial
	guardados, err := repo.GuardarOReemplazarIngresos(ctx, items, "reemplazar")
	if err != nil {
		t.Fatalf("GuardarOReemplazarIngresos falló: %v", err)
	}
	if guardados != 2 {
		t.Errorf("guardados = %d; se esperaban 2", guardados)
	}

	// 2. Reemplazo del mes 1 con nuevo monto
	itemsUpdate := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "07",
			TipoRecurso:         "A",
			RecursoMEF:          "458",
			Origen:              "CUT",
			MontoAutorizado:     15000.0,
			MontoAcreditado:     15000.0,
			PorcentajeCorriente: 95.0,
			PorcentajeCapital:   5.0,
			MontoCorriente:      14250.0,
			MontoCapital:        750.0,
		},
	}
	_, err = repo.GuardarOReemplazarIngresos(ctx, itemsUpdate, "reemplazar")
	if err != nil {
		t.Fatalf("Reemplazo falló: %v", err)
	}

	// 3. Matriz mensual
	matriz, err := repo.ConsultarMatrizIngresos(ctx, "2026", "07")
	if err != nil {
		t.Fatalf("ConsultarMatrizIngresos falló: %v", err)
	}
	if len(matriz.Filas) != 1 {
		t.Fatalf("esperaba 1 fila en matriz, obtuvo %d", len(matriz.Filas))
	}
	fila := matriz.Filas[0]
	if fila.Meses[0] != 15000.0 { // Enero actualizado
		t.Errorf("fila.Meses[0] = %f; se esperaba 15000.0", fila.Meses[0])
	}
	if fila.Meses[1] != 12000.0 { // Febrero
		t.Errorf("fila.Meses[1] = %f; se esperaba 12000.0", fila.Meses[1])
	}
	if fila.Total != 27000.0 {
		t.Errorf("fila.Total = %f; se esperaba 27000.0", fila.Total)
	}

	// 4. Datos de gráfico
	grafico, err := repo.ConsultarDatosGrafico(ctx, "2026", "07", "A")
	if err != nil {
		t.Fatalf("ConsultarDatosGrafico falló: %v", err)
	}
	if grafico.Valores[0] != 15000.0 || grafico.Valores[1] != 12000.0 {
		t.Errorf("grafico.Valores incorrectos: %v", grafico.Valores)
	}

	// 5. Paginación
	pag, err := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{AnoEje: "2026"})
	if err != nil {
		t.Fatalf("ConsultarIngresosPaginados falló: %v", err)
	}
	if len(pag.Items) != 2 {
		t.Errorf("esperaba 2 items paginados, obtuvo %d", len(pag.Items))
	}
	if pag.TotalAcreditado != 27000.0 {
		t.Errorf("TotalAcreditado = %f; se esperaba 27000.0", pag.TotalAcreditado)
	}
}

func TestIngresosNombreCuentaYEmbargo(t *testing.T) {
	db, repo := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()

	items := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "09",
			TipoRecurso:         "7",
			RecursoMEF:          "", // Sin recurso MEF
			Origen:              "BN",
			MontoAutorizado:     10000.0,
			MontoAcreditado:     10000.0,
			PorcentajeCorriente: 100.0,
			PorcentajeCapital:   0.0,
			MontoCorriente:      10000.0,
			MontoCapital:        0.0,
			NombreCuenta:        "Cta RDR Embargada",
			EstaEmbargado:       true,
		},
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "09",
			TipoRecurso:         "0", // Diferente TR, mismo mes/rubro/origen sin recurso MEF
			RecursoMEF:          "",
			Origen:              "BN",
			MontoAutorizado:     5000.0,
			MontoAcreditado:     5000.0,
			PorcentajeCorriente: 100.0,
			PorcentajeCapital:   0.0,
			MontoCorriente:      5000.0,
			MontoCapital:        0.0,
			NombreCuenta:        "Cta RDR Libre",
			EstaEmbargado:       false,
		},
	}

	guardados, err := repo.GuardarOReemplazarIngresos(ctx, items, "reemplazar")
	if err != nil {
		t.Fatalf("GuardarOReemplazarIngresos falló: %v", err)
	}
	if guardados != 2 {
		t.Fatalf("se esperaban 2 items guardados, obtuvo %d", guardados)
	}

	// Filtrar solo embargados
	pagEmb, err := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{
		AnoEje:        "2026",
		EstaEmbargado: "1",
	})
	if err != nil {
		t.Fatalf("ConsultarIngresosPaginados embargado falló: %v", err)
	}
	if len(pagEmb.Items) != 1 {
		t.Errorf("se esperaba 1 item embargado, obtuvo %d", len(pagEmb.Items))
	} else {
		if !pagEmb.Items[0].EstaEmbargado || pagEmb.Items[0].NombreCuenta != "Cta RDR Embargada" {
			t.Errorf("item embargado no coincide: %+v", pagEmb.Items[0])
		}
	}

	// Filtrar solo NO embargados
	pagNoEmb, err := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{
		AnoEje:        "2026",
		EstaEmbargado: "0",
	})
	if err != nil {
		t.Fatalf("ConsultarIngresosPaginados no embargado falló: %v", err)
	}
	if len(pagNoEmb.Items) != 1 {
		t.Errorf("se esperaba 1 item no embargado, obtuvo %d", len(pagNoEmb.Items))
	} else {
		if pagNoEmb.Items[0].EstaEmbargado || pagNoEmb.Items[0].NombreCuenta != "Cta RDR Libre" {
			t.Errorf("item no embargado no coincide: %+v", pagNoEmb.Items[0])
		}
	}

	// Probar GuardarIngresoManual (insert y update)
	nuevoManual := &ingresos.IngresoItem{
		AnoEje:              "2026",
		Mes:                 4,
		TipoIngreso:         "A",
		Rubro:               "18",
		TipoRecurso:         "H",
		RecursoMEF:          "",
		Origen:              "CUT",
		MontoAutorizado:     8000.0,
		MontoAcreditado:     8000.0,
		PorcentajeCorriente: 0.0,
		PorcentajeCapital:   100.0,
		MontoCorriente:      0.0,
		MontoCapital:        8000.0,
		NombreCuenta:        "Cta Canon Banco de la Nación",
		EstaEmbargado:       true,
	}
	if err := repo.GuardarIngresoManual(ctx, nuevoManual); err != nil {
		t.Fatalf("GuardarIngresoManual insert falló: %v", err)
	}

	// Consultar el registro insertado
	pagManual, err := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{
		AnoEje: "2026",
		Rubro:  "18",
	})
	if err != nil || len(pagManual.Items) == 0 {
		t.Fatalf("no se pudo recuperar el item manual insertado")
	}
	itemRecuperado := pagManual.Items[0]
	if itemRecuperado.NombreCuenta != "Cta Canon Banco de la Nación" || !itemRecuperado.EstaEmbargado {
		t.Errorf("valores manuales incorrectos: Cuenta=%q, Embargado=%v", itemRecuperado.NombreCuenta, itemRecuperado.EstaEmbargado)
	}

	// Actualizar mediante GuardarIngresoManual con ID existente
	itemRecuperado.NombreCuenta = "Cta Canon Modificada"
	itemRecuperado.EstaEmbargado = false
	if err := repo.GuardarIngresoManual(ctx, itemRecuperado); err != nil {
		t.Fatalf("GuardarIngresoManual update falló: %v", err)
	}

	// Verificar con ObtenerIngresoPorID
	itemActualizado, err := repo.ObtenerIngresoPorID(ctx, itemRecuperado.ID)
	if err != nil {
		t.Fatalf("ObtenerIngresoPorID falló: %v", err)
	}
	if itemActualizado.NombreCuenta != "Cta Canon Modificada" || itemActualizado.EstaEmbargado != false {
		t.Errorf("valores actualizados incorrectos: Cuenta=%q, Embargado=%v", itemActualizado.NombreCuenta, itemActualizado.EstaEmbargado)
	}
}

func TestConsultarIngresosParaExportar(t *testing.T) {
	db, repo := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()

	items := []*ingresos.IngresoItem{
		{
			AnoEje:          "2026",
			Mes:             1,
			TipoIngreso:     "A",
			Rubro:           "07",
			TipoRecurso:     "A",
			RecursoMEF:      "458",
			Origen:          "CUT",
			MontoAcreditado: 1000.0,
			NombreCuenta:    "Cta 1",
		},
		{
			AnoEje:          "2026",
			Mes:             2,
			TipoIngreso:     "A",
			Rubro:           "07",
			TipoRecurso:     "A",
			RecursoMEF:      "458",
			Origen:          "CUT",
			MontoAcreditado: 2000.0,
			NombreCuenta:    "Cta 2",
		},
		{
			AnoEje:          "2025", // Otro año
			Mes:             1,
			TipoIngreso:     "A",
			Rubro:           "07",
			TipoRecurso:     "A",
			RecursoMEF:      "458",
			Origen:          "CUT",
			MontoAcreditado: 3000.0,
			NombreCuenta:    "Cta 3",
		},
	}

	_, err := repo.GuardarOReemplazarIngresos(ctx, items, "reemplazar")
	if err != nil {
		t.Fatalf("GuardarOReemplazarIngresos falló: %v", err)
	}

	// 1. Consultar año 2026 (debe traer exactamente los 2 items de 2026)
	res2026, err := repo.ConsultarIngresosParaExportar(ctx, ingresos.FiltroIngresos{AnoEje: "2026"})
	if err != nil {
		t.Fatalf("ConsultarIngresosParaExportar 2026 falló: %v", err)
	}
	if len(res2026) != 2 {
		t.Errorf("esperaba 2 items para 2026, obtuvo %d", len(res2026))
	}
	if res2026[0].Mes != 1 || res2026[1].Mes != 2 {
		t.Errorf("orden cronológico por mes incorrecto: mes0=%d, mes1=%d", res2026[0].Mes, res2026[1].Mes)
	}

	// 2. Consultar todos (debe traer los 3)
	resTodos, err := repo.ConsultarIngresosParaExportar(ctx, ingresos.FiltroIngresos{AnoEje: "todos"})
	if err != nil {
		t.Fatalf("ConsultarIngresosParaExportar todos falló: %v", err)
	}
	if len(resTodos) != 3 {
		t.Errorf("esperaba 3 items en total, obtuvo %d", len(resTodos))
	}
}



func TestFuentesDiferenciadasYCuentasSIAF(t *testing.T) {
	db, repo := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()

	// 1. Insertar registro con fuente "propia"
	itemsPropia := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "08",
			TipoRecurso:         "7",
			Origen:              "BN",
			Fuente:              "propia",
			MontoAutorizado:     20000.0,
			MontoAcreditado:     20000.0,
			PorcentajeCorriente: 100.0,
			MontoCorriente:      20000.0,
		},
	}
	if _, err := repo.GuardarOReemplazarIngresos(ctx, itemsPropia, "reemplazar"); err != nil {
		t.Fatalf("error guardando ingresos fuente propia: %v", err)
	}

	// 2. Insertar registro con fuente "formato_b" y combinación Año-Bnc-Cta
	itemsFormatoB := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "08",
			TipoRecurso:         "7",
			Origen:              "BN",
			Fuente:              "formato_b",
			AnoCta:              "2016",
			Bnc:                 "001",
			Cta:                 "036",
			NombreCuenta:        "SIAF 2016-001-036",
			MontoAutorizado:     35000.0,
			MontoAcreditado:     35000.0,
			PorcentajeCorriente: 100.0,
			MontoCorriente:      35000.0,
		},
	}
	if _, err := repo.GuardarOReemplazarIngresos(ctx, itemsFormatoB, "reemplazar"); err != nil {
		t.Fatalf("error guardando ingresos formato_b: %v", err)
	}

	// 3. Verificar que Matriz de fuente "propia" retorna 20,000 y "formato_b" retorna 35,000
	matPropia, err := repo.ConsultarMatrizIngresos(ctx, "2026", "08", "propia")
	if err != nil {
		t.Fatalf("ConsultarMatrizIngresos propia falló: %v", err)
	}
	if matPropia.Totales.Total != 20000.0 {
		t.Errorf("matPropia.Totales.Total = %f; esperaba 20000.0", matPropia.Totales.Total)
	}

	matFB, err := repo.ConsultarMatrizIngresos(ctx, "2026", "08", "formato_b")
	if err != nil {
		t.Fatalf("ConsultarMatrizIngresos formato_b falló: %v", err)
	}
	if matFB.Totales.Total != 35000.0 {
		t.Errorf("matFB.Totales.Total = %f; esperaba 35000.0", matFB.Totales.Total)
	}

	// 4. Verificar que la combinación (Año, Bnc, Cta.) se registró en cuentas_bancarias_siaf
	cuentas, err := repo.ObtenerCuentasBancariasSIAF(ctx)
	if err != nil {
		t.Fatalf("ObtenerCuentasBancariasSIAF falló: %v", err)
	}
	if len(cuentas) != 1 {
		t.Fatalf("esperaba 1 cuenta bancaria SIAF registrada, obtuvo %d", len(cuentas))
	}
	if cuentas[0].AnoCta != "2016" || cuentas[0].Bnc != "001" || cuentas[0].Cta != "036" {
		t.Errorf("cuenta SIAF registrada con datos inesperados: %+v", cuentas[0])
	}
}

func TestMultiplesIngresosMismoRubroTRYMes(t *testing.T) {
	db, repo := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()

	// Caso real: Rubro 00, TR 0 en Enero con 24,800 (100% Corriente) y 48,193.55 (100% Capital)
	ingresoCorriente := &ingresos.IngresoItem{
		AnoEje:              "2026",
		Mes:                 1,
		TipoIngreso:         "A",
		Rubro:               "00",
		TipoRecurso:         "0",
		Origen:              "CUT",
		Fuente:              "propia",
		MontoAutorizado:     24800.00,
		MontoAcreditado:     24800.00,
		PorcentajeCorriente: 100.0,
		PorcentajeCapital:   0.0,
		MontoCorriente:      24800.00,
		MontoCapital:        0.00,
	}
	if err := repo.GuardarIngresoManual(ctx, ingresoCorriente); err != nil {
		t.Fatalf("error guardando primer ingreso manual (corriente): %v", err)
	}

	ingresoCapital := &ingresos.IngresoItem{
		AnoEje:              "2026",
		Mes:                 1,
		TipoIngreso:         "A",
		Rubro:               "00",
		TipoRecurso:         "0",
		Origen:              "CUT",
		Fuente:              "propia",
		MontoAutorizado:     48193.55,
		MontoAcreditado:     48193.55,
		PorcentajeCorriente: 0.0,
		PorcentajeCapital:   100.0,
		MontoCorriente:      0.00,
		MontoCapital:        48193.55,
	}
	if err := repo.GuardarIngresoManual(ctx, ingresoCapital); err != nil {
		t.Fatalf("error guardando segundo ingreso manual (capital): %v", err)
	}

	pag, err := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{
		AnoEje:      "2026",
		Mes:         1,
		Rubro:       "00",
		TipoRecurso: "0",
		Fuente:      "propia",
	})
	if err != nil {
		t.Fatalf("ConsultarIngresosPaginados falló: %v", err)
	}

	if len(pag.Items) != 2 {
		t.Fatalf("esperaba 2 registros coexistentes para Rubro 00 TR 0 en Enero, obtuvo %d", len(pag.Items))
	}
	if pag.TotalAcreditado != 72993.55 {
		t.Errorf("TotalAcreditado = %.2f; esperaba 72993.55", pag.TotalAcreditado)
	}
	if pag.TotalCorriente != 24800.00 {
		t.Errorf("TotalCorriente = %.2f; esperaba 24800.00", pag.TotalCorriente)
	}
	if pag.TotalCapital != 48193.55 {
		t.Errorf("TotalCapital = %.2f; esperaba 48193.55", pag.TotalCapital)
	}
}

func TestMigracionIngresosBNCUTConsolidadoYReemplazoSeguro(t *testing.T) {
	dbConn, repo := setupTestDB(t)
	defer dbConn.Close()

	ctx := context.Background()

	// Configurar una regla personalizada para RB 09 TR 7 (80% Corriente, 20% Capital) para validar cálculo de distribución
	if err := repo.GuardarReglaDistribucion(ctx, &ingresos.ReglaDistribucion{
		Rubro:               "09",
		TipoRecurso:         "7",
		PorcentajeCorriente: 80.0,
		PorcentajeCapital:   20.0,
		PorcentajeDeuda:     0.0,
		Descripcion:         "RDR 80/20",
	}); err != nil {
		t.Fatalf("GuardarReglaDistribucion falló: %v", err)
	}

	// 1. Sembrar movimientos EEE BN (incluyendo SALDO INICIAL, recaudación, intereses acreedores y cheques YG 1-a-1 y combinados)
	_, err := dbConn.ExecContext(ctx, `
		INSERT INTO eee_movimientos_bn (
			ano_eje, mes, dia, fecha, numero_cuenta_bn, nombre_cuenta_bn, rubro, tipo_recurso, cuenta_siaf,
			transaccion, codificacion, cargo, abono, saldo, es_saldo_inicial
		) VALUES
		('2026', 1, 1,  '2026-01-01', '00521042133', 'MUNI IM',  '08', '0', '2010-001-043', 'SALDO INICIAL',              '',         0,     0,        28000.00, 1),
		('2026', 1, 10, '2026-01-10', '00521042133', 'MUNI IM',  '08', '0', '2010-001-043', 'ENTREGA EFECTIVO',           'EE 0529',  0,     50000.00, 78000.00, 0),
		('2026', 1, 15, '2026-01-15', '00521042133', 'MUNI IM',  '08', '0', '2010-001-043', 'CHEQUES PAGADORES',          '80760001', 40000, 0,        38000.00, 0),
		('2026', 2, 18, '2026-02-18', '00521042133', 'MUNI IM',  '08', '0', '2010-001-043', 'NOTAS DE ABONO',             'VA 3116',  0,     60000.00, 98000.00, 0),
		('2026', 2, 18, '2026-02-18', '00521042133', 'MUNI IM',  '08', '0', '2010-001-043', 'CHEQUES PAGADORES',          '80760002', 27700, 0,        70300.00, 0),
		('2026', 2, 18, '2026-02-18', '00521042133', 'MUNI IM',  '08', '0', '2010-001-043', 'CHEQUES PAGADORES',          '80760003', 9500,  0,        60800.00, 0),
		('2026', 9, 10, '2026-09-10', '00521049537', 'MUNI RDR', '09', '0', '2014-001-051', 'ENTREGA EFECTIVO',           'EE 0529',  0,     30000.00, 30000.00, 0),
		('2026', 9, 30, '2026-09-30', '00521049537', 'MUNI RDR', '09', '0', '2014-001-051', 'INTERESES ACREEDORES',       'INT/ABO.', 0,     12.50,    30012.50, 0),
		('2026', 9, 12, '2026-09-12', '00521049537', 'MUNI RDR', '09', '0', '2014-001-051', 'CHEQUES PAGADORES',          '80770001', 20000, 0,        10012.50, 0)
	`)
	if err != nil {
		t.Fatalf("error sembrando eee_movimientos_bn: %v", err)
	}

	// 2. Sembrar Techos Financieros CUT (mezclando traslados YG 1-a-1, YG combinados 27700+9500=37200, depósitos directos CUT e intereses CUT)
	_, err = dbConn.ExecContext(ctx, `
		INSERT INTO cut_techos_financieros (
			ano_eje, mes, dia, fecha, rubro, tipo_recurso, concepto, monto
		) VALUES
		('2026', 1, 16, '2026-01-16', '08', '7', 'ASIGNACION', 40000.00), -- YG 1-a-1 desde BN (debe excluirse)
		('2026', 1, 31, '2026-01-31', '08', '7', 'INTERESES',  150.25),   -- Interés CUT RB 08
		('2026', 2, 19, '2026-02-19', '08', '7', 'ASIGNACION', 37200.00), -- YG combinado (27700+9500, debe excluirse)
		('2026', 2, 25, '2026-02-25', '08', '7', 'ASIGNACION', 8500.00),  -- Depósito directo en CUT (debe conservarse)
		('2026', 2, 28, '2026-02-28', '08', '7', 'INTERESES',  95.10),    -- Interés CUT RB 08
		('2026', 9, 13, '2026-09-13', '09', '7', 'ASIGNACION', 20000.00), -- YG 1-a-1 desde BN (debe excluirse)
		('2026', 9, 28, '2026-09-28', '09', '7', 'ASIGNACION', 12000.00), -- Depósito directo en CUT RB 09 (debe conservarse)
		('2026', 9, 30, '2026-09-30', '09', '7', 'INTERESES',  300.00)    -- Interés CUT RB 09
	`)
	if err != nil {
		t.Fatalf("error sembrando cut_techos_financieros: %v", err)
	}

	// 3. Sembrar registros preexistentes en ingresos_municipales para validar qué se reemplaza y qué se preserva
	preexistentes := []*ingresos.IngresoItem{
		// Debe reemplazarse (Enero RB 08 TR 7 Tipo A en fuente propia)
		{AnoEje: "2026", Mes: 1, TipoIngreso: "A", Rubro: "08", TipoRecurso: "7", Origen: "CUT", Fuente: "propia", MontoAcreditado: 40000.00, MontoCorriente: 40000.00, PorcentajeCorriente: 100},
		// Debe reemplazarse también si antes estaba en TR 0 manual (Enero RB 08 TR 0 Tipo A en fuente propia)
		{AnoEje: "2026", Mes: 1, TipoIngreso: "A", Rubro: "08", TipoRecurso: "0", Origen: "BN", Fuente: "propia", MontoAcreditado: 9999.00, MontoCorriente: 9999.00, PorcentajeCorriente: 100},
		// DEBE PRESERVARSE: Saldo de Balance ('S') en Enero RB 08 TR 7
		{AnoEje: "2026", Mes: 1, TipoIngreso: "S", Rubro: "08", TipoRecurso: "7", Origen: "CUT", Fuente: "propia", MontoAcreditado: 24071.04, MontoCorriente: 24071.04, PorcentajeCorriente: 100},
		// DEBE PRESERVARSE: Otro Tipo de Recurso (TR 3 Tragamonedas) en Enero RB 08
		{AnoEje: "2026", Mes: 1, TipoIngreso: "A", Rubro: "08", TipoRecurso: "3", Origen: "CUT", Fuente: "propia", MontoAcreditado: 3500.00, MontoCorriente: 3500.00, PorcentajeCorriente: 100},
		// DEBE PRESERVARSE: Proyección en Diciembre (Mes 12 sin datos en EEE/CUT)
		{AnoEje: "2026", Mes: 12, TipoIngreso: "A", Rubro: "08", TipoRecurso: "7", Origen: "CUT", Fuente: "propia", EsProyectado: true, MontoAcreditado: 15000.00, MontoCorriente: 15000.00, PorcentajeCorriente: 100},
		// DEBE PRESERVARSE: Fuente Formato B en Enero RB 08
		{AnoEje: "2026", Mes: 1, TipoIngreso: "A", Rubro: "08", TipoRecurso: "7", Origen: "BN", Fuente: "formato_b", MontoAcreditado: 49500.00, MontoCorriente: 49500.00, PorcentajeCorriente: 100},
	}
	for _, p := range preexistentes {
		if err := repo.GuardarIngresoManual(ctx, p); err != nil {
			t.Fatalf("error sembrando preexistente: %v", err)
		}
	}

	// 4. Ejecutar migración en modo por defecto (consolidado_sin_yg, sin filas en 0.00)
	res, err := repo.EjecutarMigracionIngresosBNCUT(ctx, "2026", ingresos.ModoMigracionConsolidadoSinYG, false)
	if err != nil {
		t.Fatalf("EjecutarMigracionIngresosBNCUT falló: %v", err)
	}

	if res.RegistrosEliminados != 2 {
		t.Errorf("RegistrosEliminados = %d; esperaba 2", res.RegistrosEliminados)
	}
	// Mes 1 RB 08: BN-A (50000), CUT-I (150.25) -> 2 filas
	// Mes 2 RB 08: BN-A (60000), CUT-A (8500), CUT-I (95.10) -> 3 filas
	// Mes 9 RB 09: BN-A (30000), BN-I (12.50), CUT-A (12000), CUT-I (300.00) -> las 4 filas completas!
	// Total insertados = 2 + 3 + 4 = 9
	if res.RegistrosInsertados != 9 {
		t.Errorf("RegistrosInsertados = %d; esperaba 9", res.RegistrosInsertados)
	}

	// YG excluidos: 40000 + 37200 + 20000 = 97200.00
	if res.Preview.TotalYGExcluido != 97200.00 {
		t.Errorf("TotalYGExcluido = %.2f; esperaba 97200.00", res.Preview.TotalYGExcluido)
	}

	// Total General TR 7 migrado: (50000+150.25) + (60000+8500+95.10) + (30000+12.50+12000+300) = 161057.85
	if res.Preview.TotalGeneralTR7 != 161057.85 {
		t.Errorf("TotalGeneralTR7 = %.2f; esperaba 161057.85", res.Preview.TotalGeneralTR7)
	}

	// 5. Verificar las 4 filas diferenciadas en Septiembre para RB 09 (todas en TR 7 y distribución 80/20 aplicada)
	pagSep09, err := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{
		AnoEje: "2026",
		Mes:    9,
		Rubro:  "09",
		Fuente: "propia",
	})
	if err != nil {
		t.Fatalf("ConsultarIngresosPaginados Sep 09 falló: %v", err)
	}
	if len(pagSep09.Items) != 4 {
		t.Fatalf("esperaba las 4 filas diferenciadas (BN-A, BN-I, CUT-A, CUT-I) en Sep RB 09, obtuvo %d", len(pagSep09.Items))
	}
	for _, it := range pagSep09.Items {
		if it.TipoRecurso != "7" {
			t.Errorf("esperaba transformación a TR '7', obtuvo %q", it.TipoRecurso)
		}
		if it.PorcentajeCorriente != 80.0 || it.PorcentajeCapital != 20.0 {
			t.Errorf("regla 80/20 no aplicada en RB 09: %+v", it)
		}
	}
	// Total RB 09 Sep = 42312.50 -> 80% Cte = 33850.00, 20% Cap = 8462.50
	if pagSep09.TotalAcreditado != 42312.50 || pagSep09.TotalCorriente != 33850.00 || pagSep09.TotalCapital != 8462.50 {
		t.Errorf("totales Sep 09 inesperados: Acred=%.2f Cte=%.2f Cap=%.2f", pagSep09.TotalAcreditado, pagSep09.TotalCorriente, pagSep09.TotalCapital)
	}

	// 6. Verificar preservación intacta de Saldo de Balance ('S'), TR '3', proyección Mes 12 y Formato B
	pagSaldoS, _ := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{AnoEje: "2026", Rubro: "08", TipoIngreso: "S", Fuente: "propia"})
	if len(pagSaldoS.Items) != 1 || pagSaldoS.TotalAcreditado != 24071.04 {
		t.Errorf("Saldo de Balance 'S' fue alterado: %+v", pagSaldoS)
	}
	pagTR3, _ := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{AnoEje: "2026", Rubro: "08", TipoRecurso: "3", Fuente: "propia"})
	if len(pagTR3.Items) != 1 || pagTR3.TotalAcreditado != 3500.00 {
		t.Errorf("TR 3 (Tragamonedas) fue alterado: %+v", pagTR3)
	}
	pagDic, _ := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{AnoEje: "2026", Mes: 12, Rubro: "08", Fuente: "propia"})
	if len(pagDic.Items) != 1 || !pagDic.Items[0].EsProyectado || pagDic.TotalAcreditado != 15000.00 {
		t.Errorf("Proyección de Diciembre fue alterada: %+v", pagDic)
	}
	pagFB, _ := repo.ConsultarIngresosPaginados(ctx, ingresos.FiltroIngresos{AnoEje: "2026", Rubro: "08", Fuente: "formato_b"})
	if len(pagFB.Items) != 1 || pagFB.TotalAcreditado != 49500.00 {
		t.Errorf("Fuente formato_b fue alterada: %+v", pagFB)
	}

	// 7. Verificar modo incluirCeros = true (4 filas exactas por cada uno de los 3 meses activos = 12 filas)
	resConCeros, err := repo.EjecutarMigracionIngresosBNCUT(ctx, "2026", ingresos.ModoMigracionConsolidadoSinYG, true)
	if err != nil {
		t.Fatalf("EjecutarMigracionIngresosBNCUT (incluirCeros=true) falló: %v", err)
	}
	if resConCeros.RegistrosInsertados != 12 {
		t.Errorf("con incluirCeros=true esperaba 12 registros (4 x 3 meses), obtuvo %d", resConCeros.RegistrosInsertados)
	}
}
