package db

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"ejec-report/internal/certificados"
	"ejec-report/internal/parser"
)

func TestRepositoryCertificados(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_certificados.db")

	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("error conectando a BD: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// 1. Verificar estado inicial sin datos
	tiene, ano, err := repo.TieneDatosCertificados(ctx)
	if err != nil {
		t.Fatalf("TieneDatosCertificados falló: %v", err)
	}
	if tiene || ano != "" {
		t.Errorf("se esperaba sin datos inicialmente")
	}

	// 2. Insertar Certificados MEF mockeados
	mockCerts := []*certificados.RegistroCertificadoMEF{
		{
			AnoEje:             "2026",
			SecEjec:            "301422",
			Certificado:        203,
			Secuencia:          1,
			Correlativo:        1,
			Rubro:              "08",
			NombreRubro:        "IMPUESTOS MUNICIPALES",
			Clasificador:       "2.3.1.5.1.2",
			NombreClasificador: "PAPELERIA",
			Generica:           "2.3",
			SecFunc:            "35",
			CodDoc:             "031",
			NumDoc:             "0000000001",
			Glosa:              "ADQUISICION DE UTILES",
			FechaProceso:       "2026-01-15",
			Monto:              12000.00,
			TipoCertificado:    "Certificación",
			TipoRegistro:       "OP.INICIAL",
		},
		{
			AnoEje:             "2026",
			SecEjec:            "301422",
			Certificado:        203,
			Secuencia:          2,
			Correlativo:        1,
			Rubro:              "08",
			NombreRubro:        "IMPUESTOS MUNICIPALES",
			Clasificador:       "2.3.1.5.1.2",
			NombreClasificador: "PAPELERIA",
			Generica:           "2.3",
			SecFunc:            "35",
			FechaProceso:       "2026-01-15",
			Monto:              10000.00,
			TipoCertificado:    "Compromiso Anual",
			TipoRegistro:       "OP.INICIAL",
		},
		{
			AnoEje:             "2026",
			SecEjec:            "301422",
			Certificado:        249,
			Secuencia:          1,
			Correlativo:        1,
			Rubro:              "07",
			NombreRubro:        "FONCOMUN",
			Clasificador:       "2.3.2.9.1.1",
			NombreClasificador: "LOCACION",
			Generica:           "2.3",
			SecFunc:            "83",
			Glosa:              "CONTRATACION DE SERVICIOS",
			FechaProceso:       "2026-02-10",
			Monto:              5000.00,
			TipoCertificado:    "Certificación",
			TipoRegistro:       "OP.INICIAL",
		},
		{
			AnoEje:             "2026",
			SecEjec:            "301422",
			Certificado:        249,
			Secuencia:          2,
			Correlativo:        1,
			Rubro:              "07",
			NombreRubro:        "FONCOMUN",
			Clasificador:       "2.3.2.9.1.1",
			NombreClasificador: "LOCACION",
			Generica:           "2.3",
			SecFunc:            "83",
			FechaProceso:       "2026-02-10",
			Monto:              4500.00,
			TipoCertificado:    "Compromiso Anual",
			TipoRegistro:       "OP.INICIAL",
		},
	}

	err = repo.GuardarCertificadosMEF(ctx, "2026", mockCerts)
	if err != nil {
		t.Fatalf("GuardarCertificadosMEF falló: %v", err)
	}

	tiene, ano, err = repo.TieneDatosCertificados(ctx)
	if err != nil || !tiene || ano != "2026" {
		t.Errorf("TieneDatosCertificados err=%v, tiene=%v, ano=%s", err, tiene, ano)
	}

	// 3. Insertar Formato A con detalles vinculados a certificados 203 y 249
	mockSIAF := &parser.ResumenSIAF{
		NombreArchivo:    "formato_a_mock.xlsx",
		TotalFilasLeidas: 10,
		Items: []*parser.OperacionSIAF{
			{
				AnoEje:      "2026",
				Expediente:  "270",
				Rubro:       "08",
				TipoRecurso: "07",
				Generica:    "2.3",
				Compromiso:  8000.00,
				Devengado:   6000.00,
				Girado:      5000.00,
			},
			{
				AnoEje:      "2026",
				Expediente:  "283",
				Rubro:       "07",
				TipoRecurso: "A",
				Generica:    "2.3",
				Compromiso:  4000.00,
				Devengado:   3000.00,
				Girado:      2000.00,
			},
		},
		Detalles: []*parser.DetalleOperacionSIAF{
			{
				AnoEje:          "2026",
				Expediente:      "270",
				Rubro:           "08",
				TipoRecurso:     "07",
				Generica:        "2.3",
				Clasificador:    "2.3.1.5.1.2",
				SecFunc:         "35",
				Certificado:     203,
				SecuenciaCert:   2,
				TipoOperacion:   "N",
				RUCProveedor:    "20123456789",
				NombreProveedor: "PROVEEDOR TEST SAC",
				ProdPry:         "3000840",
				FechaAprobacion: "2026-01-15",
				Compromiso:      8000.00,
				Devengado:       6000.00,
				Girado:          5000.00,
			},
			{
				AnoEje:          "2026",
				Expediente:      "283",
				Rubro:           "07",
				TipoRecurso:     "A",
				Generica:        "2.3",
				Clasificador:    "2.3.2.9.1.1",
				SecFunc:         "83",
				Certificado:     249,
				SecuenciaCert:   2,
				TipoOperacion:   "N",
				RUCProveedor:    "20987654321",
				NombreProveedor: "SERVICIOS TEST EIRL",
				ProdPry:         "2001621",
				FechaAprobacion: "2026-02-10",
				Compromiso:      4000.00,
				Devengado:       3000.00,
				Girado:          2000.00,
			},
		},
	}

	err = repo.GuardarResumen(ctx, mockSIAF)
	if err != nil {
		t.Fatalf("GuardarResumen falló: %v", err)
	}

	// 4. Probar Matriz Anual Rubro x Genérica
	matriz, err := repo.ObtenerResumenAnualRubroGenerica(ctx, "2026")
	if err != nil {
		t.Fatalf("ObtenerResumenAnualRubroGenerica falló: %v", err)
	}

	if len(matriz) != 2 {
		t.Fatalf("se esperaban 2 filas en la matriz anual (Rubros 07 y 08), obtenido %d", len(matriz))
	}

	// Fila 07 - 2.3:
	// CE = 5000, CA = 4500, C = 4000, D = 3000, G = 2000
	// Saldo CE-CA = 500, CA-C = 500, C-D = 1000, D-G = 1000 -> Total Saldo = 3000
	f07 := matriz[0]
	if f07.Rubro != "07" || f07.MontoCertificado != 5000.00 || f07.CompromisoAnual != 4500.00 ||
		f07.Compromiso != 4000.00 || f07.Devengado != 3000.00 || f07.Girado != 2000.00 ||
		f07.SaldoCE_CA != 500.00 || f07.SaldoCA_C != 500.00 || f07.SaldoC_D != 1000.00 || f07.SaldoD_G != 1000.00 ||
		f07.TotalSaldo != 3000.00 {
		t.Errorf("fila 07 de matriz incorrecta: %+v", f07)
	}

	// Fila 08 - 2.3:
	// CE = 12000, CA = 10000, C = 8000, D = 6000, G = 5000
	// Saldo CE-CA = 2000, CA-C = 2000, C-D = 2000, D-G = 1000 -> Total Saldo = 7000
	f08 := matriz[1]
	if f08.Rubro != "08" || f08.MontoCertificado != 12000.00 || f08.CompromisoAnual != 10000.00 ||
		f08.Compromiso != 8000.00 || f08.Devengado != 6000.00 || f08.Girado != 5000.00 ||
		f08.SaldoCE_CA != 2000.00 || f08.SaldoCA_C != 2000.00 || f08.SaldoC_D != 2000.00 || f08.SaldoD_G != 1000.00 ||
		f08.TotalSaldo != 7000.00 {
		t.Errorf("fila 08 de matriz incorrecta: %+v", f08)
	}

	// 5. Probar Consulta Paginada
	pag, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil {
		t.Fatalf("ObtenerCertificadosPaginados falló: %v", err)
	}

	if pag.Paginacion.TotalRegistros != 2 {
		t.Errorf("TotalRegistros esperado 2, obtenido %d", pag.Paginacion.TotalRegistros)
	}

	// 6. Probar Detalle de Certificado 203 (Modal)
	modal, err := repo.ObtenerDetalleCertificado(ctx, "2026", 203)
	if err != nil {
		t.Fatalf("ObtenerDetalleCertificado falló: %v", err)
	}

	if len(modal.Items) != 1 {
		t.Fatalf("se esperaba 1 ítem en modal para certificado 203, obtenido %d", len(modal.Items))
	}
	if modal.Items[0].SecFunc != "0035" {
		t.Errorf("SecFunc esperado '0035', obtenido '%s'", modal.Items[0].SecFunc)
	}
	if modal.Documento != "031 0000000001" {
		t.Errorf("Documento esperado '031 0000000001', obtenido '%s'", modal.Documento)
	}
	if modal.Glosa != "ADQUISICION DE UTILES" {
		t.Errorf("Glosa esperada 'ADQUISICION DE UTILES', obtenido '%s'", modal.Glosa)
	}
	if modal.Totales.MontoCertificado != 12000.00 || modal.Totales.CompromisoAnual != 10000.00 || modal.Totales.Compromiso != 8000.00 {
		t.Errorf("totales de modal incorrectos: %+v", modal.Totales)
	}

	// 7. Probar Pestaña 2: Compromisos Anuales (CA) vinculados a Certificado 203
	caResp, err := repo.ObtenerCompromisosAnualesPorCertificado(ctx, "2026", 203)
	if err != nil {
		t.Fatalf("ObtenerCompromisosAnualesPorCertificado falló: %v", err)
	}
	if caResp.TotalCAs != 1 {
		t.Errorf("TotalCAs esperado 1, obtenido %d", caResp.TotalCAs)
	}
	if len(caResp.Items) != 1 || caResp.Items[0].CANum != "203-002" || caResp.Items[0].MontoCA != 10000.00 {
		t.Errorf("Item CA incorrecto: %+v", caResp.Items)
	}
	if caResp.Items[0].Compromiso != 8000.00 || caResp.Items[0].RUCProveedor != "20123456789" {
		t.Errorf("Datos de CA incorrectos: %+v", caResp.Items[0])
	}

	// 8. Probar Pestaña 3: Expedientes vinculados a Certificado 203 (global y filtrado por CA)
	expResp, err := repo.ObtenerExpedientesPorCertificado(ctx, "2026", 203, 0)
	if err != nil {
		t.Fatalf("ObtenerExpedientesPorCertificado falló: %v", err)
	}

	if expResp.TotalExpedientes != 1 {
		t.Errorf("TotalExpedientes esperado 1, obtenido %d", expResp.TotalExpedientes)
	}
	if expResp.CompromisoAnual != 10000.00 {
		t.Errorf("CompromisoAnual esperado 10000, obtenido %f", expResp.CompromisoAnual)
	}
	if len(expResp.Items) != 1 || expResp.Items[0].Expediente != "270" || expResp.Items[0].CANum != "203-002" {
		t.Errorf("expediente vinculado incorrecto: %+v", expResp.Items)
	}

	// Filtrado por CA específico
	expRespCA, err := repo.ObtenerExpedientesPorCertificado(ctx, "2026", 203, 2)
	if err != nil {
		t.Fatalf("ObtenerExpedientesPorCertificado con CA falló: %v", err)
	}
	if len(expRespCA.Items) != 1 || expRespCA.CANum != "203-002" {
		t.Errorf("filtrado por CA incorrecto: %+v", expRespCA)
	}

	// 8. Probar Datos de Gráfico
	ce, ca, c, d, g, err := repo.ObtenerDatosGraficoCertificados(ctx, "2026", "07", "2.3")
	if err != nil {
		t.Fatalf("ObtenerDatosGraficoCertificados falló: %v", err)
	}
	if ce != 5000.00 || ca != 4500.00 || c != 4000.00 || d != 3000.00 || g != 2000.00 {
		t.Errorf("datos de gráfico incorrectos: ce=%f, ca=%f, c=%f, d=%f, g=%f", ce, ca, c, d, g)
	}

	// 9. Probar Filtro por Etapa con Saldo
	// Saldo CA-C: tanto cert 203 (10000 - 8000 = 2000) como cert 249 (4500 - 4000 = 500) tienen saldo CA-C > 0
	pagCaC, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		Saldo:     "ca_c",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil {
		t.Fatalf("ObtenerCertificadosPaginados con Saldo CA-C falló: %v", err)
	}
	if pagCaC.Paginacion.TotalRegistros != 2 {
		t.Errorf("TotalRegistros esperado 2 para saldo CA-C, obtenido %d", pagCaC.Paginacion.TotalRegistros)
	}
	for _, item := range pagCaC.Items {
		if item.SaldoCA_C == 0 {
			t.Errorf("ítem no debería tener SaldoCA_C == 0: %+v", item)
		}
	}

	// Saldo CE-CA: cert 203 (12000 - 10000 = 2000) y cert 249 (5000 - 4500 = 500)
	pagCeCa, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		Saldo:     "ce_ca",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil {
		t.Fatalf("ObtenerCertificadosPaginados con Saldo CE-CA falló: %v", err)
	}
	if pagCeCa.Paginacion.TotalRegistros != 2 {
		t.Errorf("TotalRegistros esperado 2 para saldo CE-CA, obtenido %d", pagCeCa.Paginacion.TotalRegistros)
	}

	// 10. Probar Filtros de Búsqueda Especial en Certificados
	// a. Proveedor (Razón Social de operaciones_detalle vinculadas)
	resProv, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		Proveedor: "PROVEEDOR TEST",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil || resProv.Paginacion.TotalRegistros != 1 || resProv.Items[0].Certificado != 203 {
		t.Errorf("error filtro Proveedor en certs: %+v, err: %v", resProv, err)
	}

	// b. Clasificador
	resClas, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:       "2026",
		Clasificador: "2.3.2.9.1.1",
		Pagina:       1,
		PorPagina:    10,
	})
	if err != nil || resClas.Paginacion.TotalRegistros != 1 || resClas.Items[0].Certificado != 249 {
		t.Errorf("error filtro Clasificador en certs: %+v, err: %v", resClas, err)
	}

	// c. ProdPry (mediante sec_func vinculada)
	resProd, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		ProdPry:   "3000840",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil || resProd.Paginacion.TotalRegistros != 1 || resProd.Items[0].Certificado != 203 {
		t.Errorf("error filtro ProdPry en certs: %+v, err: %v", resProd, err)
	}

	// d. Expedientes (lista de hasta 10 expedientes)
	resExp, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:      "2026",
		Expedientes: "283",
		Pagina:      1,
		PorPagina:   10,
	})
	if err != nil || resExp.Paginacion.TotalRegistros != 1 || resExp.Items[0].Certificado != 249 {
		t.Errorf("error filtro Expedientes en certs: %+v, err: %v", resExp, err)
	}

	// e. Glosa
	resGlosa, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		Glosa:     "UTILES",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil || resGlosa.Paginacion.TotalRegistros != 1 || resGlosa.Items[0].Certificado != 203 {
		t.Errorf("error filtro Glosa en certs: %+v, err: %v", resGlosa, err)
	}

	// f. Rango de Fechas
	resFechas, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:     "2026",
		FechaDesde: "2026-02-01",
		FechaHasta: "2026-02-28",
		Pagina:     1,
		PorPagina:  10,
	})
	if err != nil || resFechas.Paginacion.TotalRegistros != 1 || resFechas.Items[0].Certificado != 249 {
		t.Errorf("error filtro Rango de Fechas en certs: %+v, err: %v", resFechas, err)
	}

	// g. SecFunc unpadded "35" -> debe coincidir con sec_func 0035 o 35
	resSec, err := repo.ObtenerCertificadosPaginados(ctx, certificados.FiltroCertificados{
		AnoEje:    "2026",
		SecFunc:   "35",
		Pagina:    1,
		PorPagina: 10,
	})
	if err != nil || resSec.Paginacion.TotalRegistros != 1 || resSec.Items[0].Certificado != 203 {
		t.Errorf("error filtro SecFunc en certs: %+v, err: %v", resSec, err)
	}
}

