package presupuesto

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strconv"
	"unicode/utf16"

	"github.com/richardlehane/mscfb"
)

const (
	biffRecBOF        = 0x0809
	biffRecEOF        = 0x000A
	biffRecBoundSheet = 0x0085
	biffRecSST        = 0x00FC
	biffRecContinue   = 0x003C
	biffRecLabelSST   = 0x00FD
	biffRecLabel      = 0x0204
	biffRecRString    = 0x00D6
	biffRecNumber     = 0x0203
	biffRecRK         = 0x027E
	biffRecMulRK      = 0x00BD
	biffRecFormula    = 0x0006
	biffRecFormulaOld = 0x0406
	biffRecString     = 0x0207
)

type hojaExtraida struct {
	Nombre string
	Filas  [][]string
}

type biffRecord struct {
	ID   uint16
	Data []byte
}

// leerHojasXLS lee un archivo binario Excel 97-2003 (.xls, OLE2 Compound Document / BIFF8)
// y devuelve sus hojas de cálculo con sus filas y columnas como texto.
func leerHojasXLS(data []byte) ([]hojaExtraida, error) {
	doc, err := mscfb.New(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("error abriendo contenedor OLE2 (.xls): %w", err)
	}

	var wbBytes []byte
	for entry, err := doc.Next(); err == nil; entry, err = doc.Next() {
		if entry.Name == "Workbook" || entry.Name == "Book" {
			wbBytes, err = io.ReadAll(entry)
			if err != nil {
				return nil, fmt.Errorf("error leyendo stream Workbook (.xls): %w", err)
			}
			break
		}
	}

	if len(wbBytes) == 0 {
		return nil, fmt.Errorf("el archivo .xls no contiene un stream 'Workbook' o 'Book' válido")
	}

	return parsearStreamBIFF8(wbBytes)
}

