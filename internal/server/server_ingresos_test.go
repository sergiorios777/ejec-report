package server

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/db"
	"github.com/xuri/excelize/v2"
)

func crearExcelIngresosMock(t *testing.T) *bytes.Buffer {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Encabezados fila 1
	f.SetCellValue(sheet, "A1", "Tipo Ingreso")
	f.SetCellValue(sheet, "B1", "Año")
	f.SetCellValue(sheet, "C1", "Rubro")
	f.SetCellValue(sheet, "D1", "Recurso")
	f.SetCellValue(sheet, "E1", "Origen")
	f.SetCellValue(sheet, "F1", "Mes")
	f.SetCellValue(sheet, "G1", "Monto Autorizado")
	f.SetCellValue(sheet, "H1", "Monto Acreditado")

	// Fila 2: Foncomun
	f.SetCellValue(sheet, "A2", "A")
	f.SetCellValue(sheet, "B2", "2026")
	f.SetCellValue(sheet, "C2", "07")
	f.SetCellValue(sheet, "D2", "458")
	f.SetCellValue(sheet, "E2", "CUT")
	f.SetCellValue(sheet, "F2", "1")
	f.SetCellValue(sheet, "G2", "10,000.00")
	f.SetCellValue(sheet, "H2", "10,000.00")

	// Fila 3: Canon Minero
	f.SetCellValue(sheet, "A3", "A")
	f.SetCellValue(sheet, "B3", "2026")
	f.SetCellValue(sheet, "C3", "18")
	f.SetCellValue(sheet, "D3", "090")
	f.SetCellValue(sheet, "E3", "CUT")
	f.SetCellValue(sheet, "F3", "2")
	f.SetCellValue(sheet, "G3", "30,000.00")
	f.SetCellValue(sheet, "H3", "30,000.00")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error creando excel ingresos mock: %v", err)
	}
	return &buf
}

