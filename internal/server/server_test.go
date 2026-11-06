package server

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"ejec-report/internal/db"
	"github.com/xuri/excelize/v2"
)

func crearExcelMock(t *testing.T) *bytes.Buffer {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Cabeceras fila 8
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AI8", "Sec. Func.")
	f.SetCellValue(sheet, "AR8", "Monto S/.")

	// Fila 9: Compromiso 1000
	f.SetCellValue(sheet, "A9", "501")
	f.SetCellValue(sheet, "B9", "2026")
	f.SetCellValue(sheet, "L9", "C")
	f.SetCellValue(sheet, "R9", "07")
	f.SetCellValue(sheet, "Y9", "00")
	f.SetCellValue(sheet, "AH9", "2.3.1.5.1.2")
	f.SetCellValue(sheet, "AI9", "0010")
	f.SetCellValue(sheet, "AR9", "1,000.00")

	// Fila 10: Devengado 600
	f.SetCellValue(sheet, "A10", "501")
	f.SetCellValue(sheet, "B10", "2026")
	f.SetCellValue(sheet, "L10", "D")
	f.SetCellValue(sheet, "R10", "07")
	f.SetCellValue(sheet, "Y10", "00")
	f.SetCellValue(sheet, "AH10", "2.3.1.5.1.2")
	f.SetCellValue(sheet, "AI10", "0010")
	f.SetCellValue(sheet, "AR10", "600.00")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error creando excel mock: %v", err)
	}
	return &buf
}