func parsearStreamBIFF8(wb []byte) ([]hojaExtraida, error) {
	var records []biffRecord
	pos := 0
	for pos+4 <= len(wb) {
		recID := binary.LittleEndian.Uint16(wb[pos : pos+2])
		recLen := int(binary.LittleEndian.Uint16(wb[pos+2 : pos+4]))
		pos += 4
		if pos+recLen > len(wb) {
			recLen = len(wb) - pos
		}
		records = append(records, biffRecord{
			ID:   recID,
			Data: wb[pos : pos+recLen],
		})
		pos += recLen
	}

	// 1. Extraer nombres de hojas (BOUNDSHEET) y tabla de cadenas compartidas (SST + CONTINUE)
	var sheetNames []string
	var sst []string

	for i := 0; i < len(records); i++ {
		rec := records[i]
		switch rec.ID {
		case biffRecBoundSheet:
			name := parsearBoundSheetName(rec.Data)
			sheetNames = append(sheetNames, name)
		case biffRecSST:
			chunks := [][]byte{rec.Data}
			for i+1 < len(records) && records[i+1].ID == biffRecContinue {
				i++
				chunks = append(chunks, records[i].Data)
			}
			sst = parsearSST(chunks)
		}
	}

	// 2. Recorrer substreams de hojas (BOF tipo 0x0010 = Worksheet)
	var hojas []hojaExtraida
	sheetIdx := 0

	for i := 0; i < len(records); i++ {
		rec := records[i]
		if rec.ID != biffRecBOF || len(rec.Data) < 4 {
			continue
		}
		substreamType := binary.LittleEndian.Uint16(rec.Data[2:4])
		if substreamType != 0x0010 { // 0x0010 = Worksheet
			continue
		}

		sheetName := fmt.Sprintf("Sheet%d", sheetIdx+1)
		if sheetIdx < len(sheetNames) && sheetNames[sheetIdx] != "" {
			sheetName = sheetNames[sheetIdx]
		}
		sheetIdx++

		cells := make(map[int]map[int]string)
		maxRow := -1
		maxCol := -1

		setCell := func(r, c int, val string) {
			if r < 0 || c < 0 {
				return
			}
			rowMap, ok := cells[r]
			if !ok {
				rowMap = make(map[int]string)
				cells[r] = rowMap
			}
			rowMap[c] = val
			if r > maxRow {
				maxRow = r
			}
			if c > maxCol {
				maxCol = c
			}
		}

		lastFormulaRow := -1
		lastFormulaCol := -1
		expectingFormulaString := false

		for i++; i < len(records); i++ {
			r := records[i]
			if r.ID == biffRecEOF {
				break
			}

			switch r.ID {
			case biffRecLabelSST:
				if len(r.Data) >= 10 {
					row := int(binary.LittleEndian.Uint16(r.Data[0:2]))
					col := int(binary.LittleEndian.Uint16(r.Data[2:4]))
					sstIdx := int(binary.LittleEndian.Uint32(r.Data[6:10]))
					if sstIdx >= 0 && sstIdx < len(sst) {
						setCell(row, col, sst[sstIdx])
					}
				}
			case biffRecLabel, biffRecRString:
				if len(r.Data) >= 8 {
					row := int(binary.LittleEndian.Uint16(r.Data[0:2]))
					col := int(binary.LittleEndian.Uint16(r.Data[2:4]))
					str := parsearShortXLUnicodeString(r.Data[6:], true)
					setCell(row, col, str)
				}
			case biffRecNumber:
				if len(r.Data) >= 14 {
					row := int(binary.LittleEndian.Uint16(r.Data[0:2]))
					col := int(binary.LittleEndian.Uint16(r.Data[2:4]))
					bits := binary.LittleEndian.Uint64(r.Data[6:14])
					val := math.Float64frombits(bits)
					setCell(row, col, formatearNumeroBIFF8(val))
				}
			case biffRecRK:
				if len(r.Data) >= 10 {
					row := int(binary.LittleEndian.Uint16(r.Data[0:2]))
					col := int(binary.LittleEndian.Uint16(r.Data[2:4]))
					rk := binary.LittleEndian.Uint32(r.Data[6:10])
					val := decodificarRK(rk)
					setCell(row, col, formatearNumeroBIFF8(val))
				}
			case biffRecMulRK:
				// row (2), firstCol (2), array of [xf(2), rk(4)], lastCol (2)
				if len(r.Data) >= 10 {
					row := int(binary.LittleEndian.Uint16(r.Data[0:2]))
					firstCol := int(binary.LittleEndian.Uint16(r.Data[2:4]))
					lastCol := int(binary.LittleEndian.Uint16(r.Data[len(r.Data)-2:]))
					offset := 4
					for col := firstCol; col <= lastCol && offset+6 <= len(r.Data)-2; col++ {
						rk := binary.LittleEndian.Uint32(r.Data[offset+2 : offset+6])
						val := decodificarRK(rk)
						setCell(row, col, formatearNumeroBIFF8(val))
						offset += 6
					}
				}
			case biffRecFormula, biffRecFormulaOld:
				if len(r.Data) >= 14 {
					row := int(binary.LittleEndian.Uint16(r.Data[0:2]))
					col := int(binary.LittleEndian.Uint16(r.Data[2:4]))
					resBytes := r.Data[6:14]
					// Si bytes 6 y 7 del resultado (offset 12..14) son 0xFFFF, no es un float IEEE
					if resBytes[6] == 0xFF && resBytes[7] == 0xFF {
						if resBytes[0] == 0x00 {
							// Resultado es cadena en el siguiente registro STRING (0x0207)
							lastFormulaRow = row
							lastFormulaCol = col
							expectingFormulaString = true
						}
					} else {
						bits := binary.LittleEndian.Uint64(resBytes)
						val := math.Float64frombits(bits)
						setCell(row, col, formatearNumeroBIFF8(val))
						expectingFormulaString = false
					}
				}
			case biffRecString:
				if expectingFormulaString && lastFormulaRow >= 0 && len(r.Data) >= 3 {
					str := parsearShortXLUnicodeString(r.Data, true)
					setCell(lastFormulaRow, lastFormulaCol, str)
					expectingFormulaString = false
				}
			}
		}

		var filas [][]string
		if maxRow >= 0 && maxCol >= 0 {
			filas = make([][]string, maxRow+1)
			for r := 0; r <= maxRow; r++ {
				if rowMap, ok := cells[r]; ok {
					fila := make([]string, maxCol+1)
					for c, v := range rowMap {
						fila[c] = v
					}
					filas[r] = fila
				}
			}
		}

		hojas = append(hojas, hojaExtraida{
			Nombre: sheetName,
			Filas:  filas,
		})
	}

	return hojas, nil
}