func TestServerIngresosEndpoints(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server_ingresos.db")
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

	// 1. GET /ingresos (vista principal)
	req := httptest.NewRequest(http.MethodGet, "/ingresos", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /ingresos status %d; esperaba 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Módulo de Ingresos Municipales") {
		t.Errorf("GET /ingresos no contiene el título esperado")
	}

	// 2. POST /ingresos/upload (carga XLSX)
	excelBuf := crearExcelIngresosMock(t)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("modo", "reemplazar")
	part, err := writer.CreateFormFile("archivo", "ingresos_2026.xlsx")
	if err != nil {
		t.Fatalf("CreateFormFile error: %v", err)
	}
	if _, err := part.Write(excelBuf.Bytes()); err != nil {
		t.Fatalf("part.Write error: %v", err)
	}
	writer.Close()

	reqUpload := httptest.NewRequest(http.MethodPost, "/ingresos/upload", body)
	reqUpload.Header.Set("Content-Type", writer.FormDataContentType())
	recUpload := httptest.NewRecorder()
	mux.ServeHTTP(recUpload, reqUpload)
	if recUpload.Code != http.StatusOK {
		t.Errorf("POST /ingresos/upload status %d; esperaba 200", recUpload.Code)
	}
	if !strings.Contains(recUpload.Body.String(), "procesado con éxito") {
		t.Errorf("POST /ingresos/upload respuesta inesperada: %s", recUpload.Body.String())
	}

	// 3. GET /ingresos/matriz
	reqMatriz := httptest.NewRequest(http.MethodGet, "/ingresos/matriz?ano=2026", nil)
	recMatriz := httptest.NewRecorder()
	mux.ServeHTTP(recMatriz, reqMatriz)
	if recMatriz.Code != http.StatusOK {
		t.Errorf("GET /ingresos/matriz status %d; esperaba 200", recMatriz.Code)
	}
	if !strings.Contains(recMatriz.Body.String(), "Consolidado Mensual de Ingresos") {
		t.Errorf("GET /ingresos/matriz no contiene cabecera esperada")
	}

	// 4. GET /ingresos/grafico/datos
	reqGraf := httptest.NewRequest(http.MethodGet, "/ingresos/grafico/datos?ano=2026&rubro=07&tr=A", nil)
	recGraf := httptest.NewRecorder()
	mux.ServeHTTP(recGraf, reqGraf)
	if recGraf.Code != http.StatusOK {
		t.Errorf("GET /ingresos/grafico/datos status %d; esperaba 200", recGraf.Code)
	}
	if !strings.Contains(recGraf.Body.String(), `"rubro":"07"`) {
		t.Errorf("GET /ingresos/grafico/datos JSON inesperado: %s", recGraf.Body.String())
	}

	// 5. GET /ingresos/tabla
	reqTabla := httptest.NewRequest(http.MethodGet, "/ingresos/tabla?anoEje=2026", nil)
	recTabla := httptest.NewRecorder()
	mux.ServeHTTP(recTabla, reqTabla)
	if recTabla.Code != http.StatusOK {
		t.Errorf("GET /ingresos/tabla status %d; esperaba 200", recTabla.Code)
	}
	if !strings.Contains(recTabla.Body.String(), "10,000.00") {
		t.Errorf("GET /ingresos/tabla no contiene el monto esperado")
	}

	// 6. GET /ingresos/nuevo
	reqNuevo := httptest.NewRequest(http.MethodGet, "/ingresos/nuevo", nil)
	recNuevo := httptest.NewRecorder()
	mux.ServeHTTP(recNuevo, reqNuevo)
	if recNuevo.Code != http.StatusOK {
		t.Errorf("GET /ingresos/nuevo status %d; esperaba 200", recNuevo.Code)
	}

	// 7. POST /ingresos/guardar (manual con cuenta, embargo y servicio de deuda)
	formGuardar := url.Values{
		"anoEje":              {"2026"},
		"mes":                 {"3"},
		"tipoIngreso":         {"A"},
		"rubro":               {"07"},
		"recursoMEF":          {"458"},
		"tipoRecurso":         {"A"},
		"origen":              {"CUT"},
		"montoAutorizado":     {"15000.00"},
		"montoAcreditado":     {"15000.00"},
		"porcentajeCorriente": {"80.00"},
		"porcentajeCapital":   {"10.00"},
		"porcentajeDeuda":     {"10.00"},
		"montoCorriente":      {"12000.00"},
		"montoCapital":        {"1500.00"},
		"montoDeuda":          {"1500.00"},
		"nombreCuenta":        {"Cta Corriente Banco de la Nacion"},
		"estaEmbargado":       {"on"},
	}
	reqGuardar := httptest.NewRequest(http.MethodPost, "/ingresos/guardar", strings.NewReader(formGuardar.Encode()))
	reqGuardar.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recGuardar := httptest.NewRecorder()
	mux.ServeHTTP(recGuardar, reqGuardar)
	if recGuardar.Code != http.StatusOK {
		t.Errorf("POST /ingresos/guardar status %d; esperaba 200", recGuardar.Code)
	}

	// 7b. Verificar que la tabla muestra la cuenta, el badge de embargado y el monto de deuda
	reqTablaEmb := httptest.NewRequest(http.MethodGet, "/ingresos/tabla?anoEje=2026&estaEmbargado=1", nil)
	recTablaEmb := httptest.NewRecorder()
	mux.ServeHTTP(recTablaEmb, reqTablaEmb)
	if recTablaEmb.Code != http.StatusOK {
		t.Errorf("GET /ingresos/tabla?estaEmbargado=1 status %d; esperaba 200", recTablaEmb.Code)
	}
	if !strings.Contains(recTablaEmb.Body.String(), "Cta Corriente Banco de la Nacion") || !strings.Contains(recTablaEmb.Body.String(), "Embargado") {
		t.Errorf("GET /ingresos/tabla?estaEmbargado=1 no contiene la cuenta o el badge de embargado")
	}
	if !strings.Contains(recTablaEmb.Body.String(), "1,500.00") || !strings.Contains(recTablaEmb.Body.String(), "Servicio de Deuda Calculado") {
		t.Errorf("GET /ingresos/tabla?estaEmbargado=1 no muestra el monto o tarjeta de Servicio de Deuda")
	}

	// 8. GET /ingresos/reglas & POST /ingresos/reglas
	reqReglas := httptest.NewRequest(http.MethodGet, "/ingresos/reglas", nil)
	recReglas := httptest.NewRecorder()
	mux.ServeHTTP(recReglas, reqReglas)
	if recReglas.Code != http.StatusOK {
		t.Errorf("GET /ingresos/reglas status %d; esperaba 200", recReglas.Code)
	}

	formRegla := url.Values{
		"rubro":               {"09"},
		"tipoRecurso":         {"7"},
		"porcentajeCorriente": {"85.00"},
		"porcentajeCapital":   {"10.00"},
		"porcentajeDeuda":     {"5.00"},
		"descripcion":         {"RDR: 85% Corriente, 10% Capital, 5% Deuda"},
	}
	reqPostRegla := httptest.NewRequest(http.MethodPost, "/ingresos/reglas", strings.NewReader(formRegla.Encode()))
	reqPostRegla.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recPostRegla := httptest.NewRecorder()
	mux.ServeHTTP(recPostRegla, reqPostRegla)
	if recPostRegla.Code != http.StatusOK {
		t.Errorf("POST /ingresos/reglas status %d; esperaba 200", recPostRegla.Code)
	}
	if !strings.Contains(recPostRegla.Body.String(), "RDR: 85% Corriente, 10% Capital, 5% Deuda") || !strings.Contains(recPostRegla.Body.String(), "5.0%") {
		t.Errorf("POST /ingresos/reglas no contiene la nueva regla o su porcentaje de deuda")
	}

	// 9. GET /ingresos/exportar
	reqExport := httptest.NewRequest(http.MethodGet, "/ingresos/exportar?anoEje=2026", nil)
	recExport := httptest.NewRecorder()
	mux.ServeHTTP(recExport, reqExport)
	if recExport.Code != http.StatusOK {
		t.Errorf("GET /ingresos/exportar status %d; esperaba 200", recExport.Code)
	}
	if !strings.Contains(recExport.Header().Get("Content-Type"), "spreadsheetml") {
		t.Errorf("GET /ingresos/exportar Content-Type inesperado: %s", recExport.Header().Get("Content-Type"))
	}
	if !strings.Contains(recExport.Header().Get("Content-Disposition"), "Ingresos_Municipales_2026.xlsx") {
		t.Errorf("GET /ingresos/exportar Content-Disposition inesperado: %s", recExport.Header().Get("Content-Disposition"))
	}
	if recExport.Body.Len() == 0 {
		t.Errorf("GET /ingresos/exportar cuerpo vacío")
	}
}