func TestServerEndpoints(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server.db")
	database, err := db.Conectar(tempDB)
	if err != nil {
		t.Fatalf("db.Conectar error: %v", err)
	}
	defer database.Close()
	repo := db.NewRepository(database)

	shutdownChan := make(chan struct{}, 1)
	srv, err := NewServer(repo, shutdownChan)
	if err != nil {
		t.Fatalf("NewServer error: %v", err)
	}

	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("RegistrarRutas error: %v", err)
	}

	// 1. Test GET / (inicial sin datos)
	reqIndex := httptest.NewRequest(http.MethodGet, "/", nil)
	recIndex := httptest.NewRecorder()
	mux.ServeHTTP(recIndex, reqIndex)
	if recIndex.Code != http.StatusOK {
		t.Errorf("GET / retornó status %d; esperaba 200", recIndex.Code)
	}

	// 2. Test GET /static/css/pico.min.css
	reqCSS := httptest.NewRequest(http.MethodGet, "/static/css/pico.min.css", nil)
	recCSS := httptest.NewRecorder()
	mux.ServeHTTP(recCSS, reqCSS)
	if recCSS.Code != http.StatusOK {
		t.Errorf("GET /static/css/pico.min.css retornó status %d; esperaba 200", recCSS.Code)
	}

	// 3. Test POST /upload
	excelBuf := crearExcelMock(t)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("archivo", "test_formato_a.xlsx")
	if err != nil {
		t.Fatalf("CreateFormFile error: %v", err)
	}
	if _, err := part.Write(excelBuf.Bytes()); err != nil {
		t.Fatalf("part.Write error: %v", err)
	}
	writer.Close()

	reqUpload := httptest.NewRequest(http.MethodPost, "/upload", body)
	reqUpload.Header.Set("Content-Type", writer.FormDataContentType())
	recUpload := httptest.NewRecorder()
	mux.ServeHTTP(recUpload, reqUpload)
	if recUpload.Code != http.StatusOK {
		t.Errorf("POST /upload retornó status %d; esperaba 200. Body: %s", recUpload.Code, recUpload.Body.String())
	}

	// 4. Test GET / con datos ya cargados
	reqIndexConDatos := httptest.NewRequest(http.MethodGet, "/", nil)
	recIndexConDatos := httptest.NewRecorder()
	mux.ServeHTTP(recIndexConDatos, reqIndexConDatos)
	if recIndexConDatos.Code != http.StatusOK {
		t.Errorf("GET / con datos retornó status %d; esperaba 200", recIndexConDatos.Code)
	}

	// 5. Test GET /filter
	reqFilter := httptest.NewRequest(http.MethodGet, "/filter?tipoSaldo=con_diferencia&page=1", nil)
	recFilter := httptest.NewRecorder()
	mux.ServeHTTP(recFilter, reqFilter)
	if recFilter.Code != http.StatusOK {
		t.Errorf("GET /filter retornó status %d; esperaba 200", recFilter.Code)
	}
	if !bytes.Contains(recFilter.Body.Bytes(), []byte("Totales de la Selección")) {
		t.Errorf("GET /filter no contiene las tarjetas de totales")
	}

	// 5a. Test GET /filter con filtros especiales
	reqFilterEsp := httptest.NewRequest(http.MethodGet, "/filter?proveedor=TEST&clasificador=2.3.1.5.1.2&tipoOperacion=N&prodPry=3000840&secFunc=0010&fechaDesde=2026-01-01&fechaHasta=2026-12-31&expedientes=501", nil)
	recFilterEsp := httptest.NewRecorder()
	mux.ServeHTTP(recFilterEsp, reqFilterEsp)
	if recFilterEsp.Code != http.StatusOK {
		t.Errorf("GET /filter con filtros especiales retornó status %d; esperaba 200", recFilterEsp.Code)
	}
	if !bytes.Contains(recFilterEsp.Body.Bytes(), []byte("Totales de la Selección")) {
		t.Errorf("GET /filter con filtros especiales no contiene totales")
	}

	// 5b. Test GET /expediente/detalle filtrando por Rubro y TR
	reqDetalle := httptest.NewRequest(http.MethodGet, "/expediente/detalle?exp=501&rubro=07&tr=00", nil)
	recDetalle := httptest.NewRecorder()
	mux.ServeHTTP(recDetalle, reqDetalle)
	if recDetalle.Code != http.StatusOK {
		t.Errorf("GET /expediente/detalle retornó status %d; esperaba 200. Body: %s", recDetalle.Code, recDetalle.Body.String())
	}
	if !bytes.Contains(recDetalle.Body.Bytes(), []byte("2.3.1.5.1.2")) || !bytes.Contains(recDetalle.Body.Bytes(), []byte("0010")) {
		t.Errorf("GET /expediente/detalle no contiene el clasificador o meta esperados: %s", recDetalle.Body.String())
	}
	if !bytes.Contains(recDetalle.Body.Bytes(), []byte("Rubro:")) || !bytes.Contains(recDetalle.Body.Bytes(), []byte("TR:")) {
		t.Errorf("GET /expediente/detalle no contiene los encabezados de Rubro y TR: %s", recDetalle.Body.String())
	}

	// 5c. Test GET /resumen/ejecutivo
	reqResumenEjec := httptest.NewRequest(http.MethodGet, "/resumen/ejecutivo", nil)
	recResumenEjec := httptest.NewRecorder()
	mux.ServeHTTP(recResumenEjec, reqResumenEjec)
	if recResumenEjec.Code != http.StatusOK {
		t.Errorf("GET /resumen/ejecutivo retornó status %d; esperaba 200. Body: %s", recResumenEjec.Code, recResumenEjec.Body.String())
	}
	if !bytes.Contains(recResumenEjec.Body.Bytes(), []byte("TOTAL GENERAL")) || !bytes.Contains(recResumenEjec.Body.Bytes(), []byte("2.3")) {
		t.Errorf("GET /resumen/ejecutivo no contiene el contenido esperado: %s", recResumenEjec.Body.String())
	}

	// 5d. Test GET /resumen/exportar/excel
	reqExportResumen := httptest.NewRequest(http.MethodGet, "/resumen/exportar/excel", nil)
	recExportResumen := httptest.NewRecorder()
	mux.ServeHTTP(recExportResumen, reqExportResumen)
	if recExportResumen.Code != http.StatusOK {
		t.Errorf("GET /resumen/exportar/excel retornó status %d; esperaba 200", recExportResumen.Code)
	}
	if recExportResumen.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Errorf("GET /resumen/exportar/excel Content-Type inesperado: %s", recExportResumen.Header().Get("Content-Type"))
	}
	if recExportResumen.Body.Len() == 0 {
		t.Errorf("GET /resumen/exportar/excel devolvió un cuerpo vacío")
	}

	// 6. Test GET /export
	reqExport := httptest.NewRequest(http.MethodGet, "/export?tipoSaldo=con_diferencia", nil)
	recExport := httptest.NewRecorder()
	mux.ServeHTTP(recExport, reqExport)
	if recExport.Code != http.StatusOK {
		t.Errorf("GET /export retornó status %d; esperaba 200", recExport.Code)
	}
	if recExport.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Errorf("GET /export Content-Type inesperado: %s", recExport.Header().Get("Content-Type"))
	}

	// 7. Test POST /clear
	reqClear := httptest.NewRequest(http.MethodPost, "/clear", nil)
	recClear := httptest.NewRecorder()
	mux.ServeHTTP(recClear, reqClear)
	if recClear.Code != http.StatusOK {
		t.Errorf("POST /clear retornó status %d; esperaba 200", recClear.Code)
	}

	// 8. Test POST /shutdown
	reqShutdown := httptest.NewRequest(http.MethodPost, "/shutdown", nil)
	recShutdown := httptest.NewRecorder()
	mux.ServeHTTP(recShutdown, reqShutdown)
	if recShutdown.Code != http.StatusOK {
		t.Errorf("POST /shutdown retornó status %d; esperaba 200", recShutdown.Code)
	}
	select {
	case <-shutdownChan:
		// OK!
	case <-time.After(500 * time.Millisecond):
		t.Errorf("shutdownChan no recibió señal de apagado tras 500ms")
	}
}

