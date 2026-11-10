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