func crearExcelFormatoBMock(t *testing.T) *bytes.Buffer {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Encabezados en fila 11
	f.SetCellValue(sheet, "A11", "Expediente\nSIAF")
	f.SetCellValue(sheet, "B11", "Año \nEjec")
	f.SetCellValue(sheet, "C11", "Mes\nEje")
	f.SetCellValue(sheet, "E11", "Tipo\nOp.")
	f.SetCellValue(sheet, "G11", "Fase")
	f.SetCellValue(sheet, "H11", "Clasificación")
	f.SetCellValue(sheet, "J11", "RB")
	f.SetCellValue(sheet, "N11", "Fecha \nDoc. A")
	f.SetCellValue(sheet, "P11", "MP\nTR")
	f.SetCellValue(sheet, "R11", "Año")
	f.SetCellValue(sheet, "S11", "Bnc")
	f.SetCellValue(sheet, "T11", "Cta.")
	f.SetCellValue(sheet, "AG11", "Est\nRegistro")
	f.SetCellValue(sheet, "AL11", "Mes\nCtb")
	f.SetCellValue(sheet, "AP11", "Monto\nNacional")

	// Fila 12: Fase R válida (RB 09, MPTR 0 -> TR 7, Clasif 1.3.2.1.1.1 -> Tipo A)
	f.SetCellValue(sheet, "A12", "0000000101")
	f.SetCellValue(sheet, "B12", "2026")
	f.SetCellValue(sheet, "C12", "01")
	f.SetCellValue(sheet, "E12", "Y")
	f.SetCellValue(sheet, "G12", "R")
	f.SetCellValue(sheet, "H12", "1.3.2.1.1.1")
	f.SetCellValue(sheet, "J12", "09")
	f.SetCellValue(sheet, "N12", "15/01/2026")
	f.SetCellValue(sheet, "P12", "0")
	f.SetCellValue(sheet, "R12", "2016")
	f.SetCellValue(sheet, "S12", "001")
	f.SetCellValue(sheet, "T12", "036")
	f.SetCellValue(sheet, "AG12", "A")
	f.SetCellValue(sheet, "AL12", "01")
	f.SetCellValue(sheet, "AP12", "22,500.00")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error creando excel Formato B mock: %v", err)
	}
	return &buf
}

