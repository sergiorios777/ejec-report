package server

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/db"
	"ejec-report/internal/libroauxiliar"
)

func TestEndpointsLibroAuxiliarSIAF(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_srv_libro.db")

	database, err := db.Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer database.Close()

	repo := db.NewRepository(database)
	ctx := context.Background()

	_, err = repo.GuardarMovimientosLibroFormatoB(ctx, []*libroauxiliar.MovimientoSIAF{
		{
			Fuente:             "formato_b",
			TipoMovimiento:     "I",
			AnoEje:             "2026",
			Mes:                11,
			FechaDocB:          "2026-11-05",
			Expediente:         "0000000001",
			Fase:               "R",
			TipoOperacion:      "Y",
			TipoGiro:           "Y",
			Rubro:              "08",
			TipoRecurso:        "7",
			Clasificador:       "1.9.1.1.1.1",
			Generica:           "1.9",
			AnoCta:             "2010",
			Bnc:                "001",
			Cta:                "043",
			CuentaSIAF:         "2010-001-043",
			CodDocB:            "066",
			NumDocB:            "001",
			RUCProveedor:       "0",
			NombreBeneficiario: "MDP",
			Detalle:            "Doc.B: 066-001 | Benef: 0 - MDP",
			Monto:              1500.00,
			EstRegistro:        "A",
			EsSaldoBalance:     true,
		},
	}, "reemplazar")
	if err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB falló: %v", err)
	}

	srv, err := NewServer(repo, make(chan struct{}, 1))
	if err != nil {
		t.Fatalf("NewServer falló: %v", err)
	}

	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("RegistrarRutas falló: %v", err)
	}

	// 1. Verificar catálogo /reportes
	reqCat := httptest.NewRequest(http.MethodGet, "/reportes", nil)
	recCat := httptest.NewRecorder()
	mux.ServeHTTP(recCat, reqCat)
	if recCat.Code != http.StatusOK {
		t.Fatalf("GET /reportes código %d", recCat.Code)
	}
	if !strings.Contains(recCat.Body.String(), "Libro auxiliar SIAF") || !strings.Contains(recCat.Body.String(), "/reportes/libro-auxiliar") {
		t.Errorf("GET /reportes no contiene la tarjeta de Libro auxiliar SIAF")
	}

	// 2. Verificar vista de configuración /reportes/libro-auxiliar
	reqIdx := httptest.NewRequest(http.MethodGet, "/reportes/libro-auxiliar", nil)
	recIdx := httptest.NewRecorder()
	mux.ServeHTTP(recIdx, reqIdx)
	if recIdx.Code != http.StatusOK {
		t.Fatalf("GET /reportes/libro-auxiliar código %d", recIdx.Code)
	}
	bodyIdx := recIdx.Body.String()
	for _, needle := range []string{
		"Libro auxiliar SIAF",
		"name=\"ano\"",
		"name=\"mes\"",
		"name=\"rubro\"",
		"name=\"tipoRecurso\"",
		"name=\"cuentaSiaf\"",
		"name=\"clasifIngreso\"",
		"name=\"clasifGasto\"",
		"name=\"expediente\"",
		"name=\"detalle\"",
		"name=\"modo\"",
		"Detallado por clasificador",
		"Consolidado por Documento B",
		"2010-001-043",
	} {
		if !strings.Contains(bodyIdx, needle) {
			t.Errorf("GET /reportes/libro-auxiliar no contiene %q", needle)
		}
	}

	// 3. Verificar exportación Excel /reportes/libro-auxiliar/excel
	reqXlsx := httptest.NewRequest(http.MethodGet, "/reportes/libro-auxiliar/excel?ano=2026&mes=11&modo=detallado", nil)
	recXlsx := httptest.NewRecorder()
	mux.ServeHTTP(recXlsx, reqXlsx)
	if recXlsx.Code != http.StatusOK {
		t.Fatalf("GET /reportes/libro-auxiliar/excel código %d: %s", recXlsx.Code, recXlsx.Body.String())
	}
	if !strings.Contains(recXlsx.Header().Get("Content-Type"), "spreadsheetml.sheet") {
		t.Errorf("Content-Type Excel inesperado: %s", recXlsx.Header().Get("Content-Type"))
	}

	// 4. Verificar exportación PDF /reportes/libro-auxiliar/pdf
	reqPDF := httptest.NewRequest(http.MethodGet, "/reportes/libro-auxiliar/pdf?ano=2026&mes=11&modo=consolidado", nil)
	recPDF := httptest.NewRecorder()
	mux.ServeHTTP(recPDF, reqPDF)
	if recPDF.Code != http.StatusOK {
		t.Fatalf("GET /reportes/libro-auxiliar/pdf código %d: %s", recPDF.Code, recPDF.Body.String())
	}
	if recPDF.Header().Get("Content-Type") != "application/pdf" {
		t.Errorf("Content-Type PDF inesperado: %s", recPDF.Header().Get("Content-Type"))
	}

	// 5. Verificar nuevo Módulo /libro-auxiliar y tabla paginada /libro-auxiliar/tabla
	reqMod := httptest.NewRequest(http.MethodGet, "/libro-auxiliar?ano=2026&mes=1", nil)
	recMod := httptest.NewRecorder()
	mux.ServeHTTP(recMod, reqMod)
	if recMod.Code != http.StatusOK {
		t.Fatalf("GET /libro-auxiliar código %d: %s", recMod.Code, recMod.Body.String())
	}
	bodyMod := recMod.Body.String()
	for _, needle := range []string{
		"Módulo Libro Auxiliar SIAF",
		"/libro-auxiliar/exportar/excel",
		"/libro-auxiliar/exportar/pdf",
		"[SALDO BALANCE 1.9 - Fecha SIAF: 05/11/2026]",
		"01/01/2026",
	} {
		if !strings.Contains(bodyMod, needle) {
			t.Errorf("GET /libro-auxiliar no contiene %q", needle)
		}
	}

	// 6. Verificar endpoint HTMX /libro-auxiliar/tabla para mes 11 (con primera línea de Saldo Inicial arrastrado)
	reqTabla := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/tabla?ano=2026&mes=11&page=1", nil)
	recTabla := httptest.NewRecorder()
	mux.ServeHTTP(recTabla, reqTabla)
	if recTabla.Code != http.StatusOK {
		t.Fatalf("GET /libro-auxiliar/tabla código %d: %s", recTabla.Code, recTabla.Body.String())
	}
	if !strings.Contains(recTabla.Body.String(), "SALDO FINAL ACUMULADO DEL MES ANTERIOR (AL CIERRE DE OCTUBRE)") {
		t.Errorf("GET /libro-auxiliar/tabla mes 11 no contiene la primera línea de Saldo Final Acumulado de Octubre")
	}

	// 7. Verificar que el formulario incluya el trigger 'submit' y el llamado JS correcto a htmx.trigger
	if !strings.Contains(bodyMod, "hx-trigger=\"change from:select, keyup changed delay:350ms from:input[type='text'], submit\"") {
		t.Errorf("GET /libro-auxiliar formulario no contiene el trigger 'submit'")
	}
	if !strings.Contains(bodyMod, "htmx.trigger('#form-modulo-libro-auxiliar', 'submit')") {
		t.Errorf("GET /libro-auxiliar no contiene trigger JS con selector '#form-modulo-libro-auxiliar'")
	}

	// 8. Insertar más de 100 registros para verificar paginación efectiva en /libro-auxiliar/tabla (página 2)
	var muchosMovs []*libroauxiliar.MovimientoSIAF
	for i := 1; i <= 105; i++ {
		muchosMovs = append(muchosMovs, &libroauxiliar.MovimientoSIAF{
			Fuente:             "formato_b",
			TipoMovimiento:     "I",
			AnoEje:             "2026",
			Mes:                1,
			FechaDocB:          "2026-01-15",
			Expediente:         "0000000002",
			Fase:               "R",
			TipoOperacion:      "N",
			TipoGiro:           "N",
			Rubro:              "08",
			TipoRecurso:        "7",
			Clasificador:       "1.1.2.1.1.1",
			Generica:           "1.1",
			AnoCta:             "2010",
			Bnc:                "001",
			Cta:                "043",
			CuentaSIAF:         "2010-001-043",
			CodDocB:            "066",
			NumDocB:            "002",
			RUCProveedor:       "0",
			NombreBeneficiario: "MDP",
			Detalle:            "Ingreso adicional",
			Monto:              10.0,
			EstRegistro:        "A",
		})
	}
	if _, err := repo.GuardarMovimientosLibroFormatoB(ctx, muchosMovs, "acumular"); err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB muchosMovs falló: %v", err)
	}

	// Solicitar página 2
	reqPag2 := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/tabla?ano=2026&mes=1&page=2", nil)
	recPag2 := httptest.NewRecorder()
	mux.ServeHTTP(recPag2, reqPag2)
	if recPag2.Code != http.StatusOK {
		t.Fatalf("GET /libro-auxiliar/tabla page=2 código %d: %s", recPag2.Code, recPag2.Body.String())
	}
	bodyPag2 := recPag2.Body.String()
	if !strings.Contains(bodyPag2, "Página 2 de 2") {
		t.Errorf("GET /libro-auxiliar/tabla page=2 no indica 'Página 2 de 2', body: %s", bodyPag2)
	}
	if !strings.Contains(bodyPag2, "cambiarPaginaLibroAuxiliar(1)") {
		t.Errorf("GET /libro-auxiliar/tabla page=2 no contiene botón para regresar a página 1")
	}

	// 9. Verificar endpoints de Verificación y Auditoría: Techos Financieros CUT
	// Insertar los 2 movimientos de Octubre 2026 RB 07 TR A en Formato B
	_, err = repo.GuardarMovimientosLibroFormatoB(ctx, []*libroauxiliar.MovimientoSIAF{
		{
			Fuente:         "formato_b",
			TipoMovimiento: "I",
			AnoEje:         "2026",
			Mes:            10,
			FechaDocB:      "2026-10-13",
			Expediente:     "0000004455",
			Fase:           "R",
			TipoOperacion:  "Y",
			TipoGiro:       "Y",
			Rubro:          "07",
			TipoRecurso:    "A",
			Clasificador:   "1.4.1.4.5.1",
			Generica:       "1.4",
			CuentaSIAF:     "2010-001-045",
			Monto:          2261222.67,
			EstRegistro:    "A",
		},
		{
			Fuente:         "formato_b",
			TipoMovimiento: "I",
			AnoEje:         "2026",
			Mes:            10,
			FechaDocB:      "2026-10-13",
			Expediente:     "0000004457",
			Fase:           "R",
			TipoOperacion:  "Y",
			TipoGiro:       "Y",
			Rubro:          "07",
			TipoRecurso:    "A",
			Clasificador:   "1.5.1.1.1.1",
			Generica:       "1.5",
			CuentaSIAF:     "2010-001-045",
			Monto:          9543.23,
			EstRegistro:    "A",
		},
	}, "acumular")
	if err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB Octubre falló: %v", err)
	}

	if fCUT, errOpen := os.Open("../../apuntes/reporte_techos_financieros_cut.xls"); errOpen == nil {
		defer fCUT.Close()
		var bodyUpload bytes.Buffer
		mw := multipart.NewWriter(&bodyUpload)
		part, errPart := mw.CreateFormFile("archivo", "reporte_techos_financieros_cut.xls")
		if errPart != nil {
			t.Fatalf("CreateFormFile falló: %v", errPart)
		}
		if _, errCopy := io.Copy(part, fCUT); errCopy != nil {
			t.Fatalf("io.Copy falló: %v", errCopy)
		}
		mw.Close()

		reqUp := httptest.NewRequest(http.MethodPost, "/libro-auxiliar/auditoria/techos-cut/upload", &bodyUpload)
		reqUp.Header.Set("Content-Type", mw.FormDataContentType())
		recUp := httptest.NewRecorder()
		mux.ServeHTTP(recUp, reqUp)
		if recUp.Code != http.StatusOK {
			t.Fatalf("POST /libro-auxiliar/auditoria/techos-cut/upload código %d: %s", recUp.Code, recUp.Body.String())
		}
		if !strings.Contains(recUp.Body.String(), "RB 07") || !strings.Contains(recUp.Body.String(), "TR A") || !strings.Contains(recUp.Body.String(), "2010-001-045") {
			t.Errorf("Respuesta upload Techos CUT no identificó RB 07 / TR A / 2010-001-045: %s", recUp.Body.String())
		}

		// Verificar tabla parcial de auditoría
		reqAudTab := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/techos-cut/tabla?anoAuditoria=2026&mesAuditoria=10", nil)
		recAudTab := httptest.NewRecorder()
		mux.ServeHTTP(recAudTab, reqAudTab)
		if recAudTab.Code != http.StatusOK {
			t.Fatalf("GET /libro-auxiliar/auditoria/techos-cut/tabla código %d", recAudTab.Code)
		}
		if !strings.Contains(recAudTab.Body.String(), "2,261,222.67") || !strings.Contains(recAudTab.Body.String(), "COINCIDENTE") {
			t.Errorf("Tabla de auditoría no muestra coincidencia de S/. 2,261,222.67")
		}

		// Verificar exportación Excel de auditoría
		reqAudXls := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/techos-cut/exportar/excel?anoAuditoria=2026&mesAuditoria=10", nil)
		recAudXls := httptest.NewRecorder()
		mux.ServeHTTP(recAudXls, reqAudXls)
		if recAudXls.Code != http.StatusOK || !strings.Contains(recAudXls.Header().Get("Content-Type"), "spreadsheetml.sheet") {
			t.Errorf("Exportación Excel de auditoría falló: code=%d, type=%s", recAudXls.Code, recAudXls.Header().Get("Content-Type"))
		}

		// Verificar exportación PDF de auditoría
		reqAudPDF := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/techos-cut/exportar/pdf?anoAuditoria=2026&mesAuditoria=10", nil)
		recAudPDF := httptest.NewRecorder()
		mux.ServeHTTP(recAudPDF, reqAudPDF)
		if recAudPDF.Code != http.StatusOK || recAudPDF.Header().Get("Content-Type") != "application/pdf" {
			t.Errorf("Exportación PDF de auditoría falló: code=%d, type=%s", recAudPDF.Code, recAudPDF.Header().Get("Content-Type"))
		}
	}
}
