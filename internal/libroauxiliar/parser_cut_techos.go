package libroauxiliar

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/richardlehane/mscfb"
	"github.com/xuri/excelize/v2"
)

// EntradaCatalogoCUT representa un ítem del catálogo de recursos MEF para resolver Rubro y TR desde nombres descriptivos
type EntradaCatalogoCUT struct {
	Rubro            string
	NombreRubro      string
	RecursoMEF       string
	NombreRecursoMEF string
	TipoRecurso      string
}

type biffRecord struct {
	id   uint16
	data []byte
}

func decodeBIFFRK(rk uint32) float64 {
	var val float64
	if rk&0x02 != 0 {
		intVal := int32(rk) >> 2
		val = float64(intVal)
	} else {
		bits := uint64(rk&^uint32(3)) << 32
		val = math.Float64frombits(bits)
	}
	if rk&0x01 != 0 {
		val /= 100.0
	}
	return val
}

func parseBIFF8SST(chunks []biffRecord) []string {
	if len(chunks) == 0 {
		return nil
	}
	first := chunks[0].data
	if len(first) < 8 {
		return nil
	}
	uniqueStrings := int(binary.LittleEndian.Uint32(first[4:8]))
	var result []string

	cIdx := 0
	pos := 8

	ensureBytes := func(n int) bool {
		for cIdx < len(chunks) && len(chunks[cIdx].data)-pos < n {
			cIdx++
			pos = 0
		}
		return cIdx < len(chunks)
	}

	readByte := func() (byte, bool) {
		if !ensureBytes(1) {
			return 0, false
		}
		b := chunks[cIdx].data[pos]
		pos++
		return b, true
	}

	readUint16 := func() (uint16, bool) {
		if !ensureBytes(2) {
			return 0, false
		}
		v := binary.LittleEndian.Uint16(chunks[cIdx].data[pos : pos+2])
		pos += 2
		return v, true
	}

	readUint32 := func() (uint32, bool) {
		if !ensureBytes(4) {
			return 0, false
		}
		v := binary.LittleEndian.Uint32(chunks[cIdx].data[pos : pos+4])
		pos += 4
		return v, true
	}

	skipBytes := func(n int) {
		rem := n
		for rem > 0 && cIdx < len(chunks) {
			avail := len(chunks[cIdx].data) - pos
			if avail <= 0 {
				cIdx++
				pos = 0
				continue
			}
			if rem <= avail {
				pos += rem
				rem = 0
			} else {
				rem -= avail
				cIdx++
				pos = 0
			}
		}
	}

	for i := 0; i < uniqueStrings; i++ {
		charCount, ok := readUint16()
		if !ok {
			break
		}
		flags, ok := readByte()
		if !ok {
			break
		}
		is16Bit := (flags & 0x01) != 0
		hasExt := (flags & 0x04) != 0
		hasRich := (flags & 0x08) != 0

		var richRuns uint16
		var extSize uint32
		if hasRich {
			richRuns, _ = readUint16()
		}
		if hasExt {
			extSize, _ = readUint32()
		}

		var runes []rune
		remChars := int(charCount)
		for remChars > 0 {
			if cIdx >= len(chunks) {
				break
			}
			avail := len(chunks[cIdx].data) - pos
			if avail == 0 {
				cIdx++
				pos = 0
				if cIdx < len(chunks) && len(chunks[cIdx].data) > 0 {
					contFlags := chunks[cIdx].data[0]
					pos = 1
					is16Bit = (contFlags & 0x01) != 0
				}
				continue
			}
			if is16Bit {
				u, ok := readUint16()
				if !ok {
					break
				}
				runes = append(runes, rune(u))
			} else {
				b, ok := readByte()
				if !ok {
					break
				}
				runes = append(runes, rune(b))
			}
			remChars--
		}

		if hasRich {
			skipBytes(int(richRuns) * 4)
		}
		if hasExt {
			skipBytes(int(extSize))
		}
		result = append(result, string(runes))
	}
	return result
}

