package db

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"ejec-report/internal/presupuesto"
)

func TestRepositoryPresupuesto_GuardarYConsultar(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_ppto.db")

	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("Error conectando DB de prueba: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	rutaExcel := filepath.Join("..", "..", "apuntes", "ReporteGasto_2026.xlsx")
	f, err := os.Open(rutaExcel)
	if err != nil {
		t.Skipf("No se encontró ReporteGasto_2026.xlsx: %v", err)
	}
	defer f.Close()

	registros, resumen, err := presupuesto.ProcesarReporteGastoExcel(f, "ReporteGasto_2026.xlsx")
	if err != nil {
		t.Fatalf("Error procesando Excel: %v", err)
	}

	if err := repo.GuardarPresupuestoMEF(ctx, resumen.AnoEje, registros); err != nil {
		t.Fatalf("Error guardando presupuesto: %v", err)
	}

	// Verificar reemplazo del año (volver a guardar no debe duplicar registros)
	if err := repo.GuardarPresupuestoMEF(ctx, resumen.AnoEje, registros); err != nil {
		t.Fatalf("Error reemplazando presupuesto del año: %v", err)
	}

	tiene, ano, err := repo.TieneDatosPresupuesto(ctx)
	if err != nil || !tiene || ano != "2026" {
		t.Fatalf("TieneDatosPresupuesto falló: tiene=%v, ano=%q, err=%v", tiene, ano, err)
	}

	// Probar modo "detalle"
	resDet, err := repo.ConsultarPresupuesto(ctx, presupuesto.FiltroPresupuesto{
		AnoEje:     "2026",
		Agrupacion: "detalle",
		Pagina:     1,
		PorPagina:  100,
	}, false)
	if err != nil {
		t.Fatalf("Error en ConsultarPresupuesto(detalle): %v", err)
	}
	if resDet.TotalRegistros != 1031 || len(resDet.ItemsDetalle) != 100 {
		t.Errorf("Detalle paginado incorrecto: total=%d, items=%d", resDet.TotalRegistros, len(resDet.ItemsDetalle))
	}
	if resDet.Totales.PIM != 81455866.00 || resDet.Totales.SaldoPIM_CE != 3659843.95 {
		t.Errorf("Totales en BD no coinciden: PIM=%.2f, SaldoPIM_CE=%.2f", resDet.Totales.PIM, resDet.Totales.SaldoPIM_CE)
	}

	// Probar modo "meta"
	resMeta, err := repo.ConsultarPresupuesto(ctx, presupuesto.FiltroPresupuesto{
		AnoEje:     "2026",
		Agrupacion: "meta",
		Pagina:     1,
		PorPagina:  100,
	}, false)
	if err != nil {
		t.Fatalf("Error en ConsultarPresupuesto(meta): %v", err)
	}
	if len(resMeta.ItemsMeta) != 87 {
		t.Errorf("Se esperaban 87 metas agrupadas, se obtuvieron %d", len(resMeta.ItemsMeta))
	}

	// Probar modo "programa"
	resProg, err := repo.ConsultarPresupuesto(ctx, presupuesto.FiltroPresupuesto{
		AnoEje:     "2026",
		Agrupacion: "programa",
		Pagina:     1,
		PorPagina:  100,
	}, false)
	if err != nil {
		t.Fatalf("Error en ConsultarPresupuesto(programa): %v", err)
	}
	if len(resProg.ItemsPrograma) == 0 {
		t.Errorf("Se esperaban filas agrupadas por programa, se obtuvieron 0")
	}

	// Probar matriz Rubro x Genérica
	matriz, totMatriz, err := repo.ObtenerMatrizPresupuestoRubroGenerica(ctx, "2026")
	if err != nil || len(matriz) == 0 {
		t.Fatalf("Error en ObtenerMatrizPresupuestoRubroGenerica: len=%d, err=%v", len(matriz), err)
	}
	if totMatriz.SaldoPIM_CE != 3659843.95 {
		t.Errorf("Total SaldoPIM_CE de matriz incorrecto: %.2f", totMatriz.SaldoPIM_CE)
	}

	// Probar opciones de filtros
	op, err := repo.ObtenerOpcionesFiltrosPresupuesto(ctx, "2026")
	if err != nil {
		t.Fatalf("Error obteniendo opciones de filtros: %v", err)
	}
	if len(op.Programas) != 13 || len(op.Funciones) != 15 || len(op.SecFuncs) != 87 {
		t.Errorf("Conteo de catálogos inesperado: prog=%d, func=%d, secFunc=%d", len(op.Programas), len(op.Funciones), len(op.SecFuncs))
	}
}
