package db

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ejec-report/internal/ingresos"
	"ejec-report/internal/libroauxiliar"
	"ejec-report/internal/parser"

	"github.com/xuri/excelize/v2"
)

func TestRepositorioLibroAuxiliar(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_libro_auxiliar.db")

	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// 1. Simular movimientos de Formato B (Fase R):
	// - Exp 0001: Ingreso operativo 1.1.2.1.1.1 = 300 el 15/01/2026
	// - Exp 0001: Saldo de Balance 1.9.1.1.1.1 = 700 registrado en SIAF el 20/02/2026 (Febrero!) -> Debe ubicarse como 1er registro de Enero con fecha '01/01/2026'
	// - Exp 0002: Estado 'D' -> debe ser descartado
	// - Exp 0003: Estado 'V' el 08/01/2026 = 200
	// - Exp 0007: YG con clasificador 0.0.0.0.0.0 el 12/01/2026 = 500
	// - Exp 0020: Ingreso en Febrero (10/02/2026) = 450
	filasFB := make([][]string, 17)
	for i := 0; i < 10; i++ {
		filasFB[i] = []string{"Formato B SIAF"}
	}
	headerFB := make([]string, 45)
	headerFB[0] = "Expediente\nSIAF"
	headerFB[1] = "Año \nEjec"
	headerFB[4] = "Tipo\nOp."
	headerFB[6] = "Fase"
	headerFB[7] = "Clasificación"
	headerFB[9] = "RB"
	headerFB[15] = "MP\nTR"
	headerFB[17] = "Año"
	headerFB[18] = "Bnc"
	headerFB[19] = "Cta."
	headerFB[23] = "Cod. Doc. B"
	headerFB[24] = "Num.  Doc. B"
	headerFB[26] = "Proveedor"
	headerFB[27] = "Nombre  Proveedor/Beneficiario"
	headerFB[28] = "Fecha      Doc. B"
	headerFB[32] = "Est\nRegistro"
	headerFB[41] = "Monto\nNacional"
	filasFB[10] = headerFB

	mkRowFB := func(exp, tipoOp, fase, clasif, rb, tr, anoCta, bnc, cta, codB, numB, prov, benef, fechaB, estReg, monto string) []string {
		r := make([]string, 45)
		r[0] = exp
		r[1] = "2026"
		r[4] = tipoOp
		r[6] = fase
		r[7] = clasif
		r[9] = rb
		r[15] = tr
		r[17] = anoCta
		r[18] = bnc
		r[19] = cta
		r[23] = codB
		r[24] = numB
		r[26] = prov
		r[27] = benef
		r[28] = fechaB
		r[32] = estReg
		r[41] = monto
		return r
	}

	filasFB[11] = mkRowFB("0001", "Y", "R", "1.1.2.1.1.1", "08", "0", "2010", "001", "43", "066", "001", "0", "MDP", "15/01/2026", "A", "300.00")
	// Saldo de Balance 1.9 registrado en Febrero (20/02/2026): debe moverse al inicio de Enero!
	filasFB[12] = mkRowFB("0001", "Y", "R", "1.9.1.1.1.1", "08", "0", "2010", "001", "43", "066", "001", "0", "MDP", "20/02/2026", "A", "700.00")
	filasFB[13] = mkRowFB("0002", "Y", "R", "1.1.2.1.1.1", "08", "0", "2010", "001", "43", "066", "002", "0", "MDP", "06/01/2026", "D", "9999.00") // Descartado por D
	filasFB[14] = mkRowFB("0003", "Y", "R", "1.5.1.1.1.1", "08", "7", "2010", "001", "43", "066", "003", "0", "MDP", "08/01/2026", "V", "200.00")  // Marcado V
	filasFB[15] = mkRowFB("0007", "YG", "R", "0.0.0.0.0.0", "09", "7", "2013", "999", "999", "066", "010", "0", "DIRECCION GENERAL DEL TESORO PUBLICO", "12/01/2026", "A", "500.00")
	filasFB[16] = mkRowFB("0020", "Y", "R", "1.1.2.1.1.1", "08", "7", "2010", "001", "43", "066", "050", "0", "MDP", "10/02/2026", "A", "450.00") // Ingreso de Febrero

	movsFB, err := ingresos.ExtraerMovimientosFilasFormatoB(filasFB)
	if err != nil {
		t.Fatalf("ExtraerMovimientosFilasFormatoB falló: %v", err)
	}
	if len(movsFB) != 5 {
		t.Fatalf("esperaba 5 movimientos válidos de Formato B (descartando Est Registro D), obtuvo %d", len(movsFB))
	}

	if _, err := repo.GuardarMovimientosLibroFormatoB(ctx, movsFB, "reemplazar"); err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB falló: %v", err)
	}

	// 2. Simular Formato A (Fase G)
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	f.SetCellValue(sheet, "A8", "Expediente SIAF")
	f.SetCellValue(sheet, "B8", "Año Ejec")
	f.SetCellValue(sheet, "G8", "Tipo Op.")
	f.SetCellValue(sheet, "L8", "Fase")
	f.SetCellValue(sheet, "R8", "RB")
	f.SetCellValue(sheet, "Y8", "TR")
	f.SetCellValue(sheet, "AA8", "Año")
	f.SetCellValue(sheet, "AB8", "Bnc")
	f.SetCellValue(sheet, "AC8", "Cta.")
	f.SetCellValue(sheet, "AE8", "Proveedor")
	f.SetCellValue(sheet, "AF8", "Nombre Proveedor")
	f.SetCellValue(sheet, "AH8", "Clasificación")
	f.SetCellValue(sheet, "AI8", "Sec. Func.")
	f.SetCellValue(sheet, "AJ8", "Tipo Giro")
	f.SetCellValue(sheet, "AK8", "Cod. Doc. B")
	f.SetCellValue(sheet, "AL8", "Num. Doc. B")
	f.SetCellValue(sheet, "AM8", "Nombre Proveedor/Beneficiari")
	f.SetCellValue(sheet, "AN8", "Fecha      Doc. B")
	f.SetCellValue(sheet, "AR8", "Monto S/.")
	f.SetCellValue(sheet, "AV8", "Est Registro")
	f.SetCellValue(sheet, "BN8", "Estado Envío")

	// Fila 9: Fase G en Enero (10/01/2026, Monto 400.00)
	f.SetCellValue(sheet, "A9", "0010")
	f.SetCellValue(sheet, "B9", "2026")
	f.SetCellValue(sheet, "G9", "N")
	f.SetCellValue(sheet, "L9", "G")
	f.SetCellValue(sheet, "R9", "08")
	f.SetCellValue(sheet, "Y9", "7")
	f.SetCellValue(sheet, "AA9", "2010")
	f.SetCellValue(sheet, "AB9", "001")
	f.SetCellValue(sheet, "AC9", "43")
	f.SetCellValue(sheet, "AE9", "20111111111")
	f.SetCellValue(sheet, "AH9", "2.3.2.9.1.1")
	f.SetCellValue(sheet, "AI9", "0018")
	f.SetCellValue(sheet, "AJ9", "C")
	f.SetCellValue(sheet, "AK9", "081")
	f.SetCellValue(sheet, "AL9", "25005564")
	f.SetCellValue(sheet, "AM9", "PROVEEDOR SERVICIOS SAC")
	f.SetCellValue(sheet, "AN9", "10/01/2026")
	f.SetCellValue(sheet, "AR9", "400.00")
	f.SetCellValue(sheet, "AV9", "A")
	f.SetCellValue(sheet, "BN9", "A")

	// Fila 10: Fase G con 0.0.0.0.0.0 y YG en Enero (12/01/2026, Monto 500.00, Est Registro R)
	f.SetCellValue(sheet, "A10", "0007")
	f.SetCellValue(sheet, "B10", "2026")
	f.SetCellValue(sheet, "G10", "YG")
	f.SetCellValue(sheet, "L10", "G")
	f.SetCellValue(sheet, "R10", "09")
	f.SetCellValue(sheet, "Y10", "0")
	f.SetCellValue(sheet, "AA10", "2014")
	f.SetCellValue(sheet, "AB10", "001")
	f.SetCellValue(sheet, "AC10", "51")
	f.SetCellValue(sheet, "AE10", "0")
	f.SetCellValue(sheet, "AH10", "0.0.0.0.0.0")
	f.SetCellValue(sheet, "AI10", "0000")
	f.SetCellValue(sheet, "AJ10", "N")
	f.SetCellValue(sheet, "AK10", "065")
	f.SetCellValue(sheet, "AL10", "80760459")
	f.SetCellValue(sheet, "AM10", "DIRECCION GENERAL DEL TESORO PUBLICO")
	f.SetCellValue(sheet, "AN10", "12/01/2026")
	f.SetCellValue(sheet, "AR10", "500.00")
	f.SetCellValue(sheet, "AV10", "R")
	f.SetCellValue(sheet, "BN10", "A")

	// Fila 11: Fase G en Febrero (18/02/2026, Monto 150.00)
	f.SetCellValue(sheet, "A11", "0025")
	f.SetCellValue(sheet, "B11", "2026")
	f.SetCellValue(sheet, "G11", "N")
	f.SetCellValue(sheet, "L11", "G")
	f.SetCellValue(sheet, "R11", "08")
	f.SetCellValue(sheet, "Y11", "7")
	f.SetCellValue(sheet, "AA11", "2010")
	f.SetCellValue(sheet, "AB11", "001")
	f.SetCellValue(sheet, "AC11", "43")
	f.SetCellValue(sheet, "AE11", "20222222222")
	f.SetCellValue(sheet, "AH11", "2.3.1.5.1.2")
	f.SetCellValue(sheet, "AI11", "0018")
	f.SetCellValue(sheet, "AJ11", "N")
	f.SetCellValue(sheet, "AK11", "081")
	f.SetCellValue(sheet, "AL11", "26000999")
	f.SetCellValue(sheet, "AM11", "LIBRERIA EL SABER")
	f.SetCellValue(sheet, "AN11", "18/02/2026")
	f.SetCellValue(sheet, "AR11", "150.00")
	f.SetCellValue(sheet, "AV11", "A")
	f.SetCellValue(sheet, "BN11", "A")

	var bufFA bytes.Buffer
	if err := f.Write(&bufFA); err != nil {
		t.Fatalf("error escribiendo buffer FA: %v", err)
	}

	resFA, err := parser.ProcesarFormatoA(&bufFA, "test_fa.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA falló: %v", err)
	}
	if err := repo.GuardarResumen(ctx, resFA); err != nil {
		t.Fatalf("GuardarResumen falló: %v", err)
	}

	// 3. Consultar Enero (Mes = 1):
	// El Saldo de Balance 1.9 (registrado en SIAF el 20/02/2026 por S/. 700.00) DEBE aparecer como la Fila N° 1 de Enero con fecha "01/01/2026" y FechaSIAFOriginal "20/02/2026"
	repEne, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{
		AnoEje:    "2026",
		Mes:       1,
		ModoVista: "detallado",
	})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Enero falló: %v", err)
	}
	if len(repEne.Items) != 6 {
		t.Fatalf("esperaba 6 filas en Enero (incluyendo Saldo de Balance 1.9 reubicado), obtuvo %d", len(repEne.Items))
	}
	primeraEne := repEne.Items[0]
	if !primeraEne.EsSaldoBalance || primeraEne.Fecha != "01/01/2026" || primeraEne.FechaSIAFOriginal != "20/02/2026" || primeraEne.Ingreso != 700.00 {
		t.Errorf("la primera fila de Enero debía ser el Saldo de Balance 1.9 con fecha 01/01/2026 y fecha SIAF 20/02/2026, obtuvo: %+v", primeraEne)
	}
	// Saldo Final de Enero = 1700 (Ingresos) - 900 (Salidas) = 800.00
	if repEne.SaldoFinal != 800.00 {
		t.Errorf("SaldoFinal de Enero esperado 800.00, obtuvo %.2f", repEne.SaldoFinal)
	}

	// 4. Consultar Febrero (Mes = 2):
	// - La primera fila (N° 1) DEBE ser "SALDO FINAL ACUMULADO DEL MES ANTERIOR (AL CIERRE DE ENERO)" con Ingreso=0, Salida=0, Saldo=800.00
	// - El Saldo de Balance 1.9 del 20/02/2026 NO debe duplicarse como fila de Febrero
	// - Fila 2: Ingreso 10/02/2026 (450.00) -> Saldo = 1250.00
	// - Fila 3: Salida 18/02/2026 (150.00) -> Saldo Final = 1100.00
	repFeb, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{
		AnoEje:    "2026",
		Mes:       2,
		ModoVista: "detallado",
	})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Febrero falló: %v", err)
	}
	if !repFeb.TieneSaldoInicial || repFeb.SaldoInicialMesAnterior != 800.00 {
		t.Fatalf("Febrero debía tener SaldoInicialMesAnterior = 800.00, obtuvo %v (%.2f)", repFeb.TieneSaldoInicial, repFeb.SaldoInicialMesAnterior)
	}
	if len(repFeb.Items) != 3 {
		t.Fatalf("esperaba 3 filas en Febrero (1 Saldo Inicial + 1 Ingreso + 1 Salida), obtuvo %d", len(repFeb.Items))
	}
	filaAperturaFeb := repFeb.Items[0]
	if !filaAperturaFeb.EsSaldoInicial || filaAperturaFeb.Ingreso != 0 || filaAperturaFeb.Salida != 0 || filaAperturaFeb.Saldo != 800.00 {
		t.Errorf("fila de apertura de Febrero incorrecta: %+v", filaAperturaFeb)
	}
	if !strings.Contains(filaAperturaFeb.Detalle, "ENERO") {
		t.Errorf("detalle de apertura de Febrero debía mencionar ENERO, obtuvo: %q", filaAperturaFeb.Detalle)
	}
	if repFeb.TotalIngresos != 450.00 || repFeb.TotalSalidas != 150.00 || repFeb.SaldoFinal != 1100.00 {
		t.Errorf("totales de Febrero incorrectos: Ing=%.2f, Sal=%.2f, SaldoFinal=%.2f", repFeb.TotalIngresos, repFeb.TotalSalidas, repFeb.SaldoFinal)
	}
}