func TestParseFiltroConsulta(t *testing.T) {
	q := url.Values{
		"rubro":         {"07"},
		"tipoRecurso":   {"00"},
		"generica":      {"2.3"},
		"tipoSaldo":     {"con_diferencia"},
		"estadoEnvio":   {"con_v"},
		"busqueda":      {"501"},
		"proveedor":     {"CONSTRUCTORA"},
		"clasificador":  {"2.3.1.5.1.2"},
		"tipoOperacion": {"N"},
		"prodPry":       {"3000840"},
		"secFunc":       {"0035"},
		"fechaDesde":    {"2026-01-01"},
		"fechaHasta":    {"2026-12-31"},
		"expedientes":   {"100, 200, 300"},
		"page":          {"2"},
	}

	f := parseFiltroConsulta(q)
	if f.Rubro != "07" || f.Proveedor != "CONSTRUCTORA" || f.Clasificador != "2.3.1.5.1.2" ||
		f.TipoOperacion != "N" || f.ProdPry != "3000840" || f.SecFunc != "0035" ||
		f.FechaDesde != "2026-01-01" || f.FechaHasta != "2026-12-31" || f.ExpedientesLista != "100, 200, 300" ||
		f.Pagina != 2 || f.PorPagina != 100 {
		t.Errorf("parseFiltroConsulta mapeó campos incorrectamente: %+v", f)
	}
}

func TestParseFiltroCertificados(t *testing.T) {
	q := url.Values{
		"ano":           {"2026"},
		"rubro":         {"08"},
		"secFunc":       {"35"},
		"generica":      {"2.3"},
		"saldo":         {"ca_c"},
		"busqueda":      {"203"},
		"proveedor":     {"PROVEEDOR TEST"},
		"clasificador":  {"2.3.1.5.1.2"},
		"tipoOperacion": {"N"},
		"prodPry":       {"3000840"},
		"fechaDesde":    {"2026-01-01"},
		"fechaHasta":    {"2026-01-31"},
		"expedientes":   {"270, 287"},
		"glosa":         {"UTILES"},
		"pagina":        {"3"},
		"porPagina":     {"50"},
	}

	f := parseFiltroCertificados(q)
	if f.AnoEje != "2026" || f.Rubro != "08" || f.SecFunc != "35" || f.Saldo != "ca_c" ||
		f.Proveedor != "PROVEEDOR TEST" || f.Clasificador != "2.3.1.5.1.2" ||
		f.TipoOperacion != "N" || f.ProdPry != "3000840" || f.FechaDesde != "2026-01-01" ||
		f.FechaHasta != "2026-01-31" || f.Expedientes != "270, 287" || f.Glosa != "UTILES" ||
		f.Pagina != 3 || f.PorPagina != 50 {
		t.Errorf("parseFiltroCertificados mapeó campos incorrectamente: %+v", f)
	}
}

