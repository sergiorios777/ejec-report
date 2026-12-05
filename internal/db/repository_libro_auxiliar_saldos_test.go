package db

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/libroauxiliar"
)

func TestSaldosInicialesCUTCascadaYFlujoIntegrado(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_saldos_cut.db")

	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// Sembrar movimientos en Formato B y Formato A para 2026:
	// - RB 07 TR A (CUT 2010-001-045): Balance 1.9 = 1000.00 (Fmt B), Ingreso Ene = 500.00, Gasto Ene = 200.00, Ingreso Feb = 300.00
	// - RB 08 TR 0 (BN 2010-001-043):  Balance 1.9 = 24000.00 (Fmt B) -> NO debe ser alterado por CUT TR 7
	// - RB 08 TR 7 (CUT 2021-001-066): Balance 1.9 = 10000.00 (Fmt B), Interés Ene = 150.00, Gasto Ene = 50.00
	_, err = repo.GuardarMovimientosLibroFormatoB(ctx, []*libroauxiliar.MovimientoSIAF{
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 2, FechaDocB: "2026-02-10",
			Expediente: "0000000001", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "07", TipoRecurso: "A", Clasificador: "1.9.1.1.1.1", Generica: "1.9",
			AnoCta: "2010", Bnc: "001", Cta: "045", CuentaSIAF: "2010-001-045",
			Monto: 1000.00, EstRegistro: "A", EsSaldoBalance: true,
		},
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-15",
			Expediente: "0000000010", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "07", TipoRecurso: "A", Clasificador: "1.4.1.4.5.1", Generica: "1.4",
			AnoCta: "2010", Bnc: "001", Cta: "045", CuentaSIAF: "2010-001-045",
			Monto: 500.00, EstRegistro: "A",
		},
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 2, FechaDocB: "2026-02-15",
			Expediente: "0000000020", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "07", TipoRecurso: "A", Clasificador: "1.4.1.4.5.1", Generica: "1.4",
			AnoCta: "2010", Bnc: "001", Cta: "045", CuentaSIAF: "2010-001-045",
			Monto: 300.00, EstRegistro: "A",
		},
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-05",
			Expediente: "0000000002", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "08", TipoRecurso: "0", Clasificador: "1.9.1.1.1.1", Generica: "1.9",
			AnoCta: "2010", Bnc: "001", Cta: "043", CuentaSIAF: "2010-001-043",
			Monto: 24000.00, EstRegistro: "A", EsSaldoBalance: true,
		},
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-05",
			Expediente: "0000000003", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "08", TipoRecurso: "7", Clasificador: "1.9.1.1.1.1", Generica: "1.9",
			AnoCta: "2021", Bnc: "001", Cta: "066", CuentaSIAF: "2021-001-066",
			Monto: 10000.00, EstRegistro: "A", EsSaldoBalance: true,
		},
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-20",
			Expediente: "0000000030", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "08", TipoRecurso: "7", Clasificador: "1.5.1.1.1.1", Generica: "1.5",
			AnoCta: "2021", Bnc: "001", Cta: "066", CuentaSIAF: "2021-001-066",
			Monto: 150.00, EstRegistro: "A",
		},
	}, "reemplazar")
	if err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB falló: %v", err)
	}

	_, err = repo.GuardarMovimientosLibroFormatoA(ctx, []*libroauxiliar.MovimientoSIAF{
		{
			Fuente: "formato_a", TipoMovimiento: "G", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-18",
			Expediente: "0000000015", Fase: "G", TipoOperacion: "N", TipoGiro: "N",
			Rubro: "07", TipoRecurso: "A", Clasificador: "2.3.1.5.1.2", Generica: "2.3",
			AnoCta: "2010", Bnc: "001", Cta: "045", CuentaSIAF: "2010-001-045",
			Monto: 200.00, EstRegistro: "A",
		},
		{
			Fuente: "formato_a", TipoMovimiento: "G", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-25",
			Expediente: "0000000035", Fase: "G", TipoOperacion: "N", TipoGiro: "N",
			Rubro: "08", TipoRecurso: "7", Clasificador: "2.3.1.5.1.2", Generica: "2.3",
			AnoCta: "2021", Bnc: "001", Cta: "066", CuentaSIAF: "2021-001-066",
			Monto: 50.00, EstRegistro: "A",
		},
	})
	if err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoA falló: %v", err)
	}

	// === NIVEL 3 (FALLBACK): Sin oficial ni manual -> usa Formato B (1000.00) ===
	repEne0, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "07", TipoRecurso: "A"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar fallback falló: %v", err)
	}
	if repEne0.SaldoFinal != 1300.00 || repEne0.Items[0].FuenteSaldoInicial != libroauxiliar.FuenteSaldoInicialFormatoB {
		t.Fatalf("Nivel 3 (Formato B): esperaba SaldoFinal=1300.00 y Fuente=FORMATO_B, obtuvo %.2f (%s)", repEne0.SaldoFinal, repEne0.Items[0].FuenteSaldoInicial)
	}

	// === NIVEL 2 (MANUAL, incluyendo 0.00 explícito): Manual reemplaza Formato B ===
	if _, err := repo.GuardarSaldoManualCUT(ctx, "2026", "07", "A", 0.00, "Cierre en cero temporal"); err != nil {
		t.Fatalf("GuardarSaldoManualCUT 0.00 falló: %v", err)
	}
	repEneMan0, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "07", TipoRecurso: "A"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar manual 0.00 falló: %v", err)
	}
	// Saldo Enero con manual 0.00: 0 + 500 - 200 = 300.00
	if repEneMan0.SaldoFinal != 300.00 || repEneMan0.Items[0].FuenteSaldoInicial != libroauxiliar.FuenteSaldoInicialManual || repEneMan0.Items[0].Ingreso != 0.00 {
		t.Fatalf("Nivel 2 (Manual 0.00): esperaba SaldoFinal=300.00 y fila inicial MANUAL con 0.00, obtuvo %.2f (%+v)", repEneMan0.SaldoFinal, repEneMan0.Items[0])
	}
	// Febrero debe arrastrar exactamente 300.00 y terminar en 600.00
	repFebMan0, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 2, Rubro: "07", TipoRecurso: "A"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Febrero manual 0.00 falló: %v", err)
	}
	if repFebMan0.SaldoInicialMesAnterior != 300.00 || repFebMan0.SaldoFinal != 600.00 {
		t.Fatalf("Febrero con Manual 0.00: esperaba Inicial=300.00 Final=600.00, obtuvo %.2f / %.2f", repFebMan0.SaldoInicialMesAnterior, repFebMan0.SaldoFinal)
	}

	// Actualizar manual a 2500.00
	if _, err := repo.GuardarSaldoManualCUT(ctx, "2026", "07", "A", 2500.00, "Estimado tesorería"); err != nil {
		t.Fatalf("GuardarSaldoManualCUT 2500 falló: %v", err)
	}

	// === NIVEL 1 (OFICIAL CUT): Importar archivo real saldoDisponible_07_A.xls (3,804,373.02) ===
	// Debe prevalecer sobre Manual (2500.00) y Formato B (1000.00), conservando el Manual intacto en BD.
	fReal, err := os.Open("../../apuntes/saldoDisponible_07_A.xls")
	if err != nil {
		t.Fatalf("No se pudo abrir saldoDisponible_07_A.xls: %v", err)
	}
	resParse, err := libroauxiliar.ProcesarArchivoSaldoCUT(fReal, "saldoDisponible_07_A.xls")
	fReal.Close()
	if err != nil {
		t.Fatalf("ProcesarArchivoSaldoCUT falló: %v", err)
	}
	savedOf, err := repo.GuardarSaldoOficialCUT(ctx, resParse, "", "")
	if err != nil {
		t.Fatalf("GuardarSaldoOficialCUT falló: %v", err)
	}
	if !savedOf.TieneSaldoOficial || !savedOf.TieneSaldoManual || savedOf.SaldoManual != 2500.00 || savedOf.CuentaSIAF != "2010-001-045" {
		t.Fatalf("GuardarSaldoOficialCUT no preservó manual o no vinculó cuenta SIAF: %+v", savedOf)
	}

	repEneOf, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "07", TipoRecurso: "A"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Oficial CUT falló: %v", err)
	}
	expectedEneOf := math.Round((3804373.02+500.00-200.00)*100) / 100
	if math.Abs(repEneOf.SaldoFinal-expectedEneOf) > 0.009 || repEneOf.Items[0].FuenteSaldoInicial != libroauxiliar.FuenteSaldoInicialOficialCUT {
		t.Fatalf("Nivel 1 (Oficial CUT Enero): esperaba %.2f, obtuvo %.2f (fuente=%s)", expectedEneOf, repEneOf.SaldoFinal, repEneOf.Items[0].FuenteSaldoInicial)
	}
	if !strings.Contains(repEneOf.Items[0].DetalleFormateado(), "SALDO OFICIAL CUT - Cierre Dic 2025") {
		t.Errorf("Detalle fila inicial Oficial CUT inesperado: %q", repEneOf.Items[0].DetalleFormateado())
	}

	// Verificar consistencia Febrero y Todos los meses (Mes=0)
	repFebOf, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 2, Rubro: "07", TipoRecurso: "A"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Oficial CUT Feb falló: %v", err)
	}
	expectedFebOf := math.Round((expectedEneOf+300.00)*100) / 100
	if math.Abs(repFebOf.SaldoInicialMesAnterior-expectedEneOf) > 0.009 || math.Abs(repFebOf.SaldoFinal-expectedFebOf) > 0.009 {
		t.Fatalf("Nivel 1 (Oficial CUT Febrero): esperaba Inicial=%.2f Final=%.2f, obtuvo %.2f / %.2f",
			expectedEneOf, expectedFebOf, repFebOf.SaldoInicialMesAnterior, repFebOf.SaldoFinal)
	}

	repAllOf, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 0, Rubro: "07", TipoRecurso: "A", ModoVista: "consolidado"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Mes=0 Consolidado falló: %v", err)
	}
	if math.Abs(repAllOf.SaldoFinal-expectedFebOf) > 0.009 || repAllOf.SaldoOperativo != 600.00 {
		t.Fatalf("Mes=0 Consolidado: esperaba SaldoFinal=%.2f SaldoOperativo=600.00, obtuvo %.2f / %.2f", expectedFebOf, repAllOf.SaldoFinal, repAllOf.SaldoOperativo)
	}

	// Filtro por Expediente específico NO debe inyectar saldo sintético CUT
	repExp, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, Expediente: "10"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar por expediente falló: %v", err)
	}
	if len(repExp.Items) != 1 || repExp.SaldoFinal != 500.00 {
		t.Fatalf("Filtro por expediente inyectó indebidamente saldo CUT: len=%d, saldo=%.2f", len(repExp.Items), repExp.SaldoFinal)
	}

	// === SUB-PESTAÑA 4 (FLUJO INTEGRADO BN <-> YG <-> CUT) para RB 08 TR 7 ===
	// Registrar saldo manual para RB 08 TR 7 = 15000.00 -> debe cambiar SaldoBalanceCUT sin tocar SaldoBalanceBN (24000.00)
	if _, err := repo.GuardarSaldoManualCUT(ctx, "2026", "08", "7", 15000.00, "Saldo manual subcuenta CUT 08"); err != nil {
		t.Fatalf("GuardarSaldoManualCUT 08-7 falló: %v", err)
	}
	flujo, err := repo.ObtenerFlujoIntegradoBNCUT(ctx, libroauxiliar.FiltroFlujoIntegradoBNCUT{AnoEje: "2026", Rubro: "08"})
	if err != nil {
		t.Fatalf("ObtenerFlujoIntegradoBNCUT falló: %v", err)
	}
	if len(flujo.Rubros) != 1 {
		t.Fatalf("esperaba 1 rubro en Flujo Integrado, obtuvo %d", len(flujo.Rubros))
	}
	rf08 := flujo.Rubros[0]
	if rf08.SaldoBalanceBN != 24000.00 || rf08.SaldoBalanceCUT != 15000.00 || rf08.SaldoBalanceCUTFmtB != 10000.00 || rf08.FuenteSaldoCUT != libroauxiliar.FuenteSaldoInicialManual {
		t.Fatalf("Flujo Integrado RB 08 inesperado: BN=%.2f CUT=%.2f FmtB=%.2f Fuente=%s",
			rf08.SaldoBalanceBN, rf08.SaldoBalanceCUT, rf08.SaldoBalanceCUTFmtB, rf08.FuenteSaldoCUT)
	}
	// Saldo final CUT RB 08 = 15000 + 150 (interés) - 50 (gasto) = 15100.00
	if rf08.SaldoFinalCUT != 15100.00 || rf08.SaldoFinalConsolidado != 39100.00 {
		t.Fatalf("Flujo Integrado RB 08 saldos finales inesperados: CUT=%.2f Consolidado=%.2f", rf08.SaldoFinalCUT, rf08.SaldoFinalConsolidado)
	}

	// Filtrar Libro Auxiliar por Cuenta BN 2010-001-043 NO debe jalar el saldo CUT 08-7 (2021-001-066)
	repBN, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "08", CuentaSIAF: "2010-001-043"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar cuenta BN falló: %v", err)
	}
	if repBN.SaldoFinal != 24000.00 {
		t.Fatalf("Filtro por cuenta BN 2010-001-043 se contaminó con saldo CUT: obtuvo %.2f", repBN.SaldoFinal)
	}

	// === AUDITORÍA COMPARATIVA (AuditarSaldosInicialesCUT) ===
	aud, err := repo.AuditarSaldosInicialesCUT(ctx, libroauxiliar.FiltroAuditoriaSaldosCUT{AnoEje: "2026"})
	if err != nil {
		t.Fatalf("AuditarSaldosInicialesCUT falló: %v", err)
	}
	if aud.TotalRegistros != 3 || aud.CountOficialCUT != 1 || aud.CountManual != 1 || aud.CountSoloFormatoB != 1 {
		t.Fatalf("KPIs AuditarSaldosInicialesCUT inesperados: total=%d of=%d man=%d fb=%d",
			aud.TotalRegistros, aud.CountOficialCUT, aud.CountManual, aud.CountSoloFormatoB)
	}

	// === ELIMINAR SOLO OFICIAL DE 07-A -> debe retroceder limpiamente al MANUAL (2500.00) ===
	if err := repo.EliminarSaldoInicialCUT(ctx, "2026", "07", "A", "oficial"); err != nil {
		t.Fatalf("EliminarSaldoInicialCUT oficial falló: %v", err)
	}
	repTrasDelOf, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "07", TipoRecurso: "A"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar tras eliminar oficial falló: %v", err)
	}
	if repTrasDelOf.SaldoFinal != 2800.00 || repTrasDelOf.Items[0].FuenteSaldoInicial != libroauxiliar.FuenteSaldoInicialManual {
		t.Fatalf("Tras eliminar oficial esperaba fallback a Manual (2500+500-200=2800), obtuvo %.2f (%s)", repTrasDelOf.SaldoFinal, repTrasDelOf.Items[0].FuenteSaldoInicial)
	}

	// === ELIMINAR TAMBIÉN MANUAL DE 07-A -> debe retroceder a FORMATO B (1000.00) ===
	if err := repo.EliminarSaldoInicialCUT(ctx, "2026", "07", "A", "manual"); err != nil {
		t.Fatalf("EliminarSaldoInicialCUT manual falló: %v", err)
	}
	repTrasDelMan, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "07", TipoRecurso: "A"})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar tras eliminar manual falló: %v", err)
	}
	if repTrasDelMan.SaldoFinal != 1300.00 || repTrasDelMan.Items[0].FuenteSaldoInicial != libroauxiliar.FuenteSaldoInicialFormatoB {
		t.Fatalf("Tras eliminar manual esperaba fallback a Formato B (1300), obtuvo %.2f (%s)", repTrasDelMan.SaldoFinal, repTrasDelMan.Items[0].FuenteSaldoInicial)
	}
}
