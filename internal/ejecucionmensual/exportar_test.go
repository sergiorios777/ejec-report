package ejecucionmensual

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExportarEjecucionMensualExcelYPDF(t *testing.T) {
	var mesesF1, mesesF2, mesesM1, mesesM2, mesesTotG1 [12]float64
	mesesF1[1] = 258060.30  // Feb
	mesesF1[10] = 1758145.2 // Nov
	mesesF2[10] = 45218.50  // Nov

	mesesTotG1[1] = 258060.30
	mesesTotG1[10] = 1803363.70

	mesesM1[0] = 10000.00 // Ene TR A
	mesesM2[2] = 15000.00 // Mar TR C
	var mesesTotG2 [12]float64
	mesesTotG2[0] = 10000.00
	mesesTotG2[2] = 15000.00

	var mesesTotGen [12]float64
	for i := 0; i < 12; i++ {
		mesesTotGen[i] = Redondear2(mesesTotG1[i] + mesesTotG2[i])
	}

	data := &ReporteEjecucionMensualData{
		AnoEje:          "2026",
		Fase:            "D",
		NombreFase:      "Devengado",
		TituloTotalFase: "Total Devengado",
		AlcanceEstado:   "todos",
		FiltroDesc:      "Fase: Devengado | Estado SIAF: Prospectivo (A, X, V, F)",
		Grupos: []*GrupoEjecucionMensual{
			{
				EtiquetaTipo: "PROYECTO",
				CodProdProy:  "2435698",
				DescProdProy: "MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA",
				Titulo:       "PROYECTO: 2435698 MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA",
				Filas: []*FilaEjecucionMensual{
					{
						Rubro:           "07",
						TipoRecurso:     "C",
						SecFunc:         "0018",
						Clasificador:    "2.6.2.3.2.3",
						Certificado:     3355126.48,
						CompromisoAnual: 3355126.48,
						MostrarCECA:     true,
						Meses:           mesesF1,
						TotalFase:       2016205.50,
					},
					{
						Rubro:           "07",
						TipoRecurso:     "A",
						SecFunc:         "0068",
						Clasificador:    "2.6.8.1.4.3",
						Certificado:     197000.00,
						CompromisoAnual: 165600.00,
						MostrarCECA:     true,
						Meses:           mesesF2,
						TotalFase:       45218.50,
					},
				},
				Totales: TotalesEjecucionMensual{
					Certificado:     3552126.48,
					CompromisoAnual: 3520726.48,
					Meses:           mesesTotG1,
					TotalFase:       2061424.00,
				},
			},
			{
				EtiquetaTipo: "PROYECTO",
				CodProdProy:  "2702354",
				DescProdProy: "RENOVACION DE CENTRO DE GESTION",
				Titulo:       "PROYECTO: 2702354 RENOVACION DE CENTRO DE GESTION",
				Filas: []*FilaEjecucionMensual{
					{
						Rubro:           "07",
						TipoRecurso:     "A",
						SecFunc:         "0063",
						Clasificador:    "2.6.2.3.6.5",
						Certificado:     115100.00,
						CompromisoAnual: 115100.00,
						MostrarCECA:     true,
						Meses:           mesesM1,
						TotalFase:       10000.00,
					},
					{
						Rubro:        "07",
						TipoRecurso:  "C",
						SecFunc:      "0063",
						Clasificador: "2.6.2.3.6.5",
						MostrarCECA:  false, // Segunda fila del grupo: CE y CA vacíos
						Meses:        mesesM2,
						TotalFase:    15000.00,
					},
				},
				Totales: TotalesEjecucionMensual{
					Certificado:     115100.00,
					CompromisoAnual: 115100.00,
					Meses:           mesesTotG2,
					TotalFase:       25000.00,
				},
			},
		},
		TotalesGenerales: TotalesEjecucionMensual{
			Certificado:     3667226.48,
			CompromisoAnual: 3635826.48,
			Meses:           mesesTotGen,
			TotalFase:       2086424.00,
		},
	}

	// 1. Verificar Excel
	var excelBuf bytes.Buffer
	if err := ExportarEjecucionMensualExcel(data, &excelBuf); err != nil {
		t.Fatalf("ExportarEjecucionMensualExcel falló: %v", err)
	}
	if excelBuf.Len() == 0 {
		t.Fatal("el archivo Excel generado está vacío")
	}

	xl, err := excelize.OpenReader(&excelBuf)
	if err != nil {
		t.Fatalf("no se pudo abrir el Excel generado: %v", err)
	}
	defer xl.Close()

	sheet := "Ejecución Mensual TR"
	banner1, _ := xl.GetCellValue(sheet, "A4")
	if banner1 != "PROYECTO: 2435698 MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA" {
		t.Errorf("banner inesperado en A4: %q", banner1)
	}
	colTotalHeader, _ := xl.GetCellValue(sheet, "S5")
	if colTotalHeader != "Total Devengado" {
		t.Errorf("encabezado columna S esperado 'Total Devengado', obtenido %q", colTotalHeader)
	}

	// En fila 6 (primera partida): Enero (G6) debe estar vacío y Febrero (H6) debe tener monto
	valEne, _ := xl.GetCellValue(sheet, "G6")
	if valEne != "" {
		t.Errorf("celda G6 (Ene sin movimiento) debía estar vacía, obtenido %q", valEne)
	}
	valFeb, _ := xl.GetCellValue(sheet, "H6")
	if valFeb == "" {
		t.Errorf("celda H6 (Feb) debía tener monto, obtenido vacío")
	}

	// En segundo proyecto (fila 10 banner, fila 11 header, fila 12 TR=A con CE/CA, fila 13 TR=C sin CE/CA)
	ceFila12, _ := xl.GetCellValue(sheet, "E12")
	ceFila13, _ := xl.GetCellValue(sheet, "E13")
	caFila13, _ := xl.GetCellValue(sheet, "F13")
	if ceFila12 == "" {
		t.Errorf("fila 12 (primera del grupo multi-TR) debía mostrar CE")
	}
	if ceFila13 != "" || caFila13 != "" {
		t.Errorf("fila 13 (segunda del grupo multi-TR) debía dejar CE y CA vacíos, obtenido CE=%q CA=%q", ceFila13, caFila13)
	}

	// Fila 16 debe ser TOTAL GENERAL DEL REPORTE
	totGenLabel, _ := xl.GetCellValue(sheet, "A16")
	if totGenLabel != "TOTAL GENERAL DEL REPORTE" {
		t.Errorf("etiqueta de total general inesperada en A16: %q", totGenLabel)
	}

	// 2. Verificar PDF
	pdfBytes, err := GenerarEjecucionMensualPDF(data)
	if err != nil {
		t.Fatalf("GenerarEjecucionMensualPDF falló: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatalf("salida PDF inválida (no inicia con %%PDF-)")
	}
}
