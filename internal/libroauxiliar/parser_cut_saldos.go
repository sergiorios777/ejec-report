package libroauxiliar

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// formatearFechaHoraGeneracionCUT normaliza la fecha (R2: dd/mm/aaaa) o serial Excel a "dd/mm/aaaa",
// y la hora (R4: HH:MM:SS) o fracción de día Excel a "HH:MM:SS".
func normalizarFechaGeneracionCUT(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if m := reFechaDDMMYYYY.FindStringSubmatch(s); len(m) == 4 {
		return fmt.Sprintf("%s/%s/%s", m[1], m[2], m[3])
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 30000 && f < 80000 {
		base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		dt := base.AddDate(0, 0, int(math.Floor(f)))
		return dt.Format("02/01/2006")
	}
	return s
}

func normalizarHoraGeneracionCUT(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.Contains(s, ":") {
		return s
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && f >= 0 && f < 1 {
		totalSec := int(math.Round(f * 86400))
		hh := (totalSec / 3600) % 24
		mm := (totalSec % 3600) / 60
		ss := totalSec % 60
		return fmt.Sprintf("%02d:%02d:%02d", hh, mm, ss)
	}
	return s
}

// ProcesarArchivoSaldoCUT analiza un archivo .xls o .xlsx del "REPORTE DE SALDOS" de la CUT MEF.
// Valida que corresponda estrictamente al mes de Diciembre (mes 12) del año de proceso (D13/F13)
// y proyecta el saldo como apertura oficial del año fiscal siguiente (AnoEjeAnalisis = AnoProceso + 1).
func ProcesarArchivoSaldoCUT(r io.Reader, nombreArchivo string) (*ResultadoParseoSaldoCUT, error) {
	filas, err := LeerFilasExcelUniversal(r)
	if err != nil {
		return nil, err
	}
	if len(filas) < 13 {
		return nil, fmt.Errorf("el archivo %q no tiene suficientes filas para ser un Reporte de Saldos CUT (filas: %d)", nombreArchivo, len(filas))
	}

	// 1. Verificar título en G1 (r=0, c=6) o en la primera fila
	titulo := getCellSafe(filas, 0, 6)
	if titulo == "" {
		titulo = firstNonEmptyInRange(filas, 0, 0, 20)
	}
	tituloNorm := normalizarTextoComparacion(titulo)
	if !strings.Contains(tituloNorm, "REPORTE DE SALDOS") {
		// Buscar en las primeras 3 filas por si hubo un desplazamiento menor
		encontrado := false
		for rIdx := 0; rIdx < 3 && rIdx < len(filas); rIdx++ {
			if strings.Contains(normalizarTextoComparacion(strings.Join(filas[rIdx], " ")), "REPORTE DE SALDOS") {
				encontrado = true
				titulo = "REPORTE DE SALDOS"
				break
			}
		}
		if !encontrado {
			return nil, fmt.Errorf("el archivo %q no corresponde a un 'REPORTE DE SALDOS' de la CUT (celda G1=%q)", nombreArchivo, titulo)
		}
	}

	res := &ResultadoParseoSaldoCUT{
		NombreArchivo: nombreArchivo,
		TituloReporte: titulo,
	}

	// 2. Metadatos de generación:
	// R2 -> r=1, c=17: Fecha de generación (dd/mm/aaaa)
	// R4 -> r=3, c=17: Hora de generación (HH:MM:SS)
	fechaGenRaw := getCellSafe(filas, 1, 17)
	if fechaGenRaw == "" {
		fechaGenRaw = firstNonEmptyInRange(filas, 1, 15, 22)
	}
	res.FechaGeneracion = normalizarFechaGeneracionCUT(fechaGenRaw)

	horaGenRaw := getCellSafe(filas, 3, 17)
	if horaGenRaw == "" {
		horaGenRaw = firstNonEmptyInRange(filas, 3, 15, 22)
	}
	res.HoraGeneracion = normalizarHoraGeneracionCUT(horaGenRaw)

	// 3. Sección de identificación:
	// E5 -> r=4, c=4: Nombre de la entidad
	// E7 -> r=6, c=4: Nombre del rubro analizado
	// E9 -> r=8, c=4: Nombre descriptivo del tipo de recurso
	res.Entidad = getCellSafe(filas, 4, 4)
	if res.Entidad == "" {
		res.Entidad = firstNonEmptyInRange(filas, 4, 3, 16)
	}
	res.NombreRubro = getCellSafe(filas, 6, 4)
	if res.NombreRubro == "" {
		res.NombreRubro = firstNonEmptyInRange(filas, 6, 3, 16)
	}
	res.NombreTipoRecurso = getCellSafe(filas, 8, 4)
	if res.NombreTipoRecurso == "" {
		res.NombreTipoRecurso = firstNonEmptyInRange(filas, 8, 3, 16)
	}

	// Fallback buscando etiquetas en las primeras 11 filas
	for rIdx := 0; rIdx < 11 && rIdx < len(filas); rIdx++ {
		for cIdx := 0; cIdx < len(filas[rIdx]); cIdx++ {
			txt := strings.ToLower(strings.TrimSpace(filas[rIdx][cIdx]))
			switch {
			case strings.HasPrefix(txt, "entidad") && res.Entidad == "":
				res.Entidad = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+14)
			case strings.HasPrefix(txt, "rubro") && res.NombreRubro == "":
				val := firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+14)
				if val == "" && rIdx+1 < len(filas) {
					val = firstNonEmptyInRange(filas, rIdx+1, cIdx+1, cIdx+14)
				}
				res.NombreRubro = val
			case strings.HasPrefix(txt, "tipo recurso") && res.NombreTipoRecurso == "":
				val := firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+14)
				if val == "" && rIdx+1 < len(filas) {
					val = firstNonEmptyInRange(filas, rIdx+1, cIdx+1, cIdx+14)
				}
				res.NombreTipoRecurso = val
			}
		}
	}

	// 4. Monto del Saldo Oficial: Q10 -> r=9, c=16
	saldoRaw := getCellSafe(filas, 9, 16)
	if saldoRaw == "" {
		saldoRaw = firstNonEmptyInRange(filas, 9, 14, 21)
	}
	if saldoRaw == "" {
		return nil, fmt.Errorf("el archivo %q no contiene un monto de Saldo Oficial en la celda Q10", nombreArchivo)
	}
	// Verificar que Q10 sea numérico válido (incluso 0.00)
	saldoLimpioStr := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(saldoRaw, "S/.", ""), "S/", ""), ",", ""))
	saldoLimpioStr = strings.Trim(saldoLimpioStr, "()")
	if _, errNum := strconv.ParseFloat(strings.TrimSuffix(saldoLimpioStr, "-"), 64); errNum != nil {
		return nil, fmt.Errorf("el valor de Saldo Oficial en Q10 (%q) de %q no es un monto numérico válido", saldoRaw, nombreArchivo)
	}
	res.SaldoOficial = LimpiarMontoCUT(saldoRaw)

	// 5. Año y Mes del proceso:
	// D13 -> r=12, c=3: Año del proceso
	// F13 -> r=12, c=5: Mes del proceso
	anoProcRaw := LimpiarCodigoSIAF(getCellSafe(filas, 12, 3))
	if anoProcRaw == "" {
		anoProcRaw = LimpiarCodigoSIAF(firstNonEmptyInRange(filas, 12, 2, 4))
	}
	mesProcRaw := getCellSafe(filas, 12, 5)
	if mesProcRaw == "" {
		mesProcRaw = firstNonEmptyInRange(filas, 12, 5, 8)
	}

	anoProcInt, errAno := strconv.Atoi(anoProcRaw)
	if errAno != nil || anoProcInt < 2000 || anoProcInt > 2100 {
		return nil, fmt.Errorf("no se pudo leer un Año de proceso válido en la celda D13 (%q) del archivo %q", anoProcRaw, nombreArchivo)
	}
	mesProc := NormalizarMesCUT(mesProcRaw)
	if mesProc < 1 || mesProc > 12 {
		return nil, fmt.Errorf("no se pudo leer un Mes de proceso válido en la celda F13 (%q) del archivo %q", mesProcRaw, nombreArchivo)
	}

	// Regla de negocio: el saldo oficial de apertura debe corresponder estrictamente a Diciembre (mes 12) del año anterior
	if mesProc != 12 {
		return nil, fmt.Errorf(
			"el archivo %q corresponde al mes de %s (%d) de %d; solo se admiten Reportes de Saldos CUT del mes de Diciembre (cierre del año anterior)",
			nombreArchivo, NombreMesEspanol(mesProc), mesProc, anoProcInt,
		)
	}

	res.AnoProceso = fmt.Sprintf("%04d", anoProcInt)
	res.MesProceso = mesProc
	res.AnoEjeAnalisis = fmt.Sprintf("%04d", anoProcInt+1)

	return res, nil
}
