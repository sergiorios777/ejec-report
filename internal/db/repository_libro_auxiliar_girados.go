package db

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"ejec-report/internal/libroauxiliar"
)

// TieneTotalGiradosCUT indica si existen registros cargados en cut_total_girados
func (r *Repository) TieneTotalGiradosCUT(ctx context.Context) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM cut_total_girados`).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// IdentificarCuentaSIAFGastoPorRubroTR identifica la Cuenta SIAF principal asociada en Formato A (Gastos Fase G)
// para un Año Fiscal, Rubro y Tipo de Recurso determinados.
func (r *Repository) IdentificarCuentaSIAFGastoPorRubroTR(ctx context.Context, anoEje, rubro, tipoRecurso string) string {
	if rubro == "" || tipoRecurso == "" {
		return ""
	}
	var cuenta string
	err := r.db.QueryRowContext(ctx, `
		SELECT cuenta_siaf
		FROM libro_auxiliar_movimientos
		WHERE rubro = ? AND tipo_recurso = ?
		  AND (? = '' OR ? = 'todos' OR ano_eje = ?)
		  AND cuenta_siaf != ''
		  AND bnc NOT IN ('000', '999')
		GROUP BY cuenta_siaf
		ORDER BY
			SUM(CASE WHEN fuente = 'formato_a' THEN 10 ELSE 1 END) DESC,
			COUNT(*) DESC
		LIMIT 1
	`, rubro, tipoRecurso, anoEje, anoEje, anoEje).Scan(&cuenta)
	if err == nil && cuenta != "" {
		return cuenta
	}
	return r.IdentificarCuentaSIAFPorRubroTR(ctx, anoEje, rubro, tipoRecurso)
}

// GuardarTotalGiradosCUT identifica el Rubro, Tipo de Recurso y Cuenta SIAF asociada de los Formatos A y B,
// y persiste todos los paquetes tabulados reemplazando únicamente los meses contenidos en el archivo para ese Rubro/TR.
func (r *Repository) GuardarTotalGiradosCUT(
	ctx context.Context,
	res *libroauxiliar.ResultadoParseoGiradoCUT,
	rubroManual, trManual string,
) (int, error) {
	if res == nil || len(res.Items) == 0 {
		return 0, fmt.Errorf("no hay registros del Reporte Total Girados CUT para guardar")
	}

	rubro := strings.TrimSpace(rubroManual)
	if rubro == "" {
		rubro = strings.TrimSpace(res.Rubro)
	}
	if len(rubro) == 1 {
		rubro = "0" + rubro
	}

	tr := strings.ToUpper(strings.TrimSpace(trManual))
	if tr == "" {
		tr = strings.ToUpper(strings.TrimSpace(res.TipoRecurso))
	}

	if rubro == "" || tr == "" {
		catalogo, _ := r.ObtenerCatalogoParaCUT(ctx)
		rbAuto, trAuto := libroauxiliar.ResolverRubroYTipoRecursoCUT(res.NombreRubro, res.NombreTipoRecurso, catalogo)
		if rubro == "" {
			rubro = rbAuto
		}
		if tr == "" {
			tr = trAuto
		}
	}

	if rubro == "" || tr == "" {
		return 0, fmt.Errorf(
			"no se pudo identificar automáticamente el Rubro (%q) o Tipo de Recurso (%q); selecciónalos manualmente al cargar",
			res.NombreRubro, res.NombreTipoRecurso,
		)
	}

	cuentaSIAF := r.IdentificarCuentaSIAFGastoPorRubroTR(ctx, res.AnoEje, rubro, tr)
	res.Rubro = rubro
	res.TipoRecurso = tr
	res.CuentaSIAF = cuentaSIAF

	type periodoKey struct {
		ano string
		mes int
	}
	periodos := make(map[periodoKey]bool)

	for _, it := range res.Items {
		it.Rubro = rubro
		it.TipoRecurso = tr
		it.CuentaSIAF = cuentaSIAF
		periodos[periodoKey{ano: it.AnoEje, mes: it.Mes}] = true
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción para Total Girados CUT: %w", err)
	}
	defer tx.Rollback()

	for p := range periodos {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM cut_total_girados
			WHERE ano_eje = ? AND mes = ? AND rubro = ? AND tipo_recurso = ?
		`, p.ano, p.mes, rubro, tr); err != nil {
			return 0, fmt.Errorf("error limpiando periodo previo de Total Girados CUT (%s-%02d RB %s TR %s): %w", p.ano, p.mes, rubro, tr, err)
		}
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO cut_total_girados (
			ano_eje, mes, dia, fecha,
			rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso,
			cuenta_siaf, expediente, expediente_num, codigo_girado,
			monto, estado, entidad, nombre_archivo
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando inserción de Total Girados CUT: %w", err)
	}
	defer stmt.Close()

	for _, it := range res.Items {
		if _, err := stmt.ExecContext(ctx,
			it.AnoEje, it.Mes, it.Dia, it.Fecha,
			it.Rubro, it.NombreRubro, it.TipoRecurso, it.NombreTipoRecurso,
			it.CuentaSIAF, it.Expediente, it.ExpedienteNum, it.CodigoGirado,
			it.Monto, it.Estado, it.Entidad, it.NombreArchivo,
		); err != nil {
			return 0, fmt.Errorf("error insertando registro de Total Girados CUT: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando transacción de Total Girados CUT: %w", err)
	}

	return len(res.Items), nil
}