func TestServerIngresosUploadFormatoB(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server_formato_b.db")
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

	excelBuf := crearExcelFormatoBMock(t)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("modo", "reemplazar")
	part, err := writer.CreateFormFile("archivo", "FORMATO_B_2026.xlsx")
	if err != nil {
		t.Fatalf("CreateFormFile error: %v", err)
	}
	_, _ = part.Write(excelBuf.Bytes())
	writer.Close()

	reqUpload := httptest.NewRequest(http.MethodPost, "/ingresos/upload-formato-b", body)
	reqUpload.Header.Set("Content-Type", writer.FormDataContentType())
	recUpload := httptest.NewRecorder()
	mux.ServeHTTP(recUpload, reqUpload)
	if recUpload.Code != http.StatusOK {
		t.Errorf("POST /ingresos/upload-formato-b status %d; esperaba 200", recUpload.Code)
	}
	if !strings.Contains(recUpload.Body.String(), "Formato B SIAF") || !strings.Contains(recUpload.Body.String(), "22,500.00") {
		t.Errorf("POST /ingresos/upload-formato-b respuesta inesperada: %s", recUpload.Body.String())
	}

	// Verificar tabla filtrada por fuente=formato_b
	reqTabla := httptest.NewRequest(http.MethodGet, "/ingresos/tabla?anoEje=2026&fuente=formato_b", nil)
	recTabla := httptest.NewRecorder()
	mux.ServeHTTP(recTabla, reqTabla)
	if recTabla.Code != http.StatusOK {
		t.Errorf("GET /ingresos/tabla?fuente=formato_b status %d; esperaba 200", recTabla.Code)
	}
	if !strings.Contains(recTabla.Body.String(), "22,500.00") || !strings.Contains(recTabla.Body.String(), "2016-001-036") {
		t.Errorf("GET /ingresos/tabla?fuente=formato_b no muestra el monto o código de cuenta SIAF esperado")
	}
}

