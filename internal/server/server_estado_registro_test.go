package server

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/certificados"
	"ejec-report/internal/db"
	"ejec-report/internal/ingresos"
	"ejec-report/internal/libroauxiliar"
	"ejec-report/internal/parser"

	"github.com/xuri/excelize/v2"
)

func buildMockFormatoBBuffer(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Fila 11 = encabezados oficiales del Formato B
	headers := map[string]string{
		"A11":  "Expediente SIAF",
		"B11":  "Año Ejec",
		"C11":  "Mes Eje",
		"E11":  "Tipo Op.",
		"F11":  "Ciclo",
		"G11":  "Fase",
		"H11":  "Clasificación",
		"J11":  "RB",
		"N11":  "Fecha Doc. A",
		"P11":  "MP TR",
		"R11":  "Año",
		"S11":  "Bnc",
		"T11":  "Cta.",
		"X11":  "Cod. Doc. B",
		"Y11":  "Num. Doc. B",
		"AC11": "Fecha Doc. B",
		"AG11": "Est Registro",
		"AP11": "Monto Nacional",
		"AQ11": "Estado Envío",
	}
	for cell, val := range headers {
		f.SetCellValue(sheet, cell, val)
	}

	type fbRow struct {
		exp, tipoOp, clasif, rb, tr, anoCta, bnc, cta, fecha, estReg, monto, estEnv string
	}
	rows := []fbRow{
		// 1. Aprobado 'A' en RB 07 TR A (S/. 10,000) -> AX en ingresos y Libro Auxiliar
		{"0000000010", "Y", "1.4.1.4.5.1", "07", "A", "2010", "001", "045", "15/01/2026", "A", "10000.00", "A"},
		// 2. Estado 'X' (Aprobado con anulación en verificación) en RB 07 TR A (S/. 3,000) -> AX
		{"0000000011", "Y", "1.4.1.4.5.1", "07", "A", "2010", "001", "045", "16/01/2026", "X", "3000.00", "A"},
		// 3. Estado 'V' (Verificado en trámite) en RB 07 TR A (S/. 2,500) -> VF en ingresos y Libro Auxiliar
		{"0000000012", "Y", "1.4.1.4.5.1", "07", "A", "2010", "001", "045", "20/01/2026", "V", "2500.00", "V"},
		// 4. Estado 'B' (Pendiente depósito banco) en RB 08 TR 0 (S/. 800) -> excluido de ingresos, incluido en Libro Auxiliar Movimientos, excluido por defecto en Auditoría ('AX')
		{"0000000013", "Y", "1.1.2.1.1.1", "08", "0", "2010", "001", "043", "22/01/2026", "B", "800.00", "T"},
		// 5. Estados rechazados (D, R, I, P) -> excluidos de TODO (ni ingresos ni Libro Auxiliar)
		{"0000000014", "Y", "1.4.1.4.5.1", "07", "A", "2010", "001", "045", "23/01/2026", "D", "9000.00", ""},
		{"0000000015", "Y", "1.4.1.4.5.1", "07", "A", "2010", "001", "045", "23/01/2026", "R", "8000.00", "R"},
		{"0000000016", "Y", "1.4.1.4.5.1", "07", "A", "2010", "001", "045", "23/01/2026", "I", "7000.00", "A"},
		{"0000000017", "Y", "1.4.1.4.5.1", "07", "A", "2010", "001", "045", "23/01/2026", "P", "6000.00", "P"},
	}

	for idx, r := range rows {
		row := 12 + idx
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), r.exp)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), "2026")
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), "01")
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), r.tipoOp)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "I")
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), "R")
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), r.clasif)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), r.rb)
		f.SetCellValue(sheet, fmt.Sprintf("N%d", row), r.fecha)
		f.SetCellValue(sheet, fmt.Sprintf("P%d", row), r.tr)
		f.SetCellValue(sheet, fmt.Sprintf("R%d", row), r.anoCta)
		f.SetCellValue(sheet, fmt.Sprintf("S%d", row), r.bnc)
		f.SetCellValue(sheet, fmt.Sprintf("T%d", row), r.cta)
		f.SetCellValue(sheet, fmt.Sprintf("X%d", row), "034")
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", row), "LIQ-"+r.exp[len(r.exp)-2:])
		f.SetCellValue(sheet, fmt.Sprintf("AC%d", row), r.fecha)
		f.SetCellValue(sheet, fmt.Sprintf("AG%d", row), r.estReg)
		f.SetCellValue(sheet, fmt.Sprintf("AP%d", row), r.monto)
		f.SetCellValue(sheet, fmt.Sprintf("AQ%d", row), r.estEnv)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error generando Formato B mock: %v", err)
	}
	return buf.Bytes()
}

