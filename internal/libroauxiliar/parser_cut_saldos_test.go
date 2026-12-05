package libroauxiliar

import (
	"bytes"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestProcesarArchivoSaldoCUTReal(t *testing.T) {
	f, err := os.Open("../../apuntes/saldoDisponible_07_A.xls")
	if err != nil {
		t.Skipf("saldoDisponible_07_A.xls no encontrado, omitiendo: %v", err)
	}
	defer f.Close()

	// Inspeccionar también la matriz cruda en log para verificar posiciones reales
	rawData, err := os.ReadFile("../../apuntes/saldoDisponible_07_A.xls")
	if err != nil {
		t.Fatalf("ReadFile falló: %v", err)
	}
	filas, err := LeerFilasExcelUniversal(bytes.NewReader(rawData))
	if err != nil {
		t.Fatalf("LeerFilasExcelUniversal falló: %v", err)
	}
	for rIdx, row := range filas {
		if rIdx > 20 {
			break
		}
		for cIdx, val := range row {
			if strings.TrimSpace(val) != "" {
				colName, _ := excelize.ColumnNumberToName(cIdx + 1)
				t.Logf("  [%s%d] (r=%d,c=%d) = %q", colName, rIdx+1, rIdx, cIdx, val)
			}
		}
	}

	res, err := ProcesarArchivoSaldoCUT(bytes.NewReader(rawData), "saldoDisponible_07_A.xls")
	if err != nil {
		t.Fatalf("ProcesarArchivoSaldoCUT falló: %v", err)
	}

	t.Logf("Parseado real: Titulo=%q | FechaGen=%q HoraGen=%q | Entidad=%q | Rubro=%q | TR=%q | Saldo=%.2f | Proceso=%s-%02d -> Analisis=%s",
		res.TituloReporte, res.FechaGeneracion, res.HoraGeneracion, res.Entidad,
		res.NombreRubro, res.NombreTipoRecurso, res.SaldoOficial,
		res.AnoProceso, res.MesProceso, res.AnoEjeAnalisis)

	if res.MesProceso != 12 {
		t.Errorf("esperaba MesProceso=12, obtuvo %d", res.MesProceso)
	}
	if res.AnoProceso != "2025" || res.AnoEjeAnalisis != "2026" {
		t.Errorf("esperaba AnoProceso=2025 -> AnoEjeAnalisis=2026, obtuvo %s -> %s", res.AnoProceso, res.AnoEjeAnalisis)
	}
	if math.Abs(res.SaldoOficial-3804373.02) > 0.01 {
		t.Errorf("esperaba SaldoOficial=3804373.02, obtuvo %.2f", res.SaldoOficial)
	}

	// Validar resolución de Rubro y TR con el catálogo estándar
	catalogo := []EntradaCatalogoCUT{
		{Rubro: "07", NombreRubro: "FONDO DE COMPENSACION MUNICIPAL", RecursoMEF: "458", NombreRecursoMEF: "FONCOMUN", TipoRecurso: "A"},
		{Rubro: "07", NombreRubro: "FONDO DE COMPENSACION MUNICIPAL", RecursoMEF: "011", NombreRecursoMEF: "FONCOMUN RPIF LEY 32387", TipoRecurso: "C"},
	}
	rb, tr := ResolverRubroYTipoRecursoCUT(res.NombreRubro, res.NombreTipoRecurso, catalogo)
	if rb != "07" || tr != "A" {
		t.Errorf("esperaba RB=07 TR=A, obtuvo RB=%q TR=%q (NombreRubro=%q, NombreTR=%q)", rb, tr, res.NombreRubro, res.NombreTipoRecurso)
	}
}

func TestProcesarArchivoSaldoCUTValidaciones(t *testing.T) {
	crearXLSX := func(titulo, fecha, hora, entidad, rubro, tr, saldo, ano, mes string) *bytes.Buffer {
		f := excelize.NewFile()
		sh := f.GetSheetName(0)
		_ = f.SetCellValue(sh, "G1", titulo)
		_ = f.SetCellValue(sh, "R2", fecha)
		_ = f.SetCellValue(sh, "R4", hora)
		_ = f.SetCellValue(sh, "E5", entidad)
		_ = f.SetCellValue(sh, "E7", rubro)
		_ = f.SetCellValue(sh, "E9", tr)
		_ = f.SetCellValue(sh, "Q10", saldo)
		_ = f.SetCellValue(sh, "D13", ano)
		_ = f.SetCellValue(sh, "F13", mes)
		var buf bytes.Buffer
		_ = f.Write(&buf)
		_ = f.Close()
		return &buf
	}

	// 1. Válido con saldo 0.00 en Diciembre 2025 -> Año análisis 2026
	bufCero := crearXLSX("REPORTE DE SALDOS", "05/01/2026", "09:15:00", "MDP", "IMPUESTOS MUNICIPALES", "SUB CUENTA - IMPUESTOS MUNICIPALES", "0.00", "2025", "Diciembre")
	resCero, err := ProcesarArchivoSaldoCUT(bufCero, "saldo_cero.xlsx")
	if err != nil {
		t.Fatalf("esperaba parseo válido con saldo 0.00, falló: %v", err)
	}
	if resCero.SaldoOficial != 0.00 || resCero.AnoEjeAnalisis != "2026" || resCero.MesProceso != 12 {
		t.Errorf("resultado inesperado para saldo cero: %+v", resCero)
	}

	// 2. Rechazado si no es Diciembre (ej. Noviembre)
	bufNov := crearXLSX("REPORTE DE SALDOS", "05/12/2025", "09:15:00", "MDP", "IMPUESTOS MUNICIPALES", "SUB CUENTA - IMPUESTOS MUNICIPALES", "1500.00", "2025", "Noviembre")
	if _, err := ProcesarArchivoSaldoCUT(bufNov, "saldo_nov.xlsx"); err == nil {
		t.Errorf("esperaba error al cargar reporte de Noviembre, pero fue aceptado")
	}

	// 3. Rechazado si el título no es REPORTE DE SALDOS
	bufOtro := crearXLSX("REPORTE DE TECHOS FINANCIEROS", "05/01/2026", "09:15:00", "MDP", "FONDO DE COMPENSACION MUNICIPAL", "SUB CUENTA - FONCOMUN", "1500.00", "2025", "Diciembre")
	if _, err := ProcesarArchivoSaldoCUT(bufOtro, "otro.xlsx"); err == nil {
		t.Errorf("esperaba error para título distinto de REPORTE DE SALDOS, pero fue aceptado")
	}
}
