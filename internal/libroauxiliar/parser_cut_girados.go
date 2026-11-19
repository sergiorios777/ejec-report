package libroauxiliar

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// NormalizarExpedienteSIAF10 formatea un número de expediente SIAF a 10 dígitos con ceros a la izquierda (ej. "375" -> "0000000375")
func NormalizarExpedienteSIAF10(val string) (string, int) {
	limpio := LimpiarCodigoSIAF(val)
	if limpio == "" {
		return "", 0
	}
	num, err := strconv.Atoi(limpio)
	if err != nil || num <= 0 {
		return limpio, 0
	}
	return fmt.Sprintf("%010d", num), num
}

// ProcesarArchivoTotalGiradosCUT analiza un archivo .xls o .xlsx del Reporte Total Girados de la CUT MEF,
// recorriendo todos los paquetes de filas paginadas (21..61, 66..112, 117..163, etc.) e ignorando los separadores intercalados.
func ProcesarArchivoTotalGiradosCUT(r io.Reader, nombreArchivo string) (*ResultadoParseoGiradoCUT, error) {
	filas, err := LeerFilasExcelUniversal(r)
	if err != nil {
		return nil, err
	}
	if len(filas) < 21 {
		return nil, fmt.Errorf("el archivo %q no tiene suficientes filas para ser un Reporte Total Girados CUT (filas: %d)", nombreArchivo, len(filas))
	}

	res := &ResultadoParseoGiradoCUT{
		NombreArchivo: nombreArchivo,
	}

	// 1. Sección de identificación (Filas 15, 16, 17 -> índices 14, 15, 16):
	// Fila 15: C15="Entidad Siaf:", M15="301429" (índice 12), P15="MUNICIPALIDAD..." (índice 15)
	// Fila 16: C16="Rubro:", M16="07" (índice 12), P16="FONDO DE COMPENSACION MUNICIPAL" (índice 15)
	// Fila 17: C17="Tipo Recurso:.", M17="A" (índice 12), P17="SUB CUENTA - FONCOMUN" (índice 15)
	res.CodigoEntidad = LimpiarCodigoSIAF(getCellSafe(filas, 14, 12))
	res.Entidad = getCellSafe(filas, 14, 15)
	if res.Entidad == "" {
		res.Entidad = firstNonEmptyInRange(filas, 14, 13, 25)
	}

	res.Rubro = LimpiarCodigoSIAF(getCellSafe(filas, 15, 12))
	if len(res.Rubro) == 1 {
		res.Rubro = "0" + res.Rubro
	}
	res.NombreRubro = getCellSafe(filas, 15, 15)
	if res.NombreRubro == "" {
		res.NombreRubro = firstNonEmptyInRange(filas, 15, 13, 25)
	}

	res.TipoRecurso = strings.ToUpper(LimpiarCodigoSIAF(getCellSafe(filas, 16, 12)))
	res.NombreTipoRecurso = getCellSafe(filas, 16, 15)
	if res.NombreTipoRecurso == "" {
		res.NombreTipoRecurso = firstNonEmptyInRange(filas, 16, 13, 25)
	}

	// Fallback por búsqueda de etiquetas en las primeras 19 filas por si el archivo fue convertido a .xlsx con desplazamiento
	for rIdx := 0; rIdx < 19 && rIdx < len(filas); rIdx++ {
		for cIdx := 0; cIdx < len(filas[rIdx]); cIdx++ {
			txt := strings.ToLower(strings.TrimSpace(filas[rIdx][cIdx]))
			switch {
			case strings.HasPrefix(txt, "entidad siaf") && res.Entidad == "":
				cod, nom := extraerParCodigoNombre(filas, rIdx, cIdx+1)
				if res.CodigoEntidad == "" {
					res.CodigoEntidad = cod
				}
				if res.Entidad == "" {
					res.Entidad = nom
				}
			case strings.HasPrefix(txt, "rubro:") && (res.Rubro == "" || res.NombreRubro == ""):
				cod, nom := extraerParCodigoNombre(filas, rIdx, cIdx+1)
				if res.Rubro == "" && len(cod) <= 3 {
					res.Rubro = cod
					if len(res.Rubro) == 1 {
						res.Rubro = "0" + res.Rubro
					}
				}
				if res.NombreRubro == "" {
					res.NombreRubro = nom
				}
			case strings.HasPrefix(txt, "tipo recurso") && (res.TipoRecurso == "" || res.NombreTipoRecurso == ""):
				cod, nom := extraerParCodigoNombre(filas, rIdx, cIdx+1)
				if res.TipoRecurso == "" && len(cod) <= 3 {
					res.TipoRecurso = strings.ToUpper(cod)
				}
				if res.NombreTipoRecurso == "" {
					res.NombreTipoRecurso = nom
				}
			}
		}
	}

	// 2. Detectar inicio del primer paquete tabulado (por defecto fila 21 -> índice 20, tras encabezado en fila 19 -> índice 18)
	startRow := 20
	for rIdx := 15; rIdx < 24 && rIdx < len(filas); rIdx++ {
		rowUpper := strings.ToUpper(strings.Join(filas[rIdx], " "))
		if strings.Contains(rowUpper, "EXPEDIENTE") && strings.Contains(rowUpper, "GIRADO") && strings.Contains(rowUpper, "ESTADO") {
			startRow = rIdx + 1
			break
		}
	}

	mesesMap := make(map[int]bool)
	var sumaTotal float64
	enPaquete := false

	// 3. Recorrer paquetes de datos tabulados (21..61, 66..112, 117..163, etc.)
	for rIdx := startRow; rIdx < len(filas); rIdx++ {
		fila := filas[rIdx]
		if len(fila) == 0 {
			enPaquete = false
			continue
		}

		// 3a. Verificar si es la fila final de "TOTAL" (Columna X -> índice 23 tiene "TOTAL" y Columna AC -> índice 28 tiene el monto total)
		esFilaTotal := strings.EqualFold(getCellSafe(filas, rIdx, 23), "TOTAL")
		if !esFilaTotal {
			for c := 0; c <= 27 && c < len(fila); c++ {
				if strings.EqualFold(strings.TrimSpace(fila[c]), "TOTAL") {
					esFilaTotal = true
					break
				}
			}
		}
		if esFilaTotal {
			res.TieneTotalArchivo = true
			rawTotal := getCellSafe(filas, rIdx, 28) // Celda AC (índice 28)
			if rawTotal == "" {
				rawTotal = firstNonEmptyInRange(filas, rIdx, 25, 36)
			}
			res.TotalControlArchivo = LimpiarMontoCUT(rawTotal)
			break
		}

		// 3b. Ignorar filas separadoras entre paquetes:
		// - Fila con "Tipo Recurso:." en columna C (índice 2, ej. C62, C113)
		// - Fila de repetición de encabezados ("AÑO" en G, "EXPEDIENTE" en V, etc., ej. fila 64, 115)
		colC := strings.ToLower(getCellSafe(filas, rIdx, 2))
		colG := strings.ToUpper(getCellSafe(filas, rIdx, 6))
		colV := strings.ToUpper(getCellSafe(filas, rIdx, 21))
		if strings.HasPrefix(colC, "tipo recurso") || strings.HasPrefix(colC, "tipo de recurso") ||
			colG == "AÑO" || colG == "ANO" || colV == "EXPEDIENTE" {
			enPaquete = false
			continue
		}

		// 3c. Extraer las 7 columnas de datos del paquete:
		// - "AÑO": G21..n (índice 6)
		// - "MES": K21..n (índice 10)
		// - "DIA": R21..n (índice 17)
		// - "EXPEDIENTE": V21..n (índice 21)
		// - "GIRADO": AA21..n (índice 26, encabezado en Z19)
		// - "MONTO": AE21..n (índice 30, encabezado en AG19)
		// - "ESTADO": AL21..n (índice 37, encabezado en AL19)
		anoStr := LimpiarCodigoSIAF(getCellSafe(filas, rIdx, 6))
		if anoStr == "" {
			anoStr = LimpiarCodigoSIAF(firstNonEmptyInRange(filas, rIdx, 5, 8))
		}
		mesRaw := getCellSafe(filas, rIdx, 10)
		if mesRaw == "" {
			mesRaw = firstNonEmptyInRange(filas, rIdx, 9, 14)
		}
		diaRaw := LimpiarCodigoSIAF(getCellSafe(filas, rIdx, 17))
		if diaRaw == "" {
			diaRaw = LimpiarCodigoSIAF(firstNonEmptyInRange(filas, rIdx, 16, 19))
		}
		expRaw := LimpiarCodigoSIAF(getCellSafe(filas, rIdx, 21))
		if expRaw == "" {
			expRaw = LimpiarCodigoSIAF(firstNonEmptyInRange(filas, rIdx, 20, 23))
		}
		giradoRaw := LimpiarCodigoSIAF(getCellSafe(filas, rIdx, 26)) // Celda AA
		if giradoRaw == "" {
			giradoRaw = LimpiarCodigoSIAF(firstNonEmptyInRange(filas, rIdx, 25, 27))
		}
		montoRaw := getCellSafe(filas, rIdx, 30) // Celda AE
		if montoRaw == "" {
			montoRaw = firstNonEmptyInRange(filas, rIdx, 29, 34)
		}
		estadoRaw := strings.ToUpper(strings.TrimSpace(getCellSafe(filas, rIdx, 37))) // Celda AL
		if estadoRaw == "" {
			estadoRaw = strings.ToUpper(strings.TrimSpace(firstNonEmptyInRange(filas, rIdx, 35, 41)))
		}

		if anoStr == "" && mesRaw == "" && diaRaw == "" && expRaw == "" && montoRaw == "" {
			enPaquete = false
			continue
		}

		mesNum := NormalizarMesCUT(mesRaw)
		diaNum, _ := strconv.Atoi(diaRaw)
		expNorm, expNum := NormalizarExpedienteSIAF10(expRaw)
		monto := LimpiarMontoCUT(montoRaw)

		if anoStr == "" || mesNum < 1 || mesNum > 12 || diaNum < 1 || diaNum > 31 || expNum <= 0 {
			continue
		}

		if !enPaquete {
			enPaquete = true
			res.TotalPaquetes++
		}

		if res.AnoEje == "" {
			res.AnoEje = anoStr
		}
		mesesMap[mesNum] = true
		sumaTotal = math.Round((sumaTotal+monto)*100) / 100
		if monto < 0 {
			res.CountAnulaciones++
		}

		fechaISO := fmt.Sprintf("%s-%02d-%02d", anoStr, mesNum, diaNum)

		res.Items = append(res.Items, &RegistroGiradoCUT{
			AnoEje:            anoStr,
			Mes:               mesNum,
			NombreMes:         NombreMesEspanol(mesNum),
			Dia:               diaNum,
			Fecha:             fechaISO,
			Rubro:             res.Rubro,
			NombreRubro:       res.NombreRubro,
			TipoRecurso:       res.TipoRecurso,
			NombreTipoRecurso: res.NombreTipoRecurso,
			Expediente:        expNorm,
			ExpedienteNum:     expNum,
			CodigoGirado:      giradoRaw,
			Monto:             monto,
			Estado:            estadoRaw,
			Entidad:           res.Entidad,
			NombreArchivo:     nombreArchivo,
		})
	}

	if len(res.Items) == 0 {
		return nil, fmt.Errorf("no se encontraron registros válidos en el Reporte Total Girados CUT %q", nombreArchivo)
	}

	for m := range mesesMap {
		res.MesesDetectados = append(res.MesesDetectados, m)
	}
	sort.Ints(res.MesesDetectados)

	res.TotalCalculado = sumaTotal
	if res.TieneTotalArchivo {
		res.CuadraTotalArchivo = math.Abs(res.TotalControlArchivo-res.TotalCalculado) < 0.01
	} else {
		res.TotalControlArchivo = sumaTotal
		res.CuadraTotalArchivo = true
	}

	return res, nil
}

func extraerParCodigoNombre(filas [][]string, rowIdx, startCol int) (string, string) {
	if rowIdx < 0 || rowIdx >= len(filas) {
		return "", ""
	}
	var vals []string
	for c := startCol; c < len(filas[rowIdx]); c++ {
		v := strings.TrimSpace(filas[rowIdx][c])
		if v != "" {
			vals = append(vals, v)
		}
	}
	if len(vals) >= 2 {
		return LimpiarCodigoSIAF(vals[0]), vals[1]
	}
	if len(vals) == 1 {
		return "", vals[0]
	}
	return "", ""
}
