package ingresos

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/libroauxiliar"
)

// EsFormatoBSIAF detecta si la matriz de filas corresponde a un reporte Formato B del SIAF
func EsFormatoBSIAF(filas [][]string) bool {
	maxScan := 15
	if len(filas) < maxScan {
		maxScan = len(filas)
	}
	for i := 0; i < maxScan; i++ {
		for _, cell := range filas[i] {
			norm := normalizarCabeceraFormatoB(cell)
			if strings.Contains(norm, "formato b") || (strings.Contains(norm, "expediente siaf") && len(filas[i]) >= 30) {
				return true
			}
		}
	}
	return false
}

func normalizarCabeceraFormatoB(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(s)))
	return strings.Join(fields, " ")
}

// ExtraerMesDeFechaSIAF extrae el mes numérico (1..12) desde fechas SIAF como "05/01/2026" o "2026-01-05"
func ExtraerMesDeFechaSIAF(fecha string) int {
	fecha = strings.TrimSpace(fecha)
	if fecha == "" {
		return 0
	}

	// Formato DD/MM/YYYY o DD-MM-YYYY
	sep := "/"
	if strings.Contains(fecha, "-") {
		sep = "-"
	}
	partes := strings.Split(fecha, sep)
	if len(partes) == 3 {
		// Si la primera parte tiene 4 dígitos: YYYY-MM-DD
		if len(partes[0]) == 4 {
			if m, err := strconv.Atoi(partes[1]); err == nil && m >= 1 && m <= 12 {
				return m
			}
		}
		// Estándar SIAF: DD/MM/YYYY
		if m, err := strconv.Atoi(partes[1]); err == nil && m >= 1 && m <= 12 {
			return m
		}
		// Fallback MM/DD/YY si parte[0] <= 12 y parte[1] > 12
		if m, err := strconv.Atoi(partes[0]); err == nil && m >= 1 && m <= 12 {
			return m
		}
	}
	return 0
}

// ExtraerGenericaIngreso extrae los 3 primeros caracteres de la columna Clasificación (ej. "1.5.1.1.1.1" -> "1.5")
func ExtraerGenericaIngreso(clasificacion string) string {
	limpio := strings.TrimSpace(strings.ReplaceAll(clasificacion, " ", ""))
	if len(limpio) >= 3 {
		return limpio[:3]
	}
	return limpio
}

// MapearTipoIngresoDesdeGenerica convierte la genérica de ingreso SIAF ('1.5', '1.9', otras) en ('I', 'S', 'A')
func MapearTipoIngresoDesdeGenerica(generica string) string {
	switch generica {
	case "1.5":
		return "I" // Interés
	case "1.9":
		return "S" // Saldo de balance
	default:
		return "A" // Asignación / Recaudación
	}
}

// MapearOrigenDesdeBnc convierte el código de banco SIAF (Bnc) en CUT, BN o BP
func MapearOrigenDesdeBnc(bnc string) string {
	bnc = strings.TrimSpace(bnc)
	switch bnc {
	case "001":
		return "BN"
	case "999", "000", "":
		return "CUT"
	default:
		return "BP"
	}
}

// ProcesarArchivoFormatoB lee un archivo .xlsx del Formato B del SIAF y retorna los IngresoItem consolidados mensualmente
func ProcesarArchivoFormatoB(
	r io.Reader,
	reglasMapa map[string]*ReglaDistribucion,
) ([]*IngresoItem, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("error leyendo contenido del archivo Formato B: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("el archivo Formato B proporcionado está vacío")
	}

	filas, err := leerFilasXLSX(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("error al leer archivo Excel Formato B (.xlsx): %w", err)
	}

	return ProcesarFilasFormatoB(filas, reglasMapa)
}

