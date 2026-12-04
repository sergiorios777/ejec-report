package db

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"ejec-report/internal/ejecucionmensual"
	"ejec-report/internal/parser"
	"ejec-report/internal/presupuesto"
)

type metaCadenaInfo struct {
	CodTipoProd  string
	CodProdProy  string
	DescProdProy string
	CodActObra   string
	DescActObra  string
	CodFinalidad string
	DescFin      string
}

type partidaKey struct {
	Rubro        string
	SecFunc      string
	Clasificador string
}

type ceCaMonto struct {
	CE float64
	CA float64
}

func normRubroEM(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) == 1 && s[0] >= '0' && s[0] <= '9' {
		return "0" + s
	}
	return s
}

func normClasifEM(raw string) string {
	return strings.ReplaceAll(strings.TrimSpace(raw), " ", "")
}

// ObtenerAnosEjecucionMensual retorna la lista de ejercicios fiscales disponibles para el reporte mensual por TR
func (r *Repository) ObtenerAnosEjecucionMensual(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT ano_eje FROM (
			SELECT ano_eje FROM ejecucion_mensual_detalle WHERE ano_eje != ''
			UNION
			SELECT ano_eje FROM presupuesto_gastos WHERE ano_eje != ''
			UNION
			SELECT ano_eje FROM certificados_mef WHERE ano_eje != ''
			UNION
			SELECT ano_eje FROM operaciones_detalle WHERE ano_eje != ''
		)
		ORDER BY ano_eje DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var anos []string
	for rows.Next() {
		var a string
		if rows.Scan(&a) == nil && strings.TrimSpace(a) != "" {
			anos = append(anos, strings.TrimSpace(a))
		}
	}
	return anos, nil
}

// ObtenerCatalogosAuxiliaresEjecucionMensual retorna Rubros, Tipos de Recurso y Metas disponibles para el año seleccionado
func (r *Repository) ObtenerCatalogosAuxiliaresEjecucionMensual(ctx context.Context, anoEje string) (rubros []string, tiposRecurso []string, secFuncs []string, err error) {
	ano := strings.TrimSpace(anoEje)

	// Rubros
	rowsR, errR := r.db.QueryContext(ctx, `
		SELECT DISTINCT rb FROM (
			SELECT rubro AS rb FROM ejecucion_mensual_detalle WHERE (? = '' OR ano_eje = ?) AND rubro != ''
			UNION
			SELECT rubro AS rb FROM presupuesto_gastos WHERE (? = '' OR ano_eje = ?) AND rubro != ''
			UNION
			SELECT rubro AS rb FROM certificados_mef WHERE (? = '' OR ano_eje = ?) AND rubro != ''
		)
	`, ano, ano, ano, ano, ano, ano)
	if errR == nil {
		seenR := make(map[string]bool)
		for rowsR.Next() {
			var rb string
			if rowsR.Scan(&rb) == nil {
				rbN := normRubroEM(rb)
				if rbN != "" && !seenR[rbN] {
					seenR[rbN] = true
					rubros = append(rubros, rbN)
				}
			}
		}
		rowsR.Close()
		sort.Strings(rubros)
	}

	// Tipos de Recurso
	rowsTR, errTR := r.db.QueryContext(ctx, `
		SELECT DISTINCT UPPER(TRIM(tipo_recurso)) FROM (
			SELECT tipo_recurso FROM ejecucion_mensual_detalle WHERE (? = '' OR ano_eje = ?) AND TRIM(tipo_recurso) != ''
			UNION
			SELECT tipo_recurso FROM operaciones_detalle WHERE (? = '' OR ano_eje = ?) AND TRIM(tipo_recurso) != ''
		)
		ORDER BY 1 ASC
	`, ano, ano, ano, ano)
	if errTR == nil {
		for rowsTR.Next() {
			var tr string
			if rowsTR.Scan(&tr) == nil && tr != "" {
				tiposRecurso = append(tiposRecurso, tr)
			}
		}
		rowsTR.Close()
	}

	// Secuencias Funcionales (Metas)
	rowsSF, errSF := r.db.QueryContext(ctx, `
		SELECT DISTINCT sf FROM (
			SELECT sec_func AS sf FROM presupuesto_gastos WHERE (? = '' OR ano_eje = ?) AND sec_func != ''
			UNION
			SELECT sec_func AS sf FROM ejecucion_mensual_detalle WHERE (? = '' OR ano_eje = ?) AND sec_func != ''
			UNION
			SELECT sec_func AS sf FROM certificados_mef WHERE (? = '' OR ano_eje = ?) AND sec_func != ''
		)
	`, ano, ano, ano, ano, ano, ano)
	if errSF == nil {
		seenSF := make(map[string]bool)
		for rowsSF.Next() {
			var sf string
			if rowsSF.Scan(&sf) == nil {
				sfN := parser.NormalizarSecFunc(sf)
				if sfN != "" && !seenSF[sfN] {
					seenSF[sfN] = true
					secFuncs = append(secFuncs, sfN)
				}
			}
		}
		rowsSF.Close()
		sort.Slice(secFuncs, func(i, j int) bool {
			ni, ei := strconv.Atoi(secFuncs[i])
			nj, ej := strconv.Atoi(secFuncs[j])
			if ei == nil && ej == nil && ni != nj {
				return ni < nj
			}
			return secFuncs[i] < secFuncs[j]
		})
	}

	return rubros, tiposRecurso, secFuncs, nil
}

