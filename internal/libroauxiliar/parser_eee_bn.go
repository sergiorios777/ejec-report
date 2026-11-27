package libroauxiliar

import (
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reFechaDDMMYYYY = regexp.MustCompile(`\b(\d{2})/(\d{2})/(\d{4})\b`)
	reEntidadCodigo = regexp.MustCompile(`\((\d{4,10})\)`)
	reSoloDigitos   = regexp.MustCompile(`\d+`)
)

// NormalizarChequeBN normaliza un número de cheque del Banco de la Nación a sus 8 dígitos base
// (el EEE BN reporta 8 dígitos como "80763793", mientras SIAF Formato A Doc.B 065 suele incluir un 9° dígito verificador como "807637939").
func NormalizarChequeBN(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// Si viene con prefijo "065-807637939", tomar la parte posterior al guión
	if idx := strings.LastIndex(s, "-"); idx >= 0 && idx+1 < len(s) {
		s = strings.TrimSpace(s[idx+1:])
	}
	// Quitar decimales ".0" de Excel
	if strings.HasSuffix(s, ".0") || strings.HasSuffix(s, ".00") {
		s = strings.Split(s, ".")[0]
	}
	digs := strings.Join(reSoloDigitos.FindAllString(s, -1), "")
	// Eliminar ceros a la izquierda si los hubiera
	digs = strings.TrimLeft(digs, "0")
	if len(digs) >= 8 {
		return digs[:8]
	}
	if len(digs) >= 6 {
		return digs
	}
	return ""
}

// NormalizarNumeroCuentaBN limpia y estandariza un número de cuenta corriente BN (solo dígitos).
func NormalizarNumeroCuentaBN(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasSuffix(s, ".0") || strings.HasSuffix(s, ".00") {
		s = strings.Split(s, ".")[0]
	}
	return strings.Join(reSoloDigitos.FindAllString(s, -1), "")
}

// parseFechaEEE convierte "DD/MM/YYYY" (o número serial de Excel) a (YYYY-MM-DD, ano, mes, dia, ok).
func parseFechaEEE(raw string) (string, string, int, int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", "", 0, 0, false
	}
	if m := reFechaDDMMYYYY.FindStringSubmatch(s); len(m) == 4 {
		d, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		y, _ := strconv.Atoi(m[3])
		if y >= 2000 && y <= 2100 && mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			return fmt.Sprintf("%04d-%02d-%02d", y, mo, d), fmt.Sprintf("%04d", y), mo, d, true
		}
	}
	// Formato ISO YYYY-MM-DD
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		y, e1 := strconv.Atoi(s[0:4])
		mo, e2 := strconv.Atoi(s[5:7])
		d, e3 := strconv.Atoi(s[8:10])
		if e1 == nil && e2 == nil && e3 == nil && y >= 2000 && y <= 2100 && mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			return fmt.Sprintf("%04d-%02d-%02d", y, mo, d), fmt.Sprintf("%04d", y), mo, d, true
		}
	}
	// Serial numérico de Excel (ej. 46023)
	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 30000 && f < 80000 {
		base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		dt := base.AddDate(0, 0, int(math.Floor(f)))
		return dt.Format("2006-01-02"), dt.Format("2006"), int(dt.Month()), dt.Day(), true
	}
	return "", "", 0, 0, false
}