// ProcesarFilasFormatoB procesa la matriz de celdas del Formato B del SIAF aplicando todas las reglas de negocio
func ProcesarFilasFormatoB(
	filas [][]string,
	reglasMapa map[string]*ReglaDistribucion,
) ([]*IngresoItem, error) {
	if len(filas) < 12 {
		return nil, fmt.Errorf("el archivo Formato B no tiene suficientes filas (se esperan encabezados en la fila 11 y datos desde la fila 12)")
	}

	// Localizar la fila de encabezados (por especificación está en la fila 11 -> índice 10)
	headerRowIdx := 10
	if len(filas[headerRowIdx]) < 15 {
		// Buscar entre las primeras 20 filas si hubo desplazamiento
		for i := 0; i < len(filas) && i < 20; i++ {
			for _, c := range filas[i] {
				norm := normalizarCabeceraFormatoB(c)
				if strings.Contains(norm, "expediente") && len(filas[i]) >= 15 {
					headerRowIdx = i
					break
				}
			}
		}
	}

	// Índices por defecto según estructura oficial del Formato B SIAF (columnas A..AU)
	colIdx := map[string]int{
		"expediente":     0,  // A: Expediente\nSIAF
		"ano_eje":        1,  // B: Año \nEjec
		"mes_eje":        2,  // C: Mes\nEje
		"tipo_op":        4,  // E: Tipo\nOp.
		"ciclo":          5,  // F: Ciclo
		"fase":           6,  // G: Fase
		"clasificacion":  7,  // H: Clasificación
		"rb":             9,  // J: RB
		"fecha_doc_a":    13, // N: Fecha \nDoc. A
		"mp_tr":          15, // P: MP\nTR
		"ano_cta":        17, // R: Año
		"bnc":            18, // S: Bnc
		"cta":            19, // T: Cta.
		"est_registro":   32, // AG: Est\nRegistro
		"mes_ctb":        37, // AL: Mes\nCtb
		"monto_nacional": 41, // AP: Monto\nNacional
		"estado_envio":   42, // AQ: Estado\nEnvío
	}

	// Confirmar o ajustar índices dinámicamente leyendo los encabezados de la fila 11
	cabecera := filas[headerRowIdx]
	for i, rawCol := range cabecera {
		norm := normalizarCabeceraFormatoB(rawCol)
		switch norm {
		case "expediente siaf":
			colIdx["expediente"] = i
		case "año ejec", "ano ejec":
			colIdx["ano_eje"] = i
		case "mes eje":
			colIdx["mes_eje"] = i
		case "tipo op.", "tipo op":
			colIdx["tipo_op"] = i
		case "ciclo":
			colIdx["ciclo"] = i
		case "fase":
			colIdx["fase"] = i
		case "clasificación", "clasificacion":
			colIdx["clasificacion"] = i
		case "rb":
			colIdx["rb"] = i
		case "fecha doc. a", "fecha doc a":
			colIdx["fecha_doc_a"] = i
		case "mp tr", "mptr":
			colIdx["mp_tr"] = i
		case "año", "ano":
			colIdx["ano_cta"] = i
		case "bnc":
			colIdx["bnc"] = i
		case "cta.", "cta":
			colIdx["cta"] = i
		case "est registro":
			colIdx["est_registro"] = i
		case "mes ctb":
			colIdx["mes_ctb"] = i
		case "monto nacional":
			colIdx["monto_nacional"] = i
		case "estado envío", "estado envio":
			colIdx["estado_envio"] = i
		}
	}

	getVal := func(row []string, idx int) string {
		if idx >= 0 && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
		return ""
	}

	type groupKey struct {
		anoEje      string
		mes         int
		rubro       string
		tipoRecurso string
		tipoIngreso string
		origen      string
		anoCta      string
		bnc         string
		cta         string
		grupoEstado string
	}

	acumulados := make(map[groupKey]float64)
	var ordenKeys []groupKey

	// Los datos de los registros inician en la fila 12 (headerRowIdx + 1)
	for r := headerRowIdx + 1; r < len(filas); r++ {
		row := filas[r]
		if len(row) == 0 {
			continue
		}

		exp := getVal(row, colIdx["expediente"])
		rawRB := getVal(row, colIdx["rb"])
		rawMonto := getVal(row, colIdx["monto_nacional"])
		if exp == "" && rawRB == "" && rawMonto == "" {
			continue
		}

		// 1. Filtrar solo Fase == "R" (Recaudado)
		fase := strings.ToUpper(getVal(row, colIdx["fase"]))
		if fase != "R" {
			continue
		}

		// 2. Omitir Tipo Op. == "YG" (sin relevancia presupuestal) y "YC" (sin clasificador)
		tipoOp := strings.ToUpper(getVal(row, colIdx["tipo_op"]))
		if tipoOp == "YG" || tipoOp == "YC" {
			continue
		}

		// 3. Omitir filas con D (Descartado), R (Rechazado), I (Anulado), P (Pendiente) o B (Pendiente depósito)
		// en Est Registro o Estado Envío. Conservar A, X, V y F separando grupoEstado ("AX" vs "VF").
		estReg := strings.ToUpper(getVal(row, colIdx["est_registro"]))
		estEnv := strings.ToUpper(getVal(row, colIdx["estado_envio"]))
		esDescartado := false
		for _, pref := range []string{"D", "R", "I", "P", "B"} {
			if strings.HasPrefix(estReg, pref) || strings.HasPrefix(estEnv, pref) {
				esDescartado = true
				break
			}
		}
		if esDescartado {
			continue
		}
		grupoEstado := "AX"
		if strings.HasPrefix(estReg, "V") || strings.HasPrefix(estReg, "F") ||
			strings.HasPrefix(estEnv, "V") || strings.HasPrefix(estEnv, "F") {
			grupoEstado = "VF"
		}

		// 4. Omitir clasificador "0.0.0.0.0.0" (genérica "0.0")
		clasif := getVal(row, colIdx["clasificacion"])
		gen := ExtraerGenericaIngreso(clasif)
		if gen == "" || strings.HasPrefix(gen, "0.0") {
			continue
		}

		// 5. Determinar Tipo de Ingreso ('I' para 1.5, 'S' para 1.9, 'A' para las demás)
		tipoIngreso := MapearTipoIngresoDesdeGenerica(gen)

		// 6. Rubro y conversión de Tipo de Recurso ('0' -> '7' en rubros 08 y 09)
		rubro := NormalizarRubro(rawRB)
		if rubro == "" {
			continue
		}
		tr := strings.ToUpper(getVal(row, colIdx["mp_tr"]))
		if tr == "" {
			tr = "0"
		}
		if (rubro == "08" || rubro == "09") && tr == "0" {
			tr = "7"
		}

		// 7. Fecha del ingreso desde Fecha Doc. A -> Mes
		fechaDocA := getVal(row, colIdx["fecha_doc_a"])
		mes := ExtraerMesDeFechaSIAF(fechaDocA)
		if mes == 0 {
			// Respaldo con Mes Eje o Mes Ctb si Fecha Doc. A estuviera vacía
			if mEje := getVal(row, colIdx["mes_eje"]); mEje != "" {
				mes = NormalizarMes(mEje)
			} else if mCtb := getVal(row, colIdx["mes_ctb"]); mCtb != "" {
				mes = NormalizarMes(mCtb)
			} else {
				mes = 1
			}
		}

		// 8. Año de ejecución
		anoEje := getVal(row, colIdx["ano_eje"])
		if anoEje == "" {
			anoEje = "2026"
		}

		// 9. Combinación Año, Bnc y Cta. y mapeo de Origen
		anoCta := getVal(row, colIdx["ano_cta"])
		bnc := getVal(row, colIdx["bnc"])
		cta := getVal(row, colIdx["cta"])
		origen := MapearOrigenDesdeBnc(bnc)

		// 10. Monto Nacional
		monto := LimpiarMonto(rawMonto)
		if monto == 0 {
			continue
		}

		k := groupKey{
			anoEje:      anoEje,
			mes:         mes,
			rubro:       rubro,
			tipoRecurso: tr,
			tipoIngreso: tipoIngreso,
			origen:      origen,
			anoCta:      anoCta,
			bnc:         bnc,
			cta:         cta,
			grupoEstado: grupoEstado,
		}

		if _, exists := acumulados[k]; !exists {
			ordenKeys = append(ordenKeys, k)
		}
		acumulados[k] = math.Round((acumulados[k]+monto)*100) / 100
	}

	if len(ordenKeys) == 0 {
		return nil, fmt.Errorf("no se encontraron registros válidos en Fase R dentro del archivo Formato B")
	}

	// Ordenar por Año, Mes, Rubro, TR, TipoIngreso, Año-Bnc-Cta, GrupoEstado
	sort.Slice(ordenKeys, func(i, j int) bool {
		a, b := ordenKeys[i], ordenKeys[j]
		if a.anoEje != b.anoEje {
			return a.anoEje < b.anoEje
		}
		if a.mes != b.mes {
			return a.mes < b.mes
		}
		if a.rubro != b.rubro {
			return a.rubro < b.rubro
		}
		if a.tipoRecurso != b.tipoRecurso {
			return a.tipoRecurso < b.tipoRecurso
		}
		if a.tipoIngreso != b.tipoIngreso {
			return a.tipoIngreso < b.tipoIngreso
		}
		if a.bnc != b.bnc {
			return a.bnc < b.bnc
		}
		if a.cta != b.cta {
			return a.cta < b.cta
		}
		return a.grupoEstado < b.grupoEstado
	})

	var items []*IngresoItem
	for _, k := range ordenKeys {
		montoAcred := acumulados[k]

		// Determinar porcentajes de distribución según reglas configuradas
		pctCte := 0.0
		pctCap := 100.0
		pctDeuda := 0.0

		claveRegla := fmt.Sprintf("%s_%s", k.rubro, k.tipoRecurso)
		if regla, ok := reglasMapa[claveRegla]; ok && regla != nil {
			pctCte = regla.PorcentajeCorriente
			pctCap = regla.PorcentajeCapital
			pctDeuda = regla.PorcentajeDeuda
		} else {
			switch k.rubro {
			case "07":
				pctCte = 95.0
				pctCap = 5.0
			case "08", "09":
				pctCte = 100.0
				pctCap = 0.0
			default:
				pctCte = 0.0
				pctCap = 100.0
			}
		}

		montoCte := math.Round(montoAcred*(pctCte/100)*100) / 100
		montoDeuda := math.Round(montoAcred*(pctDeuda/100)*100) / 100
		montoCap := math.Round((montoAcred-montoCte-montoDeuda)*100) / 100

		nombreCta := ""
		if k.anoCta != "" || k.bnc != "" || k.cta != "" {
			nombreCta = fmt.Sprintf("SIAF %s-%s-%s", k.anoCta, k.bnc, k.cta)
		}

		items = append(items, &IngresoItem{
			AnoEje:              k.anoEje,
			Mes:                 k.mes,
			TipoIngreso:         k.tipoIngreso,
			Rubro:               k.rubro,
			TipoRecurso:         k.tipoRecurso,
			RecursoMEF:          "",
			Origen:              k.origen,
			MontoAutorizado:     montoAcred,
			MontoAcreditado:     montoAcred,
			PorcentajeCorriente: pctCte,
			PorcentajeCapital:   pctCap,
			PorcentajeDeuda:     pctDeuda,
			MontoCorriente:      montoCte,
			MontoCapital:        montoCap,
			MontoDeuda:          montoDeuda,
			EsAjusteManual:      false,
			NombreCuenta:        nombreCta,
			EstaEmbargado:       false,
			EsProyectado:        false,
			Fuente:              "formato_b",
			AnoCta:              k.anoCta,
			Bnc:                 k.bnc,
			Cta:                 k.cta,
			GrupoEstado:         k.grupoEstado,
		})
	}

	return items, nil
}

