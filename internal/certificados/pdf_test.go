package certificados

import (
	"bytes"
	"testing"
)

func TestGenerarReportePDF(t *testing.T) {
	mockItems := []*CertificadoResumen{
		{
			AnoEje:           "2026",
			Certificado:      203,
			Rubro:            "08",
			NombreRubro:      "IMPUESTOS MUNICIPALES",
			Generica:         "2.3",
			MontoCertificado: 12000.00,
			CompromisoAnual:  10000.00,
			Compromiso:       8000.00,
			Devengado:        6000.00,
			Girado:           5000.00,
			SaldoCE_CA:       2000.00,
			SaldoCA_C:        2000.00,
			SaldoC_D:         2000.00,
			SaldoD_G:         1000.00,
			TotalSaldo:       7000.00,
		},
		{
			AnoEje:           "2026",
			Certificado:      249,
			Rubro:            "07",
			NombreRubro:      "FONCOMUN",
			Generica:         "2.3",
			MontoCertificado: 5000.00,
			CompromisoAnual:  4500.00,
			Compromiso:       4000.00,
			Devengado:        3000.00,
			Girado:           2000.00,
			SaldoCE_CA:       500.00,
			SaldoCA_C:        500.00,
			SaldoC_D:         1000.00,
			SaldoD_G:         1000.00,
			TotalSaldo:       3000.00,
		},
	}

	totales := TotalesCertificados{
		MontoCertificado: 17000.00,
		CompromisoAnual:  14500.00,
		Compromiso:       12000.00,
		Devengado:        9000.00,
		Girado:           7000.00,
		SaldoCE_CA:       2500.00,
		SaldoCA_C:        2500.00,
		SaldoC_D:         3000.00,
		SaldoD_G:         2000.00,
		TotalSaldo:       10000.00,
	}

	filtroDesc := "Ejercicio Fiscal: 2026 | Rubro: 07, 08 | Genérica: 2.3"
	pdfBytes, err := GenerarReportePDF("2026", filtroDesc, mockItems, totales)
	if err != nil {
		t.Fatalf("GenerarReportePDF retornó error: %v", err)
	}

	if len(pdfBytes) == 0 {
		t.Fatalf("el PDF generado está vacío")
	}

	// Verificar cabecera mágica de PDF
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Errorf("los bytes no comienzan con el prefijo mágico '%%PDF-', obtenido: %s", string(pdfBytes[:10]))
	}
}

func TestGenerarReporteCascadaPDF(t *testing.T) {
	data := &ReporteCascadaData{
		AnoEje:     "2026",
		FiltroDesc: "Rubro: 00",
		Items: []*ItemReporteCertificado{
			{
				Certificado:     289,
				AnoEje:          "2026",
				Rubro:           "00",
				NombreRubro:     "RECURSOS ORDINARIOS",
				Documento:       "MEMORANDUM 045-2026",
				Glosa:           "SERVICIO DE MANTENIMIENTO PREVENTIVO Y CORRECTIVO DE EQUIPOS INFORMÁTICOS PARA LAS OFICINAS DE LA SEDE CENTRAL",
				FechaAprobacion: "12/01/2026",
				UltimaFechaCA:   "15/01/2026",
				MontoCE:         15000.00,
				MontoCA:         13800.00,
				Compromiso:      13800.00,
				Devengado:       10000.00,
				Girado:          10000.00,
				SaldoCE_CA:      1200.00,
				SaldoCA_C:       0.00,
				SaldoC_D:        3800.00,
				SaldoD_G:        0.00,
				Compromisos: []*ItemReporteCA{
					{
						Certificado:           289,
						Secuencia:             1,
						CANum:                 "289-001",
						Rubro:                 "00",
						RUCProveedor:          "20123456789",
						NombreProveedor:       "EMPRESA TECNOLÓGICA SAC",
						TipoOperacion:         "N",
						Glosa:                 "MANTENIMIENTO EQUIPOS",
						Documento:             "OS 012-2026",
						FechaAprobacion:       "15/01/2026",
						UltimaFechaCompromiso: "16/01/2026",
						MontoCA:               13800.00,
						Compromiso:            13800.00,
						Devengado:             10000.00,
						Girado:                10000.00,
						SaldoCA_C:             0.00,
						SaldoC_D:              3800.00,
						SaldoD_G:              0.00,
						Expedientes: []*ItemReporteExpediente{
							{
								Expediente:       "0000000268",
								Rubro:            "00",
								TipoRecurso:      "0",
								DocFaseC:         "032-012",
								DocFaseD:         "001-450",
								FechaAprobacion:  "16/01/2026",
								FechaMasReciente: "20/01/2026",
								Compromiso:       13800.00,
								Devengado:        10000.00,
								Girado:           10000.00,
								SaldoC_D:         3800.00,
								SaldoD_G:         0.00,
							},
						},
					},
				},
			},
		},
		Totales: TotalesReporteCascada{
			CE:         15000.00,
			CA:         13800.00,
			C:          13800.00,
			D:          10000.00,
			G:          10000.00,
			SaldoCE_CA: 1200.00,
			SaldoCA_C:  0.00,
			SaldoC_D:   3800.00,
			SaldoD_G:   0.00,
		},
		Resumen: SaldosResumenCascada{
			SaldoCE_CA: 1200.00,
			SaldoCE_C:  1200.00,
			SaldoCE_D:  5000.00,
			SaldoCE_G:  5000.00,
		},
	}

	pdfBytes, err := GenerarReporteCascadaPDF(data)
	if err != nil {
		t.Fatalf("GenerarReporteCascadaPDF retornó error: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Errorf("los bytes no comienzan con el prefijo mágico '%%PDF-'")
	}
}