func TestServerGuardarMultiplesIngresosMismoRubroTR(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server_multi_ingresos.db")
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

	// 1. Primer ingreso manual: Rubro 00, TR 0, Enero, 24800.00 (100% Corriente)
	form1 := url.Values{
		"id":                  {"0"},
		"fuente":              {"propia"},
		"anoEje":              {"2026"},
		"mes":                 {"1"},
		"tipoIngreso":         {"A"},
		"rubro":               {"00"},
		"tipoRecurso":         {"0"},
		"origen":              {"CUT"},
		"montoAutorizado":     {"24800.00"},
		"montoAcreditado":     {"24800.00"},
		"porcentajeCorriente": {"100.00"},
		"porcentajeCapital":   {"0.00"},
		"porcentajeDeuda":     {"0.00"},
		"montoCorriente":      {"24800.00"},
		"montoCapital":        {"0.00"},
		"montoDeuda":          {"0.00"},
	}
	req1 := httptest.NewRequest(http.MethodPost, "/ingresos/guardar", strings.NewReader(form1.Encode()))
	req1.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec1 := httptest.NewRecorder()
	mux.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("POST /ingresos/guardar (1) status %d; esperaba 200", rec1.Code)
	}

	// 2. Segundo ingreso manual: Rubro 00, TR 0, Enero, 48193.55 (100% Capital)
	form2 := url.Values{
		"id":                  {"0"},
		"fuente":              {"propia"},
		"anoEje":              {"2026"},
		"mes":                 {"1"},
		"tipoIngreso":         {"A"},
		"rubro":               {"00"},
		"tipoRecurso":         {"0"},
		"origen":              {"CUT"},
		"montoAutorizado":     {"48193.55"},
		"montoAcreditado":     {"48193.55"},
		"porcentajeCorriente": {"0.00"},
		"porcentajeCapital":   {"100.00"},
		"porcentajeDeuda":     {"0.00"},
		"montoCorriente":      {"0.00"},
		"montoCapital":        {"48193.55"},
		"montoDeuda":          {"0.00"},
	}
	req2 := httptest.NewRequest(http.MethodPost, "/ingresos/guardar", strings.NewReader(form2.Encode()))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("POST /ingresos/guardar (2) status %d; esperaba 200", rec2.Code)
	}

	// 3. Consultar tabla filtrada por rubro=00 y tipoRecurso=0
	reqTabla := httptest.NewRequest(http.MethodGet, "/ingresos/tabla?anoEje=2026&rubro=00&tipoRecurso=0&fuente=propia", nil)
	recTabla := httptest.NewRecorder()
	mux.ServeHTTP(recTabla, reqTabla)
	if recTabla.Code != http.StatusOK {
		t.Fatalf("GET /ingresos/tabla status %d; esperaba 200", recTabla.Code)
	}
	body := recTabla.Body.String()
	if !strings.Contains(body, "24,800.00") || !strings.Contains(body, "48,193.55") || !strings.Contains(body, "72,993.55") {
		t.Errorf("la tabla filtrada no muestra ambos ingresos y su suma total (72,993.55):\n%s", body)
	}
}