func buildMockFormatoABuffer(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	headers := map[string]string{
		"A8":  "Expediente SIAF",
		"B8":  "Año Ejec",
		"C8":  "Mes Proceso",
		"D8":  "Día Proceso",
		"F8":  "Tipo Operación",
		"L8":  "Fase",
		"R8":  "RB",
		"Y8":  "TR",
		"AH8": "Clasificación",
		"AI8": "Sec. Func.",
		"AR8": "Monto S/.",
		"AV8": "Est Registro",
		"AW8": "Certificado",
		"AX8": "Certificado Secuencia",
		"AZ8": "Año Cta",
		"BA8": "Bnc",
		"BB8": "Cta",
		"BC8": "Cod. Doc. B",
		"BD8": "Num. Doc. B",
		"BE8": "Fecha Doc. B",
		"BN8": "Estado Envío",
	}
	for cell, val := range headers {
		f.SetCellValue(sheet, cell, val)
	}

	type faRow struct {
		exp, fase, monto, estReg, estEnv string
	}
	rows := []faRow{
		// Exp 500 asociado al Certificado 80 (Sec 1), RB 07 TR A:
		// Compromiso 10,000 (A), Devengado 10,000 (A), Girado 7,000 (A) + 3,000 (V)
		{"0000000500", "C", "10000.00", "A", "A"},
		{"0000000500", "D", "10000.00", "A", "A"},
		{"0000000500", "G", "7000.00", "A", "A"},
		{"0000000500", "G", "3000.00", "V", "V"},
		// Rechazados (R y P): deben omitirse por completo
		{"0000000501", "G", "4000.00", "R", "R"},
		{"0000000502", "G", "1500.00", "P", "P"},
	}

	for idx, r := range rows {
		row := 9 + idx
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), r.exp)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), "2026")
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), "01")
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), "18")
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), "N")
		f.SetCellValue(sheet, fmt.Sprintf("L%d", row), r.fase)
		f.SetCellValue(sheet, fmt.Sprintf("R%d", row), "07")
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", row), "A")
		f.SetCellValue(sheet, fmt.Sprintf("AH%d", row), "2.3.1.5.1.2")
		f.SetCellValue(sheet, fmt.Sprintf("AI%d", row), "0015")
		f.SetCellValue(sheet, fmt.Sprintf("AR%d", row), r.monto)
		f.SetCellValue(sheet, fmt.Sprintf("AV%d", row), r.estReg)
		f.SetCellValue(sheet, fmt.Sprintf("AW%d", row), "80")
		f.SetCellValue(sheet, fmt.Sprintf("AX%d", row), "1")
		f.SetCellValue(sheet, fmt.Sprintf("AZ%d", row), "2010")
		f.SetCellValue(sheet, fmt.Sprintf("BA%d", row), "001")
		f.SetCellValue(sheet, fmt.Sprintf("BB%d", row), "045")
		f.SetCellValue(sheet, fmt.Sprintf("BC%d", row), "081")
		f.SetCellValue(sheet, fmt.Sprintf("BD%d", row), "CCI-"+r.estReg)
		f.SetCellValue(sheet, fmt.Sprintf("BE%d", row), "18/01/2026")
		f.SetCellValue(sheet, fmt.Sprintf("BN%d", row), r.estEnv)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("error generando Formato A mock: %v", err)
	}
	return buf.Bytes()
}