func decodificarRK(rk uint32) float64 {
	var val float64
	if (rk & 0x02) != 0 {
		// Entero con signo de 30 bits
		intVal := int32(rk) >> 2
		val = float64(intVal)
	} else {
		// Los 34 bits altos de un float64 IEEE 754
		bits := uint64(rk&^uint32(0x03)) << 32
		val = math.Float64frombits(bits)
	}
	if (rk & 0x01) != 0 {
		val /= 100.0
	}
	return val
}

func formatearNumeroBIFF8(val float64) string {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return "0"
	}
	// Si es un entero exacto (ej. 2026, 301429, 1), formatear sin decimales para mantener códigos limpios
	if val == math.Trunc(val) && math.Abs(val) < 1e15 {
		return strconv.FormatInt(int64(val), 10)
	}
	return strconv.FormatFloat(val, 'f', -1, 64)
}

func parsearBoundSheetName(data []byte) string {
	// lbPlyPos (4 bytes), hsState (1 byte), dt (1 byte), cch (1 byte), flags (1 byte), chars...
	if len(data) < 8 {
		return ""
	}
	cch := int(data[6])
	flags := data[7]
	isUTF16 := (flags & 0x01) != 0
	buf := data[8:]
	if isUTF16 {
		if len(buf) < cch*2 {
			cch = len(buf) / 2
		}
		u16 := make([]uint16, cch)
		for i := 0; i < cch; i++ {
			u16[i] = binary.LittleEndian.Uint16(buf[i*2 : i*2+2])
		}
		return string(utf16.Decode(u16))
	}
	if len(buf) < cch {
		cch = len(buf)
	}
	runes := make([]rune, cch)
	for i := 0; i < cch; i++ {
		runes[i] = rune(buf[i])
	}
	return string(runes)
}

func parsearShortXLUnicodeString(data []byte, cchIs16Bit bool) string {
	if len(data) < 2 {
		return ""
	}
	var cch int
	var pos int
	if cchIs16Bit {
		if len(data) < 3 {
			return ""
		}
		cch = int(binary.LittleEndian.Uint16(data[0:2]))
		pos = 2
	} else {
		cch = int(data[0])
		pos = 1
	}
	flags := data[pos]
	pos++

	if (flags & 0x08) != 0 { // RichText runs count
		if pos+2 <= len(data) {
			pos += 2
		}
	}
	if (flags & 0x04) != 0 { // Extended phonetic data size
		if pos+4 <= len(data) {
			pos += 4
		}
	}

	isUTF16 := (flags & 0x01) != 0
	if isUTF16 {
		avail := (len(data) - pos) / 2
		if cch > avail {
			cch = avail
		}
		u16 := make([]uint16, cch)
		for i := 0; i < cch; i++ {
			u16[i] = binary.LittleEndian.Uint16(data[pos+i*2 : pos+i*2+2])
		}
		return string(utf16.Decode(u16))
	}

	avail := len(data) - pos
	if cch > avail {
		cch = avail
	}
	runes := make([]rune, cch)
	for i := 0; i < cch; i++ {
		runes[i] = rune(data[pos+i])
	}
	return string(runes)
}

// sstReader maneja la lectura secuencial de la tabla SST de BIFF8 a través de límites de registros CONTINUE
type sstReader struct {
	chunks [][]byte
	cIdx   int
	offset int
}

