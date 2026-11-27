package db

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"ejec-report/internal/ingresos"
	"ejec-report/internal/libroauxiliar"
)

// esAbonoInteresEEEBN identifica si un abono del Estado Bancario Electrónico BN corresponde a intereses acreedores
func esAbonoInteresEEEBN(transaccion, codificacion string) bool {
	tr := strings.ToUpper(strings.TrimSpace(transaccion))
	cod := strings.ToUpper(strings.TrimSpace(codificacion))
	return strings.Contains(tr, "INTERES") || strings.Contains(tr, "INTERÉS") ||
		strings.HasPrefix(cod, "INT/") || strings.HasPrefix(cod, "INT ")
}

type candidatoTrasladoYG struct {
	rubro string
	fecha string
	t     time.Time
	monto float64
	usado bool
}

type registroTechoAsignacion struct {
	id          int64
	rubro       string
	mes         int
	fecha       string
	t           time.Time
	monto       float64
	esTrasladoYG bool
}

func parseFechaISOSegura(s string) time.Time {
	t, _ := time.Parse("2006-01-02", strings.TrimSpace(s))
	return t
}

func diffDiasCalendario(tPosterior, tAnterior time.Time) int {
	if tPosterior.IsZero() || tAnterior.IsZero() {
		return 9999
	}
	return int(math.Round(tPosterior.Sub(tAnterior).Hours() / 24.0))
}

func buscarSubconjuntoSumaExacta(elig []int, cands []*candidatoTrasladoYG, target float64, maxK int) []int {
	if target <= 0 || len(elig) == 0 {
		return nil
	}
	// Limitar candidatos elegibles a los 24 más cercanos en fecha para garantizar tiempo O(1)
	if len(elig) > 24 {
		elig = elig[:24]
	}
	for k := 1; k <= maxK && k <= len(elig); k++ {
		var hallado []int
		var dfs func(start, rem int, sum float64, cur []int) bool
		dfs = func(start, rem int, sum float64, cur []int) bool {
			if rem == 0 {
				if math.Abs(sum-target) < 0.01 {
					hallado = append([]int{}, cur...)
					return true
				}
				return false
			}
			for i := start; i <= len(elig)-rem; i++ {
				idx := elig[i]
				if cands[idx].monto <= 0 {
					continue
				}
				ns := sum + cands[idx].monto
				if ns > target+0.01 {
					continue
				}
				if dfs(i+1, rem-1, ns, append(cur, idx)) {
					return true
				}
			}
			return false
		}
		if dfs(0, k, 0, nil) {
			return hallado
		}
	}
	return nil
}