func TestLibroAuxiliarConArchivosReales(t *testing.T) {
	fA, errA := excelize.OpenFile("../../apuntes/FORMATO_A.xlsx")
	if errA != nil {
		t.Skipf("FORMATO_A.xlsx no encontrado, omitiendo: %v", errA)
	}
	var bufA bytes.Buffer
	_ = fA.Write(&bufA)
	_ = fA.Close()

	fB, errB := excelize.OpenFile("../../apuntes/FORMATO_B.xlsx")
	if errB != nil {
		t.Skipf("FORMATO_B.xlsx no encontrado, omitiendo: %v", errB)
	}
	var bufB bytes.Buffer
	_ = fB.Write(&bufB)
	_ = fB.Close()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_real_libro.db")
	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	resFA, err := parser.ProcesarFormatoA(&bufA, "FORMATO_A.xlsx")
	if err != nil {
		t.Fatalf("ProcesarFormatoA real falló: %v", err)
	}
	if err := repo.GuardarResumen(ctx, resFA); err != nil {
		t.Fatalf("GuardarResumen real falló: %v", err)
	}

	movsFB, err := ingresos.ExtraerMovimientosFormatoB(&bufB)
	if err != nil {
		t.Fatalf("ExtraerMovimientosFormatoB real falló: %v", err)
	}
	if _, err := repo.GuardarMovimientosLibroFormatoB(ctx, movsFB, "reemplazar"); err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB real falló: %v", err)
	}

	repEne, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{
		AnoEje:    "2026",
		Mes:       1,
		ModoVista: "consolidado",
	})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Enero falló: %v", err)
	}

	repFeb, err := repo.ObtenerReporteLibroAuxiliar(ctx, libroauxiliar.FiltroLibroAuxiliar{
		AnoEje:    "2026",
		Mes:       2,
		ModoVista: "consolidado",
	})
	if err != nil {
		t.Fatalf("ObtenerReporteLibroAuxiliar Febrero falló: %v", err)
	}

	t.Logf("Enero 2026 -> Total Ingresos: S/. %.2f (SB 1.9 reubicado a 01/01: S/. %.2f) | Salidas: S/. %.2f | Saldo Final Enero: S/. %.2f",
		repEne.TotalIngresos, repEne.TotalIngresosSaldoBalance, repEne.TotalSalidas, repEne.SaldoFinal)
	t.Logf("Febrero 2026 -> 1ra Línea (Saldo Inicial): S/. %.2f | Ingresos Feb: S/. %.2f | Salidas Feb: S/. %.2f | Saldo Final Febrero: S/. %.2f",
		repFeb.SaldoInicialMesAnterior, repFeb.TotalIngresos, repFeb.TotalSalidas, repFeb.SaldoFinal)

	if repEne.SaldoFinal != repFeb.SaldoInicialMesAnterior {
		t.Errorf("incongruencia de saldos: Saldo Final Enero (%.2f) != Saldo Inicial Febrero (%.2f)", repEne.SaldoFinal, repFeb.SaldoInicialMesAnterior)
	}
	if len(repFeb.Items) == 0 || !repFeb.Items[0].EsSaldoInicial || repFeb.Items[0].Saldo != repEne.SaldoFinal {
		t.Errorf("la primera fila de Febrero no coincide con el Saldo Final de Enero")
	}
}

