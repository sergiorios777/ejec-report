package ingresos

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/multiprocessio/go-openoffice"
	"github.com/xuri/excelize/v2"
)

// LimpiarMonto convierte texto con formato de moneda a float64
func LimpiarMonto(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return 0.0
	}

	esNegativo := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		esNegativo = true
		s = s[1 : len(s)-1]
	} else if strings.HasSuffix(s, "-") {
		esNegativo = true
		s = strings.TrimSuffix(s, "-")
	} else if strings.HasPrefix(s, "-") {
		esNegativo = true
		s = strings.TrimPrefix(s, "-")
	}

	// Remover símbolos monetarios, porcentajes y separadores de miles
	s = strings.ReplaceAll(s, "S/.", "")
	s = strings.ReplaceAll(s, "S/", "")
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, "%", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimSpace(s)

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	if esNegativo {
		val = -val
	}
	return math.Round(val*100) / 100
}

// NormalizarTipoIngreso convierte entradas a 'A', 'I' o 'S'
func NormalizarTipoIngreso(val string) string {
	val = strings.ToUpper(strings.TrimSpace(val))
	if len(val) == 0 {
		return "A"
	}
	switch {
	case strings.HasPrefix(val, "A"):
		return "A"
	case strings.HasPrefix(val, "I"):
		return "I"
	case strings.HasPrefix(val, "S"):
		return "S"
	default:
		return "A"
	}
}

// NormalizarOrigen convierte entradas a 'CUT', 'BN' o 'BP'
func NormalizarOrigen(val string) string {
	val = strings.ToUpper(strings.TrimSpace(val))
	switch {
	case strings.Contains(val, "CUT") || strings.Contains(val, "TESORO"):
		return "CUT"
	case strings.Contains(val, "BN") || strings.Contains(val, "NACION") || strings.Contains(val, "NACIÓN"):
		return "BN"
	case strings.Contains(val, "BP") || strings.Contains(val, "PRIVADO") || strings.Contains(val, "CREDITO") || strings.Contains(val, "BCP") || strings.Contains(val, "BBVA") || strings.Contains(val, "INTERBANK"):
		return "BP"
	default:
		if len(val) > 0 {
			return val
		}
		return "CUT"
	}
}

// NormalizarMes convierte cadenas o números a rango 1..12
func NormalizarMes(val string) int {
	val = strings.TrimSpace(strings.ToLower(val))
	if m, err := strconv.Atoi(val); err == nil {
		if m >= 1 && m <= 12 {
			return m
		}
	}
	meses := map[string]int{
		"enero": 1, "ene": 1, "jan": 1,
		"febrero": 2, "feb": 2,
		"marzo": 3, "mar": 3,
		"abril": 4, "abr": 4, "apr": 4,
		"mayo": 5, "may": 5,
		"junio": 6, "jun": 6,
		"julio": 7, "jul": 7,
		"agosto": 8, "ago": 8, "aug": 8,
		"setiembre": 9, "septiembre": 9, "set": 9, "sep": 9,
		"octubre": 10, "oct": 10,
		"noviembre": 11, "nov": 11,
		"diciembre": 12, "dic": 12, "dec": 12,
	}
	if m, ok := meses[val]; ok {
		return m
	}
	return 1
}

// NormalizarRubro formatea el código a 2 dígitos con ceros iniciales
func NormalizarRubro(val string) string {
	val = strings.TrimSpace(val)
	if len(val) == 1 {
		return "0" + val
	}
	return val
}

// NormalizarFuente normaliza la fuente de ingresos a "propia" o "formato_b"
func NormalizarFuente(val string) string {
	v := strings.ToLower(strings.TrimSpace(val))
	if v == "formato_b" || v == "formatob" || strings.Contains(v, "formato b") || v == "siaf_fb" {
		return "formato_b"
	}
	return "propia"
}

