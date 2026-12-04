package server

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/db"
)

func TestServerCertificadosEndpoints(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_server_certificados.db")

	database, err := db.Conectar(dbPath)
	if err != nil {
		t.Fatalf("error conectando a BD: %v", err)
	}
	defer database.Close()

	repo := db.NewRepository(database)
	shutdownChan := make(chan struct{})
	srv, err := NewServer(repo, shutdownChan)
	if err != nil {
		t.Fatalf("NewServer falló: %v", err)
	}

	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("RegistrarRutas falló: %v", err)
	}

	// 1. Probar GET /certificados inicial (sin datos)
	req1 := httptest.NewRequest(http.MethodGet, "/certificados", nil)
	rr1 := httptest.NewRecorder()
	mux.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Errorf("GET /certificados status esperado 200, obtenido %d", rr1.Code)
	}

	// 2. Probar POST /certificados/upload con archivo CSV
	csvMock := `anoEje,sectorDpto,pliegoProvincia,ejecutora,descEjecutora,secEjec,certificado,secuencia,correlativo,rubro,nombreRubro,codDoc,numDoc,fechaDoc,proveedor,clasificador,nombreClasificador,secFunc,moneda,tipoCambio,fechaProceso,monto,tipoCertificado,tipoRegistro,glosa
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,203,1,1,08,IMPUESTOS MUNICIPALES,086,000121,20/01/2026,,2.3.1.5.1.2,PAPELERIA,35,S/.,0,23/01/2026,12000,Certificación,OP.INICIAL,GLOSA 1
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,203,2,1,08,IMPUESTOS MUNICIPALES,086,000121,20/01/2026,,2.3.1.5.1.2,PAPELERIA,35,S/.,0,23/01/2026,10000,Compromiso Anual,OP.INICIAL,GLOSA 2
`
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("archivo", "PCA_Certificaciones_Compromiso_2026.csv")
	if err != nil {
		t.Fatalf("error creando form file: %v", err)
	}
	part.Write([]byte(csvMock))
	writer.Close()

	reqUpload := httptest.NewRequest(http.MethodPost, "/certificados/upload", &body)
	reqUpload.Header.Set("Content-Type", writer.FormDataContentType())
	rrUpload := httptest.NewRecorder()
	mux.ServeHTTP(rrUpload, reqUpload)
	if rrUpload.Code != http.StatusOK {
		t.Errorf("POST /certificados/upload status esperado 200, obtenido %d: %s", rrUpload.Code, rrUpload.Body.String())
	}

	// 3. Probar GET /certificados/matriz
	reqMatriz := httptest.NewRequest(http.MethodGet, "/certificados/matriz?ano=2026", nil)
	rrMatriz := httptest.NewRecorder()
	mux.ServeHTTP(rrMatriz, reqMatriz)
	if rrMatriz.Code != http.StatusOK {
		t.Errorf("GET /certificados/matriz status esperado 200, obtenido %d", rrMatriz.Code)
	}

	// 4. Probar GET /certificados/grafico/datos
	reqGrafico := httptest.NewRequest(http.MethodGet, "/certificados/grafico/datos?ano=2026&rubro=08&generica=2.3", nil)
	rrGrafico := httptest.NewRecorder()
	mux.ServeHTTP(rrGrafico, reqGrafico)
	if rrGrafico.Code != http.StatusOK {
		t.Errorf("GET /certificados/grafico/datos status esperado 200, obtenido %d", rrGrafico.Code)
	}

	// 5. Probar GET /certificados/tabla
	reqTabla := httptest.NewRequest(http.MethodGet, "/certificados/tabla?ano=2026&pagina=1&porPagina=10", nil)
	rrTabla := httptest.NewRecorder()
	mux.ServeHTTP(rrTabla, reqTabla)
	if rrTabla.Code != http.StatusOK {
		t.Errorf("GET /certificados/tabla status esperado 200, obtenido %d", rrTabla.Code)
	}
	bodyTabla := rrTabla.Body.String()
	if !strings.Contains(bodyTabla, "Exp.") || !strings.Contains(bodyTabla, "CAs") {
		t.Errorf("GET /certificados/tabla no contiene los botones CAs o Exp.: %s", bodyTabla)
	}
	if !strings.Contains(bodyTabla, "Acciones") {
		t.Errorf("GET /certificados/tabla no contiene la columna Acciones: %s", bodyTabla)
	}

	// 5b. Probar GET /certificados/tabla con filtro de Saldo CA-C
	reqTablaSaldo := httptest.NewRequest(http.MethodGet, "/certificados/tabla?ano=2026&saldo=ca_c&pagina=1&porPagina=10", nil)
	rrTablaSaldo := httptest.NewRecorder()
	mux.ServeHTTP(rrTablaSaldo, reqTablaSaldo)
	if rrTablaSaldo.Code != http.StatusOK {
		t.Errorf("GET /certificados/tabla?saldo=ca_c status esperado 200, obtenido %d", rrTablaSaldo.Code)
	}

	// 6. Probar GET /certificados/detalle?certificado=203&ano=2026
	reqDetalle := httptest.NewRequest(http.MethodGet, "/certificados/detalle?certificado=203&ano=2026", nil)
	rrDetalle := httptest.NewRecorder()
	mux.ServeHTTP(rrDetalle, reqDetalle)
	if rrDetalle.Code != http.StatusOK {
		t.Errorf("GET /certificados/detalle status esperado 200, obtenido %d", rrDetalle.Code)
	}

	// 7. Probar GET /certificados/compromisos?certificado=203&ano=2026
	reqCA := httptest.NewRequest(http.MethodGet, "/certificados/compromisos?certificado=203&ano=2026", nil)
	rrCA := httptest.NewRecorder()
	mux.ServeHTTP(rrCA, reqCA)
	if rrCA.Code != http.StatusOK {
		t.Errorf("GET /certificados/compromisos status esperado 200, obtenido %d", rrCA.Code)
	}

	// 8. Probar GET /certificados/expedientes?certificado=203&ano=2026
	reqExp := httptest.NewRequest(http.MethodGet, "/certificados/expedientes?certificado=203&ano=2026", nil)
	rrExp := httptest.NewRecorder()
	mux.ServeHTTP(rrExp, reqExp)
	if rrExp.Code != http.StatusOK {
		t.Errorf("GET /certificados/expedientes status esperado 200, obtenido %d", rrExp.Code)
	}

	// 9. Probar GET /certificados/expedientes?certificado=203&ano=2026&ca=1 (filtrado por CA)
	reqExpCA := httptest.NewRequest(http.MethodGet, "/certificados/expedientes?certificado=203&ano=2026&ca=1", nil)
	rrExpCA := httptest.NewRecorder()
	mux.ServeHTTP(rrExpCA, reqExpCA)
	if rrExpCA.Code != http.StatusOK {
		t.Errorf("GET /certificados/expedientes?ca=1 status esperado 200, obtenido %d", rrExpCA.Code)
	}

	// 10. Probar GET /certificados/exportar/pdf?ano=2026
	reqPDF := httptest.NewRequest(http.MethodGet, "/certificados/exportar/pdf?ano=2026", nil)
	rrPDF := httptest.NewRecorder()
	mux.ServeHTTP(rrPDF, reqPDF)
	if rrPDF.Code != http.StatusOK {
		t.Errorf("GET /certificados/exportar/pdf status esperado 200, obtenido %d", rrPDF.Code)
	}
	if ct := rrPDF.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("Content-Type esperado 'application/pdf', obtenido '%s'", ct)
	}
	if !bytes.HasPrefix(rrPDF.Body.Bytes(), []byte("%PDF-")) {
		t.Errorf("El cuerpo de la respuesta no es un archivo PDF válido")
	}
}

