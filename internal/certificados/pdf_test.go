package certificados

import (
	"bytes"
	"compress/zlib"
	"io"
	"strings"
	"testing"

	"github.com/go-pdf/fpdf"
)

func TestGenerarReportePDF(t *testing.T) {
	mockItems := []*CertificadoResumen{
		{
			AnoEje:           "2026",
			Certificado:      203,
			Rubro:            "08",
			NombreRubro:      "IMPUESTOS MUNICIPALES",
			Glosa:            "SERVICIO DE MANTENIMIENTO PREVENTIVO Y CORRECTIVO DE EQUIPOS INFORMATICOS DE LA SEDE CENTRAL SEGUN CONTRATO 045-2026-FINAL",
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

	// Descomprimir streams para verificar columna 4 (Glosa en multilínea) y anchos de columnas
	streamText := extraerStreamsPDF(t, pdfBytes)
	if strings.Contains(streamText, "Nombre del Rubro") {
		t.Errorf("la cabecera no debe mostrar 'Nombre del Rubro'")
	}
	if strings.Contains(streamText, "IMPUESTOS MUNICIPALES") {
		t.Errorf("la columna 4 no debe mostrar el nombre del rubro")
	}
	// Verificar que la glosa larga se renderizó íntegra (inicio y final) en múltiples líneas
	if !strings.Contains(streamText, "SERVICIO DE MANTENIMIENTO") {
		t.Errorf("no se encontró el inicio de la glosa en el PDF")
	}
	if !strings.Contains(streamText, "045-2026-FINAL") {
		t.Errorf("no se encontró el final de la glosa multilínea en el PDF (se truncó indebidamente)")
	}
	// Verificar los anchos exactos (en puntos PDF: mm * 72 / 25.4) de las primeras 4 columnas en los rectángulos:
	// Col 0: 10.5 mm = 29.76 pt | Col 1: 7.5 mm = 21.26 pt | Col 2: 8.25 mm = 23.39 pt | Col 3: 44.75 mm = 126.85 pt
	for _, anchoPt := range []string{" 29.76 ", " 21.26 ", " 23.39 ", " 126.85 "} {
		if !strings.Contains(streamText, anchoPt) {
			t.Errorf("no se encontró el ancho esperado%sen los rectángulos del PDF", anchoPt)
		}
	}
}

func extraerStreamsPDF(t *testing.T, pdfBytes []byte) string {
	t.Helper()
	var contenido strings.Builder
	idx := 0
	for {
		start := bytes.Index(pdfBytes[idx:], []byte("stream\n"))
		if start == -1 {
			break
		}
		streamStart := idx + start + len("stream\n")
		end := bytes.Index(pdfBytes[streamStart:], []byte("\nendstream"))
		if end == -1 {
			break
		}
		zr, errZ := zlib.NewReader(bytes.NewReader(pdfBytes[streamStart : streamStart+end]))
		if errZ == nil {
			dec, errR := io.ReadAll(zr)
			_ = zr.Close()
			if errR == nil {
				contenido.Write(dec)
				contenido.WriteByte('\n')
			}
		}
		idx = streamStart + end + len("\nendstream")
	}
	if contenido.Len() == 0 {
		t.Fatalf("no se pudo descomprimir ningún stream de contenido del PDF")
	}
	return contenido.String()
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

	pdfBytes, err := GenerarReporteCascadaPDF(data)
	if err != nil {
		t.Fatalf("GenerarReporteCascadaPDF retornó error: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Errorf("los bytes no comienzan con el prefijo mágico '%%PDF-'")
	}
	streamCascada := extraerStreamsPDF(t, pdfBytes)
	if !strings.Contains(streamCascada, "Exp. 0000000269") {
		t.Errorf("el PDF en cascada no debe ocultar expedientes con saldo 0.00 recibidos desde el repositorio")
	}
}

func TestAjustarTextoUnaLineaPDF(t *testing.T) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.AddPage()
	pdf.SetFont("Arial", "", 6)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	const anchoTotal = 276.0
	anchoUtil := anchoTotal - 2*pdf.GetCellMargin()

	// 1. Texto > 180 caracteres que sí cabe en 276 mm con Arial regular 6pt: no debe truncarse
	glosaMedia := "  T.Op: N | Doc: OS 012-2026 | GLOSA: SERVICIO DE MANTENIMIENTO PREVENTIVO Y CORRECTIVO DE EQUIPOS INFORMATICOS Y REDES DE COMUNICACIONES PARA LAS DIVERSAS OFICINAS ADMINISTRATIVAS DE LA SEDE CENTRAL 2026"
	if len([]rune(glosaMedia)) <= 180 {
		t.Fatalf("la prueba requiere un texto mayor a 180 caracteres, tiene %d", len([]rune(glosaMedia)))
	}
	resMedia := ajustarTextoUnaLineaPDF(pdf, tr, glosaMedia, anchoTotal)
	if resMedia != glosaMedia {
		t.Errorf("el texto que cabe en el ancho útil no debió truncarse.\nesperado: %q\nobtenido: %q", glosaMedia, resMedia)
	}
	if w := pdf.GetStringWidth(tr(resMedia)); w > anchoUtil {
		t.Errorf("el texto excede el ancho útil: %.2f > %.2f", w, anchoUtil)
	}

	// 2. Texto muy extenso (excede el borde derecho): debe recortarse hasta el límite exacto con "..."
	glosaLarga := "  T.Op: N | Doc: OS 012-2026 | GLOSA: " + strings.Repeat("ADQUISICION DE BIENES Y SERVICIOS PARA OPERACION CONTINUA ", 10)
	resLarga := ajustarTextoUnaLineaPDF(pdf, tr, glosaLarga, anchoTotal)
	if !strings.HasSuffix(resLarga, "...") {
		t.Errorf("el texto extenso debió terminar en '...', obtenido: %q", resLarga)
	}
	wLarga := pdf.GetStringWidth(tr(resLarga))
	if wLarga > anchoUtil {
		t.Errorf("el texto recortado excede el ancho útil: %.2f > %.2f", wLarga, anchoUtil)
	}
	if wLarga < anchoUtil-5.0 {
		t.Errorf("el texto recortado no aprovechó hasta el borde derecho: ancho %.2f mm frente a %.2f mm útiles", wLarga, anchoUtil)
	}

	// 3. Saltos de línea deben normalizarse a espacios
	conSaltos := "  T.Op: N | GLOSA: LINEA UNO\r\nLINEA DOS\nLINEA TRES"
	resSaltos := ajustarTextoUnaLineaPDF(pdf, tr, conSaltos, anchoTotal)
	if strings.ContainsAny(resSaltos, "\r\n") {
		t.Errorf("el resultado no debe contener saltos de línea: %q", resSaltos)
	}
}

func TestGenerarReporteCascadaPDF_Linea2CAFormatoRegularYAnchoCompleto(t *testing.T) {
	glosaCompletaQueCabe := "SERVICIO DE MANTENIMIENTO PREVENTIVO Y CORRECTIVO DE EQUIPOS INFORMATICOS Y REDES DE COMUNICACIONES PARA LAS OFICINAS ADMINISTRATIVAS DE LA SEDE CENTRAL SEGUN CONTRATO NRO 045-2026-FIN"
	glosaDesbordante := strings.Repeat("DESCRIPCION EXTENSA DE CONTRATACION PUBLICA ", 12) + "MARCA_FINAL_OCULTA"

	data := &ReporteCascadaData{
		AnoEje:     "2026",
		FiltroDesc: "Rubro: 00",
		Items: []*ItemReporteCertificado{
			{
				Certificado: 100,
				AnoEje:      "2026",
				Rubro:       "00",
				Glosa:       "GLOSA CERT",
				MontoCE:     1000,
				MontoCA:     1000,
				Compromisos: []*ItemReporteCA{
					{
						Certificado:   100,
						Secuencia:     1,
						CANum:         "100-001",
						Rubro:         "00",
						TipoOperacion: "N",
						Documento:     "OS 001-2026",
						Glosa:         glosaCompletaQueCabe,
						MontoCA:       500,
					},
					{
						Certificado:   100,
						Secuencia:     2,
						CANum:         "100-002",
						Rubro:         "00",
						TipoOperacion: "N",
						Documento:     "OS 002-2026",
						Glosa:         glosaDesbordante,
						MontoCA:       500,
					},
				},
			},
		},
	}

	pdfBytes, err := GenerarReporteCascadaPDF(data)
	if err != nil {
		t.Fatalf("GenerarReporteCascadaPDF retornó error: %v", err)
	}

	// Extraer diccionario de fuentes y contenido descomprimido de los streams del PDF
	rawPDF := string(pdfBytes)
	// Extraer streams comprimidos FlateDecode
	var contenido strings.Builder
	idx := 0
	for {
		start := bytes.Index(pdfBytes[idx:], []byte("stream\n"))
		if start == -1 {
			break
		}
		streamStart := idx + start + len("stream\n")
		end := bytes.Index(pdfBytes[streamStart:], []byte("\nendstream"))
		if end == -1 {
			break
		}
		zr, errZ := zlib.NewReader(bytes.NewReader(pdfBytes[streamStart : streamStart+end]))
		if errZ == nil {
			dec, errR := io.ReadAll(zr)
			_ = zr.Close()
			if errR == nil {
				contenido.Write(dec)
				contenido.WriteByte('\n')
			}
		}
		idx = streamStart + end + len("\nendstream")
	}

	streamText := contenido.String()
	if streamText == "" {
		t.Fatalf("no se pudo descomprimir ningún stream de contenido del PDF")
	}

	// 1. Verificar que la glosa > 180 caracteres que cabe en la línea aparece completa (sin truncar)
	if !strings.Contains(streamText, "CONTRATO NRO 045-2026-FIN") {
		t.Errorf("la glosa del CA que cabe en el ancho útil debió aparecer completa en el PDF")
	}

	// 2. Verificar que la glosa que excede el borde derecho fue recortada (no imprime el final oculto)
	if strings.Contains(streamText, "MARCA_FINAL_OCULTA") {
		t.Errorf("la glosa excesivamente larga debió truncarse en el borde derecho")
	}

	// 3. Verificar que la línea 2 del CA usa fuente regular (Arial "", 6 -> tamaño 6.00 Tf con /BaseFont /Helvetica, distinta de negrita)
	posLine2 := strings.Index(streamText, "  T.Op: N | Doc: OS 001-2026")
	if posLine2 == -1 {
		t.Fatalf("no se ubicó la línea 2 del CA en el stream")
	}
	prevChunk := streamText[max(0, posLine2-200):posLine2]
	tfIdx := strings.LastIndex(prevChunk, " Tf")
	if tfIdx == -1 {
		t.Fatalf("no se encontró operador Tf previo a la línea 2 del CA en: %q", prevChunk)
	}
	// Extraer nombre de fuente "/F..." justo antes de " 6.00 Tf"
	fStart := strings.LastIndex(prevChunk[:tfIdx], "/F")
	if fStart == -1 {
		t.Fatalf("no se encontró identificador /F en: %q", prevChunk[:tfIdx])
	}
	fontOp := strings.TrimSpace(prevChunk[fStart:tfIdx]) // ej. "/F2 6.00"
	fields := strings.Fields(fontOp)
	if len(fields) < 2 {
		t.Fatalf("operador Tf inesperado: %q", fontOp)
	}
	fontAlias := fields[0] // ej. "/F2"

	// Buscar "<fontAlias> <objNum> 0 R" en el diccionario /Font del PDF
	refIdx := strings.Index(rawPDF, fontAlias+" ")
	if refIdx == -1 {
		t.Fatalf("no se encontró referencia para %s en el PDF", fontAlias)
	}
	refParts := strings.Fields(rawPDF[refIdx:min(len(rawPDF), refIdx+len(fontAlias)+24)])
	if len(refParts) < 4 {
		t.Fatalf("referencia de fuente inesperada: %v", refParts)
	}
	objHeader := "\n" + refParts[1] + " 0 obj\n"
	objIdx := strings.Index(rawPDF, objHeader)
	if objIdx == -1 {
		t.Fatalf("no se encontró objeto %s en el PDF", objHeader)
	}
	objEnd := strings.Index(rawPDF[objIdx:], "endobj")
	objDef := rawPDF[objIdx : objIdx+objEnd]
	if strings.Contains(objDef, "Bold") {
		t.Errorf("la fila de T.Op, Documento y Glosa del CA no debe estar en negrita; definición de fuente encontrada: %s", objDef)
	}
	if !strings.Contains(objDef, "/BaseFont /Helvetica\n") && !strings.Contains(objDef, "/BaseFont /Helvetica ") && !strings.Contains(objDef, "/BaseFont /Helvetica>>") {
		t.Errorf("se esperaba fuente regular /Helvetica para la línea 2 del CA, obtenido: %s", objDef)
	}
}
