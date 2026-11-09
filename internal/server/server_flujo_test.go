package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/db"
	"ejec-report/internal/ingresos"
	"ejec-report/internal/parser"
)

func TestServerFlujoEndpoints(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server_flujo.db")
	database, err := db.Conectar(tempDB)
	if err != nil {
		t.Fatalf("db.Conectar error: %v", err)
	}
	defer database.Close()
	repo := db.NewRepository(database)
	ctx := context.Background()

	// Seed datos en ingresos y gastos
	itemsIngresos := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			Rubro:               "08",
			TipoRecurso:         "0",
			RecursoMEF:          "000",
			Origen:              "CUT",
			TipoIngreso:         "S", // Saldo de balance
			MontoAcreditado:     30000.0,
			PorcentajeCorriente: 100.0,
			MontoCorriente:      30000.0,
			EsProyectado:        false,
		},
		{
			AnoEje:              "2026",
			Mes:                 2,
			Rubro:               "08",
			TipoRecurso:         "0",
			RecursoMEF:          "001",
			Origen:              "CUT",
			TipoIngreso:         "I",
			MontoAcreditado:     15000.0,
			PorcentajeCapital:   100.0,
			MontoCapital:        15000.0,
			EsProyectado:        true,
		},
	}
	if _, err := repo.GuardarOReemplazarIngresos(ctx, itemsIngresos, "reemplazar"); err != nil {
		t.Fatalf("GuardarOReemplazarIngresos error: %v", err)
	}

	resumenSIAF := &parser.ResumenSIAF{
		NombreArchivo: "test_flujo.xlsx",
		GastosMensuales: []*parser.GastoMensualItem{
			{
				AnoEje:      "2026",
				Mes:         2,
				Rubro:       "08",
				TipoRecurso: "0",
				Generica:    "2.6",
				Categoria:   "capital",
				Fase:        "G",
				Monto:       10000.0,
			},
		},
	}
	if err := repo.GuardarResumen(ctx, resumenSIAF); err != nil {
		t.Fatalf("GuardarResumen error: %v", err)
	}

	shutdownChan := make(chan struct{}, 1)
	srv, err := NewServer(repo, shutdownChan)
	if err != nil {
		t.Fatalf("NewServer error: %v", err)
	}

	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("RegistrarRutas error: %v", err)
	}

	// 1. GET /flujo (Página principal)
	reqPrincipal := httptest.NewRequest(http.MethodGet, "/flujo", nil)
	recPrincipal := httptest.NewRecorder()
	mux.ServeHTTP(recPrincipal, reqPrincipal)
	if recPrincipal.Code != http.StatusOK {
		t.Errorf("GET /flujo status %d; esperaba 200", recPrincipal.Code)
	}
	bodyPrincipal := recPrincipal.Body.String()
	if !strings.Contains(bodyPrincipal, "Analizador SIAF - Flujo de Caja") {
		t.Errorf("GET /flujo no contiene el encabezado principal")
	}
	if !strings.Contains(bodyPrincipal, "Parámetros y Filtros de Evaluación") {
		t.Errorf("GET /flujo no contiene la sección de filtros")
	}

	// 2. GET /flujo/tabla (HTMX parcial con filtros)
	reqTabla := httptest.NewRequest(http.MethodGet, "/flujo/tabla?ano=2026&mesLimite=6&fase=G", nil)
	recTabla := httptest.NewRecorder()
	mux.ServeHTTP(recTabla, reqTabla)
	if recTabla.Code != http.StatusOK {
		t.Errorf("GET /flujo/tabla status %d; esperaba 200", recTabla.Code)
	}
	bodyTabla := recTabla.Body.String()
	// Verificamos que se rendericen los bloques clave
	if !strings.Contains(bodyTabla, "SECCIÓN 1. INGRESOS") {
		t.Errorf("GET /flujo/tabla no contiene Bloque 1 Ingresos")
	}
	if !strings.Contains(bodyTabla, "SECCIÓN 2. GASTOS") {
		t.Errorf("GET /flujo/tabla no contiene Bloque 2 Gastos")
	}
	if !strings.Contains(bodyTabla, "SECCIÓN 3. SALDOS MENSUALES") {
		t.Errorf("GET /flujo/tabla no contiene Bloque 3 Saldos")
	}
	if !strings.Contains(bodyTabla, "SECCIÓN 4. FLUJO ACUMULADO") {
		t.Errorf("GET /flujo/tabla no contiene Bloque 4 Flujo Acumulado")
	}
	if !strings.Contains(bodyTabla, "Sección 4. Alertas de Flujo de Caja") {
		t.Errorf("GET /flujo/tabla no contiene la sección de alertas")
	}

	// 3. GET /flujo/exportar (Descarga de archivo Excel .xlsx)
	reqExportar := httptest.NewRequest(http.MethodGet, "/flujo/exportar?ano=2026&fase=G", nil)
	recExportar := httptest.NewRecorder()
	mux.ServeHTTP(recExportar, reqExportar)
	if recExportar.Code != http.StatusOK {
		t.Errorf("GET /flujo/exportar status %d; esperaba 200", recExportar.Code)
	}
	contentType := recExportar.Header().Get("Content-Type")
	if !strings.Contains(contentType, "spreadsheetml.sheet") {
		t.Errorf("Content-Type inesperado: %s", contentType)
	}
	contentDisp := recExportar.Header().Get("Content-Disposition")
	if !strings.Contains(contentDisp, "Flujo_Caja_2026") {
		t.Errorf("Content-Disposition inesperado: %s", contentDisp)
	}
	if recExportar.Body.Len() < 1000 {
		t.Errorf("El archivo Excel descargado es demasiado pequeño (%d bytes)", recExportar.Body.Len())
	}
}

