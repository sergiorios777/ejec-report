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