// ObtenerOpcionesRespaldoFormatoA devuelve códigos de Producto/Proyecto y Actividad/Obra desde Formato A
// cuando aún no se ha cargado ReporteGasto en presupuesto_gastos para el ejercicio consultado.
func (r *Repository) ObtenerOpcionesRespaldoFormatoA(ctx context.Context, anoEje string) ([]presupuesto.OpcionCatalogo, []presupuesto.OpcionCatalogo, []presupuesto.RelacionCadenaProgramatica) {
	ano := strings.TrimSpace(anoEje)
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT TRIM(prod_pry), TRIM(act_obra), sec_func
		FROM ejecucion_mensual_detalle
		WHERE (? = '' OR ano_eje = ?)
		UNION
		SELECT DISTINCT TRIM(prod_pry), '', sec_func
		FROM operaciones_detalle
		WHERE (? = '' OR ano_eje = ?)
	`, ano, ano, ano, ano)
	if err != nil {
		return nil, nil, nil
	}
	defer rows.Close()

	prodMap := make(map[string]bool)
	actMap := make(map[string]bool)
	var rels []presupuesto.RelacionCadenaProgramatica

	for rows.Next() {
		var p, a, sf string
		if rows.Scan(&p, &a, &sf) == nil {
			sfN := parser.NormalizarSecFunc(sf)
			if p != "" {
				prodMap[p] = true
			}
			if a != "" {
				actMap[a] = true
			}
			if p != "" || a != "" || sfN != "" {
				rels = append(rels, presupuesto.RelacionCadenaProgramatica{
					CodProdProy: p,
					CodActObra:  a,
					SecFunc:     sfN,
				})
			}
		}
	}

	var prods, acts []presupuesto.OpcionCatalogo
	for p := range prodMap {
		prods = append(prods, presupuesto.OpcionCatalogo{Codigo: p, Descripcion: "(Código Formato A)"})
	}
	sort.Slice(prods, func(i, j int) bool { return prods[i].Codigo < prods[j].Codigo })

	for a := range actMap {
		acts = append(acts, presupuesto.OpcionCatalogo{Codigo: a, Descripcion: "(Código Formato A)"})
	}
	sort.Slice(acts, func(i, j int) bool { return acts[i].Codigo < acts[j].Codigo })

	return prods, acts, rels
}

// ObtenerReporteEjecucionMensual construye los cuadros agrupados por Producto/Proyecto con ejecución mensualizada por TR
func (r *Repository) ObtenerReporteEjecucionMensual(ctx context.Context, filtro ejecucionmensual.FiltroEjecucionMensual) (*ejecucionmensual.ReporteEjecucionMensualData, error) {
	ano := strings.TrimSpace(filtro.AnoEje)
	fase := ejecucionmensual.NormalizarFase(filtro.Fase)
	nombreFase := ejecucionmensual.NombreFaseLegible(fase)
	soloAX := strings.EqualFold(strings.TrimSpace(filtro.AlcanceEstado), "solo_ax")

	filtroRubro := normRubroEM(filtro.Rubro)
	if strings.EqualFold(filtroRubro, "todos") {
		filtroRubro = ""
	}
	filtroTR := strings.ToUpper(strings.TrimSpace(filtro.TipoRecurso))
	if strings.EqualFold(filtroTR, "todos") {
		filtroTR = ""
	}
	filtroProd := strings.TrimSpace(filtro.ProdPry)
	filtroAct := strings.TrimSpace(filtro.ActObra)
	filtroFin := strings.TrimSpace(filtro.Finalidad)
	filtroClasif := normClasifEM(filtro.Clasificador)

	secFuncsPermitidas := make(map[string]bool)
	if sfRaw := strings.TrimSpace(filtro.SecFunc); sfRaw != "" {
		for _, part := range strings.Split(sfRaw, ",") {
			norm := parser.NormalizarSecFunc(part)
			if norm != "" {
				secFuncsPermitidas[norm] = true
			}
		}
	}

	// 1. Catálogo de Cadena Programática por SecFunc desde presupuesto_gastos
	metaCatalogo := make(map[string]*metaCadenaInfo)
	rowsMeta, errMeta := r.db.QueryContext(ctx, `
		SELECT
			sec_func,
			MAX(cod_tipo_prod),
			MAX(cod_prod_proy),
			MAX(desc_prod_proy),
			MAX(cod_act_obra),
			MAX(desc_act_obra),
			MAX(cod_finalidad),
			MAX(desc_finalidad)
		FROM presupuesto_gastos
		WHERE (? = '' OR ano_eje = ?) AND sec_func != ''
		GROUP BY sec_func
	`, ano, ano)
	if errMeta != nil {
		return nil, fmt.Errorf("error consultando cadena programática por meta: %w", errMeta)
	}
	for rowsMeta.Next() {
		var sf string
		info := &metaCadenaInfo{}
		if rowsMeta.Scan(&sf, &info.CodTipoProd, &info.CodProdProy, &info.DescProdProy, &info.CodActObra, &info.DescActObra, &info.CodFinalidad, &info.DescFin) == nil {
			sfN := parser.NormalizarSecFunc(sf)
			metaCatalogo[sfN] = info
		}
	}
	rowsMeta.Close()

	// Respaldo de nombres de Producto/Proyecto por si una SecFunc nueva solo está en Formato A pero el proyecto sí existe en otra meta
	nombresProdProy := make(map[string]struct{ tipo, desc string })
	for _, m := range metaCatalogo {
		if m.CodProdProy != "" && m.DescProdProy != "" {
			nombresProdProy[m.CodProdProy] = struct{ tipo, desc string }{m.CodTipoProd, m.DescProdProy}
		}
	}

	// 2. Consultar Certificado (CE) y Compromiso Anual (CA) por (Rubro, SecFunc, Clasificador)
	ceCaPorPartida := make(map[partidaKey]ceCaMonto)
	partidaEnCerts := make(map[partidaKey]bool)

	rowsCM, errCM := r.db.QueryContext(ctx, `
		SELECT
			rubro,
			sec_func,
			clasificador,
			ROUND(SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%' THEN monto ELSE 0 END), 2) AS ce,
			ROUND(SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%' THEN monto ELSE 0 END), 2) AS ca
		FROM certificados_mef
		WHERE (? = '' OR ano_eje = ?)
		GROUP BY rubro, sec_func, clasificador
	`, ano, ano)
	if errCM != nil {
		return nil, fmt.Errorf("error consultando CE/CA en certificados_mef: %w", errCM)
	}
	for rowsCM.Next() {
		var rb, sf, cl string
		var ce, ca float64
		if rowsCM.Scan(&rb, &sf, &cl, &ce, &ca) == nil {
			pk := partidaKey{
				Rubro:        normRubroEM(rb),
				SecFunc:      parser.NormalizarSecFunc(sf),
				Clasificador: normClasifEM(cl),
			}
			cur := ceCaPorPartida[pk]
			cur.CE = ejecucionmensual.Redondear2(cur.CE + ce)
			cur.CA = ejecucionmensual.Redondear2(cur.CA + ca)
			ceCaPorPartida[pk] = cur
			partidaEnCerts[pk] = true
		}
	}
	rowsCM.Close()

	rowsPG, errPG := r.db.QueryContext(ctx, `
		SELECT
			rubro,
			sec_func,
			clasificador,
			ROUND(SUM(certificado), 2) AS ce,
			ROUND(SUM(compromiso_anual), 2) AS ca
		FROM presupuesto_gastos
		WHERE (? = '' OR ano_eje = ?)
		GROUP BY rubro, sec_func, clasificador
	`, ano, ano)
	if errPG != nil {
		return nil, fmt.Errorf("error consultando CE/CA en presupuesto_gastos: %w", errPG)
	}
	for rowsPG.Next() {
		var rb, sf, cl string
		var ce, ca float64
		if rowsPG.Scan(&rb, &sf, &cl, &ce, &ca) == nil {
			pk := partidaKey{
				Rubro:        normRubroEM(rb),
				SecFunc:      parser.NormalizarSecFunc(sf),
				Clasificador: normClasifEM(cl),
			}
			if !partidaEnCerts[pk] {
				cur := ceCaPorPartida[pk]
				cur.CE = ejecucionmensual.Redondear2(cur.CE + ce)
				cur.CA = ejecucionmensual.Redondear2(cur.CA + ca)
				ceCaPorPartida[pk] = cur
			}
		}
	}
	rowsPG.Close()

	// 3. Consultar ejecución mensualizada por (Rubro, SecFunc, Clasificador, TR, Mes, Fase) desde ejecucion_mensual_detalle
	whereEstado := ""
	if soloAX {
		whereEstado = " AND grupo_estado = 'AX'"
	}
	qEMD := fmt.Sprintf(`
		SELECT
			rubro,
			tipo_recurso,
			sec_func,
			clasificador,
			fase,
			mes,
			MAX(prod_pry),
			MAX(act_obra),
			ROUND(SUM(monto), 2)
		FROM ejecucion_mensual_detalle
		WHERE (? = '' OR ano_eje = ?)%s
		GROUP BY rubro, tipo_recurso, sec_func, clasificador, fase, mes
	`, whereEstado)

	rowsEMD, errEMD := r.db.QueryContext(ctx, qEMD, ano, ano)
	if errEMD != nil {
		return nil, fmt.Errorf("error consultando ejecucion_mensual_detalle: %w", errEMD)
	}

	// Mapa: partidaKey -> TR -> [12]float64 (solo para la fase solicitada)
	mesesFasePorPartidaTR := make(map[partidaKey]map[string]*[12]float64)
	// Mapa auxiliar: partidaKey -> conjunto de TR conocidos en cualquier fase (C, D, G)
	trsConocidosPorPartida := make(map[partidaKey]map[string]bool)
	todosPartidaKeys := make(map[partidaKey]bool)

	for pk := range ceCaPorPartida {
		todosPartidaKeys[pk] = true
	}

	for rowsEMD.Next() {
		var rb, tr, sf, cl, fRow, prodRow, actRow string
		var mes int
		var mto float64
		if rowsEMD.Scan(&rb, &tr, &sf, &cl, &fRow, &mes, &prodRow, &actRow, &mto) != nil {
			continue
		}
		pk := partidaKey{
			Rubro:        normRubroEM(rb),
			SecFunc:      parser.NormalizarSecFunc(sf),
			Clasificador: normClasifEM(cl),
		}
		trN := strings.ToUpper(strings.TrimSpace(tr))
		if trN == "" {
			trN = "-"
		}
		todosPartidaKeys[pk] = true

		// Completar metadatos de SecFunc si presupuesto_gastos no contiene esta meta
		meta, existeMeta := metaCatalogo[pk.SecFunc]
		if !existeMeta {
			meta = &metaCadenaInfo{
				CodProdProy: strings.TrimSpace(prodRow),
				CodActObra:  strings.TrimSpace(actRow),
			}
			if np, ok := nombresProdProy[meta.CodProdProy]; ok {
				meta.CodTipoProd = np.tipo
				meta.DescProdProy = np.desc
			}
			metaCatalogo[pk.SecFunc] = meta
		} else {
			if meta.CodProdProy == "" && strings.TrimSpace(prodRow) != "" {
				meta.CodProdProy = strings.TrimSpace(prodRow)
			}
			if meta.CodActObra == "" && strings.TrimSpace(actRow) != "" {
				meta.CodActObra = strings.TrimSpace(actRow)
			}
		}

		if math.Abs(mto) > 0.0001 {
			if trsConocidosPorPartida[pk] == nil {
				trsConocidosPorPartida[pk] = make(map[string]bool)
			}
			trsConocidosPorPartida[pk][trN] = true
		}

		if fRow == fase && mes >= 1 && mes <= 12 {
			if mesesFasePorPartidaTR[pk] == nil {
				mesesFasePorPartidaTR[pk] = make(map[string]*[12]float64)
			}
			arr := mesesFasePorPartidaTR[pk][trN]
			if arr == nil {
				arr = &[12]float64{}
				mesesFasePorPartidaTR[pk][trN] = arr
			}
			arr[mes-1] = ejecucionmensual.Redondear2(arr[mes-1] + mto)
		}
	}
	rowsEMD.Close()

	// Función de filtrado sobre cada partida (Rubro, SecFunc, Clasificador)
	cumpleFiltrosPartida := func(pk partidaKey) (*metaCadenaInfo, bool) {
		if pk.Rubro == "" && pk.SecFunc == "" && pk.Clasificador == "" {
			return nil, false
		}
		if filtroRubro != "" && pk.Rubro != filtroRubro {
			return nil, false
		}
		if len(secFuncsPermitidas) > 0 && !secFuncsPermitidas[pk.SecFunc] {
			return nil, false
		}
		if filtroClasif != "" && !strings.Contains(strings.ToUpper(pk.Clasificador), strings.ToUpper(filtroClasif)) {
			return nil, false
		}

		meta := metaCatalogo[pk.SecFunc]
		if meta == nil {
			meta = &metaCadenaInfo{}
		}
		if filtroProd != "" && meta.CodProdProy != filtroProd {
			return nil, false
		}
		if filtroAct != "" && meta.CodActObra != filtroAct {
			return nil, false
		}
		if filtroFin != "" && meta.CodFinalidad != filtroFin {
			return nil, false
		}
		return meta, true
	}

	// 4. Agrupar partidas válidas por Producto/Proyecto
	gruposMap := make(map[string]*ejecucionmensual.GrupoEjecucionMensual)
	partidasPorGrupo := make(map[string][]partidaKey)

	for pk := range todosPartidaKeys {
		meta, ok := cumpleFiltrosPartida(pk)
		if !ok {
			continue
		}

		codGrupo := strings.TrimSpace(meta.CodProdProy)
		if _, existeG := gruposMap[codGrupo]; !existeG {
			etiqueta := "PRODUCTO / PROYECTO"
			if meta.CodTipoProd == "2" || strings.HasPrefix(codGrupo, "2") {
				etiqueta = "PROYECTO"
			} else if meta.CodTipoProd == "3" || strings.HasPrefix(codGrupo, "3") {
				etiqueta = "PRODUCTO"
			}

			titulo := "SIN PRODUCTO / PROYECTO ASIGNADO"
			if codGrupo != "" {
				if strings.TrimSpace(meta.DescProdProy) != "" {
					titulo = fmt.Sprintf("%s: %s %s", etiqueta, codGrupo, strings.TrimSpace(meta.DescProdProy))
				} else {
					titulo = fmt.Sprintf("%s: %s", etiqueta, codGrupo)
				}
			}

			gruposMap[codGrupo] = &ejecucionmensual.GrupoEjecucionMensual{
				EtiquetaTipo: etiqueta,
				CodProdProy:  codGrupo,
				DescProdProy: strings.TrimSpace(meta.DescProdProy),
				Titulo:       titulo,
				Filas:        make([]*ejecucionmensual.FilaEjecucionMensual, 0),
			}
		}
		partidasPorGrupo[codGrupo] = append(partidasPorGrupo[codGrupo], pk)
	}

	// Ordenar códigos de Producto/Proyecto (vacíos al final)
	codigosGrupo := make([]string, 0, len(gruposMap))
	for cg := range gruposMap {
		codigosGrupo = append(codigosGrupo, cg)
	}
	sort.Slice(codigosGrupo, func(i, j int) bool {
		if codigosGrupo[i] == "" {
			return false
		}
		if codigosGrupo[j] == "" {
			return true
		}
		return codigosGrupo[i] < codigosGrupo[j]
	})

	var gruposFinales []*ejecucionmensual.GrupoEjecucionMensual
	var totGen ejecucionmensual.TotalesEjecucionMensual

	for _, cg := range codigosGrupo {
		grupo := gruposMap[cg]
		pks := partidasPorGrupo[cg]

		// Ordenar partidas dentro del proyecto: RB ASC, SecFunc numérico ASC, Clasificador ASC
		sort.Slice(pks, func(i, j int) bool {
			if pks[i].Rubro != pks[j].Rubro {
				return pks[i].Rubro < pks[j].Rubro
			}
			sfi, ei := strconv.Atoi(pks[i].SecFunc)
			sfj, ej := strconv.Atoi(pks[j].SecFunc)
			if ei == nil && ej == nil && sfi != sfj {
				return sfi < sfj
			}
			if pks[i].SecFunc != pks[j].SecFunc {
				return pks[i].SecFunc < pks[j].SecFunc
			}
			return pks[i].Clasificador < pks[j].Clasificador
		})

		for _, pk := range pks {
			ceCa := ceCaPorPartida[pk]
			tieneCECA := math.Abs(ceCa.CE) > 0.004 || math.Abs(ceCa.CA) > 0.004

			// Recolectar TR con ejecución activa en la fase consultada
			var trsActivos []string
			if trMap, ok := mesesFasePorPartidaTR[pk]; ok {
				for tr, arr := range trMap {
					if filtroTR != "" && tr != filtroTR {
						continue
					}
					tieneMonto := false
					var suma float64
					for m := 0; m < 12; m++ {
						if math.Abs(arr[m]) > 0.004 {
							tieneMonto = true
						}
						suma += arr[m]
					}
					if tieneMonto || math.Abs(suma) > 0.004 {
						trsActivos = append(trsActivos, tr)
					}
				}
			}
			sort.Strings(trsActivos)

			// Si no hay ejecución en la fase solicitada pero sí hay Certificado o Compromiso Anual,
			// incluir la partida con su(s) TR conocido(s) en otras fases o "-" si aún no tiene expediente SIAF.
			if len(trsActivos) == 0 {
				if !tieneCECA {
					continue
				}
				var trsFallback []string
				if conocidos := trsConocidosPorPartida[pk]; len(conocidos) > 0 {
					for tr := range conocidos {
						if filtroTR == "" || tr == filtroTR {
							trsFallback = append(trsFallback, tr)
						}
					}
					sort.Strings(trsFallback)
				}
				if len(trsFallback) == 0 {
					if filtroTR != "" {
						// Se filtró por un TR específico y esta partida no tiene ningún movimiento en ese TR
						continue
					}
					trsActivos = []string{"-"}
				} else {
					trsActivos = trsFallback
				}
			}

			// Emitir filas por TR: MostrarCECA = true SOLO en la primera fila del grupo (RB, SecFunc, Clasificador)
			for idx, tr := range trsActivos {
				var meses [12]float64
				if trMap := mesesFasePorPartidaTR[pk]; trMap != nil {
					if arr := trMap[tr]; arr != nil {
						meses = *arr
					}
				}
				var totalFila float64
				for m := 0; m < 12; m++ {
					meses[m] = ejecucionmensual.Redondear2(meses[m])
					totalFila += meses[m]
				}
				totalFila = ejecucionmensual.Redondear2(totalFila)

				fila := &ejecucionmensual.FilaEjecucionMensual{
					Rubro:        pk.Rubro,
					TipoRecurso:  tr,
					SecFunc:      pk.SecFunc,
					Clasificador: pk.Clasificador,
					Meses:        meses,
					TotalFase:    totalFila,
				}
				if idx == 0 {
					fila.MostrarCECA = true
					fila.Certificado = ceCa.CE
					fila.CompromisoAnual = ceCa.CA

					grupo.Totales.Certificado = ejecucionmensual.Redondear2(grupo.Totales.Certificado + ceCa.CE)
					grupo.Totales.CompromisoAnual = ejecucionmensual.Redondear2(grupo.Totales.CompromisoAnual + ceCa.CA)
				}

				for m := 0; m < 12; m++ {
					grupo.Totales.Meses[m] = ejecucionmensual.Redondear2(grupo.Totales.Meses[m] + meses[m])
				}
				grupo.Totales.TotalFase = ejecucionmensual.Redondear2(grupo.Totales.TotalFase + totalFila)

				grupo.Filas = append(grupo.Filas, fila)
			}
		}

		if len(grupo.Filas) > 0 {
			totGen.Certificado = ejecucionmensual.Redondear2(totGen.Certificado + grupo.Totales.Certificado)
			totGen.CompromisoAnual = ejecucionmensual.Redondear2(totGen.CompromisoAnual + grupo.Totales.CompromisoAnual)
			for m := 0; m < 12; m++ {
				totGen.Meses[m] = ejecucionmensual.Redondear2(totGen.Meses[m] + grupo.Totales.Meses[m])
			}
			totGen.TotalFase = ejecucionmensual.Redondear2(totGen.TotalFase + grupo.Totales.TotalFase)

			gruposFinales = append(gruposFinales, grupo)
		}
	}

	// Construir descripción legible de filtros activos para cabecera de Excel y PDF
	var descParts []string
	descParts = append(descParts, "Fase: "+nombreFase)
	if filtroProd != "" {
		descParts = append(descParts, "Prod/Proy: "+filtroProd)
	}
	if filtroAct != "" {
		descParts = append(descParts, "Act/Obra: "+filtroAct)
	}
	if filtroFin != "" {
		descParts = append(descParts, "Finalidad: "+filtroFin)
	}
	if strings.TrimSpace(filtro.SecFunc) != "" {
		descParts = append(descParts, "Sec.Func: "+strings.TrimSpace(filtro.SecFunc))
	}
	if filtroRubro != "" {
		descParts = append(descParts, "Rubro: "+filtroRubro)
	}
	if filtroTR != "" {
		descParts = append(descParts, "TR: "+filtroTR)
	}
	if filtroClasif != "" {
		descParts = append(descParts, "Clasif: "+filtroClasif)
	}
	if soloAX {
		descParts = append(descParts, "Estado SIAF: Solo Aprobados (A y X)")
	} else {
		descParts = append(descParts, "Estado SIAF: Prospectivo (A, X, V, F)")
	}

	alcanceStr := "todos"
	if soloAX {
		alcanceStr = "solo_ax"
	}

	return &ejecucionmensual.ReporteEjecucionMensualData{
		AnoEje:           ano,
		Fase:             fase,
		NombreFase:       nombreFase,
		TituloTotalFase:  "Total " + nombreFase,
		AlcanceEstado:    alcanceStr,
		FiltroDesc:       strings.Join(descParts, " | "),
		Grupos:           gruposFinales,
		TotalesGenerales: totGen,
	}, nil
}