// ProcesarArchivoEEEBN analiza un archivo .xls o .xlsx de "Estados Bancarios Electrónicos" del SIAFMIB (Banco de la Nación).
func ProcesarArchivoEEEBN(r io.Reader, nombreArchivo string) (*ResultadoParseoEEEBN, error) {
	filas, err := LeerFilasExcelUniversal(r)
	if err != nil {
		return nil, err
	}
	if len(filas) < 16 {
		return nil, fmt.Errorf("el archivo %q no tiene suficientes filas para ser un Estado Bancario Electrónico SIAFMIB (filas: %d)", nombreArchivo, len(filas))
	}

	res := &ResultadoParseoEEEBN{
		NombreArchivo: nombreArchivo,
	}

	// 1. Sección de cabecera (posiciones estándar SIAFMIB: G5, G8, G9, G10 + fallback por etiquetas)
	entidadRaw := getCellSafe(filas, 4, 6) // G5
	if entidadRaw == "" {
		entidadRaw = firstNonEmptyInRange(filas, 4, 5, 14)
	}
	ctaRaw := getCellSafe(filas, 7, 6) // G8
	if ctaRaw == "" {
		ctaRaw = firstNonEmptyInRange(filas, 7, 5, 11)
	}
	nomCtaRaw := getCellSafe(filas, 8, 6) // G9
	if nomCtaRaw == "" {
		nomCtaRaw = firstNonEmptyInRange(filas, 8, 5, 14)
	}
	periodoRaw := getCellSafe(filas, 9, 6) // G10
	if periodoRaw == "" {
		periodoRaw = firstNonEmptyInRange(filas, 9, 5, 14)
	}

	// Fallback buscando etiquetas en las primeras 14 filas
	for rIdx := 0; rIdx < 14 && rIdx < len(filas); rIdx++ {
		for cIdx := 0; cIdx < len(filas[rIdx]); cIdx++ {
			lbl := strings.ToLower(strings.TrimSpace(filas[rIdx][cIdx]))
			switch {
			case strings.HasPrefix(lbl, "entidad:") && entidadRaw == "":
				entidadRaw = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+10)
			case strings.Contains(lbl, "número de la") || strings.Contains(lbl, "numero de la"):
				if ctaRaw == "" {
					ctaRaw = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+6)
				}
			case strings.Contains(lbl, "nombre de la") && nomCtaRaw == "":
				nomCtaRaw = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+10)
			case strings.Contains(lbl, "estado de cuenta") && periodoRaw == "":
				periodoRaw = firstNonEmptyInRange(filas, rIdx, cIdx+1, cIdx+10)
			}
		}
	}

	res.Entidad = strings.TrimSpace(entidadRaw)
	if m := reEntidadCodigo.FindStringSubmatch(entidadRaw); len(m) == 2 {
		res.CodigoEntidad = m[1]
		res.Entidad = strings.TrimSpace(strings.ReplaceAll(entidadRaw, m[0], ""))
	}
	res.NumeroCuentaBN = NormalizarNumeroCuentaBN(ctaRaw)
	res.NombreCuentaBN = strings.TrimSpace(nomCtaRaw)
	res.PeriodoTexto = strings.TrimSpace(periodoRaw)

	// Extraer PeriodoDesde y PeriodoHasta desde G10 ("Del 01/01/2026 Al 23/11/2026")
	fechasPer := reFechaDDMMYYYY.FindAllString(res.PeriodoTexto, -1)
	if len(fechasPer) >= 1 {
		if iso, ano, _, _, ok := parseFechaEEE(fechasPer[0]); ok {
			res.PeriodoDesde = iso
			res.AnoEje = ano
		}
	}
	if len(fechasPer) >= 2 {
		if iso, ano, _, _, ok := parseFechaEEE(fechasPer[1]); ok {
			res.PeriodoHasta = iso
			if res.AnoEje == "" {
				res.AnoEje = ano
			}
		}
	}

	// 2. Localizar fila de encabezados de movimientos (por defecto fila 13 -> índice 12)
	headerIdx := 12
	colFecha, colTrans, colCod, colCargo, colAbono, colSaldo := 2, 5, 10, 12, 14, 16 // C, F, K, M, O, Q
	for rIdx := 8; rIdx < 20 && rIdx < len(filas); rIdx++ {
		fIdx, tIdx, cIdx, caIdx, abIdx, saIdx := -1, -1, -1, -1, -1, -1
		for c, val := range filas[rIdx] {
			norm := strings.ToLower(strings.TrimSpace(val))
			switch {
			case norm == "fecha":
				fIdx = c
			case norm == "transacción" || norm == "transaccion":
				tIdx = c
			case strings.Contains(norm, "codificaci") || strings.Contains(norm, "cheque"):
				cIdx = c
			case norm == "cargos" || norm == "cargo":
				caIdx = c
			case norm == "abonos" || norm == "abono":
				abIdx = c
			case norm == "saldo":
				saIdx = c
			}
		}
		if fIdx >= 0 && tIdx >= 0 && caIdx >= 0 && abIdx >= 0 {
			headerIdx = rIdx
			colFecha, colTrans = fIdx, tIdx
			if cIdx >= 0 {
				colCod = cIdx
			}
			colCargo, colAbono = caIdx, abIdx
			if saIdx >= 0 {
				colSaldo = saIdx
			}
			break
		}
	}

	// 3. Recorrer filas de movimientos desde headerIdx + 1 hasta fila TOTAL
	var sumaCargos, sumaAbonos float64
	orden := 0
	var minFecha, maxFecha string

	for rIdx := headerIdx + 1; rIdx < len(filas); rIdx++ {
		transRaw := getCellSafe(filas, rIdx, colTrans)
		if transRaw == "" {
			transRaw = firstNonEmptyInRange(filas, rIdx, colTrans-1, colTrans+2)
		}
		transUpper := strings.ToUpper(strings.TrimSpace(transRaw))

		// Detectar fila TOTAL (fin del extracto)
		if transUpper == "TOTAL" || strings.HasPrefix(transUpper, "TOTAL ") {
			cargoTot := firstNonEmptyInRange(filas, rIdx, colCargo-1, colCargo+1)
			abonoTot := firstNonEmptyInRange(filas, rIdx, colAbono-1, colAbono+1)
			saldoTot := firstNonEmptyInRange(filas, rIdx, colSaldo-1, colSaldo+1)
			res.TotalCargosArchivo = LimpiarMontoCUT(cargoTot)
			res.TotalAbonosArchivo = LimpiarMontoCUT(abonoTot)
			res.SaldoFinalArchivo = LimpiarMontoCUT(saldoTot)
			break
		}

		fechaRaw := getCellSafe(filas, rIdx, colFecha)
		if fechaRaw == "" {
			fechaRaw = firstNonEmptyInRange(filas, rIdx, colFecha-1, colFecha+1)
		}
		fechaISO, ano, mes, dia, okFecha := parseFechaEEE(fechaRaw)
		if !okFecha || transUpper == "" || transUpper == "TRANSACCIÓN" || transUpper == "TRANSACCION" {
			continue
		}

		codRaw := getCellSafe(filas, rIdx, colCod)
		if codRaw == "" {
			codRaw = firstNonEmptyInRange(filas, rIdx, colCod-1, colCod+1)
		}
		// Colapsar espacios múltiples solo en presentación si conviene, conservando código limpio
		codLimpio := strings.Join(strings.Fields(codRaw), " ")

		cargoStr := getCellSafe(filas, rIdx, colCargo)
		if cargoStr == "" {
			cargoStr = firstNonEmptyInRange(filas, rIdx, colCargo-1, colCargo+1)
		}
		abonoStr := getCellSafe(filas, rIdx, colAbono)
		if abonoStr == "" {
			abonoStr = firstNonEmptyInRange(filas, rIdx, colAbono-1, colAbono+1)
		}
		saldoStr := getCellSafe(filas, rIdx, colSaldo)
		if saldoStr == "" {
			saldoStr = firstNonEmptyInRange(filas, rIdx, colSaldo-1, colSaldo+1)
		}

		cargo := math.Abs(LimpiarMontoCUT(cargoStr))
		abono := math.Abs(LimpiarMontoCUT(abonoStr))
		saldo := LimpiarMontoCUT(saldoStr)

		esSaldoIni := strings.Contains(transUpper, "SALDO INICIAL")
		if esSaldoIni {
			res.TieneSaldoInicial = true
			res.SaldoInicial = saldo
			cargo = 0
			abono = 0
		} else {
			if cargo == 0 && abono == 0 {
				continue
			}
			orden++
			sumaCargos = math.Round((sumaCargos+cargo)*100) / 100
			sumaAbonos = math.Round((sumaAbonos+abono)*100) / 100
		}

		chequeNorm := ""
		if cargo > 0 && strings.Contains(transUpper, "CHEQUE") {
			chequeNorm = NormalizarChequeBN(codLimpio)
		}

		if res.AnoEje == "" {
			res.AnoEje = ano
		}
		if minFecha == "" || fechaISO < minFecha {
			minFecha = fechaISO
		}
		if maxFecha == "" || fechaISO > maxFecha {
			maxFecha = fechaISO
		}

		res.Items = append(res.Items, &MovimientoEEEBN{
			AnoEje:         ano,
			Mes:            mes,
			Dia:            dia,
			Fecha:          fechaISO,
			NumeroCuentaBN: res.NumeroCuentaBN,
			NombreCuentaBN: res.NombreCuentaBN,
			CodigoEntidad:  res.CodigoEntidad,
			Entidad:        res.Entidad,
			Transaccion:    strings.Join(strings.Fields(transRaw), " "),
			Codificacion:   codLimpio,
			ChequeNorm:     chequeNorm,
			Cargo:          cargo,
			Abono:          abono,
			Saldo:          saldo,
			EsSaldoInicial: esSaldoIni,
			OrdenArchivo:   orden,
			PeriodoDesde:   res.PeriodoDesde,
			PeriodoHasta:   res.PeriodoHasta,
			NombreArchivo:  nombreArchivo,
		})
	}

	if len(res.Items) == 0 {
		return nil, fmt.Errorf("no se encontraron movimientos bancarios válidos en %q", nombreArchivo)
	}

	if res.PeriodoDesde == "" {
		res.PeriodoDesde = minFecha
	}
	if res.PeriodoHasta == "" {
		res.PeriodoHasta = maxFecha
	}
	for _, it := range res.Items {
		if it.PeriodoDesde == "" {
			it.PeriodoDesde = res.PeriodoDesde
		}
		if it.PeriodoHasta == "" {
			it.PeriodoHasta = res.PeriodoHasta
		}
	}

	res.TotalMovimientos = orden
	res.TotalCargosCalc = sumaCargos
	res.TotalAbonosCalc = sumaAbonos
	res.SaldoFinalCalc = math.Round((res.SaldoInicial+sumaAbonos-sumaCargos)*100) / 100
	res.CuadraControl = math.Abs(res.TotalCargosCalc-res.TotalCargosArchivo) < 0.02 &&
		math.Abs(res.TotalAbonosCalc-res.TotalAbonosArchivo) < 0.02

	return res, nil
}