func TestServerNuevasVistasYReportes(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_vistas.db")
	database, err := db.Conectar(tempDB)
	if err != nil {
		t.Fatalf("db.Conectar error: %v", err)
	}
	defer database.Close()
	repo := db.NewRepository(database)

	srv, err := NewServer(repo, nil)
	if err != nil {
		t.Fatalf("NewServer error: %v", err)
	}

	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("RegistrarRutas error: %v", err)
	}

	// 1. GET /carga
	reqCarga := httptest.NewRequest(http.MethodGet, "/carga", nil)
	recCarga := httptest.NewRecorder()
	mux.ServeHTTP(recCarga, reqCarga)
	if recCarga.Code != http.StatusOK {
		t.Errorf("GET /carga retornó status %d; esperaba 200", recCarga.Code)
	}
	if !bytes.Contains(recCarga.Body.Bytes(), []byte("Centro de Carga")) {
		t.Errorf("GET /carga no contiene el texto esperado en el HTML")
	}

	// 2. GET /reportes
	reqReportes := httptest.NewRequest(http.MethodGet, "/reportes", nil)
	recReportes := httptest.NewRecorder()
	mux.ServeHTTP(recReportes, reqReportes)
	if recReportes.Code != http.StatusOK {
		t.Errorf("GET /reportes retornó status %d; esperaba 200", recReportes.Code)
	}
	if !bytes.Contains(recReportes.Body.Bytes(), []byte("Catálogo de Reportes")) {
		t.Errorf("GET /reportes no contiene el texto esperado en el HTML")
	}

	// 3. GET /reportes/cascada
	reqCascada := httptest.NewRequest(http.MethodGet, "/reportes/cascada", nil)
	recCascada := httptest.NewRecorder()
	mux.ServeHTTP(recCascada, reqCascada)
	if recCascada.Code != http.StatusOK {
		t.Errorf("GET /reportes/cascada retornó status %d; esperaba 200", recCascada.Code)
	}
	if !bytes.Contains(recCascada.Body.Bytes(), []byte("Reporte en Cascada")) {
		t.Errorf("GET /reportes/cascada no contiene el texto esperado en el HTML")
	}
	if !bytes.Contains(recCascada.Body.Bytes(), []byte("Año de Ejecución")) || !bytes.Contains(recCascada.Body.Bytes(), []byte("filtro-ano")) {
		t.Errorf("GET /reportes/cascada no contiene el selector de año de ejecución")
	}

	// 4. GET /reportes/cascada/excel
	reqExcel := httptest.NewRequest(http.MethodGet, "/reportes/cascada/excel?ano=2026&rubro=07", nil)
	recExcel := httptest.NewRecorder()
	mux.ServeHTTP(recExcel, reqExcel)
	if recExcel.Code != http.StatusOK {
		t.Errorf("GET /reportes/cascada/excel retornó status %d; esperaba 200", recExcel.Code)
	}
	ctExcel := recExcel.Header().Get("Content-Type")
	if !bytes.Contains([]byte(ctExcel), []byte("spreadsheetml")) {
		t.Errorf("GET /reportes/cascada/excel Content-Type %s no contiene 'spreadsheetml'", ctExcel)
	}

	// 5. GET /reportes/cascada/pdf
	reqPDF := httptest.NewRequest(http.MethodGet, "/reportes/cascada/pdf?anoEje=2026&rubro=07", nil)
	recPDF := httptest.NewRecorder()
	mux.ServeHTTP(recPDF, reqPDF)
	if recPDF.Code != http.StatusOK {
		t.Errorf("GET /reportes/cascada/pdf retornó status %d; esperaba 200", recPDF.Code)
	}
	ctPDF := recPDF.Header().Get("Content-Type")
	if ctPDF != "application/pdf" {
		t.Errorf("GET /reportes/cascada/pdf Content-Type %s; esperaba 'application/pdf'", ctPDF)
	}
	if !bytes.HasPrefix(recPDF.Body.Bytes(), []byte("%PDF")) {
		t.Errorf("GET /reportes/cascada/pdf no genera un archivo PDF válido")
	}
}