func TestCheckIndexHTML(t *testing.T) {
	database, err := db.Conectar("../../siaf_datos.db")
	if err != nil {
		t.Skip("siaf_datos.db no accesible")
	}
	defer database.Close()

	repo := db.NewRepository(database)
	srv, err := NewServer(repo, make(chan struct{}))
	if err != nil {
		t.Fatalf("NewServer falló: %v", err)
	}
	mux := http.NewServeMux()
	_ = srv.RegistrarRutas(mux)

	tiene, ano, err := repo.TieneDatosCertificados(context.Background())
	if err != nil || !tiene {
		t.Skip("siaf_datos.db no tiene datos de certificados cargados")
	}

	rubros, secFuncs, genericas, errF := repo.ObtenerFiltrosDisponiblesCertificados(context.Background(), ano)
	if errF != nil {
		t.Fatalf("ObtenerFiltrosDisponiblesCertificados devolvió error: %v", errF)
	}
	if len(rubros) == 0 {
		t.Errorf("Se esperaba al menos 1 rubro, obtenido 0")
	}
	if len(genericas) == 0 {
		t.Errorf("Se esperaba al menos 1 genérica, obtenido 0")
	}
	if len(secFuncs) == 0 {
		t.Errorf("Se esperaba al menos 1 secFunc, obtenido 0")
	}

	req := httptest.NewRequest(http.MethodGet, "/certificados", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Status esperado 200, obtenido %d", rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, `id="filtro-rubro"`) {
		t.Errorf("No se encontró select filtro-rubro")
	}
	if !strings.Contains(body, `value="07">Rubro 07`) {
		t.Errorf("filtro-rubro no contiene la opción de Rubro 07: %s", body)
	}
	if !strings.Contains(body, `id="filtro-generica"`) {
		t.Errorf("No se encontró select filtro-generica")
	}
	if !strings.Contains(body, `value="2.3">Genérica 2.3`) {
		t.Errorf("filtro-generica no contiene la opción de Genérica 2.3: %s", body)
	}
	if !strings.Contains(body, `id="grafico-rubro"`) {
		t.Errorf("No se encontró select grafico-rubro")
	}
	if !strings.Contains(body, `id="grafico-generica"`) {
		t.Errorf("No se encontró select grafico-generica")
	}
	if !strings.Contains(body, `id="filtro-saldo"`) {
		t.Errorf("No se encontró select filtro-saldo")
	}
	if !strings.Contains(body, `value="ca_c">Saldo CA - C`) {
		t.Errorf("filtro-saldo no contiene la opción Saldo CA - C: %s", body)
	}
	if !strings.Contains(body, `class="resumen-retractil"`) {
		t.Errorf("No se encontró contenedor retráctil class=resumen-retractil")
	}
	if !strings.Contains(body, `📋 Pestaña 1: Certificados`) {
		t.Errorf("No se encontró título de Pestaña 1")
	}
	if !strings.Contains(body, `📑 Pestaña 2: Compromisos Anuales (CA)`) {
		t.Errorf("No se encontró título de Pestaña 2")
	}
	if !strings.Contains(body, `exportarPDFCertificados`) {
		t.Errorf("No se encontró función exportarPDFCertificados en certificados.html")
	}
}