// NormalizarFechaSIAF convierte fechas SIAF como "05/01/2026" o "2026-01-05" a formato ISO "2026-01-05"
func NormalizarFechaSIAF(val string) string {
	val = strings.TrimSpace(val)
	if val == "" {
		return ""
	}
	if idx := strings.Index(val, " "); idx != -1 {
		val = strings.TrimSpace(val[:idx])
	}
	formatos := []string{
		"2006-01-02",
		"02/01/2006",
		"02-01-2006",
		"2/1/2006",
		"02/1/2006",
		"2/01/2006",
		"2006/01/02",
	}
	for _, f := range formatos {
		if t, err := time.Parse(f, val); err == nil {
			if t.Year() >= 1900 && t.Year() <= 2100 {
				return t.Format("2006-01-02")
			}
		}
	}
	return ""
}

// ExtraerMovimientosFormatoB lee un archivo .xlsx del Formato B SIAF y extrae todos los movimientos de Fase R
// para el Libro Auxiliar SIAF (incluyendo clasificador 0.0.0.0.0.0 y descartando solo Est Registro == 'D')
func ExtraerMovimientosFormatoB(r io.Reader) ([]*libroauxiliar.MovimientoSIAF, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("error leyendo archivo Formato B para Libro Auxiliar: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("el archivo Formato B está vacío")
	}
	filas, err := leerFilasXLSX(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("error leyendo filas XLSX del Formato B: %w", err)
	}
	return ExtraerMovimientosFilasFormatoB(filas)
}

