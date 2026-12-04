package certificados

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExportarReporteCascadaExcel(t *testing.T) {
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
				Glosa:           "SERVICIO DE MANTENIMIENTO PREVENTIVO Y CORRECTIVO",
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
							{
								Expediente:       "0000000269",
								Rubro:            "00",
								TipoRecurso:      "0",
								DocFaseC:         "032-013",
								DocFaseD:         "001-451",
								FechaAprobacion:  "17/01/2026",
								FechaMasReciente: "21/01/2026",
								Compromiso:       1000.00,
								Devengado:        1000.00,
								Girado:           1000.00,
								SaldoC_D:         0.00,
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

	var buf bytes.Buffer
	if err := ExportarReporteCascadaExcel(data, &buf); err != nil {
		t.Fatalf("ExportarReporteCascadaExcel falló: %v", err)
	}

	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatalf("Error abriendo el archivo excel generado: %v", err)
	}
	defer f.Close()

	sheet := "Reporte Cascada"

	// Verificar encabezados fila 4
	valA4, _ := f.GetCellValue(sheet, "A4")
	valB4, _ := f.GetCellValue(sheet, "B4")
	valC4, _ := f.GetCellValue(sheet, "C4")
	valD4, _ := f.GetCellValue(sheet, "D4")
	valE4, _ := f.GetCellValue(sheet, "E4")
	valI4, _ := f.GetCellValue(sheet, "I4")

	if valA4 != "Nivel / Identificador" || valB4 != "Tipo Operación" || valC4 != "RUC - Proveedor" || valD4 != "Documento" || valE4 != "Glosa" {
		t.Errorf("Encabezados de fila 4 no coinciden: A4=%s, B4=%s, C4=%s, D4=%s, E4=%s", valA4, valB4, valC4, valD4, valE4)
	}
	if valI4 != "Certificación (CE)" {
		t.Errorf("Encabezado I4 esperado 'Certificación (CE)', obtenido '%s'", valI4)
	}

	// Verificar fila 5 (Nivel 1)
	valA5, _ := f.GetCellValue(sheet, "A5")
	valD5, _ := f.GetCellValue(sheet, "D5")
	valE5, _ := f.GetCellValue(sheet, "E5")
	if valA5 != "CERTIFICADO 289" {
		t.Errorf("A5 esperado 'CERTIFICADO 289', obtenido '%s'", valA5)
	}
	if valD5 != "MEMORANDUM 045-2026" {
		t.Errorf("D5 esperado 'MEMORANDUM 045-2026', obtenido '%s'", valD5)
	}
	if valE5 != "SERVICIO DE MANTENIMIENTO PREVENTIVO Y CORRECTIVO" {
		t.Errorf("E5 esperado glosa de cert, obtenido '%s'", valE5)
	}

	// Verificar fila 6 (Nivel 2)
	valB6, _ := f.GetCellValue(sheet, "B6")
	valC6, _ := f.GetCellValue(sheet, "C6")
	valD6, _ := f.GetCellValue(sheet, "D6")
	valE6, _ := f.GetCellValue(sheet, "E6")

	if valB6 != "N" {
		t.Errorf("B6 esperado 'N', obtenido '%s'", valB6)
	}
	if valC6 != "20123456789 - EMPRESA TECNOLÓGICA SAC" {
		t.Errorf("C6 esperado '20123456789 - EMPRESA TECNOLÓGICA SAC', obtenido '%s'", valC6)
	}
	if valD6 != "OS 012-2026" {
		t.Errorf("D6 esperado 'OS 012-2026', obtenido '%s'", valD6)
	}
	if valE6 != "MANTENIMIENTO EQUIPOS" {
		t.Errorf("E6 esperado 'MANTENIMIENTO EQUIPOS', obtenido '%s'", valE6)
	}

	// Verificar que ambos expedientes se escriben (incluyendo 0000000269 con saldo 0.00)
	valA7, _ := f.GetCellValue(sheet, "A7")
	valA8, _ := f.GetCellValue(sheet, "A8")
	if valA7 != "    EXP. 0000000268" || valA8 != "    EXP. 0000000269" {
		t.Errorf("los expedientes (incluido saldo 0.00) debieron exportarse sin ocultarse: A7=%q, A8=%q", valA7, valA8)
	}
}
