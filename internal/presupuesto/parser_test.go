package presupuesto

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProcesarReporteGastoExcel_ArchivoModelo(t *testing.T) {
	ruta := filepath.Join("..", "..", "apuntes", "ReporteGasto_2026.xlsx")
	f, err := os.Open(ruta)
	if err != nil {
		t.Skipf("No se encontró el archivo modelo en %s: %v", ruta, err)
	}
	defer f.Close()

	registros, resumen, err := ProcesarReporteGastoExcel(f, "ReporteGasto_2026.xlsx")
	if err != nil {
		t.Fatalf("Error inesperado procesando ReporteGasto_2026.xlsx: %v", err)
	}

	if len(registros) != 1031 {
		t.Errorf("Se esperaban 1031 registros, se obtuvieron %d", len(registros))
	}
	if resumen.AnoEje != "2026" {
		t.Errorf("Se esperaba AnoEje '2026', se obtuvo %q", resumen.AnoEje)
	}
	if resumen.TotalMetas != 87 {
		t.Errorf("Se esperaban 87 metas únicas (sec_func), se obtuvieron %d", resumen.TotalMetas)
	}

	// Verificar primer registro (fila 2 del Excel)
	r0 := registros[0]
	if r0.CodPrograma != "0002" || r0.DescPrograma != "SALUD MATERNO NEONATAL" {
		t.Errorf("Programa incorrecto: %q - %q", r0.CodPrograma, r0.DescPrograma)
	}
	if r0.SecFunc != "0001" {
		t.Errorf("SecFunc esperada '0001', obtenida %q", r0.SecFunc)
	}
	if r0.Rubro != "18" {
		t.Errorf("Rubro esperado '18', obtenido %q", r0.Rubro)
	}
	if r0.Generica != "2.3" {
		t.Errorf("Genérica esperada '2.3', obtenida %q", r0.Generica)
	}
	if r0.Clasificador != "2.3.2.7.11.6" {
		t.Errorf("Clasificador esperado '2.3.2.7.11.6', obtenido %q", r0.Clasificador)
	}
	if r0.PIM != 44760 || r0.Certificado != 44200 || r0.SaldoPIM_CE != 560 {
		t.Errorf("Montos de fila 1 incorrectos: PIM=%.2f, CE=%.2f, SaldoPIM_CE=%.2f", r0.PIM, r0.Certificado, r0.SaldoPIM_CE)
	}
	if r0.Compromiso != 44200 || r0.Devengado != 44200 || r0.Girado != 44200 {
		t.Errorf("Consolidación mensual incorrecta en fila 1: C=%.2f, D=%.2f, G=%.2f", r0.Compromiso, r0.Devengado, r0.Girado)
	}

	// Verificar totales generales del archivo
	if resumen.TotalPIA != 53120752.00 {
		t.Errorf("TotalPIA esperado 53120752.00, obtenido %.2f", resumen.TotalPIA)
	}
	if resumen.TotalPIM != 81455866.00 {
		t.Errorf("TotalPIM esperado 81455866.00, obtenido %.2f", resumen.TotalPIM)
	}
	if resumen.TotalSaldoPIM_CE != 3659843.95 {
		t.Errorf("TotalSaldoPIM_CE esperado 3659843.95, obtenido %.2f", resumen.TotalSaldoPIM_CE)
	}
}
