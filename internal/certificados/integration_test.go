package certificados_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"ejec-report/internal/certificados"
	"ejec-report/internal/db"
	"ejec-report/internal/parser"
)

func TestCruceRealCertificadosYFormatoA(t *testing.T) {
	csvPath := "../../apuntes/PCA_Certificaciones_Compromiso_2026.csv"
	xlsxPath := "../../apuntes/Formato_A.xlsx"

	csvFile, err := os.Open(csvPath)
	if err != nil {
		t.Skipf("CSV no encontrado, omitiendo test: %v", err)
	}
	defer csvFile.Close()

	xlsxFile, err := os.Open(xlsxPath)
	if err != nil {
		t.Skipf("Excel Formato A no encontrado, omitiendo test: %v", err)
	}
	defer xlsxFile.Close()

	// 1. Procesar CSV de Certificados
	registros, resumenCSV, err := certificados.ProcesarCertificadosCSV(csvFile, filepath.Base(csvPath))
	if err != nil {
		t.Fatalf("error parseando CSV real: %v", err)
	}

	// 2. Procesar Formato A
	resumenSIAF, err := parser.ProcesarFormatoA(xlsxFile, filepath.Base(xlsxPath))
	if err != nil {
		t.Fatalf("error parseando Formato A real: %v", err)
	}

	// 3. Inicializar BD de prueba en memoria o temp
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_cruce_real.db")
	database, err := db.Conectar(dbPath)
	if err != nil {
		t.Fatalf("error al conectar BD: %v", err)
	}
	defer database.Close()

	repo := db.NewRepository(database)
	ctx := context.Background()

	// Guardar ambos datasets en SQLite
	if err := repo.GuardarCertificadosMEF(ctx, resumenCSV.AnoEje, registros); err != nil {
		t.Fatalf("error guardando certificados MEF: %v", err)
	}

	if err := repo.GuardarResumen(ctx, resumenSIAF); err != nil {
		t.Fatalf("error guardando resumen Formato A: %v", err)
	}

	// 4. Verificar Matriz Anual Rubro x Genérica
	matriz, err := repo.ObtenerResumenAnualRubroGenerica(ctx, "2026")
	if err != nil {
		t.Fatalf("error obteniendo matriz anual: %v", err)
	}
	if len(matriz) == 0 {
		t.Fatalf("la matriz anual no tiene datos")
	}

	t.Logf("Matriz anual generada con %d combinaciones Rubro x Genérica", len(matriz))
	for _, m := range matriz[:min(5, len(matriz))] {
		t.Logf("  Rubro %s | Genérica %s | CE: %.2f | CA: %.2f | C: %.2f | D: %.2f | G: %.2f | TotalSaldo: %.2f",
			m.Rubro, m.Generica, m.MontoCertificado, m.CompromisoAnual, m.Compromiso, m.Devengado, m.Girado, m.TotalSaldo)
	}

	// 5. Verificar Consulta de Expedientes vinculados para Certificado 249
	exp249, err := repo.ObtenerExpedientesPorCertificado(ctx, "2026", 249, 0)
	if err != nil {
		t.Fatalf("error consultando certificado 249: %v", err)
	}
	t.Logf("Certificado 249: CE=%.2f, CA=%.2f, Expedientes SIAF vinculados=%d",
		exp249.MontoCertificado, exp249.CompromisoAnual, exp249.TotalExpedientes)

	if exp249.CompromisoAnual == 0 {
		t.Errorf("se esperaba Compromiso Anual mayor a cero para certificado 249")
	}

	// 5b. Verificar Compromisos Anuales (CA) para Certificado 289 (caso de estudio del usuario)
	cas289, err := repo.ObtenerCompromisosAnualesPorCertificado(ctx, "2026", 289)
	if err != nil {
		t.Fatalf("error consultando CAs del certificado 289: %v", err)
	}
	t.Logf("Certificado 289: Total CAs=%d, Total CA=%.2f, Total Comp=%.2f",
		cas289.TotalCAs, cas289.CompromisoAnual, cas289.Compromiso)
	for _, ca := range cas289.Items {
		t.Logf("  CA %s | Rubro %s | Oper %s | Proveedor: %s (%s) | MontoCA: %.2f | C: %.2f | Saldo CA-C: %.2f | Exp SIAF vinculados: %d",
			ca.CANum, ca.Rubro, ca.TipoOperacion, ca.RUCProveedor, ca.NombreProveedor, ca.MontoCA, ca.Compromiso, ca.SaldoCA_C, ca.TotalExpedientes)
	}
	if cas289.TotalCAs == 0 {
		t.Errorf("se esperaban CAs para el certificado 289")
	}

	// 5c. Verificar Expedientes filtrados por la secuencia 4 del Certificado 289
	expCA4, err := repo.ObtenerExpedientesPorCertificado(ctx, "2026", 289, 4)
	if err != nil {
		t.Fatalf("error consultando expedientes del CA 289-004: %v", err)
	}
	t.Logf("Expedientes del CA 289-004: %d registrados", expCA4.TotalExpedientes)
	for _, e := range expCA4.Items {
		t.Logf("  Exp SIAF: %s | CA: %s | Oper: %s | Prov: %s (%s) | C: %.2f | D: %.2f | G: %.2f",
			e.Expediente, e.CANum, e.TipoOperacion, e.RUCProveedor, e.NombreProv, e.Compromiso, e.Devengado, e.Girado)
	}

	// 6. Verificar Consulta Paginada
	pag, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil {
		t.Fatalf("error en consulta paginada: %v", err)
	}
	t.Logf("Total certificados únicos en consulta: %d (Páginas: %d)",
		pag.Paginacion.TotalRegistros, pag.Paginacion.TotalPaginas)
	if pag.Paginacion.TotalRegistros == 0 {
		t.Errorf("se esperaban certificados registrados en la consulta paginada")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