func formatFloatCell(val float64) string {
	rounded := math.Round(val*10000) / 10000
	if math.Abs(rounded-math.Round(rounded)) < 1e-9 {
		return fmt.Sprintf("%.0f", math.Round(rounded))
	}
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

func leerFilasBIFF8XLS(data []byte) ([][]string, error) {
	doc, err := mscfb.New(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("error abriendo contenedor OLE2 (.xls): %w", err)
	}

	var workbookData []byte
	for entry, err := doc.Next(); err == nil; entry, err = doc.Next() {
		nameLower := strings.ToLower(entry.Name)
		if nameLower == "workbook" || nameLower == "book" {
			workbookData, err = io.ReadAll(entry)
			if err != nil {
				return nil, fmt.Errorf("error leyendo stream Workbook (.xls): %w", err)
			}
			break
		}
	}
	if len(workbookData) == 0 {
		return nil, fmt.Errorf("el archivo .xls no contiene un stream Workbook válido")
	}

	var records []biffRecord
	pos := 0
	for pos+4 <= len(workbookData) {
		recID := binary.LittleEndian.Uint16(workbookData[pos : pos+2])
		recLen := int(binary.LittleEndian.Uint16(workbookData[pos+2 : pos+4]))
		pos += 4
		if pos+recLen > len(workbookData) {
			break
		}
		records = append(records, biffRecord{
			id:   recID,
			data: workbookData[pos : pos+recLen],
		})
		pos += recLen
	}

	var sstChunks []biffRecord
	inSST := false
	for _, r := range records {
		if r.id == 0x00FC {
			inSST = true
			sstChunks = append(sstChunks, r)
		} else if inSST && r.id == 0x003C {
			sstChunks = append(sstChunks, r)
		} else {
			inSST = false
		}
	}
	sst := parseBIFF8SST(sstChunks)

	grid := make(map[int]map[int]string)
	maxRow := -1
	maxColPorFila := make(map[int]int)

	setCell := func(row, col int, val string) {
		if row < 0 || col < 0 {
			return
		}
		if grid[row] == nil {
			grid[row] = make(map[int]string)
		}
		grid[row][col] = val
		if row > maxRow {
			maxRow = row
		}
		if col > maxColPorFila[row] {
			maxColPorFila[row] = col
		}
	}

	// Leer solo la primera hoja (detenerse si aparece un segundo BOF de hoja 0x0809 con tipo 0x0010)
	sheetCount := 0
	for _, r := range records {
		if r.id == 0x0809 && len(r.data) >= 4 {
			subType := binary.LittleEndian.Uint16(r.data[2:4])
			if subType == 0x0010 { // Worksheet
				sheetCount++
				if sheetCount > 1 {
					break
				}
			}
		}

		switch r.id {
		case 0x00FD: // LABELSST
			if len(r.data) >= 10 {
				row := int(binary.LittleEndian.Uint16(r.data[0:2]))
				col := int(binary.LittleEndian.Uint16(r.data[2:4]))
				idx := int(binary.LittleEndian.Uint32(r.data[6:10]))
				if idx >= 0 && idx < len(sst) {
					setCell(row, col, sst[idx])
				}
			}
		case 0x0204: // LABEL
			if len(r.data) >= 9 {
				row := int(binary.LittleEndian.Uint16(r.data[0:2]))
				col := int(binary.LittleEndian.Uint16(r.data[2:4]))
				cch := int(binary.LittleEndian.Uint16(r.data[6:8]))
				flags := r.data[8]
				if flags&0x01 != 0 {
					var u16 []uint16
					for i := 0; i < cch && 9+i*2+2 <= len(r.data); i++ {
						u16 = append(u16, binary.LittleEndian.Uint16(r.data[9+i*2:9+i*2+2]))
					}
					setCell(row, col, string(utf16.Decode(u16)))
				} else if 9+cch <= len(r.data) {
					setCell(row, col, string(r.data[9:9+cch]))
				}
			}
		case 0x0203: // NUMBER
			if len(r.data) >= 14 {
				row := int(binary.LittleEndian.Uint16(r.data[0:2]))
				col := int(binary.LittleEndian.Uint16(r.data[2:4]))
				bits := binary.LittleEndian.Uint64(r.data[6:14])
				setCell(row, col, formatFloatCell(math.Float64frombits(bits)))
			}
		case 0x027E: // RK
			if len(r.data) >= 10 {
				row := int(binary.LittleEndian.Uint16(r.data[0:2]))
				col := int(binary.LittleEndian.Uint16(r.data[2:4]))
				rk := binary.LittleEndian.Uint32(r.data[6:10])
				setCell(row, col, formatFloatCell(decodeBIFFRK(rk)))
			}
		case 0x00BD: // MULRK
			if len(r.data) >= 6 {
				row := int(binary.LittleEndian.Uint16(r.data[0:2]))
				firstCol := int(binary.LittleEndian.Uint16(r.data[2:4]))
				lastCol := int(binary.LittleEndian.Uint16(r.data[len(r.data)-2:]))
				offset := 4
				for col := firstCol; col <= lastCol && offset+6 <= len(r.data)-2; col++ {
					rk := binary.LittleEndian.Uint32(r.data[offset+2 : offset+6])
					setCell(row, col, formatFloatCell(decodeBIFFRK(rk)))
					offset += 6
				}
			}
		}
	}

	if maxRow < 0 {
		return [][]string{}, nil
	}

	filas := make([][]string, maxRow+1)
	for r := 0; r <= maxRow; r++ {
		if rowMap, ok := grid[r]; ok {
			maxC := maxColPorFila[r]
			fila := make([]string, maxC+1)
			for c, val := range rowMap {
				fila[c] = val
			}
			filas[r] = fila
		} else {
			filas[r] = []string{}
		}
	}

	return filas, nil
}

// LeerFilasExcelUniversal lee tanto archivos Excel antiguos (.xls BIFF8) como modernos (.xlsx) y devuelve una matriz 0-indexed de filas y columnas
func LeerFilasExcelUniversal(r io.Reader) ([][]string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("error leyendo contenido del archivo Excel: %w", err)
	}
	if len(data) < 8 {
		return nil, fmt.Errorf("el archivo Excel está vacío o es demasiado pequeño")
	}

	// Firma OLE2 Compound Document (.xls): D0 CF 11 E0 A1 B1 1A E1
	oleMagic := []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
	if bytes.HasPrefix(data, oleMagic) {
		return leerFilasBIFF8XLS(data)
	}

	// Intentar como XLSX moderno
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		// Fallback por si el archivo fuera BIFF8 sin coincidencia exacta
		if filasXLS, errXLS := leerFilasBIFF8XLS(data); errXLS == nil && len(filasXLS) > 0 {
			return filasXLS, nil
		}
		return nil, fmt.Errorf("error abriendo archivo Excel (.xls/.xlsx): %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("el archivo Excel no contiene hojas de cálculo")
	}

	filas, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("error leyendo filas de la hoja %q: %w", sheets[0], err)
	}
	return filas, nil
}