func TestServerIngresosMigrarBNCUT(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server_migrar_bncut.db")
	database, err := db.Conectar(tempDB)
	if err != nil {
		t.Fatalf("db.Conectar error: %v", err)
	}
	defer database.Close()
	repo := db.NewRepository(database)

	// Sembrar datos mínimos de EEE BN y Techos CUT para 2026
	_, err = database.Exec(`
		INSERT INTO eee_movimientos_bn (
			ano_eje, mes, dia, fecha, numero_cuenta_bn, rubro, tipo_recurso, transaccion, codificacion, cargo, abono, saldo, es_saldo_inicial
		) VALUES
		('2026', 3, 10, '2026-03-10', '00521042133', '08', '0', 'ENTREGA EFECTIVO', 'EE 0529', 0, 25000.00, 25000.00, 0),
		('2026', 3, 12, '2026-03-12', '00521042133', '08', '0', 'CHEQUES PAGADORES', '80763900', 20000.00, 0, 5000.00, 0);

		INSERT INTO cut_techos_financieros (
			ano_eje, mes, dia, fecha, rubro, tipo_recurso, concepto, monto
		) VALUES
		('2026', 3, 13, '2026-03-13', '08', '7', 'ASIGNACION', 20000.00),
		('2026', 3, 25, '2026-03-25', '08', '7', 'ASIGNACION', 4200.00),
		('2026', 3, 31, '2026-03-31', '08', '7', 'INTERESES', 180.50);
	`)
	if err != nil {
		t.Fatalf("error sembrando datos BN/CUT: %v", err)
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

	// 1. Verificar que GET /ingresos incluye el bloque compacto de botones y el botón de migración
	reqIdx := httptest.NewRequest(http.MethodGet, "/ingresos", nil)
	recIdx := httptest.NewRecorder()
	mux.ServeHTTP(recIdx, reqIdx)
	if recIdx.Code != http.StatusOK {
		t.Fatalf("GET /ingresos status %d; esperaba 200", recIdx.Code)
	}
	if !strings.Contains(recIdx.Body.String(), "ingresos-actions-bar") || !strings.Contains(recIdx.Body.String(), "btn-migrar-bncut") {
		t.Errorf("GET /ingresos no contiene la barra compacta de botones o el botón btn-migrar-bncut")
	}

	// 2. GET /ingresos/migrar-bn-cut?anoEje=2026 (vista previa modal)
	reqPrev := httptest.NewRequest(http.MethodGet, "/ingresos/migrar-bn-cut?anoEje=2026", nil)
	recPrev := httptest.NewRecorder()
	mux.ServeHTTP(recPrev, reqPrev)
	if recPrev.Code != http.StatusOK {
		t.Fatalf("GET /ingresos/migrar-bn-cut status %d; esperaba 200", recPrev.Code)
	}
	prevBody := recPrev.Body.String()
	// Total esperado: 25,000 (BN) + 4,200 (CUT directo) + 180.50 (CUT int) = 29,380.50; YG excluido = 20,000.00
	if !strings.Contains(prevBody, "29,380.50") || !strings.Contains(prevBody, "-20,000.00") {
		t.Errorf("vista previa de migración no muestra los montos consolidados esperados:\n%s", prevBody)
	}

	// 3. POST /ingresos/migrar-bn-cut (ejecución de migración)
	formMig := url.Values{
		"anoEje":        {"2026"},
		"modoMigracion": {"consolidado_sin_yg"},
		"incluirCeros":  {"0"},
	}
	reqPost := httptest.NewRequest(http.MethodPost, "/ingresos/migrar-bn-cut", strings.NewReader(formMig.Encode()))
	reqPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusOK {
		t.Fatalf("POST /ingresos/migrar-bn-cut status %d; esperaba 200", recPost.Code)
	}
	if recPost.Header().Get("HX-Trigger") != "migracionBNCUTCompletada" {
		t.Errorf("HX-Trigger = %q; esperaba 'migracionBNCUTCompletada'", recPost.Header().Get("HX-Trigger"))
	}
	if !strings.Contains(recPost.Body.String(), "29,380.50") {
		t.Errorf("respuesta POST /ingresos/migrar-bn-cut no muestra total migrado:\n%s", recPost.Body.String())
	}

	// 4. Verificar registros persistidos en GET /ingresos/tabla?anoEje=2026&fuente=propia&rubro=08&tipoRecurso=7
	reqTab := httptest.NewRequest(http.MethodGet, "/ingresos/tabla?anoEje=2026&fuente=propia&rubro=08&tipoRecurso=7", nil)
	recTab := httptest.NewRecorder()
	mux.ServeHTTP(recTab, reqTab)
	if recTab.Code != http.StatusOK {
		t.Fatalf("GET /ingresos/tabla status %d; esperaba 200", recTab.Code)
	}
	tabBody := recTab.Body.String()
	if !strings.Contains(tabBody, "25,000.00") || !strings.Contains(tabBody, "4,200.00") || !strings.Contains(tabBody, "180.50") || !strings.Contains(tabBody, "29,380.50") {
		t.Errorf("la tabla de ingresos propia en TR 7 no refleja los registros migrados:\n%s", tabBody)
	}
}
