package server

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/db"
	"ejec-report/internal/libroauxiliar"

	"github.com/xuri/excelize/v2"
)

func crearBufferSaldoCUTXLSX(t *testing.T, rubro, tr, saldo, ano, mes string) []byte {
	t.Helper()
	f := excelize.NewFile()
	sh := f.GetSheetName(0)
	_ = f.SetCellValue(sh, "G1", "REPORTE DE SALDOS")
	_ = f.SetCellValue(sh, "R2", "05/01/2026")
	_ = f.SetCellValue(sh, "R4", "08:30:00")
	_ = f.SetCellValue(sh, "E5", "MUNICIPALIDAD DE PRUEBA")
	_ = f.SetCellValue(sh, "E7", rubro)
	_ = f.SetCellValue(sh, "E9", tr)
	_ = f.SetCellValue(sh, "Q10", saldo)
	_ = f.SetCellValue(sh, "D13", ano)
	_ = f.SetCellValue(sh, "F13", mes)
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("f.Write falló: %v", err)
	}
	_ = f.Close()
	return buf.Bytes()
}

func TestEndpointsSaldosInicialesCUT(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_srv_saldos_cut.db")

	database, err := db.Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer database.Close()

	repo := db.NewRepository(database)
	ctx := context.Background()

	// Sembrar movimientos base en Formato B para 07-A y 08-7
	_, err = repo.GuardarMovimientosLibroFormatoB(ctx, []*libroauxiliar.MovimientoSIAF{
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-10",
			Expediente: "0000000001", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "07", TipoRecurso: "A", Clasificador: "1.9.1.1.1.1", Generica: "1.9",
			AnoCta: "2010", Bnc: "001", Cta: "045", CuentaSIAF: "2010-001-045",
			Monto: 3800000.00, EstRegistro: "A", EsSaldoBalance: true,
		},
		{
			Fuente: "formato_b", TipoMovimiento: "I", AnoEje: "2026", Mes: 1, FechaDocB: "2026-01-10",
			Expediente: "0000000002", Fase: "R", TipoOperacion: "Y", TipoGiro: "Y",
			Rubro: "08", TipoRecurso: "7", Clasificador: "1.9.1.1.1.1", Generica: "1.9",
			AnoCta: "2021", Bnc: "001", Cta: "066", CuentaSIAF: "2021-001-066",
			Monto: 5000.00, EstRegistro: "A", EsSaldoBalance: true,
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

	// 1. Verificar tarjeta en /carga con soporte multi-archivo
	reqCarga := httptest.NewRequest(http.MethodGet, "/carga", nil)
	recCarga := httptest.NewRecorder()
	mux.ServeHTTP(recCarga, reqCarga)
	if recCarga.Code != http.StatusOK {
		t.Fatalf("GET /carga código %d", recCarga.Code)
	}
	bodyCarga := recCarga.Body.String()
	for _, needle := range []string{
		"Saldos Iniciales CUT",
		"/libro-auxiliar/auditoria/saldos-cut/upload",
		`id="input-cut-saldos-carga"`,
		`multiple`,
	} {
		if !strings.Contains(bodyCarga, needle) {
			t.Errorf("GET /carga no contiene %q", needle)
		}
	}

	// 2. Upload simultáneo multi-archivo:
	//    - Archivo 1: real saldoDisponible_07_A.xls (Dic 2025 -> 2026, RB 07 TR A = 3,804,373.02)
	//    - Archivo 2: sintético .xlsx válido con saldo 0.00 (Dic 2025 -> 2026, RB 08 TR 7 = 0.00)
	//    - Archivo 3: sintético .xlsx inválido (Noviembre 2025 -> debe rechazarse)
	var bodyUp bytes.Buffer
	mw := multipart.NewWriter(&bodyUp)

	fReal, err := os.Open("../../apuntes/saldoDisponible_07_A.xls")
	if err != nil {
		t.Fatalf("No se pudo abrir saldoDisponible_07_A.xls: %v", err)
	}
	p1, _ := mw.CreateFormFile("archivo", "saldoDisponible_07_A.xls")
	_, _ = io.Copy(p1, fReal)
	fReal.Close()

	p2, _ := mw.CreateFormFile("archivo", "saldo_08_7_cero.xlsx")
	_, _ = p2.Write(crearBufferSaldoCUTXLSX(t, "IMPUESTOS MUNICIPALES", "SUB CUENTA - IMPUESTOS MUNICIPALES", "0.00", "2025", "Diciembre"))

	p3, _ := mw.CreateFormFile("archivo", "saldo_noviembre_invalido.xlsx")
	_, _ = p3.Write(crearBufferSaldoCUTXLSX(t, "RECURSOS DIRECTAMENTE RECAUDADOS", "SUB CUENTA - RECURSOS DIRECTAMENTE RECAUDADOS", "999.00", "2025", "Noviembre"))

	mw.Close()

	reqUp := httptest.NewRequest(http.MethodPost, "/libro-auxiliar/auditoria/saldos-cut/upload", &bodyUp)
	reqUp.Header.Set("Content-Type", mw.FormDataContentType())
	recUp := httptest.NewRecorder()
	mux.ServeHTTP(recUp, reqUp)
	if recUp.Code != http.StatusOK {
		t.Fatalf("POST upload multi-archivo código %d: %s", recUp.Code, recUp.Body.String())
	}
	respUp := recUp.Body.String()
	if !strings.Contains(respUp, "Se procesaron 2 archivo(s)") ||
		!strings.Contains(respUp, "3,804,373.02") ||
		!strings.Contains(respUp, "RB 08") ||
		!strings.Contains(respUp, "solo se admiten Reportes de Saldos CUT del mes de Diciembre") {
		t.Errorf("Respuesta upload multi-archivo inesperada: %s", respUp)
	}
	if recUp.Header().Get("HX-Trigger") != "recargarAuditoriaSaldos" {
		t.Errorf("Falta header HX-Trigger=recargarAuditoriaSaldos")
	}

	// 3. Guardar saldo manual para RB 09 TR 7 (sin archivo oficial)
	formMan := url.Values{}
	formMan.Set("anoManual", "2026")
	formMan.Set("rubroManual", "09")
	formMan.Set("trManual", "7")
	formMan.Set("montoManual", "42500.50")
	formMan.Set("observacionManual", "Saldo preliminar RDR")
	reqMan := httptest.NewRequest(http.MethodPost, "/libro-auxiliar/auditoria/saldos-cut/manual", strings.NewReader(formMan.Encode()))
	reqMan.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recMan := httptest.NewRecorder()
	mux.ServeHTTP(recMan, reqMan)
	if recMan.Code != http.StatusOK || !strings.Contains(recMan.Body.String(), "42,500.50") {
		t.Fatalf("POST saldo manual falló (%d): %s", recMan.Code, recMan.Body.String())
	}

	// 4. Verificar vista /libro-auxiliar?tab=auditoria&subtab=saldos y tabla parcial
	reqIdx := httptest.NewRequest(http.MethodGet, "/libro-auxiliar?tab=auditoria&subtab=saldos&ano=2026", nil)
	recIdx := httptest.NewRecorder()
	mux.ServeHTTP(recIdx, reqIdx)
	if recIdx.Code != http.StatusOK {
		t.Fatalf("GET /libro-auxiliar?tab=auditoria&subtab=saldos código %d", recIdx.Code)
	}
	bodyIdx := recIdx.Body.String()
	for _, needle := range []string{
		"Saldos Iniciales CUT",
		"3,804,373.02",
		"42,500.50",
		"Oficial CUT",
		"Manual",
	} {
		if !strings.Contains(bodyIdx, needle) {
			t.Errorf("Vista subtab=saldos no contiene %q", needle)
		}
	}

	// 5. Verificar que Pestaña 1 (/libro-auxiliar/tabla) muestra la fila inicial Oficial CUT para RB 07 TR A
	reqTab := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/tabla?ano=2026&mes=1&rubro=07&tipoRecurso=A", nil)
	recTab := httptest.NewRecorder()
	mux.ServeHTTP(recTab, reqTab)
	if recTab.Code != http.StatusOK {
		t.Fatalf("GET /libro-auxiliar/tabla código %d", recTab.Code)
	}
	bodyTab := recTab.Body.String()
	if !strings.Contains(bodyTab, "SALDO OFICIAL CUT - Cierre Dic 2025") || !strings.Contains(bodyTab, "3,804,373.02") {
		t.Errorf("Tabla Libro Auxiliar Enero no muestra Saldo Oficial CUT: %s", bodyTab)
	}

	// 6. Verificar impacto en Sub-pestaña 4 (Flujo Integrado BN <-> YG <-> CUT) para RB 08 (Oficial 0.00) y RB 09 (Manual 42,500.50)
	reqFlujo := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/flujo-bn-cut/tabla?anoFlujo=2026", nil)
	recFlujo := httptest.NewRecorder()
	mux.ServeHTTP(recFlujo, reqFlujo)
	if recFlujo.Code != http.StatusOK {
		t.Fatalf("GET flujo integrado código %d", recFlujo.Code)
	}
	bodyFlujo := recFlujo.Body.String()
	if !strings.Contains(bodyFlujo, "Oficial CUT") || !strings.Contains(bodyFlujo, "42,500.50") || !strings.Contains(bodyFlujo, "Manual") {
		t.Errorf("Flujo integrado no reflejó Oficial CUT y Manual: %s", bodyFlujo)
	}

	// 7. Exportaciones Excel y PDF de Auditoría Saldos CUT
	reqXls := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/saldos-cut/exportar/excel?anoSaldos=2026", nil)
	recXls := httptest.NewRecorder()
	mux.ServeHTTP(recXls, reqXls)
	if recXls.Code != http.StatusOK || !strings.Contains(recXls.Header().Get("Content-Type"), "spreadsheetml.sheet") {
		t.Errorf("Export Excel Saldos CUT falló: code=%d type=%s", recXls.Code, recXls.Header().Get("Content-Type"))
	}

	reqPDF := httptest.NewRequest(http.MethodGet, "/libro-auxiliar/auditoria/saldos-cut/exportar/pdf?anoSaldos=2026", nil)
	recPDF := httptest.NewRecorder()
	mux.ServeHTTP(recPDF, reqPDF)
	if recPDF.Code != http.StatusOK || recPDF.Header().Get("Content-Type") != "application/pdf" {
		t.Errorf("Export PDF Saldos CUT falló: code=%d type=%s", recPDF.Code, recPDF.Header().Get("Content-Type"))
	}

	// 8. Eliminación del saldo manual de RB 09 TR 7
	formDel := url.Values{}
	formDel.Set("ano", "2026")
	formDel.Set("rubro", "09")
	formDel.Set("tipoRecurso", "7")
	formDel.Set("tipo", "manual")
	reqDel := httptest.NewRequest(http.MethodPost, "/libro-auxiliar/auditoria/saldos-cut/eliminar", strings.NewReader(formDel.Encode()))
	reqDel.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recDel := httptest.NewRecorder()
	mux.ServeHTTP(recDel, reqDel)
	if recDel.Code != http.StatusOK || recDel.Header().Get("HX-Trigger") != "recargarAuditoriaSaldos" {
		t.Errorf("POST eliminar saldo manual falló: code=%d trigger=%s", recDel.Code, recDel.Header().Get("HX-Trigger"))
	}
}