// ProcesarArchivoIngresos lee un archivo .xlsx o .ods y retorna los IngresoItem calculados
func ProcesarArchivoIngresos(
	r io.Reader,
	nombreArchivo string,
	catalogoMapa map[string]string,
	reglasMapa map[string]*ReglaDistribucion,
) ([]*IngresoItem, error) {
	ext := strings.ToLower(strings.TrimSpace(nombreArchivo))
	var filas [][]string
	var err error

	// Leer todo el buffer para determinar formato o pasarlo a los lectores
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("error leyendo contenido del archivo: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("el archivo proporcionado está vacío")
	}

	readerAt := bytes.NewReader(data)

	if strings.HasSuffix(ext, ".ods") {
		filas, err = leerFilasODS(readerAt, int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("error al procesar archivo ODS: %w", err)
		}
	} else {
		// Por defecto intentar como XLSX
		filas, err = leerFilasXLSX(readerAt)
		if err != nil {
			// Si falla y tenía extensión ods o viceversa, reintentar con el otro
			if filasODS, errODS := leerFilasODS(readerAt, int64(len(data))); errODS == nil && len(filasODS) > 0 {
				filas = filasODS
			} else {
				return nil, fmt.Errorf("error al procesar archivo Excel XLSX: %w", err)
			}
		}
	}

	return ProcesarFilas(filas, catalogoMapa, reglasMapa)
}

func leerFilasXLSX(r io.Reader) ([][]string, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("el archivo Excel no contiene hojas de cálculo")
	}

	return f.GetRows(sheets[0])
}

func leerFilasODS(r io.ReaderAt, size int64) ([][]string, error) {
	ods, err := openoffice.NewODSReader(r, size)
	if err != nil {
		return nil, err
	}

	doc, err := ods.ParseContent()
	if err != nil {
		return nil, err
	}

	if len(doc.Sheets) == 0 {
		return nil, fmt.Errorf("el archivo ODS no contiene hojas de cálculo")
	}

	return doc.Sheets[0].Strings(), nil
}