// NormalizarMesCUT convierte nombres de meses en español ("Enero", "Octubre", "Setiembre", "Septiembre") o números ("1".."12") a entero 1..12
func NormalizarMesCUT(val string) int {
	v := strings.ToLower(strings.TrimSpace(val))
	v = strings.TrimSuffix(v, ".0")
	if v == "" {
		return 0
	}
	if m, err := strconv.Atoi(v); err == nil && m >= 1 && m <= 12 {
		return m
	}
	switch {
	case strings.HasPrefix(v, "ene"):
		return 1
	case strings.HasPrefix(v, "feb"):
		return 2
	case strings.HasPrefix(v, "mar"):
		return 3
	case strings.HasPrefix(v, "abr"):
		return 4
	case strings.HasPrefix(v, "may"):
		return 5
	case strings.HasPrefix(v, "jun"):
		return 6
	case strings.HasPrefix(v, "jul"):
		return 7
	case strings.HasPrefix(v, "ago"):
		return 8
	case strings.HasPrefix(v, "set") || strings.HasPrefix(v, "sep"):
		return 9
	case strings.HasPrefix(v, "oct"):
		return 10
	case strings.HasPrefix(v, "nov"):
		return 11
	case strings.HasPrefix(v, "dic"):
		return 12
	}
	return 0
}

// LimpiarMontoCUT convierte montos con comas como "2,261,222.67" a float64 redondeado a 2 decimales
func LimpiarMontoCUT(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return 0.0
	}
	esNeg := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		esNeg = true
		s = s[1 : len(s)-1]
	} else if strings.HasPrefix(s, "-") {
		esNeg = true
		s = strings.TrimPrefix(s, "-")
	} else if strings.HasSuffix(s, "-") {
		esNeg = true
		s = strings.TrimSuffix(s, "-")
	}
	s = strings.ReplaceAll(s, "S/.", "")
	s = strings.ReplaceAll(s, "S/", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimSpace(s)
	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	if esNeg {
		val = -val
	}
	return math.Round(val*100) / 100
}

func getCellSafe(filas [][]string, rowIdx, colIdx int) string {
	if rowIdx < 0 || rowIdx >= len(filas) {
		return ""
	}
	fila := filas[rowIdx]
	if colIdx < 0 || colIdx >= len(fila) {
		return ""
	}
	return strings.TrimSpace(fila[colIdx])
}