func TestReporteCascada_FiltroNivel3Expedientes(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_cascada.db")

	database, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("error conectando a BD: %v", err)
	}
	defer database.Close()

	repo := NewRepository(database)
	ctx := context.Background()

	// 1. Insertar Certificado 100 y Compromiso Anual 100-001
	mockCerts := []*certificados.RegistroCertificadoMEF{
		{
			AnoEje:          "2026",
			SecEjec:         "301422",
			Certificado:     100,
			Secuencia:       1,
			Correlativo:     1,
			Rubro:           "07",
			NombreRubro:     "FONCOMUN",
			Clasificador:    "2.3.1.5.1.2",
			Generica:        "2.3",
			SecFunc:         "10",
			CodDoc:          "031",
			NumDoc:          "123",
			Glosa:           "CERTIFICACION SERVICIO",
			FechaProceso:    "2026-01-10",
			Monto:           1000.00,
			TipoCertificado: "Certificación",
			TipoRegistro:    "OP.INICIAL",
		},
		{
			AnoEje:          "2026",
			SecEjec:         "301422",
			Certificado:     100,
			Secuencia:       1,
			Correlativo:     1,
			Rubro:           "07",
			NombreRubro:     "FONCOMUN",
			Clasificador:    "2.3.1.5.1.2",
			Generica:        "2.3",
			SecFunc:         "10",
			CodDoc:          "032",
			NumDoc:          "456",
			Glosa:           "COMPROMISO ANUAL 1",
			FechaProceso:    "2026-01-15",
			Monto:           800.00,
			TipoCertificado: "Compromiso Anual",
			TipoRegistro:    "OP.INICIAL",
		},
	}
	if err := repo.GuardarCertificadosMEF(ctx, "2026", mockCerts); err != nil {
		t.Fatalf("GuardarCertificadosMEF falló: %v", err)
	}

	// 2. Insertar 3 expedientes bajo CA 100-001:
	// - Exp 10: Comp=300, Dev=300, Gir=300 -> Saldo C-D = 0, Saldo D-G = 0 (Totalmente ejecutado, debe omitirse)
	// - Exp 20: Comp=200, Dev=150, Gir=100 -> Saldo C-D = 50, Saldo D-G = 50 (Con saldo en ambas etapas)
	// - Exp 30: Comp=100, Dev=100, Gir=50  -> Saldo C-D = 0, Saldo D-G = 50 (Con saldo solo en D-G)
	mockSIAF := &parser.ResumenSIAF{
		NombreArchivo:    "formato_a_cascada.xlsx",
		TotalFilasLeidas: 3,
		Items: []*parser.OperacionSIAF{
			{AnoEje: "2026", Expediente: "10", Rubro: "07", Compromiso: 300, Devengado: 300, Girado: 300},
			{AnoEje: "2026", Expediente: "20", Rubro: "07", Compromiso: 200, Devengado: 150, Girado: 100},
			{AnoEje: "2026", Expediente: "30", Rubro: "07", Compromiso: 100, Devengado: 100, Girado: 50},
		},
		Detalles: []*parser.DetalleOperacionSIAF{
			{
				AnoEje: "2026", Expediente: "10", Rubro: "07", Generica: "2.3", Clasificador: "2.3.1.5.1.2", SecFunc: "10",
				Certificado: 100, SecuenciaCert: 1, TipoOperacion: "N", RUCProveedor: "11111111111", NombreProveedor: "PROV 1",
				Compromiso: 300, Devengado: 300, Girado: 300,
			},
			{
				AnoEje: "2026", Expediente: "20", Rubro: "07", Generica: "2.3", Clasificador: "2.3.1.5.1.2", SecFunc: "10",
				Certificado: 100, SecuenciaCert: 1, TipoOperacion: "N", RUCProveedor: "22222222222", NombreProveedor: "PROV 2",
				Compromiso: 200, Devengado: 150, Girado: 100,
			},
			{
				AnoEje: "2026", Expediente: "30", Rubro: "07", Generica: "2.3", Clasificador: "2.3.1.5.1.2", SecFunc: "10",
				Certificado: 100, SecuenciaCert: 1, TipoOperacion: "N", RUCProveedor: "33333333333", NombreProveedor: "PROV 3",
				Compromiso: 100, Devengado: 100, Girado: 50,
			},
		},
	}
	if err := repo.GuardarResumen(ctx, mockSIAF); err != nil {
		t.Fatalf("GuardarResumen falló: %v", err)
	}

	// 3. Consulta Cascada General (sin filtro de saldo específico)
	// Saldo CE-CA: 1000 - 800 = 200
	// Saldo CA-C: 800 - (300 + 200 + 100) = 800 - 600 = 200 (¡El compromiso de Exp 10 debe ser contado para CA-C aunque Exp 10 esté oculto!)
	// Expedientes mostrados: Exp 20 y Exp 30 (Exp 10 omitido porque C-D=0 y D-G=0)
	repGeneral, err := repo.ObtenerReporteCascada(ctx, certificados.FiltroCertificados{AnoEje: "2026"})
	if err != nil {
		t.Fatalf("ObtenerReporteCascada falló: %v", err)
	}

	if len(repGeneral.Items) != 1 {
		t.Fatalf("se esperaba 1 certificado, obtenido %d", len(repGeneral.Items))
	}
	cert100 := repGeneral.Items[0]
	if cert100.MontoCE != 1000.00 || cert100.MontoCA != 800.00 || cert100.Compromiso != 600.00 ||
		cert100.Devengado != 550.00 || cert100.Girado != 450.00 || cert100.SaldoCE_CA != 200.00 ||
		cert100.SaldoCA_C != 200.00 || cert100.SaldoC_D != 50.00 || cert100.SaldoD_G != 100.00 {
		t.Errorf("CE Nivel 1 incorrecto: %+v", cert100)
	}

	if len(cert100.Compromisos) != 1 {
		t.Fatalf("se esperaba 1 CA, obtenido %d", len(cert100.Compromisos))
	}
	ca1 := cert100.Compromisos[0]
	if ca1.MontoCA != 800.00 || ca1.Compromiso != 600.00 || ca1.Devengado != 550.00 || ca1.Girado != 450.00 ||
		ca1.SaldoCA_C != 200.00 || ca1.SaldoC_D != 50.00 || ca1.SaldoD_G != 100.00 {
		t.Errorf("CA Nivel 2 incorrecto: %+v", ca1)
	}

	// Nivel 3: Solo deben estar los expedientes con saldo (Exp 20 y Exp 30), NO el Exp 10
	if len(ca1.Expedientes) != 2 {
		t.Fatalf("se esperaban 2 expedientes con saldo en Nivel 3, obtenidos %d", len(ca1.Expedientes))
	}
	if ca1.Expedientes[0].Expediente != "20" || ca1.Expedientes[1].Expediente != "30" {
		t.Errorf("expedientes incorrectos: %+v, %+v", ca1.Expedientes[0], ca1.Expedientes[1])
	}

	// Totales generales:
	// CE = 1000, CA = 800, C = 600, D = 550, G = 450
	// Saldo CE-CA = 200, Saldo CA-C = 200, Saldo C-D = 50, Saldo D-G = 100
	if repGeneral.Totales.CE != 1000.00 || repGeneral.Totales.CA != 800.00 ||
		repGeneral.Totales.C != 600.00 || repGeneral.Totales.D != 550.00 || repGeneral.Totales.G != 450.00 ||
		repGeneral.Totales.SaldoCE_CA != 200.00 || repGeneral.Totales.SaldoCA_C != 200.00 ||
		repGeneral.Totales.SaldoC_D != 50.00 || repGeneral.Totales.SaldoD_G != 100.00 {
		t.Errorf("totales incorrectos: %+v", repGeneral.Totales)
	}

	// 4. Probar exportación a PDF y Excel
	pdfBytes, err := certificados.GenerarReporteCascadaPDF(repGeneral)
	if err != nil {
		t.Fatalf("GenerarReporteCascadaPDF falló: %v", err)
	}
	if len(pdfBytes) == 0 {
		t.Errorf("PDF generado está vacío")
	}

	err = certificados.ExportarReporteCascadaExcel(repGeneral, io.Discard)
	if err != nil {
		t.Fatalf("ExportarReporteCascadaExcel falló: %v", err)
	}

	// 5. Probar con filtro Saldo = "c_d" (Solo debe retornar Exp 20 en Nivel 3)
	repCD, err := repo.ObtenerReporteCascada(ctx, certificados.FiltroCertificados{
		AnoEje: "2026",
		Saldo:  "c_d",
	})
	if err != nil {
		t.Fatalf("ObtenerReporteCascada c_d falló: %v", err)
	}
	if len(repCD.Items) != 1 || len(repCD.Items[0].Compromisos) != 1 {
		t.Fatalf("repCD estructura inesperada")
	}
	expListCD := repCD.Items[0].Compromisos[0].Expedientes
	if len(expListCD) != 1 || expListCD[0].Expediente != "20" {
		t.Errorf("repCD debía retornar solo expediente 20, obtenido: %d items", len(expListCD))
	}

	// 6. Probar con filtro Saldo = "d_g" (Debe retornar Exp 20 y Exp 30 en Nivel 3)
	repDG, err := repo.ObtenerReporteCascada(ctx, certificados.FiltroCertificados{
		AnoEje: "2026",
		Saldo:  "d_g",
	})
	if err != nil {
		t.Fatalf("ObtenerReporteCascada d_g falló: %v", err)
	}
	if len(repDG.Items) != 1 || len(repDG.Items[0].Compromisos) != 1 {
		t.Fatalf("repDG estructura inesperada")
	}
	expListDG := repDG.Items[0].Compromisos[0].Expedientes
	if len(expListDG) != 2 {
		t.Errorf("repDG debía retornar 2 expedientes, obtenido: %d items", len(expListDG))
	}
}

