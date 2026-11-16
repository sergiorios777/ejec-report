package server

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/db"
)

func TestServerPresupuesto_EndToEnd(t *testing.T) {
	tmpDir := t.TempDir()
	database, err := db.Conectar(filepath.Join(tmpDir, "test_srv_ppto.db"))
	if err != nil {
		t.Fatalf("Error conectando DB: %v", err)
	}
	defer database.Close()

	repo := db.NewRepository(database)
	srv, err := NewServer(repo, make(chan struct{}, 1))
	if err != nil {
		t.Fatalf("Error creando servidor: %v", err)
	}

	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("Error registrando rutas: %v", err)
	}

	// 1. Subir ReporteGasto_2026.xlsx a POST /presupuesto/upload
	rutaExcel := filepath.Join("..", "..", "apuntes", "ReporteGasto_2026.xlsx")
	f, err := os.Open(rutaExcel)
	if err != nil {
		t.Skipf("No se encontró ReporteGasto_2026.xlsx: %v", err)
	}
	defer f.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("archivo", "ReporteGasto_2026.xlsx")
	if err != nil {
		t.Fatalf("Error creando form file: %v", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		t.Fatalf("Error copiando archivo: %v", err)
	}
	mw.Close()

	reqUp := httptest.NewRequest(http.MethodPost, "/presupuesto/upload", &body)
	reqUp.Header.Set("Content-Type", mw.FormDataContentType())
	recUp := httptest.NewRecorder()
	mux.ServeHTTP(recUp, reqUp)

	if recUp.Code != http.StatusOK {
		t.Fatalf("Upload falló con código %d: %s", recUp.Code, recUp.Body.String())
	}
	if !strings.Contains(recUp.Body.String(), "3,659,843.95") {
		t.Errorf("Respuesta de upload no contiene el Saldo PIM - CE esperado: %s", recUp.Body.String())
	}

	// 2. Verificar GET /presupuesto
	reqIdx := httptest.NewRequest(http.MethodGet, "/presupuesto", nil)
	recIdx := httptest.NewRecorder()
	mux.ServeHTTP(recIdx, reqIdx)
	if recIdx.Code != http.StatusOK {
		t.Fatalf("GET /presupuesto devolvió %d: %s", recIdx.Code, recIdx.Body.String())
	}
	if !strings.Contains(recIdx.Body.String(), "Libre Disponibilidad") {
		t.Errorf("GET /presupuesto no contiene sección de Libre Disponibilidad")
	}

	// 3. Verificar los 3 modos de agrupación en GET /presupuesto/tabla
	for _, modo := range []string{"detalle", "meta", "programa"} {
		reqTab := httptest.NewRequest(http.MethodGet, "/presupuesto/tabla?ano=2026&agrupacion="+modo+"&estadoSaldo=libre_disp", nil)
		recTab := httptest.NewRecorder()
		mux.ServeHTTP(recTab, reqTab)
		if recTab.Code != http.StatusOK {
			t.Fatalf("GET /presupuesto/tabla (agrupacion=%s) devolvió %d: %s", modo, recTab.Code, recTab.Body.String())
		}

		// Exportar Excel y PDF en cada modo
		reqEx := httptest.NewRequest(http.MethodGet, "/presupuesto/exportar/excel?ano=2026&agrupacion="+modo, nil)
		recEx := httptest.NewRecorder()
		mux.ServeHTTP(recEx, reqEx)
		if recEx.Code != http.StatusOK || recEx.Body.Len() == 0 {
			t.Errorf("Exportar Excel (agrupacion=%s) falló: code=%d, len=%d", modo, recEx.Code, recEx.Body.Len())
		}

		reqPDF := httptest.NewRequest(http.MethodGet, "/presupuesto/exportar/pdf?ano=2026&agrupacion="+modo, nil)
		recPDF := httptest.NewRecorder()
		mux.ServeHTTP(recPDF, reqPDF)
		if recPDF.Code != http.StatusOK || recPDF.Body.Len() == 0 {
			t.Errorf("Exportar PDF (agrupacion=%s) falló: code=%d, len=%d", modo, recPDF.Code, recPDF.Body.Len())
		}
	}

	// 4. Verificar modal GET /presupuesto/detalle?id=1
	reqDet := httptest.NewRequest(http.MethodGet, "/presupuesto/detalle?id=1", nil)
	recDet := httptest.NewRecorder()
	mux.ServeHTTP(recDet, reqDet)
	if recDet.Code != http.StatusOK || !strings.Contains(recDet.Body.String(), "2.3.2.7.11.6") {
		t.Errorf("GET /presupuesto/detalle?id=1 falló: code=%d", recDet.Code)
	}

	// 5. Verificar GET /carga muestra el registro de carga de presupuesto_mef
	reqCarga := httptest.NewRequest(http.MethodGet, "/carga", nil)
	recCarga := httptest.NewRecorder()
	mux.ServeHTTP(recCarga, reqCarga)
	if recCarga.Code != http.StatusOK || !strings.Contains(recCarga.Body.String(), "ReporteGasto_2026.xlsx") {
		t.Errorf("GET /carga no muestra la última carga de ReporteGasto_2026.xlsx")
	}
}