// marcarTechosCorrespondientesAYG identifica qué registros 'ASIGNACION' de cut_techos_financieros
// provienen de traslados YG desde cuentas recaudadoras BN (1-a-1 o agrupados en 2..4 cheques/operaciones YG)
// para evitar duplicarlos con los abonos ya registrados en eee_movimientos_bn.
func marcarTechosCorrespondientesAYG(techos []*registroTechoAsignacion, cands []*candidatoTrasladoYG) {
	if len(techos) == 0 || len(cands) == 0 {
		return
	}

	// Pasada 1: Coincidencia exacta 1 a 1 en el mismo Rubro priorizando menor distancia en días [-3, +25]
	for _, tc := range techos {
		if tc.esTrasladoYG || tc.monto <= 0 {
			continue
		}
		bestIdx := -1
		bestAbs := 9999
		for i, c := range cands {
			if c.usado || c.rubro != tc.rubro || c.monto <= 0 {
				continue
			}
			if math.Abs(tc.monto-c.monto) < 0.01 {
				d := diffDiasCalendario(tc.t, c.t)
				if d >= -3 && d <= 25 {
					absD := d
					if absD < 0 {
						absD = -absD
					}
					if absD < bestAbs {
						bestAbs = absD
						bestIdx = i
					}
				}
			}
		}
		if bestIdx >= 0 {
			cands[bestIdx].usado = true
			tc.esTrasladoYG = true
		}
	}

	// Pasada 2: Suma exacta de 2 a 4 cheques/YG del mismo Rubro dentro de la ventana [-3, +25] días
	for _, tc := range techos {
		if tc.esTrasladoYG || tc.monto <= 0 {
			continue
		}
		var elig []int
		for i, c := range cands {
			if !c.usado && c.rubro == tc.rubro && c.monto > 0 && c.monto <= tc.monto+0.01 {
				d := diffDiasCalendario(tc.t, c.t)
				if d >= -3 && d <= 25 {
					elig = append(elig, i)
				}
			}
		}
		sort.SliceStable(elig, func(a, b int) bool {
			da := int(math.Abs(float64(diffDiasCalendario(tc.t, cands[elig[a]].t))))
			db := int(math.Abs(float64(diffDiasCalendario(tc.t, cands[elig[b]].t))))
			return da < db
		})
		if matched := buscarSubconjuntoSumaExacta(elig, cands, tc.monto, 4); len(matched) > 0 {
			for _, idx := range matched {
				cands[idx].usado = true
			}
			tc.esTrasladoYG = true
		}
	}

	// Pasada 3: Traslados cruzados entre Rubros 08 <-> 09 (1 a 4 cheques/YG en ventana estrecha [-2, +15] días)
	for _, tc := range techos {
		if tc.esTrasladoYG || tc.monto <= 0 {
			continue
		}
		var elig []int
		for i, c := range cands {
			if !c.usado && c.monto > 0 && c.monto <= tc.monto+0.01 {
				d := diffDiasCalendario(tc.t, c.t)
				if d >= -2 && d <= 15 {
					elig = append(elig, i)
				}
			}
		}
		sort.SliceStable(elig, func(a, b int) bool {
			da := int(math.Abs(float64(diffDiasCalendario(tc.t, cands[elig[a]].t))))
			db := int(math.Abs(float64(diffDiasCalendario(tc.t, cands[elig[b]].t))))
			return da < db
		})
		if matched := buscarSubconjuntoSumaExacta(elig, cands, tc.monto, 4); len(matched) > 0 {
			for _, idx := range matched {
				cands[idx].usado = true
			}
			tc.esTrasladoYG = true
		}
	}
}

func separarCodigoCuentaSIAF(cuentaSIAF string) (string, string, string) {
	partes := strings.Split(strings.TrimSpace(cuentaSIAF), "-")
	if len(partes) == 3 {
		return strings.TrimSpace(partes[0]), strings.TrimSpace(partes[1]), strings.TrimSpace(partes[2])
	}
	return "", "", ""
}

func calcularDistribucionMonto(monto float64, pctCte, pctCap, pctDeuda float64) (float64, float64, float64) {
	sumaPct := pctCte + pctCap + pctDeuda
	mCte := math.Round(monto*(pctCte/100.0)*100) / 100
	mDeuda := math.Round(monto*(pctDeuda/100.0)*100) / 100
	var mCap float64
	if pctCap > 0 && math.Abs(sumaPct-100.0) < 0.01 {
		mCap = math.Round((monto-mCte-mDeuda)*100) / 100
	} else {
		mCap = math.Round(monto*(pctCap/100.0)*100) / 100
		if pctDeuda > 0 && pctCap == 0 && math.Abs(sumaPct-100.0) < 0.01 {
			mDeuda = math.Round((monto-mCte)*100) / 100
		}
	}
	return mCte, mCap, mDeuda
}