// ProcesarFilas procesa la matriz bidimensional de celdas
func ProcesarFilas(
	filas [][]string,
	catalogoMapa map[string]string,
	reglasMapa map[string]*ReglaDistribucion,
) ([]*IngresoItem, error) {
	if len(filas) < 2 {
		return nil, fmt.Errorf("el archivo debe contener al menos la fila de encabezados y un registro de datos")
	}

	// Si el archivo cargado corresponde a un Formato B del SIAF, delegar automáticamente
	if EsFormatoBSIAF(filas) {
		return ProcesarFilasFormatoB(filas, reglasMapa)
	}

	// Localizar índice de columnas por encabezado en fila 0
	cabecera := filas[0]
	colIdx := map[string]int{
		"tipo":          -1,
		"ano":           -1,
		"rubro":         -1,
		"recurso":       -1,
		"tr":            -1,
		"origen":        -1,
		"mes":           -1,
		"autorizado":    -1,
		"acreditado":    -1,
		"cuenta":        -1,
		"embargado":     -1,
		"proyectado":    -1,
		"pct_cte":       -1,
		"pct_cap":       -1,
		"pct_deuda":     -1,
		"ajuste_manual": -1,
		"fuente":        -1,
		"ano_cta":       -1,
		"bnc":           -1,
		"cta":           -1,
	}

	for i, c := range cabecera {
		colName := strings.ToLower(strings.TrimSpace(c))
		colName = strings.ReplaceAll(colName, "_", " ")
		colName = strings.ReplaceAll(colName, "-", " ")

		switch {
		case strings.Contains(colName, "tipo") && !strings.Contains(colName, "recurso"):
			if colIdx["tipo"] == -1 {
				colIdx["tipo"] = i
			}
		case (strings.Contains(colName, "año") || strings.Contains(colName, "ano")) && !strings.Contains(colName, "cta"):
			if colIdx["ano"] == -1 {
				colIdx["ano"] = i
			}
		case strings.Contains(colName, "rubro") || colName == "rb":
			if colIdx["rubro"] == -1 {
				colIdx["rubro"] = i
			}
		case colName == "tr" || strings.Contains(colName, "tipo recurso") || strings.Contains(colName, "tipo de recurso"):
			if colIdx["tr"] == -1 {
				colIdx["tr"] = i
			}
		case strings.Contains(colName, "recurso") || colName == "rec":
			if colIdx["recurso"] == -1 {
				colIdx["recurso"] = i
			}
		case strings.Contains(colName, "origen"):
			if colIdx["origen"] == -1 {
				colIdx["origen"] = i
			}
		case strings.Contains(colName, "mes"):
			if colIdx["mes"] == -1 {
				colIdx["mes"] = i
			}
		case strings.Contains(colName, "autorizado"):
			if colIdx["autorizado"] == -1 {
				colIdx["autorizado"] = i
			}
		case strings.Contains(colName, "acreditado") || (strings.Contains(colName, "monto") && !strings.Contains(colName, "corriente") && !strings.Contains(colName, "capital") && !strings.Contains(colName, "deuda")):
			if colIdx["acreditado"] == -1 {
				colIdx["acreditado"] = i
			}
		case strings.Contains(colName, "cuenta") || strings.Contains(colName, "nombre cuenta") || strings.Contains(colName, "banco"):
			if colIdx["cuenta"] == -1 {
				colIdx["cuenta"] = i
			}
		case strings.Contains(colName, "embarg"):
			if colIdx["embargado"] == -1 {
				colIdx["embargado"] = i
			}
		case strings.Contains(colName, "proyectad"):
			if colIdx["proyectado"] == -1 {
				colIdx["proyectado"] = i
			}
		case (strings.Contains(colName, "cte") || strings.Contains(colName, "corriente")) && (strings.Contains(colName, "%") || strings.Contains(colName, "porcentaje") || strings.Contains(colName, "pct")):
			if colIdx["pct_cte"] == -1 {
				colIdx["pct_cte"] = i
			}
		case (strings.Contains(colName, "cap") || strings.Contains(colName, "capital")) && (strings.Contains(colName, "%") || strings.Contains(colName, "porcentaje") || strings.Contains(colName, "pct")):
			if colIdx["pct_cap"] == -1 {
				colIdx["pct_cap"] = i
			}
		case strings.Contains(colName, "deuda") && (strings.Contains(colName, "%") || strings.Contains(colName, "porcentaje") || strings.Contains(colName, "pct")):
			if colIdx["pct_deuda"] == -1 {
				colIdx["pct_deuda"] = i
			}
		case strings.Contains(colName, "ajuste") || (strings.Contains(colName, "manual") && !strings.Contains(colName, "monto")):
			if colIdx["ajuste_manual"] == -1 {
				colIdx["ajuste_manual"] = i
			}
		case colName == "fuente":
			if colIdx["fuente"] == -1 {
				colIdx["fuente"] = i
			}
		case strings.Contains(colName, "año cta") || strings.Contains(colName, "ano cta"):
			if colIdx["ano_cta"] == -1 {
				colIdx["ano_cta"] = i
			}
		case colName == "bnc" || colName == "bnc siaf":
			if colIdx["bnc"] == -1 {
				colIdx["bnc"] = i
			}
		case colName == "cta" || colName == "cta siaf":
			if colIdx["cta"] == -1 {
				colIdx["cta"] = i
			}
		}
	}

	// Si las cabeceras no tuvieron nombres explícitos, usar orden canónico por defecto:
	if colIdx["acreditado"] == -1 {
		if len(cabecera) >= 9 {
			// Formato nuevo de 9 columnas:
			// 0: Tipo Ingreso, 1: Año, 2: Rubro, 3: Recurso, 4: TR, 5: Origen, 6: Mes, 7: Monto Autorizado, 8: Monto Acreditado
			colIdx["tipo"] = 0
			colIdx["ano"] = 1
			colIdx["rubro"] = 2
			colIdx["recurso"] = 3
			colIdx["tr"] = 4
			colIdx["origen"] = 5
			colIdx["mes"] = 6
			colIdx["autorizado"] = 7
			colIdx["acreditado"] = 8
		} else if len(cabecera) >= 8 {
			// Formato anterior de 8 columnas:
			// 0: Tipo Ingreso, 1: Año, 2: Rubro, 3: Recurso, 4: Origen, 5: Mes, 6: Monto Autorizado, 7: Monto Acreditado
			colIdx["tipo"] = 0
			colIdx["ano"] = 1
			colIdx["rubro"] = 2
			colIdx["recurso"] = 3
			colIdx["origen"] = 4
			colIdx["mes"] = 5
			colIdx["autorizado"] = 6
			colIdx["acreditado"] = 7
		}
	}

	if colIdx["rubro"] == -1 || (colIdx["recurso"] == -1 && colIdx["tr"] == -1) || colIdx["acreditado"] == -1 {
		return nil, fmt.Errorf("no se detectaron las columnas requeridas ('Rubro', 'Recurso'/'TR', 'Monto Acreditado') en la fila 1")
	}

	getVal := func(row []string, idx int) string {
		if idx >= 0 && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
		return ""
	}

	var items []*IngresoItem

	for r := 1; r < len(filas); r++ {
		row := filas[r]
		if len(row) == 0 {
			continue
		}

		rawRubro := getVal(row, colIdx["rubro"])
		rawRecurso := getVal(row, colIdx["recurso"])
		rawTR := getVal(row, colIdx["tr"])
		rawAcreditado := getVal(row, colIdx["acreditado"])

		// Si las columnas clave están vacías, omitir fila
		if rawRubro == "" && rawRecurso == "" && rawTR == "" && rawAcreditado == "" {
			continue
		}

		ano := getVal(row, colIdx["ano"])
		if ano == "" {
			ano = "2026"
		}

		rubro := NormalizarRubro(rawRubro)
		tipoIngreso := NormalizarTipoIngreso(getVal(row, colIdx["tipo"]))
		origen := NormalizarOrigen(getVal(row, colIdx["origen"]))
		mes := NormalizarMes(getVal(row, colIdx["mes"]))
		montoAut := LimpiarMonto(getVal(row, colIdx["autorizado"]))
		montoAcred := LimpiarMonto(rawAcreditado)

		nombreCuenta := getVal(row, colIdx["cuenta"])
		estaEmbargado := false
		if rawEmb := strings.ToLower(getVal(row, colIdx["embargado"])); rawEmb != "" {
			if rawEmb == "1" || rawEmb == "si" || rawEmb == "sí" || rawEmb == "true" || rawEmb == "s" {
				estaEmbargado = true
			}
		}

		esProyectado := false
		if rawProy := strings.ToLower(getVal(row, colIdx["proyectado"])); rawProy != "" {
			if rawProy == "1" || rawProy == "si" || rawProy == "sí" || rawProy == "true" || rawProy == "s" {
				esProyectado = true
			}
		}

		// 1. Regla de prioridad: Evaluar primero columna Recurso; si está vacío, evaluar TR
		var recursoMEF string
		var tipoRecurso string

		if rawRecurso != "" {
			recursoMEF = strings.TrimSpace(rawRecurso)
			claveCat := fmt.Sprintf("%s_%s", rubro, recursoMEF)
			if trSIAF, ok := catalogoMapa[claveCat]; ok && trSIAF != "" {
				tipoRecurso = trSIAF
			} else if rawTR != "" {
				tipoRecurso = strings.ToUpper(strings.TrimSpace(rawTR))
			} else {
				tipoRecurso = recursoMEF
			}
		} else if rawTR != "" {
			recursoMEF = ""
			tipoRecurso = strings.ToUpper(strings.TrimSpace(rawTR))
		} else {
			recursoMEF = ""
			tipoRecurso = "00"
		}

		// 2. Obtención de porcentajes de distribución corriente / capital / deuda
		pctCte := 0.0
		pctCap := 100.0 // Por defecto capital
		pctDeuda := 0.0
		esAjusteManual := false

		rawPctCte := getVal(row, colIdx["pct_cte"])
		rawPctCap := getVal(row, colIdx["pct_cap"])
		rawPctDeuda := getVal(row, colIdx["pct_deuda"])
		rawAjuste := strings.ToLower(getVal(row, colIdx["ajuste_manual"]))

		if rawAjuste == "1" || rawAjuste == "si" || rawAjuste == "sí" || rawAjuste == "true" || rawAjuste == "s" {
			esAjusteManual = true
		}

		// Si el archivo trae explícitamente porcentajes, respetarlos:
		if rawPctCte != "" || rawPctCap != "" || rawPctDeuda != "" {
			if rawPctCte != "" {
				pctCte = LimpiarMonto(rawPctCte)
			}
			if rawPctCap != "" {
				pctCap = LimpiarMonto(rawPctCap)
			}
			if rawPctDeuda != "" {
				pctDeuda = LimpiarMonto(rawPctDeuda)
			}
		} else {
			// Si no vienen porcentajes en el archivo, aplicar catálogo/reglas generales:
			claveRegla := fmt.Sprintf("%s_%s", rubro, tipoRecurso)
			if regla, ok := reglasMapa[claveRegla]; ok && regla != nil {
				pctCte = regla.PorcentajeCorriente
				pctCap = regla.PorcentajeCapital
				pctDeuda = regla.PorcentajeDeuda
			} else {
				// Reglas heurísticas estándar si no está configurado:
				if rubro == "07" {
					pctCte = 95.0
					pctCap = 5.0
					pctDeuda = 0.0
				} else if rubro == "08" || rubro == "09" {
					pctCte = 100.0
					pctCap = 0.0
					pctDeuda = 0.0
				}
			}
		}

		// 3. Cálculo de montos sin descuadre de céntimos
		montoCte := math.Round(montoAcred*(pctCte/100)*100) / 100
		montoDeuda := math.Round(montoAcred*(pctDeuda/100)*100) / 100
		montoCap := math.Round((montoAcred-montoCte-montoDeuda)*100) / 100

		fuente := strings.ToLower(strings.TrimSpace(getVal(row, colIdx["fuente"])))
		if fuente != "formato_b" {
			fuente = "propia"
		}
		anoCta := getVal(row, colIdx["ano_cta"])
		bnc := getVal(row, colIdx["bnc"])
		cta := getVal(row, colIdx["cta"])

		item := &IngresoItem{
			AnoEje:              ano,
			Mes:                 mes,
			TipoIngreso:         tipoIngreso,
			Rubro:               rubro,
			TipoRecurso:         tipoRecurso,
			RecursoMEF:          recursoMEF,
			Origen:              origen,
			MontoAutorizado:     montoAut,
			MontoAcreditado:     montoAcred,
			PorcentajeCorriente: pctCte,
			PorcentajeCapital:   pctCap,
			PorcentajeDeuda:     pctDeuda,
			MontoCorriente:      montoCte,
			MontoCapital:        montoCap,
			MontoDeuda:          montoDeuda,
			EsAjusteManual:      esAjusteManual,
			NombreCuenta:        nombreCuenta,
			EstaEmbargado:       estaEmbargado,
			EsProyectado:        esProyectado,
			Fuente:              fuente,
			AnoCta:              anoCta,
			Bnc:                 bnc,
			Cta:                 cta,
		}

		items = append(items, item)
	}

	return items, nil
}