func TestReportesCascada_FiltrosCadenaProgramatica(t *testing.T) {
	tempDir := t.TempDir()
	database, err := db.Conectar(tempDir + "/test_cascada_srv.db")
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer database.Close()

	_, err = database.Exec(`
		INSERT INTO presupuesto_gastos (
			ano_eje, cod_programa, desc_programa, cod_prod_proy, desc_prod_proy,
			cod_act_obra, desc_act_obra, sec_func, rubro, generica, clasificador
		) VALUES (
			'2026', '0036', 'RESIDUOS SOLIDOS', '3000848', 'GESTION DE RESIDUOS',
			'5006159', 'RECOLECCION', '0001', '07', '2.3', '2.3.2.7.11.99'
		)
	`)
	if err != nil {
		t.Fatalf("error insertando presupuesto_gastos: %v", err)
	}

	repo := db.NewRepository(database)
	srv, err := NewServer(repo, make(chan struct{}))
	if err != nil {
		t.Fatalf("NewServer falló: %v", err)
	}
	mux := http.NewServeMux()
	_ = srv.RegistrarRutas(mux)

	// 1. Vista /reportes/cascada?ano=2026 debe renderizar los 3 selectores poblados
	reqVista := httptest.NewRequest(http.MethodGet, "/reportes/cascada?ano=2026", nil)
	rrVista := httptest.NewRecorder()
	mux.ServeHTTP(rrVista, reqVista)
	if rrVista.Code != http.StatusOK {
		t.Fatalf("GET /reportes/cascada status esperado 200, obtenido %d", rrVista.Code)
	}
	body := rrVista.Body.String()
	for _, esperado := range []string{
		`id="filtro-cascada-programa"`,
		`id="filtro-cascada-prodpry"`,
		`id="filtro-cascada-actobra"`,
		`<option value="con_saldo" selected>Cualquier Saldo Pendiente</option>`,
		`0036. RESIDUOS SOLIDOS`,
		`3000848. GESTION DE RESIDUOS`,
		`5006159. RECOLECCION`,
	} {
		if !strings.Contains(body, esperado) {
			t.Errorf("la vista /reportes/cascada no contiene %q", esperado)
		}
	}

	// 2. Endpoint PDF con los 3 filtros aplicados debe responder 200 con PDF válido
	reqPDF := httptest.NewRequest(http.MethodGet, "/reportes/cascada/pdf?ano=2026&programa=0036&prodPry=3000848&actObra=5006159", nil)
	rrPDF := httptest.NewRecorder()
	mux.ServeHTTP(rrPDF, reqPDF)
	if rrPDF.Code != http.StatusOK {
		t.Fatalf("GET /reportes/cascada/pdf status esperado 200, obtenido %d", rrPDF.Code)
	}
	if !bytes.HasPrefix(rrPDF.Body.Bytes(), []byte("%PDF-")) {
		t.Errorf("la respuesta de /reportes/cascada/pdf no es un PDF válido")
	}
}