func TestAuditoriaTechosFinancierosCUT(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_auditoria_cut.db")
	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// 1. Insertar movimientos reales de Formato B para Octubre 2026 (RB 07, TR A, Cuenta 2010-001-045)
	// más un movimiento adicional en Noviembre para probar desajustes y faltantes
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
			AnoCta:         "2010",
			Bnc:            "001",
			Cta:            "045",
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
			AnoCta:         "2010",
			Bnc:            "001",
			Cta:            "045",
			CuentaSIAF:     "2010-001-045",
			Monto:          9543.23,
			EstRegistro:    "A",
		},
	}, "reemplazar")
	if err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB falló: %v", err)
	}

	// 2. Procesar y guardar el archivo real apuntes/reporte_techos_financieros_cut.xls
	fCUT, errFile := os.Open("../../apuntes/reporte_techos_financieros_cut.xls")
	if errFile != nil {
		t.Skipf("reporte_techos_financieros_cut.xls no encontrado: %v", errFile)
	}
	defer fCUT.Close()

	resParse, err := libroauxiliar.ProcesarArchivoTechosFinancierosCUT(fCUT, "reporte_techos_financieros_cut.xls")
	if err != nil {
		t.Fatalf("ProcesarArchivoTechosFinancierosCUT falló: %v", err)
	}

	n, err := repo.GuardarTechosFinancierosCUT(ctx, resParse, "", "")
	if err != nil {
		t.Fatalf("GuardarTechosFinancierosCUT falló: %v", err)
	}
	if n != 2 {
		t.Errorf("GuardarTechosFinancierosCUT guardó %d registros; esperaba 2", n)
	}
	if resParse.Rubro != "07" || resParse.TipoRecurso != "A" || resParse.CuentaSIAF != "2010-001-045" {
		t.Errorf("Identificación automática inesperada: RB=%q, TR=%q, CuentaSIAF=%q",
			resParse.Rubro, resParse.TipoRecurso, resParse.CuentaSIAF)
	}

	// 3. Verificar Matriz de Cobertura de los 12 meses
	matriz, err := repo.ObtenerMatrizCoberturaTechosCUT(ctx, "2026")
	if err != nil {
		t.Fatalf("ObtenerMatrizCoberturaTechosCUT falló: %v", err)
	}
	if len(matriz) != 1 || matriz[0].MesesCargados != 1 || !matriz[0].Meses[9].Cargado {
		t.Errorf("Matriz de cobertura inesperada para Octubre (índice 9): %+v", matriz)
	}

	// 4. Auditar Octubre 2026 -> 2 coincidencias exactas, diferencia 0.00
	repAud, err := repo.AuditarTechosFinancierosCUT(ctx, libroauxiliar.FiltroAuditoriaLibroAuxiliar{
		AnoEje: "2026",
		Mes:    10,
	})
	if err != nil {
		t.Fatalf("AuditarTechosFinancierosCUT falló: %v", err)
	}
	if repAud.CountCoincidentes != 2 || repAud.CountDesajustes != 0 || repAud.CountFaltantesSIAF != 0 || repAud.CountFaltantesCUT != 0 || repAud.DiferenciaNeta != 0 {
		t.Errorf("Resultado auditoría Octubre inesperado: Coinc=%d, Desaj=%d, FaltSIAF=%d, FaltCUT=%d, Dif=%.2f",
			repAud.CountCoincidentes, repAud.CountDesajustes, repAud.CountFaltantesSIAF, repAud.CountFaltantesCUT, repAud.DiferenciaNeta)
	}

	// 5. Cargar un segundo mes (Noviembre 2026) con un desajuste de fecha y un faltante en SIAF, verificando que Octubre NO se sobrescriba
	resNov := &libroauxiliar.ResultadoParseoTechoCUT{
		NombreArchivo:     "techos_noviembre.xls",
		Entidad:           "MUNICIPALIDAD DISTRITAL DE PUNCHANA",
		NombreRubro:       "FONDO DE COMPENSACION MUNICIPAL",
		NombreTipoRecurso: "SUB CUENTA - FONCOMUN",
		AnoEje:            "2026",
		MesesDetectados:   []int{11},
		Items: []*libroauxiliar.RegistroTechoCUT{
			{
				AnoEje:        "2026",
				Mes:           11,
				Dia:           15,
				Fecha:         "2026-11-15",
				Concepto:      "ASIGNACION",
				Monto:         1800000.00,
				NombreArchivo: "techos_noviembre.xls",
			},
			{
				AnoEje:        "2026",
				Mes:           11,
				Dia:           15,
				Fecha:         "2026-11-15",
				Concepto:      "INTERESES",
				Monto:         7500.00,
				NombreArchivo: "techos_noviembre.xls",
			},
		},
	}
	if _, err := repo.GuardarTechosFinancierosCUT(ctx, resNov, "", ""); err != nil {
		t.Fatalf("GuardarTechosFinancierosCUT Noviembre falló: %v", err)
	}

	// En SIAF Formato B, Noviembre solo tiene la asignación pero registrada el día 18 (desajuste de fecha) y no tiene los intereses (faltante en SIAF)
	_, err = repo.GuardarMovimientosLibroFormatoB(ctx, []*libroauxiliar.MovimientoSIAF{
		{
			Fuente:         "formato_b",
			TipoMovimiento: "I",
			AnoEje:         "2026",
			Mes:            11,
			FechaDocB:      "2026-11-18",
			Expediente:     "0000005100",
			Fase:           "R",
			TipoOperacion:  "Y",
			TipoGiro:       "Y",
			Rubro:          "07",
			TipoRecurso:    "A",
			Clasificador:   "1.4.1.4.5.1",
			Generica:       "1.4",
			CuentaSIAF:     "2010-001-045",
			Monto:          1800000.00,
			EstRegistro:    "A",
		},
	}, "acumular")
	if err != nil {
		t.Fatalf("GuardarMovimientosLibroFormatoB Noviembre falló: %v", err)
	}

	repNov, err := repo.AuditarTechosFinancierosCUT(ctx, libroauxiliar.FiltroAuditoriaLibroAuxiliar{
		AnoEje: "2026",
		Mes:    11,
	})
	if err != nil {
		t.Fatalf("AuditarTechosFinancierosCUT Noviembre falló: %v", err)
	}
	if repNov.CountDesajustes != 1 || repNov.CountFaltantesSIAF != 1 {
		t.Errorf("Auditoría Noviembre debía detectar 1 Desajuste de Fecha y 1 Faltante en SIAF, obtuvo: Desaj=%d, FaltSIAF=%d",
			repNov.CountDesajustes, repNov.CountFaltantesSIAF)
	}
	if len(repNov.MatrizCobertura) != 1 || repNov.MatrizCobertura[0].MesesCargados != 2 {
		t.Errorf("La matriz de cobertura anual debía reflejar 2 meses cargados (Octubre y Noviembre), obtuvo: %+v", repNov.MatrizCobertura)
	}
}