func (r *Repository) resolverAnoMigracionBNCUT(ctx context.Context, anoSolicitado string) (string, []string) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT ano_eje FROM (
			SELECT ano_eje FROM eee_movimientos_bn WHERE rubro IN ('08', '09') AND ano_eje != ''
			UNION
			SELECT ano_eje FROM cut_techos_financieros WHERE rubro IN ('08', '09') AND ano_eje != ''
			UNION
			SELECT ano_eje FROM ingresos_municipales WHERE rubro IN ('08', '09') AND ano_eje != ''
		)
		ORDER BY ano_eje DESC
	`)
	var anos []string
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var a string
			if err := rows.Scan(&a); err == nil && strings.TrimSpace(a) != "" {
				anos = append(anos, strings.TrimSpace(a))
			}
		}
	}
	if len(anos) == 0 {
		anos = []string{"2026"}
	}

	ano := strings.TrimSpace(anoSolicitado)
	if ano == "" || strings.EqualFold(ano, "todos") {
		var maxFuente sql.NullString
		_ = r.db.QueryRowContext(ctx, `
			SELECT MAX(ano_eje) FROM (
				SELECT MAX(ano_eje) AS ano_eje FROM eee_movimientos_bn WHERE rubro IN ('08', '09')
				UNION ALL
				SELECT MAX(ano_eje) AS ano_eje FROM cut_techos_financieros WHERE rubro IN ('08', '09')
			)
		`).Scan(&maxFuente)
		if maxFuente.Valid && strings.TrimSpace(maxFuente.String) != "" {
			ano = strings.TrimSpace(maxFuente.String)
		} else {
			ano = anos[0]
		}
	}

	tieneAno := false
	for _, a := range anos {
		if a == ano {
			tieneAno = true
			break
		}
	}
	if !tieneAno {
		anos = append([]string{ano}, anos...)
	}
	return ano, anos
}

// PrevisualizarMigracionIngresosBNCUT calcula el consolidado mensual de ingresos para los Rubros 08 y 09
// desde Estados Bancarios Electrónicos BN (eee_movimientos_bn) y Techos Financieros CUT (cut_techos_financieros),
// distinguiendo Intereses ('I') de los demás ingresos ('A') y convirtiendo todo al Tipo de Recurso '7' en fuente 'propia'.
func (r *Repository) PrevisualizarMigracionIngresosBNCUT(
	ctx context.Context,
	anoSolicitado string,
	modo string,
	incluirCeros bool,
) (*ingresos.PreviewMigracionBNCUT, error) {
	ano, anosDisp := r.resolverAnoMigracionBNCUT(ctx, anoSolicitado)
	modoNorm := ingresos.NormalizarModoMigracionBNCUT(modo)

	preview := &ingresos.PreviewMigracionBNCUT{
		AnoEje:          ano,
		AnosDisponibles: anosDisp,
		Modo:            modoNorm,
		ModoDescripcion: ingresos.DescripcionModoMigracionBNCUT(modoNorm),
		IncluirCeros:    incluirCeros,
		Filas:           make([]*ingresos.FilaPreviewMigracionBNCUT, 0),
		ItemsPropuestos: make([]*ingresos.IngresoItem, 0),
	}

	// 1. Obtener mapa de cuentas BN/CUT, catálogo MEF y reglas de distribución
	cuentasMapa, _ := r.ObtenerMapaCuentasEEEBN(ctx)
	mapaCtaPorRB := make(map[string]*libroauxiliar.MapaCuentaEEEBN)
	for _, m := range cuentasMapa {
		if m.Rubro != "" {
			mapaCtaPorRB[m.Rubro] = m
		}
	}

	catList, _, _ := r.ObtenerCatalogoRecursos(ctx)
	recursoMEFPorRB := map[string]string{
		"08": "729",
		"09": "516",
	}
	nombreRubroPorRB := map[string]string{
		"08": "IMPUESTOS MUNICIPALES",
		"09": "RECURSOS DIRECTAMENTE RECAUDADOS",
	}
	for _, c := range catList {
		if (c.Rubro == "08" || c.Rubro == "09") && c.TipoRecurso == "7" {
			if c.RecursoMEF != "" {
				recursoMEFPorRB[c.Rubro] = c.RecursoMEF
			}
			if c.NombreRubro != "" {
				nombreRubroPorRB[c.Rubro] = c.NombreRubro
			}
		}
	}

	_, reglasMapa, _ := r.ObtenerReglasDistribucion(ctx)

	type mesAcum struct {
		tieneEEE     bool
		tieneCUT     bool
		bnAsig       float64
		bnInt        float64
		cutAsigBruta float64
		cutAsigNeta  float64
		cutInt       float64
		ygExcluido   float64
		numCtaBN     string
	}
	datos := map[string]*[12]mesAcum{
		"08": {},
		"09": {},
	}

	// 2. Leer movimientos EEE BN (abonos y cheques pagadores) del año seleccionado
	var chequesEEE []*candidatoTrasladoYG
	rowsEEE, err := r.db.QueryContext(ctx, `
		SELECT rubro, mes, fecha, numero_cuenta_bn, transaccion, codificacion, cargo, abono
		FROM eee_movimientos_bn
		WHERE ano_eje = ? AND rubro IN ('08', '09') AND es_saldo_inicial = 0
		ORDER BY fecha ASC, orden_archivo ASC, id ASC
	`, ano)
	if err != nil {
		return nil, fmt.Errorf("error consultando movimientos EEE BN: %w", err)
	}
	for rowsEEE.Next() {
		var rb, fecha, numBN, trans, cod string
		var mes int
		var cargo, abono float64
		if err := rowsEEE.Scan(&rb, &mes, &fecha, &numBN, &trans, &cod, &cargo, &abono); err != nil {
			rowsEEE.Close()
			return nil, err
		}
		arr, ok := datos[rb]
		if !ok || mes < 1 || mes > 12 {
			continue
		}
		preview.TieneDatosEEEBN = true
		slot := &arr[mes-1]
		slot.tieneEEE = true
		if slot.numCtaBN == "" && numBN != "" {
			slot.numCtaBN = numBN
		}
		if abono > 0 {
			if esAbonoInteresEEEBN(trans, cod) {
				slot.bnInt = math.Round((slot.bnInt+abono)*100) / 100
			} else {
				slot.bnAsig = math.Round((slot.bnAsig+abono)*100) / 100
			}
		}
		if cargo > 0 && strings.Contains(strings.ToUpper(trans), "CHEQUE") {
			chequesEEE = append(chequesEEE, &candidatoTrasladoYG{
				rubro: rb,
				fecha: fecha,
				t:     parseFechaISOSegura(fecha),
				monto: math.Round(cargo*100) / 100,
			})
		}
	}
	rowsEEE.Close()

	// 3. Leer Techos Financieros CUT del año seleccionado
	var techosAsig []*registroTechoAsignacion
	rowsCUT, err := r.db.QueryContext(ctx, `
		SELECT id, rubro, mes, fecha, UPPER(TRIM(concepto)), monto
		FROM cut_techos_financieros
		WHERE ano_eje = ? AND rubro IN ('08', '09')
		ORDER BY fecha ASC, id ASC
	`, ano)
	if err != nil {
		return nil, fmt.Errorf("error consultando Techos Financieros CUT: %w", err)
	}
	for rowsCUT.Next() {
		var id int64
		var rb, fecha, concepto string
		var mes int
		var monto float64
		if err := rowsCUT.Scan(&id, &rb, &mes, &fecha, &concepto, &monto); err != nil {
			rowsCUT.Close()
			return nil, err
		}
		arr, ok := datos[rb]
		if !ok || mes < 1 || mes > 12 {
			continue
		}
		preview.TieneDatosTechosCUT = true
		slot := &arr[mes-1]
		slot.tieneCUT = true
		if strings.Contains(concepto, "INTERES") {
			slot.cutInt = math.Round((slot.cutInt+monto)*100) / 100
		} else {
			slot.cutAsigBruta = math.Round((slot.cutAsigBruta+monto)*100) / 100
			techosAsig = append(techosAsig, &registroTechoAsignacion{
				id:    id,
				rubro: rb,
				mes:   mes,
				fecha: fecha,
				t:     parseFechaISOSegura(fecha),
				monto: math.Round(monto*100) / 100,
			})
		}
	}
	rowsCUT.Close()

	// 4. Descontar traslados YG en ASIGNACION CUT para evitar doble conteo con abonos BN
	marcarTechosCorrespondientesAYG(techosAsig, chequesEEE)

	// Respaldo secundario: cruzar techos aún pendientes contra expedientes YG en Formato B (útil si falta algún mes de EEE BN)
	rowsYG, errYG := r.db.QueryContext(ctx, `
		SELECT rubro, fecha_doc_b, ROUND(SUM(monto), 2)
		FROM libro_auxiliar_movimientos
		WHERE ano_eje = ? AND rubro IN ('08', '09')
		  AND fuente = 'formato_b' AND es_saldo_balance = 0
		  AND bnc = '999' AND UPPER(tipo_operacion) = 'YG'
		  AND UPPER(COALESCE(NULLIF(TRIM(est_registro), ''), 'A')) IN ('A', 'X')
		GROUP BY rubro, fecha_doc_b, expediente
		HAVING ABS(SUM(monto)) > 0.009
		ORDER BY fecha_doc_b ASC, expediente ASC
	`, ano)
	if errYG == nil {
		var candsSIAF []*candidatoTrasladoYG
		for rowsYG.Next() {
			var rb, fDoc string
			var m float64
			if err := rowsYG.Scan(&rb, &fDoc, &m); err == nil && m > 0 {
				preview.TieneDatosFormatoBSIAF = true
				tDoc := parseFechaISOSegura(fDoc)
				// Omitir si ya fue cubierto por un cheque EEE BN usado cercano en fecha y mismo monto
				yaCubierto := false
				for _, ch := range chequesEEE {
					if ch.usado && math.Abs(ch.monto-m) < 0.01 {
						d := diffDiasCalendario(ch.t, tDoc)
						if d >= -5 && d <= 20 {
							yaCubierto = true
							break
						}
					}
				}
				if !yaCubierto {
					candsSIAF = append(candsSIAF, &candidatoTrasladoYG{
						rubro: rb,
						fecha: fDoc,
						t:     tDoc,
						monto: m,
					})
				}
			}
		}
		rowsYG.Close()
		if len(candsSIAF) > 0 {
			marcarTechosCorrespondientesAYG(techosAsig, candsSIAF)
		}
	}

	for _, tc := range techosAsig {
		slot := &datos[tc.rubro][tc.mes-1]
		if tc.esTrasladoYG {
			slot.ygExcluido = math.Round((slot.ygExcluido+tc.monto)*100) / 100
		} else {
			slot.cutAsigNeta = math.Round((slot.cutAsigNeta+tc.monto)*100) / 100
		}
	}

	// 5. Construir filas de vista previa e IngresoItems propuestos (4 combinaciones por mes/rubro: BN-A, BN-I, CUT-A, CUT-I -> TR 7)
	for _, rb := range []string{"08", "09"} {
		arr := datos[rb]
		mCta := mapaCtaPorRB[rb]

		numBNDefault := ""
		ctaSIAFBN := ""
		ctaSIAFCUT := ""
		if mCta != nil {
			numBNDefault = mCta.NumeroCuentaBN
			ctaSIAFBN = mCta.CuentaSIAFBN
			ctaSIAFCUT = mCta.CuentaSIAFCUT
		}
		anoCtaBN, bncBN, ctaBN := separarCodigoCuentaSIAF(ctaSIAFBN)
		anoCtaCUT, bncCUT, ctaCUT := separarCodigoCuentaSIAF(ctaSIAFCUT)

		pctCte, pctCap, pctDeuda := 100.0, 0.0, 0.0
		if reg := reglasMapa[fmt.Sprintf("%s_7", rb)]; reg != nil {
			pctCte = reg.PorcentajeCorriente
			pctCap = reg.PorcentajeCapital
			pctDeuda = reg.PorcentajeDeuda
		}
		recursoMEF := recursoMEFPorRB[rb]

		for mIdx := 0; mIdx < 12; mIdx++ {
			mes := mIdx + 1
			slot := arr[mIdx]

			var mBNA, mBNI, mCUTA, mCUTI, ygExc float64
			tieneDatoSegunModo := false

			switch modoNorm {
			case ingresos.ModoMigracionSoloTechosCUT:
				tieneDatoSegunModo = slot.tieneCUT
				mCUTA = slot.cutAsigBruta
				mCUTI = slot.cutInt
			case ingresos.ModoMigracionEEEBNYCutInt:
				tieneDatoSegunModo = slot.tieneEEE || (slot.tieneCUT && math.Abs(slot.cutInt) >= 0.005)
				mBNA = slot.bnAsig
				mBNI = slot.bnInt
				mCUTA = 0
				mCUTI = slot.cutInt
				ygExc = slot.cutAsigBruta
			default: // ModoMigracionConsolidadoSinYG (Opción A + C)
				tieneDatoSegunModo = slot.tieneEEE || slot.tieneCUT
				mBNA = slot.bnAsig
				mBNI = slot.bnInt
				mCUTA = slot.cutAsigNeta
				mCUTI = slot.cutInt
				ygExc = slot.ygExcluido
			}

			if !tieneDatoSegunModo {
				continue
			}

			numBN := slot.numCtaBN
			if numBN == "" {
				numBN = numBNDefault
			}
			etiquetaBN := "EEE BN"
			if numBN != "" {
				etiquetaBN = fmt.Sprintf("EEE BN %s", numBN)
			}
			etiquetaCUTAsig := "Techos CUT - Depósitos Directos (TR 7)"
			if modoNorm == ingresos.ModoMigracionSoloTechosCUT {
				etiquetaCUTAsig = "Techos CUT - Asignación (TR 7)"
			}

			cuatroSlots := []struct {
				origen   string
				tipo     string
				monto    float64
				nomCta   string
				anoCta   string
				bnc      string
				cta      string
				habilita bool
			}{
				{
					origen:   "BN",
					tipo:     "A",
					monto:    mBNA,
					nomCta:   etiquetaBN + " (Recaudación)",
					anoCta:   anoCtaBN,
					bnc:      bncBN,
					cta:      ctaBN,
					habilita: modoNorm != ingresos.ModoMigracionSoloTechosCUT,
				},
				{
					origen:   "BN",
					tipo:     "I",
					monto:    mBNI,
					nomCta:   etiquetaBN + " (Intereses)",
					anoCta:   anoCtaBN,
					bnc:      bncBN,
					cta:      ctaBN,
					habilita: modoNorm != ingresos.ModoMigracionSoloTechosCUT,
				},
				{
					origen:   "CUT",
					tipo:     "A",
					monto:    mCUTA,
					nomCta:   etiquetaCUTAsig,
					anoCta:   anoCtaCUT,
					bnc:      bncCUT,
					cta:      ctaCUT,
					habilita: modoNorm != ingresos.ModoMigracionEEEBNYCutInt,
				},
				{
					origen:   "CUT",
					tipo:     "I",
					monto:    mCUTI,
					nomCta:   "Techos CUT - Intereses (TR 7)",
					anoCta:   anoCtaCUT,
					bnc:      bncCUT,
					cta:      ctaCUT,
					habilita: true,
				},
			}

			filasMes := 0
			for _, cs := range cuatroSlots {
				if !cs.habilita {
					continue
				}
				if math.Abs(cs.monto) < 0.005 && !incluirCeros {
					continue
				}
				mAcred := math.Round(cs.monto*100) / 100
				mCte, mCap, mDeuda := calcularDistribucionMonto(mAcred, pctCte, pctCap, pctDeuda)
				preview.ItemsPropuestos = append(preview.ItemsPropuestos, &ingresos.IngresoItem{
					AnoEje:              ano,
					Mes:                 mes,
					TipoIngreso:         cs.tipo,
					Rubro:               rb,
					TipoRecurso:         "7",
					RecursoMEF:          recursoMEF,
					Origen:              cs.origen,
					MontoAutorizado:     mAcred,
					MontoAcreditado:     mAcred,
					PorcentajeCorriente: pctCte,
					PorcentajeCapital:   pctCap,
					PorcentajeDeuda:     pctDeuda,
					MontoCorriente:      mCte,
					MontoCapital:        mCap,
					MontoDeuda:          mDeuda,
					EsAjusteManual:      false,
					NombreCuenta:        cs.nomCta,
					EstaEmbargado:       false,
					EsProyectado:        false,
					Fuente:              "propia",
					AnoCta:              cs.anoCta,
					Bnc:                 cs.bnc,
					Cta:                 cs.cta,
					GrupoEstado:         "AX",
				})
				filasMes++
			}

			totMes := math.Round((mBNA+mBNI+mCUTA+mCUTI)*100) / 100
			filaPrev := &ingresos.FilaPreviewMigracionBNCUT{
				Rubro:                   rb,
				NombreRubro:             nombreRubroPorRB[rb],
				Mes:                     mes,
				NombreMes:               libroauxiliar.NombreMesEspanol(mes),
				TieneEEEBN:              slot.tieneEEE,
				TieneTechosCUT:          slot.tieneCUT,
				MontoBNAsignacion:       mBNA,
				MontoBNInteres:          mBNI,
				MontoCUTAsignacion:      mCUTA,
				MontoCUTInteres:         mCUTI,
				RefCUTAsignacionBruta:   slot.cutAsigBruta,
				RefTrasladosYGExcluidos: ygExc,
				TotalMesTR7:             totMes,
				FilasAGenerar:           filasMes,
			}
			preview.Filas = append(preview.Filas, filaPrev)

			if rb == "08" {
				preview.MesesConDatos08++
			} else {
				preview.MesesConDatos09++
			}
			preview.TotalBNAsignacion = math.Round((preview.TotalBNAsignacion+mBNA)*100) / 100
			preview.TotalBNInteres = math.Round((preview.TotalBNInteres+mBNI)*100) / 100
			preview.TotalCUTAsignacion = math.Round((preview.TotalCUTAsignacion+mCUTA)*100) / 100
			preview.TotalCUTInteres = math.Round((preview.TotalCUTInteres+mCUTI)*100) / 100
			preview.TotalYGExcluido = math.Round((preview.TotalYGExcluido+ygExc)*100) / 100
			preview.TotalGeneralTR7 = math.Round((preview.TotalGeneralTR7+totMes)*100) / 100
		}
	}

	preview.RegistrosNuevosInsertar = len(preview.ItemsPropuestos)
	preview.TieneDatosParaMigrar = len(preview.Filas) > 0

	// 6. Contabilizar cuántos registros previos ('A' e 'I') en fuente 'propia' se reemplazarán y cuántos Saldos de Balance ('S') quedan intactos
	for _, f := range preview.Filas {
		var cntBorrar int
		_ = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM ingresos_municipales
			WHERE fuente = 'propia' AND ano_eje = ? AND rubro = ? AND mes = ?
			  AND tipo_recurso IN ('7', '0', '1') AND tipo_ingreso IN ('A', 'I')
		`, ano, f.Rubro, f.Mes).Scan(&cntBorrar)
		preview.RegistrosExistentesBorrar += cntBorrar
	}

	_ = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(monto_acreditado), 0)
		FROM ingresos_municipales
		WHERE fuente = 'propia' AND ano_eje = ? AND rubro IN ('08', '09') AND tipo_ingreso = 'S'
	`, ano).Scan(&preview.SaldosBalancePreservados, &preview.MontoSaldosPreservados)
	preview.MontoSaldosPreservados = math.Round(preview.MontoSaldosPreservados*100) / 100

	return preview, nil
}

// EjecutarMigracionIngresosBNCUT reemplaza atómicamente los ingresos mensuales (tipos 'A' e 'I') de los Rubros 08 y 09
// en la fuente 'propia' (transformados a TR '7') únicamente para los meses con información en EEE BN / Techos CUT,
// preservando intactos los Saldos de Balance ('S'), otros tipos de recurso (ej. TR '3') y meses sin datos cargados.
func (r *Repository) EjecutarMigracionIngresosBNCUT(
	ctx context.Context,
	anoSolicitado string,
	modo string,
	incluirCeros bool,
) (*ingresos.ResultadoMigracionBNCUT, error) {
	preview, err := r.PrevisualizarMigracionIngresosBNCUT(ctx, anoSolicitado, modo, incluirCeros)
	if err != nil {
		return nil, err
	}
	if !preview.TieneDatosParaMigrar {
		return nil, fmt.Errorf("no existen datos cargados en Estados Bancarios Electrónicos BN ni en Techos Financieros CUT para los rubros 08 y 09 en el año %s", preview.AnoEje)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("error iniciando transacción de migración BN/CUT: %w", err)
	}
	defer tx.Rollback()

	stmtDel, err := tx.PrepareContext(ctx, `
		DELETE FROM ingresos_municipales
		WHERE fuente = 'propia'
		  AND ano_eje = ?
		  AND rubro = ?
		  AND mes = ?
		  AND tipo_recurso IN ('7', '0', '1')
		  AND tipo_ingreso IN ('A', 'I')
	`)
	if err != nil {
		return nil, fmt.Errorf("error preparando limpieza mensual de ingresos: %w", err)
	}
	defer stmtDel.Close()

	eliminados := 0
	for _, f := range preview.Filas {
		res, err := stmtDel.ExecContext(ctx, preview.AnoEje, f.Rubro, f.Mes)
		if err != nil {
			return nil, fmt.Errorf("error limpiando ingresos previos (Año %s, RB %s, Mes %d): %w", preview.AnoEje, f.Rubro, f.Mes, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			eliminados += int(n)
		}
	}

	stmtCuenta, err := tx.PrepareContext(ctx, `
		INSERT OR IGNORE INTO cuentas_bancarias_siaf (ano_cta, bnc, cta, origen, nombre_cuenta)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return nil, fmt.Errorf("error preparando catálogo de cuentas SIAF: %w", err)
	}
	defer stmtCuenta.Close()

	stmtIns, err := tx.PrepareContext(ctx, `
		INSERT INTO ingresos_municipales (
			ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
			monto_autorizado, monto_acreditado,
			porcentaje_corriente, porcentaje_capital, porcentaje_deuda,
			monto_corriente, monto_capital, monto_deuda,
			es_ajuste_manual, nombre_cuenta, esta_embargado, es_proyectado,
			fuente, ano_cta, bnc, cta, grupo_estado
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, 0, 0, 'propia', ?, ?, ?, 'AX')
	`)
	if err != nil {
		return nil, fmt.Errorf("error preparando inserción de ingresos migrados: %w", err)
	}
	defer stmtIns.Close()

	insertados := 0
	for _, it := range preview.ItemsPropuestos {
		if it.AnoCta != "" || it.Bnc != "" || it.Cta != "" {
			_, _ = stmtCuenta.ExecContext(ctx, it.AnoCta, it.Bnc, it.Cta, it.Origen, it.NombreCuenta)
		}
		res, err := stmtIns.ExecContext(ctx,
			it.AnoEje, it.Mes, it.TipoIngreso, it.Rubro, it.TipoRecurso, it.RecursoMEF, it.Origen,
			it.MontoAutorizado, it.MontoAcreditado,
			it.PorcentajeCorriente, it.PorcentajeCapital, it.PorcentajeDeuda,
			it.MontoCorriente, it.MontoCapital, it.MontoDeuda,
			it.NombreCuenta, it.AnoCta, it.Bnc, it.Cta,
		)
		if err != nil {
			return nil, fmt.Errorf("error insertando ingreso migrado (RB %s, Mes %d, %s-%s): %w", it.Rubro, it.Mes, it.Origen, it.TipoIngreso, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			insertados += int(n)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error confirmando migración BN/CUT: %w", err)
	}

	return &ingresos.ResultadoMigracionBNCUT{
		Preview:             preview,
		RegistrosEliminados: eliminados,
		RegistrosInsertados: insertados,
	}, nil
}