func (sr *sstReader) hasMore() bool {
	for sr.cIdx < len(sr.chunks) {
		if sr.offset < len(sr.chunks[sr.cIdx]) {
			return true
		}
		sr.cIdx++
		sr.offset = 0
	}
	return false
}

func (sr *sstReader) remainingInCurrentChunk() int {
	if sr.cIdx >= len(sr.chunks) {
		return 0
	}
	return len(sr.chunks[sr.cIdx]) - sr.offset
}

func (sr *sstReader) advanceChunk() bool {
	sr.cIdx++
	sr.offset = 0
	return sr.cIdx < len(sr.chunks)
}

func (sr *sstReader) readByte() (byte, bool) {
	if !sr.hasMore() {
		return 0, false
	}
	b := sr.chunks[sr.cIdx][sr.offset]
	sr.offset++
	return b, true
}

func (sr *sstReader) readUint16() (uint16, bool) {
	b0, ok0 := sr.readByte()
	b1, ok1 := sr.readByte()
	if !ok0 || !ok1 {
		return 0, false
	}
	return uint16(b0) | (uint16(b1) << 8), true
}

func (sr *sstReader) readUint32() (uint32, bool) {
	w0, ok0 := sr.readUint16()
	w1, ok1 := sr.readUint16()
	if !ok0 || !ok1 {
		return 0, false
	}
	return uint32(w0) | (uint32(w1) << 16), true
}

func (sr *sstReader) skipBytes(n int) {
	for n > 0 && sr.hasMore() {
		rem := sr.remainingInCurrentChunk()
		if rem <= n {
			n -= rem
			sr.advanceChunk()
		} else {
			sr.offset += n
			n = 0
		}
	}
}

func parsearSST(chunks [][]byte) []string {
	if len(chunks) == 0 || len(chunks[0]) < 8 {
		return nil
	}
	uniqueCount := int(binary.LittleEndian.Uint32(chunks[0][4:8]))
	if uniqueCount <= 0 {
		return nil
	}

	sr := &sstReader{
		chunks: chunks,
		cIdx:   0,
		offset: 8,
	}

	result := make([]string, 0, uniqueCount)
	for sIdx := 0; sIdx < uniqueCount && sr.hasMore(); sIdx++ {
		cch16, ok := sr.readUint16()
		if !ok {
			break
		}
		flags, ok := sr.readByte()
		if !ok {
			break
		}

		isUTF16 := (flags & 0x01) != 0
		hasExt := (flags & 0x04) != 0
		hasRich := (flags & 0x08) != 0

		var richRuns int
		if hasRich {
			rt, ok := sr.readUint16()
			if !ok {
				break
			}
			richRuns = int(rt)
		}

		var extSize int
		if hasExt {
			sz, ok := sr.readUint32()
			if !ok {
				break
			}
			extSize = int(sz)
		}

		charsLeft := int(cch16)
		runes := make([]rune, 0, charsLeft)

		for charsLeft > 0 {
			if sr.remainingInCurrentChunk() == 0 {
				if !sr.advanceChunk() {
					break
				}
				// Al cruzar a un registro CONTINUE en medio de los caracteres de una cadena,
				// el primer byte del CONTINUE indica el nuevo flag de compresión (0x00 o 0x01)
				contFlag, ok := sr.readByte()
				if !ok {
					break
				}
				isUTF16 = (contFlag & 0x01) != 0
			}

			if isUTF16 {
				b0, ok0 := sr.readByte()
				b1, ok1 := sr.readByte()
				if !ok0 || !ok1 {
					break
				}
				u := uint16(b0) | (uint16(b1) << 8)
				runes = append(runes, rune(u))
			} else {
				b, ok := sr.readByte()
				if !ok {
					break
				}
				runes = append(runes, rune(b))
			}
			charsLeft--
		}

		if richRuns > 0 {
			sr.skipBytes(richRuns * 4)
		}
		if extSize > 0 {
			sr.skipBytes(extSize)
		}

		result = append(result, string(runes))
	}

	return result
}
