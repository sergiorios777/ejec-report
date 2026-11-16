package libroauxiliar

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestNormalizarCuentaSIAF(t *testing.T) {
	a, b, c, cod := NormalizarCuentaSIAF("2010.0", "1", "43.0")
	if a != "2010" || b != "001" || c != "043" || cod != "2010-001-043" {
		t.Errorf("NormalizarCuentaSIAF inesperado: a=%q, b=%q, c=%q, cod=%q", a, b, c, cod)
	}

	a2, b2, c2, cod2 := NormalizarCuentaSIAF("2013", "999", "999")
	if a2 != "2013" || b2 != "999" || c2 != "999" || cod2 != "2013-999-999" {
		t.Errorf("NormalizarCuentaSIAF CUT inesperado: %q", cod2)
	}
}

func TestConstruirDetalleMovimientoMultilinea(t *testing.T) {
	det := ConstruirDetalleMovimiento("066", "001", "0.0", "MDP")
	if !strings.Contains(det, "066-001\nBenef: 0 - MDP") {
		t.Errorf("ConstruirDetalleMovimiento debía ser multilínea, obtuvo: %q", det)
	}

	detRUC := ConstruirDetalleMovimiento("081", "25005564", "1.0718705164E10", "RODRIGUEZ ARBILDO KEVIN")
	if !strings.Contains(detRUC, "081-25005564\nBenef: 10718705164 - RODRIGUEZ ARBILDO KEVIN") {
		t.Errorf("ConstruirDetalleMovimiento con RUC científico inesperado: %q", detRUC)
	}
}

func TestExportarLibroAuxiliarExcelYPDFMonocromatico(t *testing.T) {
	data := &ReporteLibroAuxiliarData{
		AnoEje:                  "2026",
		Mes:                     2,
		NombreMes:               "Febrero",
		ModoVista:               "detallado",
		TieneSaldoInicial:       true,
		SaldoInicialMesAnterior: 10000.00,
		Items: []*FilaLibroAuxiliar{
			{
				NumeroOrden:    1,
				Fecha:          "01/02/2026",
				FechaISO:       "2026-02-01",
				Detalle:        "SALDO FINAL ACUMULADO DEL MES ANTERIOR (AL CIERRE DE ENERO)",
				TipoMovimiento: "SI",
				Ingreso:        0,
				Salida:         0,
				Saldo:          10000.00,
				EsSaldoInicial: true,
			},
			{
				NumeroOrden:       2,
				Fecha:             "01/01/2026",
				FechaISO:          "2026-01-01",
				FechaSIAFOriginal: "15/02/2026",
				Expediente:        "0000000001",
				CuentaSIAF:        "2010-001-043",
				Rubro:             "08",
				TipoRecurso:       "7",
				RubroTR:           "08 / 7",
				Clasificador:      "1.9.1.1.1.1",
				TipoGiro:          "Y",
				Detalle:           "Doc.B: 066-001\nBenef: 0 - MDP",
				TipoMovimiento:    "I",
				Ingreso:           5000.00,
				Salida:            0,
				Saldo:             15000.00,
				EstRegistro:       "A",
				EsSaldoBalance:    true,
				EsEstadoDistintoA: false,
			},
			{
				NumeroOrden:       3,
				Fecha:             "12/02/2026",
				FechaISO:          "2026-02-12",
				Expediente:        "0000000007",
				CuentaSIAF:        "2010-001-043",
				Rubro:             "08",
				TipoRecurso:       "7",
				RubroTR:           "08 / 7",
				Clasificador:      "0.0.0.0.0.0",
				TipoGiro:          "N",
				Detalle:           "Doc.B: 065-80760459\nBenef: 0 - DIRECCION GENERAL DEL TESORO PUBLICO",
				TipoMovimiento:    "G",
				Ingreso:           0,
				Salida:            2500.00,
				Saldo:             12500.00,
				EstRegistro:       "V",
				EsSaldoBalance:    false,
				EsSinClasificador: true,
				EsEstadoDistintoA: true,
			},
		},
		TotalIngresos:             5000.00,
		TotalIngresosOperativos:   0.00,
		TotalIngresosSaldoBalance: 5000.00,
		TotalSalidas:              2500.00,
		SaldoFinal:                12500.00,
		SaldoOperativo:            7500.00,
		CountSaldoBalance:         1,
		CountEstadoDistintoA:      1,
		CountSinClasificador:      1,
	}

	var bufExcel bytes.Buffer
	if err := ExportarLibroAuxiliarExcel(data, &bufExcel); err != nil {
		t.Fatalf("ExportarLibroAuxiliarExcel falló: %v", err)
	}
	if bufExcel.Len() == 0 {
		t.Fatalf("Excel generado vacío")
	}

	f, err := excelize.OpenReader(&bufExcel)
	if err != nil {
		t.Fatalf("error abriendo Excel generado: %v", err)
	}
	defer f.Close()

	sheet := "Libro Auxiliar SIAF"
	det1, _ := f.GetCellValue(sheet, "H5")
	if !strings.Contains(det1, "SALDO FINAL ACUMULADO DEL MES ANTERIOR") {
		t.Errorf("fila 1 debía ser el Saldo Final Acumulado del mes anterior, obtuvo: %q", det1)
	}
	det2, _ := f.GetCellValue(sheet, "H6")
	if !strings.Contains(det2, "[SALDO BALANCE 1.9 - Fecha SIAF: 15/02/2026]") || !strings.Contains(det2, "\n") {
		t.Errorf("fila 2 debía contener fecha SIAF y salto de línea en detalle, obtuvo: %q", det2)
	}
	det3, _ := f.GetCellValue(sheet, "H7")
	if !strings.Contains(det3, "[EST. REG: V]") || !strings.Contains(det3, "[SIN CLASIF.]") {
		t.Errorf("fila 3 debía contener marcas [EST. REG: V] y [SIN CLASIF.], obtuvo: %q", det3)
	}

	pdfBytes, err := GenerarLibroAuxiliarPDF(data)
	if err != nil {
		t.Fatalf("GenerarLibroAuxiliarPDF falló: %v", err)
	}
	if len(pdfBytes) < 100 || !strings.HasPrefix(string(pdfBytes[:5]), "%PDF-") {
		t.Fatalf("PDF inválido generado")
	}
}
