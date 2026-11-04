package db

import (
	"context"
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