// EliminarTotalGiradosCUT elimina registros cargados del Reporte Total Girados CUT para un Rubro/TR y mes (o año completo si mes == 0)
func (r *Repository) EliminarTotalGiradosCUT(ctx context.Context, anoEje, rubro, tipoRecurso string, mes int) error {
	if mes > 0 {
		_, err := r.db.ExecContext(ctx, `
			DELETE FROM cut_total_girados
			WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ? AND mes = ?
		`, anoEje, rubro, tipoRecurso, mes)
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM cut_total_girados
		WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
	`, anoEje, rubro, tipoRecurso)
	return err
}

// ObtenerMatrizCoberturaGiradosCUT construye el tablero de control de los 12 meses del año por cada Rubro / TR / Cuenta SIAF cargado en cut_total_girados
func (r *Repository) ObtenerMatrizCoberturaGiradosCUT(ctx context.Context, anoEje string) ([]*libroauxiliar.FilaMatrizCoberturaCUT, error) {
	whereAno := ""
	var args []interface{}
	if anoEje != "" && !strings.EqualFold(anoEje, "todos") {
		whereAno = "WHERE ano_eje = ?"
		args = append(args, anoEje)
	}

	query := fmt.Sprintf(`
		SELECT
			ano_eje, rubro, MAX(nombre_rubro), tipo_recurso, MAX(nombre_tipo_recurso), MAX(cuenta_siaf),
			mes, COUNT(*), COALESCE(SUM(monto), 0), MAX(nombre_archivo)
		FROM cut_total_girados
		%s
		GROUP BY ano_eje, rubro, tipo_recurso, mes
		ORDER BY ano_eje DESC, rubro ASC, tipo_recurso ASC, mes ASC
	`, whereAno)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando matriz de cobertura Total Girados CUT: %w", err)
	}
	defer rows.Close()

	type rowKey struct {
		ano string
		rb  string
		tr  string
	}
	mapa := make(map[rowKey]*libroauxiliar.FilaMatrizCoberturaCUT)
	var orden []rowKey

	for rows.Next() {
		var ano, rb, nomRb, tr, nomTr, cta, arch string
		var mes, cnt int
		var suma float64
		if err := rows.Scan(&ano, &rb, &nomRb, &tr, &nomTr, &cta, &mes, &cnt, &suma, &arch); err != nil {
			return nil, err
		}

		k := rowKey{ano: ano, rb: rb, tr: tr}
		fila, ok := mapa[k]
		if !ok {
			if cta == "" {
				cta = r.IdentificarCuentaSIAFGastoPorRubroTR(ctx, ano, rb, tr)
			}
			meses := make([]libroauxiliar.EstadoMesCUT, 12)
			for m := 1; m <= 12; m++ {
				meses[m-1] = libroauxiliar.EstadoMesCUT{
					Mes:      m,
					AbrevMes: abreviaturasMeses[m],
					Cargado:  false,
				}
			}
			fila = &libroauxiliar.FilaMatrizCoberturaCUT{
				AnoEje:            ano,
				Rubro:             rb,
				NombreRubro:       nomRb,
				TipoRecurso:       tr,
				NombreTipoRecurso: nomTr,
				CuentaSIAF:        cta,
				Meses:             meses,
			}
			mapa[k] = fila
			orden = append(orden, k)
		}

		if fila.CuentaSIAF == "" && cta != "" {
			fila.CuentaSIAF = cta
		}
		if mes >= 1 && mes <= 12 {
			fila.Meses[mes-1] = libroauxiliar.EstadoMesCUT{
				Mes:            mes,
				AbrevMes:       abreviaturasMeses[mes],
				Cargado:        true,
				TotalRegistros: cnt,
				MontoTotal:     math.Round(suma*100) / 100,
				NombreArchivo:  arch,
			}
			fila.MesesCargados++
			fila.TotalRegistros += cnt
			fila.MontoAnual = math.Round((fila.MontoAnual+suma)*100) / 100
		}
	}

	var resultado []*libroauxiliar.FilaMatrizCoberturaCUT
	for _, k := range orden {
		resultado = append(resultado, mapa[k])
	}
	return resultado, nil
}

type giroConsolidadoSIAF struct {
	anoEje         string
	mes            int
	fechaDocB      string
	dia            int
	rubro          string
	tipoRecurso    string
	expediente     string
	expedienteNum  int
	secuencia      string
	secuenciaNum   int
	correlativo    string
	codDocB        string
	numDocB        string
	cuentaSIAF     string
	beneficiario   string
	clasificadores string
	estRegistro    string
	monto          float64
}

func (g *giroConsolidadoSIAF) docBFormateado() string {
	if g.codDocB != "" && g.numDocB != "" {
		return g.codDocB + "-" + g.numDocB
	}
	if g.numDocB != "" {
		return g.numDocB
	}
	return g.codDocB
}

func parseFiltroExpedientesSet(raw string) map[int]bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	res := make(map[int]bool)
	partes := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == ' '
	})
	for _, p := range partes {
		p = strings.TrimSpace(p)
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			res[n] = true
		}
	}
	if len(res) == 0 {
		return nil
	}
	return res
}

// AuditarTotalGiradosCUT realiza la conciliación entre los registros del Reporte Total Girados de la CUT
// y los movimientos de gastos girados (Formato A - Fase G) del Libro Auxiliar SIAF.
func (r *Repository) AuditarTotalGiradosCUT(
	ctx context.Context,
	f libroauxiliar.FiltroAuditoriaGiradosCUT,
) (*libroauxiliar.ReporteAuditoriaGiradosData, error) {
	ano := strings.TrimSpace(f.AnoEje)
	if ano == "" {
		ano = "2026"
	}
	if strings.TrimSpace(f.AlcanceSIAF) == "" {
		f.AlcanceSIAF = "AX"
	}

	matriz, err := r.ObtenerMatrizCoberturaGiradosCUT(ctx, ano)
	if err != nil {
		return nil, err
	}

	expFilterSet := parseFiltroExpedientesSet(f.Expediente)

	// 1. Consultar registros CUT según filtros
	var condsCUT []string
	var argsCUT []interface{}

	if ano != "" && !strings.EqualFold(ano, "todos") {
		condsCUT = append(condsCUT, "ano_eje = ?")
		argsCUT = append(argsCUT, ano)
	}
	if f.Mes >= 1 && f.Mes <= 12 {
		condsCUT = append(condsCUT, "mes = ?")
		argsCUT = append(argsCUT, f.Mes)
	}
	if f.Rubro != "" && !strings.EqualFold(f.Rubro, "todos") {
		condsCUT = append(condsCUT, "rubro = ?")
		argsCUT = append(argsCUT, f.Rubro)
	}
	if f.TipoRecurso != "" && !strings.EqualFold(f.TipoRecurso, "todos") {
		condsCUT = append(condsCUT, "tipo_recurso = ?")
		argsCUT = append(argsCUT, f.TipoRecurso)
	}
	if f.CuentaSIAF != "" && !strings.EqualFold(f.CuentaSIAF, "todos") {
		condsCUT = append(condsCUT, "cuenta_siaf = ?")
		argsCUT = append(argsCUT, f.CuentaSIAF)
	}
	switch strings.ToUpper(strings.TrimSpace(f.EstadoCUT)) {
	case "AUTORIZADO":
		condsCUT = append(condsCUT, "UPPER(estado) = 'AUTORIZADO'")
	case "NO_AUTORIZADO":
		condsCUT = append(condsCUT, "UPPER(estado) != 'AUTORIZADO'")
	case "ANULACION", "NEGATIVO":
		condsCUT = append(condsCUT, "monto < 0")
	}

	whereCUT := ""
	if len(condsCUT) > 0 {
		whereCUT = "WHERE " + strings.Join(condsCUT, " AND ")
	}

	queryCUT := fmt.Sprintf(`
		SELECT
			id, ano_eje, mes, dia, fecha,
			rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso,
			cuenta_siaf, expediente, expediente_num, codigo_girado,
			monto, estado, entidad, nombre_archivo
		FROM cut_total_girados
		%s
		ORDER BY fecha DESC, expediente_num ASC, CAST(codigo_girado AS INTEGER) ASC, id ASC
	`, whereCUT)

	rowsCUT, err := r.db.QueryContext(ctx, queryCUT, argsCUT...)
	if err != nil {
		return nil, fmt.Errorf("error consultando Total Girados CUT para auditoría: %w", err)
	}
	defer rowsCUT.Close()

	type scopeKey struct {
		ano string
		mes int
		rb  string
		tr  string
	}

	var listCUT []*libroauxiliar.RegistroGiradoCUT
	scopesAuditados := make(map[scopeKey]string)

	for rowsCUT.Next() {
		it := &libroauxiliar.RegistroGiradoCUT{}
		if err := rowsCUT.Scan(
			&it.ID, &it.AnoEje, &it.Mes, &it.Dia, &it.Fecha,
			&it.Rubro, &it.NombreRubro, &it.TipoRecurso, &it.NombreTipoRecurso,
			&it.CuentaSIAF, &it.Expediente, &it.ExpedienteNum, &it.CodigoGirado,
			&it.Monto, &it.Estado, &it.Entidad, &it.NombreArchivo,
		); err != nil {
			return nil, err
		}
		if expFilterSet != nil && !expFilterSet[it.ExpedienteNum] {
			continue
		}
		if it.CuentaSIAF == "" {
			it.CuentaSIAF = r.IdentificarCuentaSIAFGastoPorRubroTR(ctx, it.AnoEje, it.Rubro, it.TipoRecurso)
		}
		it.NombreMes = libroauxiliar.NombreMesEspanol(it.Mes)
		listCUT = append(listCUT, it)

		sk := scopeKey{ano: it.AnoEje, mes: it.Mes, rb: it.Rubro, tr: it.TipoRecurso}
		if scopesAuditados[sk] == "" {
			scopesAuditados[sk] = it.CuentaSIAF
		}
	}

	// Si no había filtro de expediente y el usuario seleccionó un mes/rubro específico con datos CUT cargados
	if len(scopesAuditados) == 0 && expFilterSet != nil {
		// Obtener scopes cargados en la matriz para que los expedientes buscados también evalúen SIAF
		for _, fm := range matriz {
			for _, em := range fm.Meses {
				if em.Cargado && (f.Mes == 0 || f.Mes == em.Mes) {
					scopesAuditados[scopeKey{ano: fm.AnoEje, mes: em.Mes, rb: fm.Rubro, tr: fm.TipoRecurso}] = fm.CuentaSIAF
				}
			}
		}
	}

	// 2. Consultar los giros del Libro Auxiliar (Formato A - Fase G) consolidados por giro individual
	var listSIAF []*giroConsolidadoSIAF
	if len(scopesAuditados) > 0 {
		var condsSIAF []string
		var argsSIAF []interface{}

		condsSIAF = append(condsSIAF, "fuente = 'formato_a'")
		if condEst := condicionAlcanceAuditoriaSIAF(f.AlcanceSIAF); condEst != "" {
			condsSIAF = append(condsSIAF, condEst)
		}
		if ano != "" && !strings.EqualFold(ano, "todos") {
			condsSIAF = append(condsSIAF, "ano_eje = ?")
			argsSIAF = append(argsSIAF, ano)
		}
		if f.Mes >= 1 && f.Mes <= 12 {
			condsSIAF = append(condsSIAF, "mes = ?")
			argsSIAF = append(argsSIAF, f.Mes)
		}
		if f.Rubro != "" && !strings.EqualFold(f.Rubro, "todos") {
			condsSIAF = append(condsSIAF, "rubro = ?")
			argsSIAF = append(argsSIAF, f.Rubro)
		}
		if f.TipoRecurso != "" && !strings.EqualFold(f.TipoRecurso, "todos") {
			condsSIAF = append(condsSIAF, "tipo_recurso = ?")
			argsSIAF = append(argsSIAF, f.TipoRecurso)
		}
		if f.CuentaSIAF != "" && !strings.EqualFold(f.CuentaSIAF, "todos") {
			condsSIAF = append(condsSIAF, "cuenta_siaf = ?")
			argsSIAF = append(argsSIAF, f.CuentaSIAF)
		}

		querySIAF := fmt.Sprintf(`
			SELECT
				ano_eje, mes, fecha_doc_b, rubro, tipo_recurso,
				expediente, CAST(expediente AS INTEGER) as exp_num,
				secuencia, correlativo, cod_doc_b, num_doc_b,
				cuenta_siaf, MAX(nombre_beneficiario),
				GROUP_CONCAT(DISTINCT clasificador), est_registro,
				ROUND(SUM(monto), 2) as monto_giro
			FROM libro_auxiliar_movimientos
			WHERE %s
			GROUP BY
				ano_eje, mes, fecha_doc_b, rubro, tipo_recurso,
				expediente, secuencia, correlativo, cod_doc_b, num_doc_b,
				cuenta_siaf, est_registro, CASE WHEN monto < 0 THEN -1 ELSE 1 END
			ORDER BY fecha_doc_b DESC, exp_num ASC, secuencia ASC, correlativo ASC
		`, strings.Join(condsSIAF, " AND "))

		rowsSIAF, err := r.db.QueryContext(ctx, querySIAF, argsSIAF...)
		if err != nil {
			return nil, fmt.Errorf("error consultando giros Formato A para auditoría: %w", err)
		}
		defer rowsSIAF.Close()

		for rowsSIAF.Next() {
			g := &giroConsolidadoSIAF{}
			if err := rowsSIAF.Scan(
				&g.anoEje, &g.mes, &g.fechaDocB, &g.rubro, &g.tipoRecurso,
				&g.expediente, &g.expedienteNum,
				&g.secuencia, &g.correlativo, &g.codDocB, &g.numDocB,
				&g.cuentaSIAF, &g.beneficiario,
				&g.clasificadores, &g.estRegistro, &g.monto,
			); err != nil {
				return nil, err
			}

			if expFilterSet != nil && !expFilterSet[g.expedienteNum] {
				continue
			}
			if strings.ToUpper(strings.TrimSpace(f.EstadoCUT)) == "ANULACION" && g.monto >= 0 {
				continue
			}

			sk := scopeKey{ano: g.anoEje, mes: g.mes, rb: g.rubro, tr: g.tipoRecurso}
			if _, ok := scopesAuditados[sk]; !ok {
				continue
			}

			if len(g.fechaDocB) == 10 {
				g.dia, _ = strconv.Atoi(g.fechaDocB[8:10])
			}
			g.secuenciaNum, _ = strconv.Atoi(strings.TrimSpace(g.secuencia))
			listSIAF = append(listSIAF, g)
		}
	}

	// 3. Algoritmo de emparejamiento 1 a 1 entre Total Girados CUT y Formato A SIAF (indexado por Expediente para O(1) por fila)
	usedCUT := make([]bool, len(listCUT))
	usedSIAF := make([]bool, len(listSIAF))

	type expScopeKey struct {
		ano    string
		mes    int
		rb     string
		tr     string
		expNum int
	}
	siafByExp := make(map[expScopeKey][]int, len(listSIAF))
	for j, s := range listSIAF {
		ek := expScopeKey{ano: s.anoEje, mes: s.mes, rb: s.rubro, tr: s.tipoRecurso, expNum: s.expedienteNum}
		siafByExp[ek] = append(siafByExp[ek], j)
	}

	type matchPair struct {
		cutIdx   int
		siafIdx  int
		estado   string
		etiqueta string
		obs      string
	}
	var pairs []matchPair

	evaluarEstadoCoincidencia := func(c *libroauxiliar.RegistroGiradoCUT, s *giroConsolidadoSIAF) (string, string, string) {
		estCUT := strings.ToUpper(strings.TrimSpace(c.Estado))
		estSIAF := strings.ToUpper(strings.TrimSpace(s.estRegistro))
		if c.Monto < 0 && estCUT != "AUTORIZADO" {
			return libroauxiliar.EstadoAuditoriaObservadoEstado,
				"OBSERVADO (ANULACIÓN != AUTORIZADO)",
				fmt.Sprintf("Giro negativo/anulación con estado CUT '%s' (un valor negativo debe tener estado AUTORIZADO)", c.Estado)
		}
		if estCUT != "AUTORIZADO" {
			return libroauxiliar.EstadoAuditoriaObservadoEstado,
				"OBSERVADO (ESTADO CUT != AUTORIZADO)",
				fmt.Sprintf("Coincide en expediente, día y monto, pero el estado en CUT es '%s'", c.Estado)
		}
		if estSIAF != "" && estSIAF != "A" {
			return libroauxiliar.EstadoAuditoriaObservadoEstado,
				"OBSERVADO (EST. SIAF != A)",
				fmt.Sprintf("Coincide en expediente, día y monto, pero Est. Registro en SIAF es '%s'", s.estRegistro)
		}
		return libroauxiliar.EstadoAuditoriaCoincidente,
			"COINCIDENTE",
			"Coincidencia exacta en expediente SIAF, día/fecha, monto, estado AUTORIZADO, cuenta SIAF, rubro y TR"
	}

	// Pasada 1a: Coincidencia exacta en (AnoEje, Mes, Rubro, TR, ExpedienteNum, Fecha, Monto) + Código Girado == Secuencia
	for i, c := range listCUT {
		girNum, _ := strconv.Atoi(strings.TrimSpace(c.CodigoGirado))
		if girNum <= 0 {
			continue
		}
		ek := expScopeKey{ano: c.AnoEje, mes: c.Mes, rb: c.Rubro, tr: c.TipoRecurso, expNum: c.ExpedienteNum}
		for _, j := range siafByExp[ek] {
			if usedSIAF[j] {
				continue
			}
			s := listSIAF[j]
			if c.Fecha == s.fechaDocB && math.Abs(c.Monto-s.monto) < 0.009 && girNum == s.secuenciaNum {
				usedCUT[i] = true
				usedSIAF[j] = true
				est, etq, obs := evaluarEstadoCoincidencia(c, s)
				pairs = append(pairs, matchPair{cutIdx: i, siafIdx: j, estado: est, etiqueta: etq, obs: obs})
				break
			}
		}
	}

	// Pasada 1b: Coincidencia exacta en (AnoEje, Mes, Rubro, TR, ExpedienteNum, Fecha, Monto)
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		ek := expScopeKey{ano: c.AnoEje, mes: c.Mes, rb: c.Rubro, tr: c.TipoRecurso, expNum: c.ExpedienteNum}
		for _, j := range siafByExp[ek] {
			if usedSIAF[j] {
				continue
			}
			s := listSIAF[j]
			if c.Fecha == s.fechaDocB && math.Abs(c.Monto-s.monto) < 0.009 {
				usedCUT[i] = true
				usedSIAF[j] = true
				est, etq, obs := evaluarEstadoCoincidencia(c, s)
				pairs = append(pairs, matchPair{cutIdx: i, siafIdx: j, estado: est, etiqueta: etq, obs: obs})
				break
			}
		}
	}

	// Pasada 2a: Coincidencia en (AnoEje, Mes, Rubro, TR, ExpedienteNum, Monto) + Código Girado == Secuencia, pero diferente Día
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		girNum, _ := strconv.Atoi(strings.TrimSpace(c.CodigoGirado))
		if girNum <= 0 {
			continue
		}
		ek := expScopeKey{ano: c.AnoEje, mes: c.Mes, rb: c.Rubro, tr: c.TipoRecurso, expNum: c.ExpedienteNum}
		for _, j := range siafByExp[ek] {
			if usedSIAF[j] {
				continue
			}
			s := listSIAF[j]
			if math.Abs(c.Monto-s.monto) < 0.009 && girNum == s.secuenciaNum {
				usedCUT[i] = true
				usedSIAF[j] = true
				pairs = append(pairs, matchPair{
					cutIdx:   i,
					siafIdx:  j,
					estado:   libroauxiliar.EstadoAuditoriaDesajusteFecha,
					etiqueta: "DESAJUSTE DE FECHA",
					obs: fmt.Sprintf(
						"Coincide en Expediente (%s), Sec. Giro (%s) y Monto, pero fecha CUT (%s) difiere de Fecha Doc. B en SIAF (%s)",
						c.Expediente, c.CodigoGirado,
						libroauxiliar.FormatearFechaVisual(c.Fecha),
						libroauxiliar.FormatearFechaVisual(s.fechaDocB),
					),
				})
				break
			}
		}
	}

	// Pasada 2b: Coincidencia en (AnoEje, Mes, Rubro, TR, ExpedienteNum, Monto), pero diferente Día
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		ek := expScopeKey{ano: c.AnoEje, mes: c.Mes, rb: c.Rubro, tr: c.TipoRecurso, expNum: c.ExpedienteNum}
		for _, j := range siafByExp[ek] {
			if usedSIAF[j] {
				continue
			}
			s := listSIAF[j]
			if math.Abs(c.Monto-s.monto) < 0.009 {
				usedCUT[i] = true
				usedSIAF[j] = true
				pairs = append(pairs, matchPair{
					cutIdx:   i,
					siafIdx:  j,
					estado:   libroauxiliar.EstadoAuditoriaDesajusteFecha,
					etiqueta: "DESAJUSTE DE FECHA",
					obs: fmt.Sprintf(
						"Coincide en Expediente (%s) y Monto, pero fecha CUT (%s) difiere de Fecha Doc. B en SIAF (%s)",
						c.Expediente,
						libroauxiliar.FormatearFechaVisual(c.Fecha),
						libroauxiliar.FormatearFechaVisual(s.fechaDocB),
					),
				})
				break
			}
		}
	}

	// Pasada 3: Coincidencia en (AnoEje, Mes, Rubro, TR, ExpedienteNum) y (Secuencia o Fecha), pero diferente Monto
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		girNum, _ := strconv.Atoi(strings.TrimSpace(c.CodigoGirado))
		ek := expScopeKey{ano: c.AnoEje, mes: c.Mes, rb: c.Rubro, tr: c.TipoRecurso, expNum: c.ExpedienteNum}
		for _, j := range siafByExp[ek] {
			if usedSIAF[j] {
				continue
			}
			s := listSIAF[j]
			if (girNum > 0 && girNum == s.secuenciaNum) || c.Fecha == s.fechaDocB {
				usedCUT[i] = true
				usedSIAF[j] = true
				dif := math.Round((c.Monto-s.monto)*100) / 100
				pairs = append(pairs, matchPair{
					cutIdx:   i,
					siafIdx:  j,
					estado:   libroauxiliar.EstadoAuditoriaDesajusteMonto,
					etiqueta: "DESAJUSTE DE MONTO",
					obs:      fmt.Sprintf("Coincide en Expediente (%s), pero existe diferencia de monto (Dif: S/. %.2f)", c.Expediente, dif),
				})
				break
			}
		}
	}

	// Precargar mapas inter-mensuales en bloque (evita consultas N+1 al escalar a miles de registros)
	type crossMonthKey struct {
		ano      string
		rb       string
		tr       string
		expNum   int
		centimos int64
	}

	hayUnmatchedCUT := false
	for _, u := range usedCUT {
		if !u {
			hayUnmatchedCUT = true
			break
		}
	}
	siafCrossMap := make(map[crossMonthKey]string)
	if hayUnmatchedCUT {
		var qArgs []interface{}
		qWhere := "fuente = 'formato_a'"
		if ano != "" && !strings.EqualFold(ano, "todos") {
			qWhere += " AND ano_eje = ?"
			qArgs = append(qArgs, ano)
		}
		if f.Rubro != "" && !strings.EqualFold(f.Rubro, "todos") {
			qWhere += " AND rubro = ?"
			qArgs = append(qArgs, f.Rubro)
		}
		if f.TipoRecurso != "" && !strings.EqualFold(f.TipoRecurso, "todos") {
			qWhere += " AND tipo_recurso = ?"
			qArgs = append(qArgs, f.TipoRecurso)
		}
		rowsCrossSIAF, errCross := r.db.QueryContext(ctx, fmt.Sprintf(`
			SELECT ano_eje, rubro, tipo_recurso, CAST(expediente AS INTEGER), fecha_doc_b, ROUND(SUM(monto), 2)
			FROM libro_auxiliar_movimientos
			WHERE %s
			GROUP BY ano_eje, rubro, tipo_recurso, expediente, fecha_doc_b, secuencia, correlativo, CASE WHEN monto < 0 THEN -1 ELSE 1 END
		`, qWhere), qArgs...)
		if errCross == nil {
			for rowsCrossSIAF.Next() {
				var a, rb, tr, fDoc string
				var expN int
				var m float64
				if err := rowsCrossSIAF.Scan(&a, &rb, &tr, &expN, &fDoc, &m); err == nil {
					ck := crossMonthKey{ano: a, rb: rb, tr: tr, expNum: expN, centimos: int64(math.Round(m * 100))}
					if siafCrossMap[ck] == "" {
						siafCrossMap[ck] = fDoc
					}
				}
			}
			rowsCrossSIAF.Close()
		}
	}

	hayUnmatchedSIAF := false
	for _, u := range usedSIAF {
		if !u {
			hayUnmatchedSIAF = true
			break
		}
	}
	cutCrossMap := make(map[crossMonthKey]string)
	if hayUnmatchedSIAF {
		var qArgs []interface{}
		var qConds []string
		if ano != "" && !strings.EqualFold(ano, "todos") {
			qConds = append(qConds, "ano_eje = ?")
			qArgs = append(qArgs, ano)
		}
		if f.Rubro != "" && !strings.EqualFold(f.Rubro, "todos") {
			qConds = append(qConds, "rubro = ?")
			qArgs = append(qArgs, f.Rubro)
		}
		if f.TipoRecurso != "" && !strings.EqualFold(f.TipoRecurso, "todos") {
			qConds = append(qConds, "tipo_recurso = ?")
			qArgs = append(qArgs, f.TipoRecurso)
		}
		qWhere := ""
		if len(qConds) > 0 {
			qWhere = "WHERE " + strings.Join(qConds, " AND ")
		}
		rowsCrossCUT, errCross := r.db.QueryContext(ctx, fmt.Sprintf(`
			SELECT ano_eje, rubro, tipo_recurso, expediente_num, fecha, monto
			FROM cut_total_girados
			%s
		`, qWhere), qArgs...)
		if errCross == nil {
			for rowsCrossCUT.Next() {
				var a, rb, tr, fCut string
				var expN int
				var m float64
				if err := rowsCrossCUT.Scan(&a, &rb, &tr, &expN, &fCut, &m); err == nil {
					ck := crossMonthKey{ano: a, rb: rb, tr: tr, expNum: expN, centimos: int64(math.Round(m * 100))}
					if cutCrossMap[ck] == "" {
						cutCrossMap[ck] = fCut
					}
				}
			}
			rowsCrossCUT.Close()
		}
	}

	// Pasada 4a: Registros en CUT sin pareja en SIAF en el mismo mes (con verificación cruzada inter-mensual en memoria)
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		obs := "Registrado en Reporte Total Girados CUT, pero no figura en el Libro Auxiliar SIAF (Formato A)"
		if c.Monto < 0 && strings.ToUpper(strings.TrimSpace(c.Estado)) != "AUTORIZADO" {
			obs += fmt.Sprintf(" | ATENCIÓN: Monto negativo con estado '%s' (distinto de AUTORIZADO)", c.Estado)
		}

		ck := crossMonthKey{ano: c.AnoEje, rb: c.Rubro, tr: c.TipoRecurso, expNum: c.ExpedienteNum, centimos: int64(math.Round(c.Monto * 100))}
		if otraFechaSIAF := siafCrossMap[ck]; otraFechaSIAF != "" {
			obs = fmt.Sprintf(
				"Desfase inter-mensual: Registrado en CUT el %s, pero figura en Libro Auxiliar SIAF con Fecha Doc. B %s",
				libroauxiliar.FormatearFechaVisual(c.Fecha),
				libroauxiliar.FormatearFechaVisual(otraFechaSIAF),
			)
		} else if c.Mes <= 3 && c.ExpedienteNum >= 3500 {
			obs = "Registrado en CUT, no figura en Formato A del año actual (corresponde a giro/anulación de expediente de ejercicio fiscal anterior)"
		}

		pairs = append(pairs, matchPair{
			cutIdx:   i,
			siafIdx:  -1,
			estado:   libroauxiliar.EstadoAuditoriaFaltanteEnSIAF,
			etiqueta: "FALTANTE EN LIBRO AUXILIAR",
			obs:      obs,
		})
	}

	// Pasada 4b: Registros en Libro Auxiliar SIAF sin pareja en CUT en el mismo mes (con verificación cruzada inter-mensual en memoria)
	for j, s := range listSIAF {
		if usedSIAF[j] {
			continue
		}
		obs := "Registrado en el Libro Auxiliar SIAF (Formato A - Fase G), pero no figura en el Reporte Total Girados CUT del mes"

		ck := crossMonthKey{ano: s.anoEje, rb: s.rubro, tr: s.tipoRecurso, expNum: s.expedienteNum, centimos: int64(math.Round(s.monto * 100))}
		if otraFechaCUT := cutCrossMap[ck]; otraFechaCUT != "" {
			obs = fmt.Sprintf(
				"Desfase inter-mensual: Registrado en SIAF con Fecha Doc. B %s, y autorizado en CUT el %s",
				libroauxiliar.FormatearFechaVisual(s.fechaDocB),
				libroauxiliar.FormatearFechaVisual(otraFechaCUT),
			)
		}

		pairs = append(pairs, matchPair{
			cutIdx:   -1,
			siafIdx:  j,
			estado:   libroauxiliar.EstadoAuditoriaFaltanteEnCUT,
			etiqueta: "FALTANTE EN CUT",
			obs:      obs,
		})
	}

	rep := &libroauxiliar.ReporteAuditoriaGiradosData{
		AnoEje:          ano,
		Mes:             f.Mes,
		NombreMes:       libroauxiliar.NombreMesEspanol(f.Mes),
		Filtro:          f,
		FiltroDesc:      construirDescripcionFiltroAuditoriaGirados(f),
		TieneDatosCUT:   len(matriz) > 0,
		MatrizCobertura: matriz,
	}

	var todosItems []*libroauxiliar.ItemAuditoriaGiradoCUT
	for _, p := range pairs {
		item := &libroauxiliar.ItemAuditoriaGiradoCUT{
			Estado:         p.estado,
			EtiquetaEstado: p.etiqueta,
			EsCoincidente:  p.estado == libroauxiliar.EstadoAuditoriaCoincidente,
			EsDiscrepancia: p.estado != libroauxiliar.EstadoAuditoriaCoincidente,
			Observacion:    p.obs,
		}

		if p.cutIdx >= 0 {
			c := listCUT[p.cutIdx]
			item.TieneCUT = true
			item.AnoEje = c.AnoEje
			item.Mes = c.Mes
			item.NombreMes = c.NombreMes
			item.Rubro = c.Rubro
			item.TipoRecurso = c.TipoRecurso
			item.RubroTR = fmt.Sprintf("%s-%s", c.Rubro, c.TipoRecurso)
			item.CuentaSIAF = c.CuentaSIAF
			item.FechaISOCUT = c.Fecha
			item.FechaCUT = libroauxiliar.FormatearFechaVisual(c.Fecha)
			item.ExpedienteCUT = c.Expediente
			item.ExpedienteNumCUT = c.ExpedienteNum
			item.CodigoGiradoCUT = c.CodigoGirado
			item.EstadoCUT = c.Estado
			item.MontoCUT = c.Monto
			item.ArchivoCUT = c.NombreArchivo
		}

		if p.siafIdx >= 0 {
			s := listSIAF[p.siafIdx]
			item.TieneSIAF = true
			if item.AnoEje == "" {
				item.AnoEje = s.anoEje
				item.Mes = s.mes
				item.NombreMes = libroauxiliar.NombreMesEspanol(s.mes)
				item.Rubro = s.rubro
				item.TipoRecurso = s.tipoRecurso
				item.RubroTR = fmt.Sprintf("%s-%s", s.rubro, s.tipoRecurso)
			}
			if s.cuentaSIAF != "" {
				item.CuentaSIAF = s.cuentaSIAF
			}
			item.FechaISOSIAF = s.fechaDocB
			item.FechaSIAF = libroauxiliar.FormatearFechaVisual(s.fechaDocB)
			item.ExpedienteSIAF = s.expediente
			item.SecuenciaSIAF = s.secuencia
			item.DocumentoBSIAF = s.docBFormateado()
			item.BeneficiarioSIAF = s.beneficiario
			item.ClasificadoresSIAF = s.clasificadores
			item.EstRegistroSIAF = s.estRegistro
			item.MontoSIAF = s.monto
		}

		item.Diferencia = math.Round((item.MontoCUT-item.MontoSIAF)*100) / 100

		// Acumular KPIs globales del periodo auditado (antes del filtro de Estado de Conciliación)
		if item.TieneCUT {
			rep.TotalRegistrosCUTGlobal++
			rep.TotalMontoCUTGlobal = math.Round((rep.TotalMontoCUTGlobal+item.MontoCUT)*100) / 100
		}
		if item.TieneSIAF {
			rep.TotalRegistrosSIAFGlobal++
			rep.TotalMontoSIAFGlobal = math.Round((rep.TotalMontoSIAFGlobal+item.MontoSIAF)*100) / 100
		}

		switch item.Estado {
		case libroauxiliar.EstadoAuditoriaCoincidente:
			rep.CountCoincidentes++
		case libroauxiliar.EstadoAuditoriaFaltanteEnSIAF:
			rep.CountFaltantesSIAF++
		case libroauxiliar.EstadoAuditoriaFaltanteEnCUT:
			rep.CountFaltantesCUT++
		default:
			rep.CountDesajustes++
		}

		if !cumpleFiltroEstadoAuditoria(item.Estado, f.EstadoAuditoria) {
			continue
		}

		if item.TieneCUT {
			rep.TotalRegistrosCUT++
			rep.TotalMontoCUT = math.Round((rep.TotalMontoCUT+item.MontoCUT)*100) / 100
		}
		if item.TieneSIAF {
			rep.TotalRegistrosSIAF++
			rep.TotalMontoSIAF = math.Round((rep.TotalMontoSIAF+item.MontoSIAF)*100) / 100
		}

		todosItems = append(todosItems, item)
	}

	// Ordenar por fecha descendente (como viene en el reporte CUT) y luego expediente
	sort.SliceStable(todosItems, func(i, j int) bool {
		fi := todosItems[i].FechaISOCUT
		if fi == "" {
			fi = todosItems[i].FechaISOSIAF
		}
		fj := todosItems[j].FechaISOCUT
		if fj == "" {
			fj = todosItems[j].FechaISOSIAF
		}
		if fi != fj {
			return fi > fj
		}
		ei := todosItems[i].ExpedienteNumCUT
		if ei == 0 {
			ei, _ = strconv.Atoi(todosItems[i].ExpedienteSIAF)
		}
		ej := todosItems[j].ExpedienteNumCUT
		if ej == 0 {
			ej, _ = strconv.Atoi(todosItems[j].ExpedienteSIAF)
		}
		return ei > ej
	})

	for idx, it := range todosItems {
		it.NumeroOrden = idx + 1
	}

	rep.Items = todosItems
	rep.DiferenciaNetaGlobal = math.Round((rep.TotalMontoCUTGlobal-rep.TotalMontoSIAFGlobal)*100) / 100
	rep.DiferenciaNeta = math.Round((rep.TotalMontoCUT-rep.TotalMontoSIAF)*100) / 100

	desde := 0
	hasta := 0
	if len(todosItems) > 0 {
		desde = 1
		hasta = len(todosItems)
	}
	rep.Paginacion = libroauxiliar.PaginacionLibroAuxiliar{
		PaginaActual:   1,
		PorPagina:      len(todosItems),
		TotalRegistros: len(todosItems),
		TotalPaginas:   1,
		Desde:          desde,
		Hasta:          hasta,
	}

	return rep, nil
}

// AuditarTotalGiradosCUTPaginado ejecuta AuditarTotalGiradosCUT conservando los KPIs globales y totales del filtro,
// y pagina las filas visibles en bloques de 100 registros por vez para la vista web.
func (r *Repository) AuditarTotalGiradosCUTPaginado(
	ctx context.Context,
	f libroauxiliar.FiltroAuditoriaGiradosCUT,
) (*libroauxiliar.ReporteAuditoriaGiradosData, error) {
	rep, err := r.AuditarTotalGiradosCUT(ctx, f)
	if err != nil {
		return nil, err
	}

	porPagina := f.PorPagina
	if porPagina <= 0 {
		porPagina = 100
	}

	totalReg := len(rep.Items)
	totalPaginas := 1
	if totalReg > 0 {
		totalPaginas = int(math.Ceil(float64(totalReg) / float64(porPagina)))
	}

	pagina := f.Pagina
	if pagina < 1 {
		pagina = 1
	}
	if pagina > totalPaginas && totalPaginas > 0 {
		pagina = totalPaginas
	}

	offset := (pagina - 1) * porPagina
	desde := 0
	hasta := 0
	var pageItems []*libroauxiliar.ItemAuditoriaGiradoCUT

	if totalReg > 0 && offset < totalReg {
		end := offset + porPagina
		if end > totalReg {
			end = totalReg
		}
		pageItems = rep.Items[offset:end]
		desde = offset + 1
		hasta = end
	}

	rep.Items = pageItems
	rep.Paginacion = libroauxiliar.PaginacionLibroAuxiliar{
		PaginaActual:   pagina,
		PorPagina:      porPagina,
		TotalRegistros: totalReg,
		TotalPaginas:   totalPaginas,
		Desde:          desde,
		Hasta:          hasta,
		TienePrev:      pagina > 1,
		TieneNext:      pagina < totalPaginas,
		PrevPagina:     pagina - 1,
		NextPagina:     pagina + 1,
	}

	return rep, nil
}

func construirDescripcionFiltroAuditoriaGirados(f libroauxiliar.FiltroAuditoriaGiradosCUT) string {
	var partes []string
	if f.Rubro != "" && f.Rubro != "todos" {
		partes = append(partes, "Rubro: "+f.Rubro)
	}
	if f.TipoRecurso != "" && f.TipoRecurso != "todos" {
		partes = append(partes, "TR: "+f.TipoRecurso)
	}
	if f.CuentaSIAF != "" && f.CuentaSIAF != "todos" {
		partes = append(partes, "Cuenta SIAF: "+f.CuentaSIAF)
	}
	if f.Expediente != "" {
		partes = append(partes, "Exp. SIAF: "+f.Expediente)
	}
	if f.EstadoCUT != "" && f.EstadoCUT != "todos" {
		partes = append(partes, "Estado CUT: "+strings.ToUpper(f.EstadoCUT))
	}
	if f.EstadoAuditoria != "" && f.EstadoAuditoria != "todos" {
		partes = append(partes, "Conciliación: "+strings.ToUpper(f.EstadoAuditoria))
	}
	if strings.EqualFold(strings.TrimSpace(f.AlcanceSIAF), "TODOS") {
		partes = append(partes, "SIAF: Incluir en trámite (A, X, V, F, B)")
	} else {
		partes = append(partes, "SIAF: Solo Aprobados (A y X)")
	}
	return strings.Join(partes, " | ")
}