func firstNonEmptyInRange(filas [][]string, rowIdx, startCol, endCol int) string {
	if rowIdx < 0 || rowIdx >= len(filas) {
		return ""
	}
	fila := filas[rowIdx]
	for c := startCol; c <= endCol && c < len(fila); c++ {
		if c < 0 {
			continue
		}
		v := strings.TrimSpace(fila[c])
		if v != "" {
			return v
		}
	}
	return ""
}

// ProcesarArchivoTechosFinancierosCUT analiza un archivo .xls o .xlsx del Reporte de Techos Financieros de la CUT MEF
func ProcesarArchivoTechosFinancierosCUT(r io.Reader, nombreArchivo string) (*ResultadoParseoTechoCUT, error) {
	filas, err := LeerFilasExcelUniversal(r)
	if err != nil {
		return nil, err
	}
	if len(filas) < 12 {
		return nil, fmt.Errorf("el archivo %q no tiene suficientes filas para ser un Reporte de Techos Financieros CUT (filas: %d)", nombreArchivo, len(filas))
	}

	res := &ResultadoParseoTechoCUT{
		NombreArchivo: nombreArchivo,
	}

	// 1. Sección de identificación:
	// E8 -> filas[7][4]: Nombre de la entidad
	// E9 -> filas[8][4]: Nombre descriptivo del rubro
	// E10 -> filas[9][4]: Nombre descriptivo del tipo de recurso
	res.Entidad = getCellSafe(filas, 7, 4)
	if res.Entidad == "" {
		res.Entidad = firstNonEmptyInRange(filas, 7, 3, 16)
	}
	res.NombreRubro = getCellSafe(filas, 8, 4)
	if res.NombreRubro == "" {
		res.NombreRubro = firstNonEmptyInRange(filas, 8, 3, 16)
	}
	res.NombreTipoRecurso = getCellSafe(filas, 9, 4)
	if res.NombreTipoRecurso == "" {
		res.NombreTipoRecurso = firstNonEmptyInRange(filas, 9, 3, 16)
	}

	// Fallback: buscar por etiquetas "Entidad Siaf:", "Rubro:", "Tipo Recurso:" en las primeras 15 filas
	for rIdx := 0; rIdx < 15 && rIdx < len(filas); rIdx++ {
		for cIdx := 0; cIdx < len(filas[rIdx]); cIdx++ {
			txt := strings.ToLower(strings.TrimSpace(filas[rIdx][cIdx]))
			switch {
			case strings.HasPrefix(txt, "entidad siaf") && res.Entidad == "":
				res.Entidad = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+16)
			case strings.HasPrefix(txt, "rubro:") && res.NombreRubro == "":
				res.NombreRubro = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+16)
			case strings.HasPrefix(txt, "tipo recurso") && res.NombreTipoRecurso == "":
				res.NombreTipoRecurso = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+16)
			}
		}
	}

	// 2. Detectar inicio de la tabla tabulada (por defecto fila 12 -> índice 11, encabezado en fila 11 -> índice 10)
	startRow := 11
	for rIdx := 8; rIdx < 16 && rIdx < len(filas); rIdx++ {
		rowStr := strings.ToUpper(strings.Join(filas[rIdx], " "))
		if strings.Contains(rowStr, "TECHO FINANCIERO") && strings.Contains(rowStr, "CONCEPTO") {
			startRow = rIdx + 1
			break
		}
	}

	mesesMap := make(map[int]bool)
	var sumaTotal float64

	// 3. Recorrer filas de datos (12...n) hasta encontrar "TOTAL" en Columna L (índice 11)
	for rIdx := startRow; rIdx < len(filas); rIdx++ {
		// Verificar fin de datos tabulados: Columna L (índice 11) tiene "TOTAL" (o cualquier celda previa a R)
		colL := strings.ToUpper(getCellSafe(filas, rIdx, 11))
		esFilaTotal := colL == "TOTAL"
		if !esFilaTotal {
			for c := 0; c <= 16 && c < len(filas[rIdx]); c++ {
				if strings.ToUpper(strings.TrimSpace(filas[rIdx][c])) == "TOTAL" {
					esFilaTotal = true
					break
				}
			}
		}
		if esFilaTotal {
			res.TieneTotalArchivo = true
			rawTotal := getCellSafe(filas, rIdx, 17) // Columna R (índice 17)
			if rawTotal == "" {
				rawTotal = firstNonEmptyInRange(filas, rIdx, 15, 22)
			}
			res.TotalControlArchivo = LimpiarMontoCUT(rawTotal)
			break
		}

		// Extraer columnas de la fila:
		// F (índice 5): Año (ej. "2026")
		// I (índice 8): Mes (ej. "Octubre")
		// N (índice 13): Día (ej. "13")
		// R (índice 17): Techo Financiero (ej. "2,261,222.67")
		// V (índice 21): Concepto (ej. "ASIGNACION", "INTERESES")
		anoStr := LimpiarCodigoSIAF(getCellSafe(filas, rIdx, 5))
		if anoStr == "" {
			anoStr = LimpiarCodigoSIAF(firstNonEmptyInRange(filas, rIdx, 4, 7))
		}
		mesRaw := getCellSafe(filas, rIdx, 8)
		if mesRaw == "" {
			mesRaw = firstNonEmptyInRange(filas, rIdx, 8, 12)
		}
		diaRaw := LimpiarCodigoSIAF(getCellSafe(filas, rIdx, 13))
		if diaRaw == "" {
			diaRaw = LimpiarCodigoSIAF(firstNonEmptyInRange(filas, rIdx, 12, 15))
		}
		montoRaw := getCellSafe(filas, rIdx, 17)
		if montoRaw == "" {
			montoRaw = firstNonEmptyInRange(filas, rIdx, 16, 19)
		}
		conceptoRaw := strings.ToUpper(strings.TrimSpace(getCellSafe(filas, rIdx, 21)))
		if conceptoRaw == "" {
			conceptoRaw = strings.ToUpper(strings.TrimSpace(firstNonEmptyInRange(filas, rIdx, 20, 25)))
		}

		if anoStr == "" && mesRaw == "" && diaRaw == "" && montoRaw == "" {
			continue
		}

		mesNum := NormalizarMesCUT(mesRaw)
		diaNum, _ := strconv.Atoi(diaRaw)
		monto := LimpiarMontoCUT(montoRaw)

		if anoStr == "" || mesNum < 1 || mesNum > 12 || diaNum < 1 || diaNum > 31 {
			continue
		}

		// Normalizar concepto ('ASIGNACION' o 'INTERESES')
		concepto := normalizarConceptoCUT(conceptoRaw)
		fechaISO := fmt.Sprintf("%s-%02d-%02d", anoStr, mesNum, diaNum)

		if res.AnoEje == "" {
			res.AnoEje = anoStr
		}
		mesesMap[mesNum] = true
		sumaTotal = math.Round((sumaTotal+monto)*100) / 100

		res.Items = append(res.Items, &RegistroTechoCUT{
			AnoEje:            anoStr,
			Mes:               mesNum,
			NombreMes:         NombreMesEspanol(mesNum),
			Dia:               diaNum,
			Fecha:             fechaISO,
			NombreRubro:       res.NombreRubro,
			NombreTipoRecurso: res.NombreTipoRecurso,
			Concepto:          concepto,
			Monto:             monto,
			Entidad:           res.Entidad,
			NombreArchivo:     nombreArchivo,
		})
	}

	if len(res.Items) == 0 {
		return nil, fmt.Errorf("no se encontraron registros válidos de Techos Financieros en %q", nombreArchivo)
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

func normalizarConceptoCUT(c string) string {
	c = normalizarTextoComparacion(c)
	switch {
	case strings.Contains(c, "INTERES"):
		return "INTERESES"
	case strings.Contains(c, "ASIGNAC"):
		return "ASIGNACION"
	default:
		if c == "" {
			return "ASIGNACION"
		}
		return c
	}
}

func normalizarTextoComparacion(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	replacer := strings.NewReplacer(
		"Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U",
		"À", "A", "È", "E", "Ì", "I", "Ò", "O", "Ù", "U",
		"–", "-", "—", "-",
	)
	s = replacer.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func limpiarPrefijoSubCuenta(s string) string {
	norm := normalizarTextoComparacion(s)
	prefijos := []string{
		"SUB CUENTA - ",
		"SUBCUENTA - ",
		"SUB-CUENTA - ",
		"SUB CUENTA ",
		"SUBCUENTA ",
	}
	for _, p := range prefijos {
		if strings.HasPrefix(norm, p) {
			return strings.TrimSpace(strings.TrimPrefix(norm, p))
		}
	}
	return norm
}

// ResolverRubroYTipoRecursoCUT identifica el código de Rubro (ej. "07") y Tipo de Recurso (ej. "A")
// a partir de los textos descriptivos de las celdas E9 y E10 del Reporte de Techos Financieros CUT.
func ResolverRubroYTipoRecursoCUT(nombreRubro, nombreTR string, catalogo []EntradaCatalogoCUT) (string, string) {
	normRubro := normalizarTextoComparacion(nombreRubro)
	normTR := normalizarTextoComparacion(nombreTR)
	normTRSinPrefijo := limpiarPrefijoSubCuenta(nombreTR)

	var rubroCod, trCod string

	// 1. Intentar identificar Rubro desde catálogo
	for _, item := range catalogo {
		catRubroNorm := normalizarTextoComparacion(item.NombreRubro)
		if catRubroNorm != "" && (catRubroNorm == normRubro || strings.Contains(normRubro, catRubroNorm) || strings.Contains(catRubroNorm, normRubro)) {
			rubroCod = item.Rubro
			break
		}
	}

	// Fallback de Rubros estándar SIAF-MEF si el catálogo no tuviera coincidencia exacta
	if rubroCod == "" {
		switch {
		case strings.Contains(normRubro, "COMPENSACION MUNICIPAL") || strings.Contains(normRubro, "FONCOMUN"):
			rubroCod = "07"
		case strings.Contains(normRubro, "IMPUESTOS MUNICIPALES"):
			rubroCod = "08"
		case strings.Contains(normRubro, "DIRECTAMENTE RECAUDADOS"):
			rubroCod = "09"
		case strings.Contains(normRubro, "CANON Y SOBRECANON") || strings.Contains(normRubro, "REGALIAS"):
			rubroCod = "18"
		case strings.Contains(normRubro, "DONACIONES Y TRANSFERENCIAS"):
			rubroCod = "13"
		case strings.Contains(normRubro, "OPERACIONES OFICIALES DE CREDITO"):
			rubroCod = "19"
		case strings.Contains(normRubro, "RECURSOS ORDINARIOS"):
			rubroCod = "00"
		}
	}

	// 2. Intentar identificar Tipo de Recurso (TR) dentro del Rubro identificado
	// Paso 2a: Coincidencia exacta con nombre completo en catálogo
	for _, item := range catalogo {
		if rubroCod != "" && item.Rubro != rubroCod {
			continue
		}
		catTRNorm := normalizarTextoComparacion(item.NombreRecursoMEF)
		if catTRNorm != "" && catTRNorm == normTR {
			if rubroCod == "" {
				rubroCod = item.Rubro
			}
			trCod = item.TipoRecurso
			return rubroCod, trCod
		}
	}

	// Paso 2b: Coincidencia quitando prefijo "SUB CUENTA - " en ambos lados
	for _, item := range catalogo {
		if rubroCod != "" && item.Rubro != rubroCod {
			continue
		}
		catTRSinPref := limpiarPrefijoSubCuenta(item.NombreRecursoMEF)
		if catTRSinPref != "" && catTRSinPref == normTRSinPrefijo {
			if rubroCod == "" {
				rubroCod = item.Rubro
			}
			trCod = item.TipoRecurso
			return rubroCod, trCod
		}
	}

	// Paso 2c: Coincidencia por contención (priorizando el nombre de catálogo más largo/específico)
	mejorLargo := 0
	for _, item := range catalogo {
		if rubroCod != "" && item.Rubro != rubroCod {
			continue
		}
		catTRSinPref := limpiarPrefijoSubCuenta(item.NombreRecursoMEF)
		if catTRSinPref == "" {
			continue
		}
		if strings.Contains(normTRSinPrefijo, catTRSinPref) || strings.Contains(catTRSinPref, normTRSinPrefijo) {
			if len(catTRSinPref) > mejorLargo {
				mejorLargo = len(catTRSinPref)
				trCod = item.TipoRecurso
				if rubroCod == "" {
					rubroCod = item.Rubro
				}
			}
		}
	}

	return rubroCod, trCod
}

// InferirConceptoDesdeClasificadorSIAF determina si un clasificador de ingreso del Formato B corresponde a 'INTERESES' o 'ASIGNACION'
func InferirConceptoDesdeClasificadorSIAF(clasificador string) string {
	c := NormalizarClasificadorSIAF(clasificador)
	if strings.HasPrefix(c, "1.5.1") {
		return "INTERESES"
	}
	return "ASIGNACION"
}
