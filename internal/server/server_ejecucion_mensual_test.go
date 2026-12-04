package server

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/db"
	"ejec-report/internal/parser"
	"ejec-report/internal/presupuesto"
)

func TestEndpointsReporteEjecucionMensual(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test_srv_em.db")
	conn, err := db.Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer conn.Close()

	repo := db.NewRepository(conn)
	ctx := context.Background()

	_ = repo.GuardarPresupuestoMEF(ctx, "2026", []*presupuesto.RegistroPresupuesto{
		{
			AnoEje:          "2026",
			CodTipoProd:     "2",
			CodProdProy:     "2435698",
			DescProdProy:    "MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA",
			CodActObra:      "4000084",
			DescActObra:     "MEJORAMIENTO DE VIA LOCAL",
			CodFinalidad:    "0215410",
			DescFinalidad:   "PAVIMENTACION",
			SecFunc:         "0018",
			Rubro:           "07",
			Clasificador:    "2.6.2.3.2.3",
			Certificado:     3355126.48,
			CompromisoAnual: 3355126.48,
		},
	})

	_ = repo.GuardarResumen(ctx, &parser.ResumenSIAF{
		NombreArchivo: "FORMATO_A.xlsx",
		EjecucionMensualDetalle: []*parser.EjecucionMensualDetalleItem{
			{AnoEje: "2026", Mes: 2, Rubro: "07", TipoRecurso: "C", SecFunc: "0018", Clasificador: "2.6.2.3.2.3", ProdPry: "2435698", Fase: "D", Monto: 258060.30, GrupoEstado: "AX"},
		},
	})

	srv, err := NewServer(repo, make(chan struct{}, 1))
	if err != nil {
		t.Fatalf("NewServer falló: %v", err)
	}
	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("RegistrarRutas falló: %v", err)
	}

	// 1. Catálogo /reportes muestra el nuevo reporte
	reqCat := httptest.NewRequest(http.MethodGet, "/reportes", nil)
	recCat := httptest.NewRecorder()
	mux.ServeHTTP(recCat, reqCat)
	if recCat.Code != http.StatusOK || !strings.Contains(recCat.Body.String(), "/reportes/ejecucion-mensual") {
		t.Fatalf("catálogo /reportes no expone enlace a /reportes/ejecucion-mensual (status=%d)", recCat.Code)
	}

	// 2. Vista de filtros /reportes/ejecucion-mensual
	reqIdx := httptest.NewRequest(http.MethodGet, "/reportes/ejecucion-mensual?ano=2026", nil)
	recIdx := httptest.NewRecorder()
	mux.ServeHTTP(recIdx, reqIdx)
	if recIdx.Code != http.StatusOK {
		t.Fatalf("GET /reportes/ejecucion-mensual devolvió %d: %s", recIdx.Code, recIdx.Body.String())
	}
	bodyIdx := recIdx.Body.String()
	if !strings.Contains(bodyIdx, "2435698") || !strings.Contains(bodyIdx, "0215410") {
		t.Errorf("vista de filtros no renderizó Producto/Proyecto ni Finalidad esperados")
	}

	// 3. Exportación Excel
	reqXlsx := httptest.NewRequest(http.MethodGet, "/reportes/ejecucion-mensual/excel?ano=2026&fase=D&prodPry=2435698", nil)
	recXlsx := httptest.NewRecorder()
	mux.ServeHTTP(recXlsx, reqXlsx)
	if recXlsx.Code != http.StatusOK {
		t.Fatalf("GET /reportes/ejecucion-mensual/excel devolvió %d", recXlsx.Code)
	}
	if !strings.Contains(recXlsx.Header().Get("Content-Type"), "spreadsheetml") || recXlsx.Body.Len() == 0 {
		t.Errorf("respuesta Excel inválida: CT=%q len=%d", recXlsx.Header().Get("Content-Type"), recXlsx.Body.Len())
	}

	// 4. Exportación PDF
	reqPDF := httptest.NewRequest(http.MethodGet, "/reportes/ejecucion-mensual/pdf?ano=2026&fase=D&prodPry=2435698", nil)
	recPDF := httptest.NewRecorder()
	mux.ServeHTTP(recPDF, reqPDF)
	if recPDF.Code != http.StatusOK {
		t.Fatalf("GET /reportes/ejecucion-mensual/pdf devolvió %d", recPDF.Code)
	}
	if recPDF.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(recPDF.Body.Bytes(), []byte("%PDF-")) {
		t.Errorf("respuesta PDF inválida: CT=%q", recPDF.Header().Get("Content-Type"))
	}
}