func TestServerFlujoComparacionFuentes(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server_flujo_fuentes.db")
	database, err := db.Conectar(tempDB)
	if err != nil {
		t.Fatalf("db.Conectar error: %v", err)
	}
	defer database.Close()
	repo := db.NewRepository(database)
	ctx := context.Background()

	// Seed fuente "propia" (10,000) vs fuente "formato_b" (45,000)
	items := []*ingresos.IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			Rubro:               "09",
			TipoRecurso:         "7",
			Origen:              "BN",
			TipoIngreso:         "A",
			Fuente:              "propia",
			MontoAcreditado:     10000.0,
			PorcentajeCorriente: 100.0,
			MontoCorriente:      10000.0,
		},
		{
			AnoEje:              "2026",
			Mes:                 1,
			Rubro:               "09",
			TipoRecurso:         "7",
			Origen:              "BN",
			TipoIngreso:         "A",
			Fuente:              "formato_b",
			AnoCta:              "2016",
			Bnc:                 "001",
			Cta:                 "036",
			MontoAcreditado:     45000.0,
			PorcentajeCorriente: 100.0,
			MontoCorriente:      45000.0,
		},
	}
	if _, err := repo.GuardarOReemplazarIngresos(ctx, items, "reemplazar"); err != nil {
		t.Fatalf("GuardarOReemplazarIngresos error: %v", err)
	}

	shutdownChan := make(chan struct{}, 1)
	srv, _ := NewServer(repo, shutdownChan)
	mux := http.NewServeMux()
	_ = srv.RegistrarRutas(mux)

	// 1. Evaluar flujo con fuente=propia
	reqPropia := httptest.NewRequest(http.MethodGet, "/flujo/tabla?ano=2026&fuente=propia", nil)
	recPropia := httptest.NewRecorder()
	mux.ServeHTTP(recPropia, reqPropia)
	if !strings.Contains(recPropia.Body.String(), "10,000.00") || !strings.Contains(recPropia.Body.String(), "Propia") {
		t.Errorf("GET /flujo/tabla?fuente=propia no muestra los datos de fuente propia")
	}

	// 2. Evaluar flujo con fuente=formato_b
	reqFB := httptest.NewRequest(http.MethodGet, "/flujo/tabla?ano=2026&fuente=formato_b", nil)
	recFB := httptest.NewRecorder()
	mux.ServeHTTP(recFB, reqFB)
	if !strings.Contains(recFB.Body.String(), "45,000.00") || !strings.Contains(recFB.Body.String(), "Formato B (SIAF)") {
		t.Errorf("GET /flujo/tabla?fuente=formato_b no muestra los datos de Formato B")
	}
}