func TestIntegracionAlcanceSoloAXTodosLosModulos(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_alcance_ax.db")
	conn, err := db.Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer conn.Close()

	repo := db.NewRepository(conn)
	srv, err := NewServer(repo, make(chan struct{}))
	if err != nil {
		t.Fatalf("NewServer falló: %v", err)
	}
	mux := http.NewServeMux()
	if err := srv.RegistrarRutas(mux); err != nil {
		t.Fatalf("RegistrarRutas falló: %v", err)
	}

	// 1. Cargar Formato A y Formato B en SQLite
	faBytes := buildMockFormatoABuffer(t)
	resFA, err := parser.ProcesarFormatoA(bytes.NewReader(faBytes), "mock_fa.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}
	if err := repo.GuardarResumen(ctx, resFA); err != nil {
		t.Fatalf("GuardarResumen falló: %v", err)
	}

	fbBytes := buildMockFormatoBBuffer(t)
	_, reglasMapa, _ := repo.ObtenerReglasDistribucion(ctx)
	itemsFB, err := ingresos.ProcesarArchivoFormatoB(bytes.NewReader(fbBytes), reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarArchivoFormatoB falló: %v", err)
	}
	if _, err := repo.GuardarOReemplazarIngresos(ctx, itemsFB, "reemplazar"); err != nil {
		t.Fatalf("GuardarOReemplazarIngresos falló: %v", err)
	}
	movsFB, err := ingresos.ExtraerMovimientosFormatoB(bytes.NewReader(fbBytes))
	if err != nil {
		t.Fatalf("ExtraerMovimientosFormatoB falló: %v", err)
	}
	if _, err := repo.GuardarMovimientosLibroFormatoB(ctx, movsFB, "reemplazar"); err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB falló: %v", err)
	}

	// Cargar Certificado 80 en certificados_mef
	if err := repo.GuardarCertificadosMEF(ctx, "2026", []*certificados.RegistroCertificadoMEF{
		{
			AnoEje: "2026", SecEjec: "301429", Certificado: 80, Secuencia: 1, Correlativo: 1,
			Rubro: "07", NombreRubro: "FONCOMUN", Clasificador: "2.3.1.5.1.2", Generica: "2.3",
			SecFunc: "0015", FechaProceso: "2026-01-10", Monto: 10000, TipoCertificado: "Certificación",
		},
		{
			AnoEje: "2026", SecEjec: "301429", Certificado: 80, Secuencia: 1, Correlativo: 1,
			Rubro: "07", NombreRubro: "FONCOMUN", Clasificador: "2.3.1.5.1.2", Generica: "2.3",
			SecFunc: "0015", FechaProceso: "2026-01-12", Monto: 10000, TipoCertificado: "Compromiso Anual",
		},
	}); err != nil {
		t.Fatalf("GuardarCertificadosMEF falló: %v", err)
	}

	// 2. Verificar Módulo Ejecución Presupuestal (operaciones):
	// Prospectivo = Girado 10,000 (7k A + 3k V); Solo A y X = Girado 7,000 y Saldo D-G = 3,000
	resTodos, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{TipoSaldo: "todos", EstadoEnvio: "todos"})
	if err != nil || len(resTodos.Items) != 1 || math.Abs(resTodos.Totales.Girado-10000) > 0.01 {
		t.Fatalf("Operaciones prospectivo esperaba Girado=10000, obtuvo: %+v (err=%v)", resTodos, err)
	}
	resSoloAX, err := repo.ConsultarOperacionesPaginadas(ctx, parser.FiltroConsulta{TipoSaldo: "d_gt_g", EstadoEnvio: "solo_ax"})
	if err != nil || len(resSoloAX.Items) != 1 || math.Abs(resSoloAX.Totales.Girado-7000) > 0.01 || math.Abs(resSoloAX.Totales.SaldoDevGir-3000) > 0.01 {
		t.Fatalf("Operaciones solo_ax esperaba Girado=7000 y SaldoDG=3000, obtuvo: %+v (err=%v)", resSoloAX, err)
	}

	// 3. Verificar Módulo Ingresos (Formato B):
	// Prospectivo (A=10000 + X=3000 + V=2500 = 15,500; B/D/R/I/P excluidos!)
	// Solo A y X (A=10000 + X=3000 = 13,000)
	matIngTodos, err := repo.ConsultarMatrizIngresos(ctx, "2026", "07", "formato_b", "todos")
	if err != nil || math.Abs(matIngTodos.Totales.Total-15500) > 0.01 {
		t.Fatalf("Matriz Ingresos prospectivo esperaba 15500.00, obtuvo %.2f (err=%v)", matIngTodos.Totales.Total, err)
	}
	matIngAX, err := repo.ConsultarMatrizIngresos(ctx, "2026", "07", "formato_b", "solo_ax")
	if err != nil || math.Abs(matIngAX.Totales.Total-13000) > 0.01 {
		t.Fatalf("Matriz Ingresos solo_ax esperaba 13000.00, obtuvo %.2f (err=%v)", matIngAX.Totales.Total, err)
	}

	// 4. Verificar Flujo de Caja HTTP (/flujo/tabla):
	reqFlujoTodos := httptest.NewRequest(http.MethodGet, "/flujo/tabla?ano=2026&fuente=formato_b&fase=G&alcanceEstado=todos", nil)
	recFlujoTodos := httptest.NewRecorder()
	mux.ServeHTTP(recFlujoTodos, reqFlujoTodos)
	if recFlujoTodos.Code != http.StatusOK || !strings.Contains(recFlujoTodos.Body.String(), "15,500.00") || !strings.Contains(recFlujoTodos.Body.String(), "10,000.00") {
		t.Errorf("Flujo prospectivo esperaba Ingresos=15,500.00 y Gastos=10,000.00")
	}

	reqFlujoAX := httptest.NewRequest(http.MethodGet, "/flujo/tabla?ano=2026&fuente=formato_b&fase=G&alcanceEstado=solo_ax", nil)
	recFlujoAX := httptest.NewRecorder()
	mux.ServeHTTP(recFlujoAX, reqFlujoAX)
	if recFlujoAX.Code != http.StatusOK || !strings.Contains(recFlujoAX.Body.String(), "13,000.00") || !strings.Contains(recFlujoAX.Body.String(), "7,000.00") {
		t.Errorf("Flujo solo_ax esperaba Ingresos=13,000.00 y Gastos=7,000.00; body=%s", recFlujoAX.Body.String())
	}

	// 5. Verificar Certificados y Reporte en Cascada:
	certsAX, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{AnoEje: "2026", AlcanceEstado: "solo_ax"})
	if err != nil || math.Abs(certsAX.Totales.Girado-7000) > 0.01 || math.Abs(certsAX.Totales.SaldoD_G-3000) > 0.01 {
		t.Fatalf("Certificados solo_ax esperaba Girado=7000 y SaldoDG=3000, obtuvo: %+v", certsAX.Totales)
	}
	cascAX, err := repo.ObtenerReporteCascada(ctx, certificados.FiltroCertificados{AnoEje: "2026", AlcanceEstado: "solo_ax"})
	if err != nil || math.Abs(cascAX.Totales.G-7000) > 0.01 || math.Abs(cascAX.Totales.SaldoD_G-3000) > 0.01 {
		t.Fatalf("Reporte Cascada solo_ax esperaba G=7000 y SaldoDG=3000, obtuvo: %+v", cascAX.Totales)
	}

	// 6. Verificar Libro Auxiliar (Movimientos vs Subpestañas de Auditoría):
	// Movimientos por defecto (""): incluye A(10000) + X(3000) + V(2500) + B(800) = 16,300 en ingresos, y A(7000) + V(3000) = 10,000 en salidas.
	repLibroDef, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1})
	if err != nil || math.Abs(repLibroDef.TotalIngresos-16300) > 0.01 || math.Abs(repLibroDef.TotalSalidas-10000) > 0.01 {
		t.Fatalf("Libro Auxiliar Movimientos por defecto esperaba Ing=16300 y Sal=10000, obtuvo Ing=%.2f Sal=%.2f",
			repLibroDef.TotalIngresos, repLibroDef.TotalSalidas)
	}
	// Movimientos con AlcanceEstado = "AX": Ing = 13,000 (A+X) y Sal = 7,000 (A)
	repLibroAX, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{AnoEje: "2026", Mes: 1, AlcanceEstado: "AX"})
	if err != nil || math.Abs(repLibroAX.TotalIngresos-13000) > 0.01 || math.Abs(repLibroAX.TotalSalidas-7000) > 0.01 {
		t.Fatalf("Libro Auxiliar Movimientos AX esperaba Ing=13000 y Sal=7000, obtuvo Ing=%.2f Sal=%.2f",
			repLibroAX.TotalIngresos, repLibroAX.TotalSalidas)
	}

	// Subpestañas de Auditoría: por defecto (sin pasar AlcanceSIAF en URL) DEBEN iniciar en 'AX' (Solo Aprobados A y X)!
	// Verifiquemos Subpestaña 1 (Techos CUT) y Subpestaña 4 (Flujo Integrado BN-YG-CUT para RB 08 donde hay S/. 800 en estado 'B'):
	audTechosDef, err := repo.AuditarTechosFinancierosCUT(ctx, libroauxiliar.FiltroAuditoriaLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "07", TipoRecurso: "A"})
	if err != nil || math.Abs(audTechosDef.TotalMontoSIAF-13000) > 0.01 {
		t.Fatalf("Auditoría Techos CUT por defecto debía evaluar solo A y X (13000.00), obtuvo %.2f", audTechosDef.TotalMontoSIAF)
	}
	audTechosTodos, err := repo.AuditarTechosFinancierosCUT(ctx, libroauxiliar.FiltroAuditoriaLibroAuxiliar{AnoEje: "2026", Mes: 1, Rubro: "07", TipoRecurso: "A", AlcanceSIAF: "TODOS"})
	if err != nil || math.Abs(audTechosTodos.TotalMontoSIAF-15500) > 0.01 {
		t.Fatalf("Auditoría Techos CUT con TODOS debía incluir V (15500.00), obtuvo %.2f", audTechosTodos.TotalMontoSIAF)
	}

	// En Subpestaña 4 (Flujo Integrado RB 08): el ingreso de S/. 800 tiene Est Registro = 'B'.
	// Por defecto ('AX') IngresosBN debe ser 0.00; con AlcanceSIAF='TODOS' debe ser 800.00!
	flujoIntDef, err := repo.ObtenerFlujoIntegradoBNCUT(ctx, libroauxiliar.FiltroFlujoIntegradoBNCUT{AnoEje: "2026", Rubro: "08"})
	if err != nil || len(flujoIntDef.Rubros) != 1 || math.Abs(flujoIntDef.Rubros[0].TotalIngresosBN-0) > 0.01 {
		t.Fatalf("Flujo Integrado por defecto ('AX') debía excluir estado 'B' (esperaba 0.00), obtuvo %.2f", flujoIntDef.Rubros[0].TotalIngresosBN)
	}
	flujoIntTodos, err := repo.ObtenerFlujoIntegradoBNCUT(ctx, libroauxiliar.FiltroFlujoIntegradoBNCUT{AnoEje: "2026", Rubro: "08", AlcanceSIAF: "TODOS"})
	if err != nil || len(flujoIntTodos.Rubros) != 1 || math.Abs(flujoIntTodos.Rubros[0].TotalIngresosBN-800) > 0.01 {
		t.Fatalf("Flujo Integrado con TODOS debía incluir estado 'B' (esperaba 800.00), obtuvo %.2f", flujoIntTodos.Rubros[0].TotalIngresosBN)
	}
}