// ExtraerMovimientosFilasFormatoB procesa la matriz de celdas del Formato B SIAF y retorna cada movimiento individual de Fase R
func ExtraerMovimientosFilasFormatoB(filas [][]string) ([]*libroauxiliar.MovimientoSIAF, error) {
	if len(filas) < 12 {
		return nil, fmt.Errorf("el archivo Formato B no tiene suficientes filas (se esperan encabezados en la fila 11)")
	}

	headerRowIdx := 10
	if len(filas[headerRowIdx]) < 15 {
		for i := 0; i < len(filas) && i < 20; i++ {
			for _, c := range filas[i] {
				norm := normalizarCabeceraFormatoB(c)
				if strings.Contains(norm, "expediente") && len(filas[i]) >= 15 {
					headerRowIdx = i
					break
				}
			}
		}
	}

	colIdx := map[string]int{
		"expediente":          0,  // A: Expediente SIAF
		"ano_eje":             1,  // B: Año Ejec
		"mes_eje":             2,  // C: Mes Eje
		"tipo_op":             4,  // E: Tipo Op.
		"ciclo":               5,  // F: Ciclo
		"fase":                6,  // G: Fase
		"clasificacion":       7,  // H: Clasificación
		"rb":                  9,  // J: RB
		"fecha_doc_a":         13, // N: Fecha Doc. A
		"mp_tp":               14, // O: MP TP
		"mp_tr":               15, // P: MP TR
		"ano_cta":             17, // R: Año
		"bnc":                 18, // S: Bnc
		"cta":                 19, // T: Cta.
		"cod_doc_b":           23, // X: Cod. Doc. B
		"num_doc_b":           24, // Y: Num. Doc. B
		"proveedor":           26, // AA: Proveedor
		"nombre_beneficiario": 27, // AB: Nombre Proveedor/Beneficiario
		"fecha_doc_b":         28, // AC: Fecha Doc. B
		"fecha_proceso":       30, // AE: Fecha Proceso
		"est_registro":        32, // AG: Est Registro
		"secuencia":           35, // AJ: Secuencia
		"mes_ctb":             37, // AL: Mes Ctb
		"sec_padre":           39, // AN: Sec Padre
		"monto_nacional":      41, // AP: Monto Nacional
		"estado_envio":        42, // AQ: Estado Envío
	}

	cabecera := filas[headerRowIdx]
	for i, rawCol := range cabecera {
		norm := normalizarCabeceraFormatoB(rawCol)
		switch norm {
		case "expediente siaf":
			colIdx["expediente"] = i
		case "año ejec", "ano ejec":
			colIdx["ano_eje"] = i
		case "mes eje":
			colIdx["mes_eje"] = i
		case "tipo op.", "tipo op":
			colIdx["tipo_op"] = i
		case "ciclo":
			colIdx["ciclo"] = i
		case "fase":
			colIdx["fase"] = i
		case "clasificación", "clasificacion":
			colIdx["clasificacion"] = i
		case "rb":
			colIdx["rb"] = i
		case "fecha doc. a", "fecha doc a":
			colIdx["fecha_doc_a"] = i
		case "mp tp", "mptp":
			colIdx["mp_tp"] = i
		case "mp tr", "mptr":
			colIdx["mp_tr"] = i
		case "año", "ano":
			colIdx["ano_cta"] = i
		case "bnc":
			colIdx["bnc"] = i
		case "cta.", "cta":
			colIdx["cta"] = i
		case "cod. doc. b", "cod doc b", "cod. doc b":
			colIdx["cod_doc_b"] = i
		case "num. doc. b", "num doc b", "num. doc b":
			colIdx["num_doc_b"] = i
		case "proveedor":
			colIdx["proveedor"] = i
		case "nombre proveedor/beneficiario", "nombre proveedor/beneficiari":
			colIdx["nombre_beneficiario"] = i
		case "fecha doc. b", "fecha doc b":
			colIdx["fecha_doc_b"] = i
		case "fecha proceso":
			colIdx["fecha_proceso"] = i
		case "est registro":
			colIdx["est_registro"] = i
		case "secuencia":
			colIdx["secuencia"] = i
		case "mes ctb":
			colIdx["mes_ctb"] = i
		case "sec padre":
			colIdx["sec_padre"] = i
		case "monto nacional":
			colIdx["monto_nacional"] = i
		case "estado envío", "estado envio":
			colIdx["estado_envio"] = i
		}
	}

	getVal := func(row []string, idx int) string {
		if idx >= 0 && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
		return ""
	}

	var movs []*libroauxiliar.MovimientoSIAF

	for r := headerRowIdx + 1; r < len(filas); r++ {
		row := filas[r]
		if len(row) == 0 {
			continue
		}

		exp := libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["expediente"]))
		rawRB := libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["rb"]))
		rawMonto := getVal(row, colIdx["monto_nacional"])
		if exp == "" && rawRB == "" && rawMonto == "" {
			continue
		}

		// 1. Solo Fase R (Recaudado)
		fase := strings.ToUpper(getVal(row, colIdx["fase"]))
		if fase != "R" {
			continue
		}

		// 2. Descartar filas con D (Descartado), R (Rechazado), I (Anulado) o P (Pendiente)
		// en Est Registro o Estado Envío; conservar A, X, V, F y B (marcando != 'A').
		estReg := strings.ToUpper(getVal(row, colIdx["est_registro"]))
		estEnv := strings.ToUpper(getVal(row, colIdx["estado_envio"]))
		esDescartadoLibro := false
		for _, pref := range []string{"D", "R", "I", "P"} {
			if strings.HasPrefix(estReg, pref) || strings.HasPrefix(estEnv, pref) {
				esDescartadoLibro = true
				break
			}
		}
		if esDescartadoLibro {
			continue
		}
		if estReg == "" {
			estReg = "A"
		}

		// 3. Monto Nacional
		monto := LimpiarMonto(rawMonto)
		if math.Abs(monto) < 0.0001 {
			continue
		}

		// 4. Fecha de la operación desde Fecha Doc. B (con respaldo en Fecha Doc. A o Fecha Proceso)
		fechaDocB := NormalizarFechaSIAF(getVal(row, colIdx["fecha_doc_b"]))
		if fechaDocB == "" {
			fechaDocB = NormalizarFechaSIAF(getVal(row, colIdx["fecha_doc_a"]))
		}
		if fechaDocB == "" {
			fechaDocB = NormalizarFechaSIAF(getVal(row, colIdx["fecha_proceso"]))
		}

		mes := ExtraerMesDeFechaSIAF(fechaDocB)
		if mes == 0 {
			if mEje := getVal(row, colIdx["mes_eje"]); mEje != "" {
				mes = NormalizarMes(mEje)
			} else if mCtb := getVal(row, colIdx["mes_ctb"]); mCtb != "" {
				mes = NormalizarMes(mCtb)
			} else {
				mes = 1
			}
		}

		anoEje := libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["ano_eje"]))
		if anoEje == "" {
			if len(fechaDocB) >= 4 {
				anoEje = fechaDocB[:4]
			} else {
				anoEje = "2026"
			}
		}

		// 5. Rubro y Tipo de Recurso (conservar TR original del SIAF para separar cuentas BN vs subcuentas CUT)
		rubro := NormalizarRubro(rawRB)
		tr := strings.ToUpper(libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["mp_tr"])))
		if tr == "" || tr == "00" {
			tr = "0"
		}

		// 6. Clasificador, Saldo de Balance (1.9) y Sin Clasificador (0.0.0.0.0.0)
		clasifRaw := getVal(row, colIdx["clasificacion"])
		clasif := libroauxiliar.NormalizarClasificadorSIAF(clasifRaw)
		gen := ExtraerGenericaIngreso(clasif)
		esSaldoBalance := strings.HasPrefix(gen, "1.9") || strings.HasPrefix(clasif, "1.9")
		esSinClasif := clasif == "0.0.0.0.0.0" || strings.HasPrefix(clasif, "0.0.0") || strings.HasPrefix(gen, "0.0")

		// 7. Cuenta SIAF (Año, Bnc, Cta.)
		anoCta, bnc, cta, cuentaSIAF := libroauxiliar.NormalizarCuentaSIAF(
			getVal(row, colIdx["ano_cta"]),
			getVal(row, colIdx["bnc"]),
			getVal(row, colIdx["cta"]),
		)

		// 8. Documento B y Beneficiario
		codDocB := libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["cod_doc_b"]))
		numDocB := libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["num_doc_b"]))
		rucProv := libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["proveedor"]))
		nomBenef := strings.TrimSpace(getVal(row, colIdx["nombre_beneficiario"]))

		tipoOp := strings.ToUpper(getVal(row, colIdx["tipo_op"]))
		tipoGiro := tipoOp
		if mpTP := strings.ToUpper(getVal(row, colIdx["mp_tp"])); mpTP != "" && tipoGiro == "" {
			tipoGiro = mpTP
		}

		movs = append(movs, &libroauxiliar.MovimientoSIAF{
			Fuente:             "formato_b",
			TipoMovimiento:     "I",
			AnoEje:             anoEje,
			Mes:                mes,
			FechaDocB:          fechaDocB,
			Expediente:         exp,
			Fase:               "R",
			Secuencia:          libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["secuencia"])),
			Correlativo:        libroauxiliar.LimpiarCodigoSIAF(getVal(row, colIdx["sec_padre"])),
			TipoOperacion:      tipoOp,
			TipoGiro:           tipoGiro,
			Rubro:              rubro,
			TipoRecurso:        tr,
			Clasificador:       clasif,
			Generica:           gen,
			AnoCta:             anoCta,
			Bnc:                bnc,
			Cta:                cta,
			CuentaSIAF:         cuentaSIAF,
			CodDocB:            codDocB,
			NumDocB:            numDocB,
			RUCProveedor:       rucProv,
			NombreBeneficiario: nomBenef,
			Detalle:            libroauxiliar.ConstruirDetalleMovimiento(codDocB, numDocB, rucProv, nomBenef),
			Monto:              monto,
			EstRegistro:        estReg,
			EstadoEnvio:        strings.ToUpper(getVal(row, colIdx["estado_envio"])),
			EsSaldoBalance:     esSaldoBalance,
			EsSinClasificador:  esSinClasif,
		})
	}

	return movs, nil
}

