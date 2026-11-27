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

	// 10. Verificar Fase 2: Reporte Total Girados CUT (upload, tabla, Excel y PDF)
	_, err = repo.GuardarMovimientosLibroFormatoA(ctx, []*libroauxiliar.MovimientoSIAF{
		{
			Fuente:         "formato_a",
			TipoMovimiento: "G",
			AnoEje:         "2026",
			Mes:            1,
			FechaDocB:      "2026-01-30",
			Expediente:     "0000000375",
			Fase:           "G",
			Secuencia:      "0005",
			Correlativo:    "0001",
			Rubro:          "07",
			TipoRecurso:    "A",
			Clasificador:   "2.3.2.7.11.99",
			CuentaSIAF:     "2010-001-045",
			Bnc:            "001",
			CodDocB:        "081",
			NumDocB:        "26000309",
			Monto:          20000.00,
			EstRegistro:    "A",
		},
	})
	if err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoA falló: %v", err)
	}

	if fGir, errOpen := os.Open("../../apuntes/reporte_total_girados_cut.xls"); errOpen == nil {
		defer fGir.Close()
		var bodyGir bytes.Buffer
		mwGir := multipart.NewWriter(&bodyGir)
		partGir, errPart := mwGir.CreateFormFile("archivo", "reporte_total_girados_cut.xls")
		if errPart != nil {
			t.Fatalf("CreateFormFile Girados falló: %v", errPart)
		}
		if _, errCopy := io.Copy(partGir, fGir); errCopy != nil {
			t.Fatalf("io.Copy Girados falló: %v", errCopy)
		}
		mwGir.Close()

		reqUpGir := httptest.NewRequest(http.MethodPost, "/libro-auxiliar/auditoria/girados-cut/upload", &bodyGir)
		reqUpGir.Header.Set("Content-Type", mwGir.FormDataContentType())
		recUpGir := httptest.NewRecorder()
		mux.ServeHTTP(recUpGir, reqUpGir)
		if recUpGir.Code != http.StatusOK {
			t.Fatalf("POST /libro-auxiliar/auditoria/girados-cut/upload código %d: %s", recUpGir.Code, recUpGir.Body.String())
		}
		if !strings.Contains(recUpGir.Body.String(), "RB 07") || !strings.Contains(recUpGir.Body.String(), "TR A") || !strings.Contains(recUpGir.Body.String(), "411") {
			t.Errorf("Respuesta upload Total Girados CUT no identificó RB 07 / TR A / 411 registros: %s", recUpGir.Body.String())
		}

		// 10.1 Verificar que la vista inicial selecciona DISCREPANCIAS por defecto en Total Girados CUT
		reqIdxGir := httptest.NewRequest(http.MethodGet, "/libro-auxiliar?tab=auditoria&subtab=girados", nil)
		recIdxGir := httptest.NewRecorder()
		mux.ServeHTTP(recIdxGir, reqIdxGir)
		if recIdxGir.Code != http.StatusOK {
			t.Fatalf("GET /libro-auxiliar?tab=auditoria&subtab=girados código %d", recIdxGir.Code)
		}
		if !strings.Contains(recIdxGir.Body.String(), `value="DISCREPANCIAS" selected`) {
			t.Errorf("El selector de Estado Conciliación en Total Girados CUT debía iniciar seleccionado en DISCREPANCIAS")
		}

		// 10.2 Búsqueda de Exp. 375 (COINCIDENTE) sin parámetro estadoAuditoriaGirados: debe respetar default DISCREPANCIAS y no listarlo
		reqGirExpDef := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/girados-cut/tabla?anoGirados=2026&mesGirados=1&expedienteGirados=375", nil)
		recGirExpDef := httptest.NewRecorder()
		mux.ServeHTTP(recGirExpDef, reqGirExpDef)
		if recGirExpDef.Code != http.StatusOK {
			t.Fatalf("GET /libro-auxiliar/auditoria/girados-cut/tabla (default) código %d", recGirExpDef.Code)
		}
		if strings.Contains(recGirExpDef.Body.String(), "✔ COINCIDENTE") {
			t.Errorf("Con filtro por defecto DISCREPANCIAS no debía mostrar Exp. 375 COINCIDENTE en la tabla")
		}

		// 10.3 Búsqueda de Exp. 375 seleccionando explícitamente Todos los estados (estadoAuditoriaGirados="")
		reqGirTab := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/girados-cut/tabla?anoGirados=2026&mesGirados=1&expedienteGirados=375&estadoAuditoriaGirados=", nil)
		recGirTab := httptest.NewRecorder()
		mux.ServeHTTP(recGirTab, reqGirTab)
		if recGirTab.Code != http.StatusOK {
			t.Fatalf("GET /libro-auxiliar/auditoria/girados-cut/tabla código %d", recGirTab.Code)
		}
		if !strings.Contains(recGirTab.Body.String(), "0000000375") || !strings.Contains(recGirTab.Body.String(), "20,000.00") || !strings.Contains(recGirTab.Body.String(), "COINCIDENTE") {
			t.Errorf("Tabla auditoría girados no muestra coincidencia para Exp. 375 con Todos los estados: %s", recGirTab.Body.String())
		}

		// 10.4 Verificar paginación por defecto (DISCREPANCIAS: 410 registros -> 5 páginas, 100 en página 1)
		reqGirPag1 := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/girados-cut/tabla?anoGirados=2026&mesGirados=1", nil)
		recGirPag1 := httptest.NewRecorder()
		mux.ServeHTTP(recGirPag1, reqGirPag1)
		if recGirPag1.Code != http.StatusOK {
			t.Fatalf("GET tabla girados página 1 código %d", recGirPag1.Code)
		}
		bodyPag1 := recGirPag1.Body.String()
		if !strings.Contains(bodyPag1, "Mostrando 1 al 100 de 410 registros del filtro") || !strings.Contains(bodyPag1, "Página 1 de 5") || !strings.Contains(bodyPag1, "cambiarPaginaAuditoriaGiradosCUT") || strings.Contains(bodyPag1, "ZgotmplZ") {
			t.Errorf("Paginación página 1 (DISCREPANCIAS) inesperada: hasMostrando=%v hasPag=%v hasBtn=%v hasZgotmplZ=%v",
				strings.Contains(bodyPag1, "Mostrando 1 al 100 de 410 registros del filtro"),
				strings.Contains(bodyPag1, "Página 1 de 5"),
				strings.Contains(bodyPag1, "cambiarPaginaAuditoriaGiradosCUT"),
				strings.Contains(bodyPag1, "ZgotmplZ"))
		}
		if idxPag := strings.Index(bodyPag1, "pagination-bar"); idxPag >= 0 {
			if !strings.Contains(bodyPag1[idxPag:], "Siguiente ▶") {
				t.Errorf("Barra de paginación página 1 no contiene botón Siguiente: %s", bodyPag1[idxPag:])
			}
		} else {
			t.Errorf("Falta div pagination-bar en página 1")
		}
		if !strings.Contains(bodyPag1, "411 giro(s) en CUT") {
			t.Errorf("KPI global debía mostrar 411 giro(s) en CUT incluso filtrando por DISCREPANCIAS")
		}

		// 10.5 Verificar página 2 con Todos los estados (411 registros -> 5 páginas, 101..200)
		reqGirPag2 := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/girados-cut/tabla?anoGirados=2026&mesGirados=1&estadoAuditoriaGirados=&pageGirados=2", nil)
		recGirPag2 := httptest.NewRecorder()
		mux.ServeHTTP(recGirPag2, reqGirPag2)
		if recGirPag2.Code != http.StatusOK {
			t.Fatalf("GET tabla girados página 2 código %d", recGirPag2.Code)
		}
		bodyPag2 := recGirPag2.Body.String()
		if !strings.Contains(bodyPag2, "Mostrando 101 al 200 de 411 registros del filtro") || !strings.Contains(bodyPag2, "Página 2 de 5") || !strings.Contains(bodyPag2, "cambiarPaginaAuditoriaGiradosCUT(1)") {
			t.Errorf("Paginación página 2 (Todos) inesperada")
		}

		reqGirXls := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/girados-cut/exportar/excel?anoGirados=2026&mesGirados=1&estadoAuditoriaGirados=DISCREPANCIAS", nil)
		recGirXls := httptest.NewRecorder()
		mux.ServeHTTP(recGirXls, reqGirXls)
		if recGirXls.Code != http.StatusOK || !strings.Contains(recGirXls.Header().Get("Content-Type"), "spreadsheetml.sheet") {
			t.Errorf("Exportación Excel auditoría girados falló: code=%d", recGirXls.Code)
		}

		reqGirPDF := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/girados-cut/exportar/pdf?anoGirados=2026&mesGirados=1&estadoAuditoriaGirados=DISCREPANCIAS", nil)
		recGirPDF := httptest.NewRecorder()
		mux.ServeHTTP(recGirPDF, reqGirPDF)
		if recGirPDF.Code != http.StatusOK || recGirPDF.Header().Get("Content-Type") != "application/pdf" {
			t.Errorf("Exportación PDF auditoría girados falló: code=%d", recGirPDF.Code)
		}
	}

	// 11. Verificar Fase 3: Estados Bancarios Electrónicos BN + Puente YG (upload, vista, tabla, Excel y PDF)
	if fEEE, errOpen := os.Open("../../apuntes/EEE_IM_0521_042133.xls"); errOpen == nil {
		defer fEEE.Close()
		var bodyEEE bytes.Buffer
		mwEEE := multipart.NewWriter(&bodyEEE)
		partEEE, errPart := mwEEE.CreateFormFile("archivo", "EEE_IM_0521_042133.xls")
		if errPart != nil {
			t.Fatalf("CreateFormFile EEE falló: %v", errPart)
		}
		if _, errCopy := io.Copy(partEEE, fEEE); errCopy != nil {
			t.Fatalf("io.Copy EEE falló: %v", errCopy)
		}
		mwEEE.Close()

		reqUpEEE := httptest.NewRequest(http.MethodPost, "/libro-auxiliar/auditoria/eee-bn/upload", &bodyEEE)
		reqUpEEE.Header.Set("Content-Type", mwEEE.FormDataContentType())
		recUpEEE := httptest.NewRecorder()
		mux.ServeHTTP(recUpEEE, reqUpEEE)
		if recUpEEE.Code != http.StatusOK {
			t.Fatalf("POST /libro-auxiliar/auditoria/eee-bn/upload código %d: %s", recUpEEE.Code, recUpEEE.Body.String())
		}
		if !strings.Contains(recUpEEE.Body.String(), "00521042133") || !strings.Contains(recUpEEE.Body.String(), "RB 08") || !strings.Contains(recUpEEE.Body.String(), "430") {
			t.Errorf("Respuesta upload EEE BN inesperada: %s", recUpEEE.Body.String())
		}

		reqIdxEEE := httptest.NewRequest(http.MethodGet, "/libro-auxiliar?tab=auditoria&subtab=eee", nil)
		recIdxEEE := httptest.NewRecorder()
		mux.ServeHTTP(recIdxEEE, reqIdxEEE)
		if recIdxEEE.Code != http.StatusOK || !strings.Contains(recIdxEEE.Body.String(), "Estados Bancarios Electrónicos") {
			t.Errorf("GET /libro-auxiliar?tab=auditoria&subtab=eee falló: code=%d", recIdxEEE.Code)
		}

		reqTabEEE := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/eee-bn/tabla?anoEEE=2026&rubroEEE=08", nil)
		recTabEEE := httptest.NewRecorder()
		mux.ServeHTTP(recTabEEE, reqTabEEE)
		if recTabEEE.Code != http.StatusOK || !strings.Contains(recTabEEE.Body.String(), "00521042133") || !strings.Contains(recTabEEE.Body.String(), "Página 1 de") {
			t.Errorf("GET /libro-auxiliar/auditoria/eee-bn/tabla falló: code=%d", recTabEEE.Code)
		}

		reqXlsEEE := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/eee-bn/exportar/excel?anoEEE=2026&rubroEEE=08", nil)
		recXlsEEE := httptest.NewRecorder()
		mux.ServeHTTP(recXlsEEE, reqXlsEEE)
		if recXlsEEE.Code != http.StatusOK || !strings.Contains(recXlsEEE.Header().Get("Content-Type"), "spreadsheetml.sheet") {
			t.Errorf("Exportación Excel EEE BN falló: code=%d", recXlsEEE.Code)
		}

		reqPdfEEE := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/eee-bn/exportar/pdf?anoEEE=2026&rubroEEE=08", nil)
		recPdfEEE := httptest.NewRecorder()
		mux.ServeHTTP(recPdfEEE, reqPdfEEE)
		if recPdfEEE.Code != http.StatusOK || recPdfEEE.Header().Get("Content-Type") != "application/pdf" {
			t.Errorf("Exportación PDF EEE BN falló: code=%d", recPdfEEE.Code)
		}

		// Verificar que la tabla EEE BN incluye ahora la Verificación Rápida Mensual de Ingresos BN
		if !strings.Contains(recTabEEE.Body.String(), "Verificación Rápida Mensual de Ingresos en Cuenta BN") {
			t.Errorf("Falta el bloque de Verificación Rápida Mensual de Ingresos BN en subpestaña 3")
		}

		// 12. Verificar Subpestaña 4: Flujo Integrado BN <-> YG <-> CUT (vista, tabla, Excel y PDF)
		reqIdxFlujo := httptest.NewRequest(http.MethodGet, "/libro-auxiliar?tab=auditoria&subtab=flujo", nil)
		recIdxFlujo := httptest.NewRecorder()
		mux.ServeHTTP(recIdxFlujo, reqIdxFlujo)
		if recIdxFlujo.Code != http.StatusOK || !strings.Contains(recIdxFlujo.Body.String(), "Flujo Integrado BN") {
			t.Errorf("GET /libro-auxiliar?tab=auditoria&subtab=flujo falló: code=%d", recIdxFlujo.Code)
		}

		reqTabFlujo := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/flujo-bn-cut/tabla?anoFlujo=2026&rubroFlujo=08", nil)
		recTabFlujo := httptest.NewRecorder()
		mux.ServeHTTP(recTabFlujo, reqTabFlujo)
		if recTabFlujo.Code != http.StatusOK || !strings.Contains(recTabFlujo.Body.String(), "Saldo de Balance 1.9") || !strings.Contains(recTabFlujo.Body.String(), "PUENTE YG") {
			t.Errorf("GET /libro-auxiliar/auditoria/flujo-bn-cut/tabla falló: code=%d", recTabFlujo.Code)
		}

		reqXlsFlujo := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/flujo-bn-cut/exportar/excel?anoFlujo=2026", nil)
		recXlsFlujo := httptest.NewRecorder()
		mux.ServeHTTP(recXlsFlujo, reqXlsFlujo)
		if recXlsFlujo.Code != http.StatusOK || !strings.Contains(recXlsFlujo.Header().Get("Content-Type"), "spreadsheetml.sheet") {
			t.Errorf("Exportación Excel Flujo Integrado falló: code=%d", recXlsFlujo.Code)
		}

		reqPdfFlujo := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/flujo-bn-cut/exportar/pdf?anoFlujo=2026", nil)
		recPdfFlujo := httptest.NewRecorder()
		mux.ServeHTTP(recPdfFlujo, reqPdfFlujo)
		if recPdfFlujo.Code != http.StatusOK || recPdfFlujo.Header().Get("Content-Type") != "application/pdf" {
			t.Errorf("Exportación PDF Flujo Integrado falló: code=%d", recPdfFlujo.Code)
		}
	}
}
