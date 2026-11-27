package db

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"ejec-report/internal/libroauxiliar"
)

var abreviaturasMeses = [13]string{
	"", "Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Set", "Oct", "Nov", "Dic",
}

// ObtenerCatalogoParaCUT retorna las entradas de catalogo_recursos_mef para identificar Rubro y TR desde archivos CUT
func (r *Repository) ObtenerCatalogoParaCUT(ctx context.Context) ([]libroauxiliar.EntradaCatalogoCUT, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT rubro, nombre_rubro, recurso_mef, nombre_recurso_mef, tipo_recurso
		FROM catalogo_recursos_mef
		ORDER BY rubro ASC, tipo_recurso ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []libroauxiliar.EntradaCatalogoCUT
	for rows.Next() {
		var it libroauxiliar.EntradaCatalogoCUT
		if err := rows.Scan(&it.Rubro, &it.NombreRubro, &it.RecursoMEF, &it.NombreRecursoMEF, &it.TipoRecurso); err != nil {
			return nil, err
		}
		list = append(list, it)
	}
	return list, rows.Err()
}

// IdentificarCuentaSIAFPorRubroTR identifica la Cuenta SIAF (Año-Bnc-Cta) asociada en los Formatos A y B
// para un Año Fiscal, Rubro y Tipo de Recurso determinados.
func (r *Repository) IdentificarCuentaSIAFPorRubroTR(ctx context.Context, anoEje, rubro, tipoRecurso string) string {
	if rubro == "" || tipoRecurso == "" {
		return ""
	}

	// 1. Buscar primero en movimientos del año solicitado, priorizando ingresos de CUT (formato_b sin Doc.B de papeleta BN, sin saldo de balance 1.9, bnc != 000/999)
	query := `
		SELECT cuenta_siaf
		FROM libro_auxiliar_movimientos
		WHERE rubro = ? AND tipo_recurso = ?
		  AND (? = '' OR ? = 'todos' OR ano_eje = ?)
		  AND cuenta_siaf != ''
		  AND es_saldo_balance = 0
		  AND es_sin_clasificador = 0
		  AND bnc NOT IN ('000', '999')
		GROUP BY cuenta_siaf
		ORDER BY
			SUM(CASE WHEN fuente = 'formato_b' AND cod_doc_b = '' THEN 100 WHEN fuente = 'formato_b' THEN 10 ELSE 1 END) DESC,
			COUNT(*) DESC
		LIMIT 1
	`
	var cuenta string
	err := r.db.QueryRowContext(ctx, query, rubro, tipoRecurso, anoEje, anoEje, anoEje).Scan(&cuenta)
	if err == nil && cuenta != "" {
		return cuenta
	}

	// 2. Fallback sin restricción de año o clasificador
	queryFallback := `
		SELECT cuenta_siaf
		FROM libro_auxiliar_movimientos
		WHERE rubro = ? AND tipo_recurso = ?
		  AND cuenta_siaf != ''
		  AND es_saldo_balance = 0
		  AND bnc NOT IN ('000', '999')
		GROUP BY cuenta_siaf
		ORDER BY COUNT(*) DESC
		LIMIT 1
	`
	_ = r.db.QueryRowContext(ctx, queryFallback, rubro, tipoRecurso).Scan(&cuenta)
	return cuenta
}

// TieneTechosFinancierosCUT indica si existen registros cargados en cut_techos_financieros
func (r *Repository) TieneTechosFinancierosCUT(ctx context.Context) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM cut_techos_financieros`).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GuardarTechosFinancierosCUT identifica el Rubro, Tipo de Recurso y Cuenta SIAF asociada de los Formatos A y B,
// y persiste los registros reemplazando únicamente los meses contenidos en el archivo para ese Rubro/TR.
func (r *Repository) GuardarTechosFinancierosCUT(
	ctx context.Context,
	res *libroauxiliar.ResultadoParseoTechoCUT,
	rubroManual, trManual string,
) (int, error) {
	if res == nil || len(res.Items) == 0 {
		return 0, fmt.Errorf("no hay registros de Techos Financieros CUT para guardar")
	}

	catalogo, _ := r.ObtenerCatalogoParaCUT(ctx)
	rubroAuto, trAuto := libroauxiliar.ResolverRubroYTipoRecursoCUT(res.NombreRubro, res.NombreTipoRecurso, catalogo)

	rubro := strings.TrimSpace(rubroManual)
	if rubro == "" {
		rubro = rubroAuto
	}
	if len(rubro) == 1 {
		rubro = "0" + rubro
	}

	tr := strings.ToUpper(strings.TrimSpace(trManual))
	if tr == "" {
		tr = trAuto
	}

	// Heurística secundaria: si aún no se identificó Rubro o TR por nombre, buscar coincidencia por Fecha + Monto en Formato B
	if rubro == "" || tr == "" {
		for _, it := range res.Items {
			var rbDB, trDB string
			q := `
				SELECT rubro, tipo_recurso
				FROM libro_auxiliar_movimientos
				WHERE fuente = 'formato_b' AND fecha_doc_b = ? AND ABS(monto - ?) < 0.01
				  AND (? = '' OR rubro = ?)
				LIMIT 1
			`
			if err := r.db.QueryRowContext(ctx, q, it.Fecha, it.Monto, rubro, rubro).Scan(&rbDB, &trDB); err == nil {
				if rubro == "" && rbDB != "" {
					rubro = rbDB
				}
				if tr == "" && trDB != "" {
					tr = trDB
				}
				if rubro != "" && tr != "" {
					break
				}
			}
		}
	}

	if rubro == "" || tr == "" {
		return 0, fmt.Errorf(
			"no se pudo identificar automáticamente el Rubro (%q) o Tipo de Recurso (%q); selecciónalos manualmente al cargar",
			res.NombreRubro, res.NombreTipoRecurso,
		)
	}

	cuentaSIAF := r.IdentificarCuentaSIAFPorRubroTR(ctx, res.AnoEje, rubro, tr)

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

		// Si existe el movimiento exacto en Formato B con una cuenta SIAF específica, usarla y actualizar la cuenta general si estaba vacía
		var ctaExacta string
		errCta := r.db.QueryRowContext(ctx, `
			SELECT cuenta_siaf
			FROM libro_auxiliar_movimientos
			WHERE fuente = 'formato_b' AND ano_eje = ? AND rubro = ? AND tipo_recurso = ?
			  AND fecha_doc_b = ? AND ABS(monto - ?) < 0.01 AND cuenta_siaf != ''
			LIMIT 1
		`, it.AnoEje, rubro, tr, it.Fecha, it.Monto).Scan(&ctaExacta)
		if errCta == nil && ctaExacta != "" {
			it.CuentaSIAF = ctaExacta
			if res.CuentaSIAF == "" {
				res.CuentaSIAF = ctaExacta
				cuentaSIAF = ctaExacta
			}
		}

		periodos[periodoKey{ano: it.AnoEje, mes: it.Mes}] = true
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción para Techos Financieros CUT: %w", err)
	}
	defer tx.Rollback()

	// Reemplazar únicamente los meses incluidos en este archivo para el par (Rubro, TipoRecurso)
	for p := range periodos {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM cut_techos_financieros
			WHERE ano_eje = ? AND mes = ? AND rubro = ? AND tipo_recurso = ?
		`, p.ano, p.mes, rubro, tr); err != nil {
			return 0, fmt.Errorf("error limpiando periodo previo (%s-%02d RB %s TR %s): %w", p.ano, p.mes, rubro, tr, err)
		}
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO cut_techos_financieros (
			ano_eje, mes, dia, fecha,
			rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso,
			cuenta_siaf, concepto, monto, entidad, nombre_archivo
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando inserción de Techos Financieros CUT: %w", err)
	}
	defer stmt.Close()

	for _, it := range res.Items {
		cta := it.CuentaSIAF
		if cta == "" {
			cta = cuentaSIAF
		}
		if _, err := stmt.ExecContext(ctx,
			it.AnoEje, it.Mes, it.Dia, it.Fecha,
			it.Rubro, it.NombreRubro, it.TipoRecurso, it.NombreTipoRecurso,
			cta, it.Concepto, it.Monto, it.Entidad, it.NombreArchivo,
		); err != nil {
			return 0, fmt.Errorf("error insertando registro de Techo Financiero CUT: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando transacción de Techos Financieros CUT: %w", err)
	}

	return len(res.Items), nil
}

// EliminarTechosFinancierosCUT elimina los registros cargados de un Rubro/TR (para un mes específico o todo el año si mes == 0)
func (r *Repository) EliminarTechosFinancierosCUT(ctx context.Context, anoEje, rubro, tipoRecurso string, mes int) error {
	if mes > 0 {
		_, err := r.db.ExecContext(ctx, `
			DELETE FROM cut_techos_financieros
			WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ? AND mes = ?
		`, anoEje, rubro, tipoRecurso, mes)
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM cut_techos_financieros
		WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
	`, anoEje, rubro, tipoRecurso)
	return err
}

// ObtenerMatrizCoberturaTechosCUT construye el tablero de control de los 12 meses del año por cada Rubro / TR / Cuenta SIAF cargado
func (r *Repository) ObtenerMatrizCoberturaTechosCUT(ctx context.Context, anoEje string) ([]*libroauxiliar.FilaMatrizCoberturaCUT, error) {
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
		FROM cut_techos_financieros
		%s
		GROUP BY ano_eje, rubro, tipo_recurso, mes
		ORDER BY ano_eje DESC, rubro ASC, tipo_recurso ASC, mes ASC
	`, whereAno)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando matriz de cobertura Techos CUT: %w", err)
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
				cta = r.IdentificarCuentaSIAFPorRubroTR(ctx, ano, rb, tr)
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

// condicionAlcanceAuditoriaSIAF devuelve la cláusula SQL de filtrado por est_registro en las subpestañas de Auditoría.
// Por defecto ("AX" o vacío) filtra estrictamente registros aprobados ('A' y 'X').
// Cuando el usuario selecciona "TODOS", incluye también los registros en trámite ('V', 'F', 'B').
func condicionAlcanceAuditoriaSIAF(alcance string) string {
	if strings.EqualFold(strings.TrimSpace(alcance), "TODOS") {
		return ""
	}
	return "UPPER(COALESCE(NULLIF(TRIM(est_registro), ''), 'A')) IN ('A', 'X')"
}

// AuditarTechosFinancierosCUT realiza la conciliación detallada entre los registros de Techos Financieros de la CUT
// y los movimientos de ingresos recaudados (Formato B - Fase R) del Libro Auxiliar SIAF.
func (r *Repository) AuditarTechosFinancierosCUT(
	ctx context.Context,
	f libroauxiliar.FiltroAuditoriaLibroAuxiliar,
) (*libroauxiliar.ReporteAuditoriaTechosData, error) {
	ano := strings.TrimSpace(f.AnoEje)
	if ano == "" {
		ano = "2026"
	}
	if strings.TrimSpace(f.AlcanceSIAF) == "" {
		f.AlcanceSIAF = "AX"
	}

	matriz, err := r.ObtenerMatrizCoberturaTechosCUT(ctx, ano)
	if err != nil {
		return nil, err
	}

	// 1. Consultar registros CUT según los filtros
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
	if f.Concepto != "" && !strings.EqualFold(f.Concepto, "todos") {
		condsCUT = append(condsCUT, "UPPER(concepto) = ?")
		argsCUT = append(argsCUT, strings.ToUpper(strings.TrimSpace(f.Concepto)))
	}
	if f.CuentaSIAF != "" && !strings.EqualFold(f.CuentaSIAF, "todos") {
		condsCUT = append(condsCUT, "cuenta_siaf = ?")
		argsCUT = append(argsCUT, f.CuentaSIAF)
	}

	whereCUT := ""
	if len(condsCUT) > 0 {
		whereCUT = "WHERE " + strings.Join(condsCUT, " AND ")
	}

	queryCUT := fmt.Sprintf(`
		SELECT
			id, ano_eje, mes, dia, fecha,
			rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso,
			cuenta_siaf, concepto, monto, entidad, nombre_archivo
		FROM cut_techos_financieros
		%s
		ORDER BY fecha ASC, rubro ASC, tipo_recurso ASC, concepto ASC, id ASC
	`, whereCUT)

	rowsCUT, err := r.db.QueryContext(ctx, queryCUT, argsCUT...)
	if err != nil {
		return nil, fmt.Errorf("error consultando Techos Financieros CUT para auditoría: %w", err)
	}
	defer rowsCUT.Close()

	type scopeKey struct {
		ano string
		mes int
		rb  string
		tr  string
	}

	var listCUT []*libroauxiliar.RegistroTechoCUT
	scopesAuditados := make(map[scopeKey]string) // scopeKey -> cuentaSIAF

	for rowsCUT.Next() {
		it := &libroauxiliar.RegistroTechoCUT{}
		if err := rowsCUT.Scan(
			&it.ID, &it.AnoEje, &it.Mes, &it.Dia, &it.Fecha,
			&it.Rubro, &it.NombreRubro, &it.TipoRecurso, &it.NombreTipoRecurso,
			&it.CuentaSIAF, &it.Concepto, &it.Monto, &it.Entidad, &it.NombreArchivo,
		); err != nil {
			return nil, err
		}
		if it.CuentaSIAF == "" {
			it.CuentaSIAF = r.IdentificarCuentaSIAFPorRubroTR(ctx, it.AnoEje, it.Rubro, it.TipoRecurso)
		}
		it.NombreMes = libroauxiliar.NombreMesEspanol(it.Mes)
		listCUT = append(listCUT, it)

		sk := scopeKey{ano: it.AnoEje, mes: it.Mes, rb: it.Rubro, tr: it.TipoRecurso}
		if scopesAuditados[sk] == "" {
			scopesAuditados[sk] = it.CuentaSIAF
		}
	}

	// Si el usuario filtró explícitamente un Mes y Rubro/TR aunque aún no haya CUT cargado para ese mes, incluir ese scope
	if len(scopesAuditados) == 0 && f.Mes >= 1 && f.Mes <= 12 && f.Rubro != "" {
		cta := f.CuentaSIAF
		if cta == "" && f.TipoRecurso != "" {
			cta = r.IdentificarCuentaSIAFPorRubroTR(ctx, ano, f.Rubro, f.TipoRecurso)
		}
		scopesAuditados[scopeKey{ano: ano, mes: f.Mes, rb: f.Rubro, tr: f.TipoRecurso}] = cta
	}

	// 2. Consultar los movimientos del Libro Auxiliar (Formato B - Fase R) correspondientes a los periodos y Rubro/TR auditados
	var listSIAF []*libroauxiliar.MovimientoSIAF
	if len(scopesAuditados) > 0 {
		var condsSIAF []string
		var argsSIAF []interface{}

		condsSIAF = append(condsSIAF, "fuente = 'formato_b'")
		condsSIAF = append(condsSIAF, "es_saldo_balance = 0")
		if condEst := condicionAlcanceAuditoriaSIAF(f.AlcanceSIAF); condEst != "" {
			condsSIAF = append(condsSIAF, condEst)
		}
		// En RB 07/18/etc. solo entran ingresos presupuestales (sin YG/YC/TC/YT).
		// En RB 08 y 09 (subcuentas CUT TR 7), las asignaciones CUT también ingresan vía Op='YG' en la cuenta 2013-999-999 (bnc='999') con clasificador 0.0.0.0.0.0.
		condsSIAF = append(condsSIAF, `(
			(es_sin_clasificador = 0 AND UPPER(tipo_operacion) NOT IN ('YG', 'YC', 'TC', 'YT'))
			OR (rubro IN ('08', '09') AND UPPER(tipo_operacion) = 'YG' AND bnc = '999')
		)`)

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
			if f.TipoRecurso == "7" {
				// Incluir también los YG en cuenta CUT 2013-999-999 que el SIAF haya etiquetado con TR='0'
				condsSIAF = append(condsSIAF, "(tipo_recurso = ? OR (rubro IN ('08', '09') AND UPPER(tipo_operacion) = 'YG' AND bnc = '999'))")
				argsSIAF = append(argsSIAF, f.TipoRecurso)
			} else {
				condsSIAF = append(condsSIAF, "tipo_recurso = ?")
				argsSIAF = append(argsSIAF, f.TipoRecurso)
			}
		}
		if f.CuentaSIAF != "" && !strings.EqualFold(f.CuentaSIAF, "todos") {
			condsSIAF = append(condsSIAF, "(cuenta_siaf = ? OR (rubro IN ('08', '09') AND bnc = '999'))")
			argsSIAF = append(argsSIAF, f.CuentaSIAF)
		}

		querySIAF := fmt.Sprintf(`
			SELECT
				id, ano_eje, mes, fecha_doc_b, expediente,
				rubro, tipo_recurso, clasificador, cuenta_siaf,
				bnc, tipo_operacion, cod_doc_b, num_doc_b, monto, est_registro
			FROM libro_auxiliar_movimientos
			WHERE %s
			ORDER BY fecha_doc_b ASC, expediente ASC, id ASC
		`, strings.Join(condsSIAF, " AND "))

		rowsSIAF, err := r.db.QueryContext(ctx, querySIAF, argsSIAF...)
		if err != nil {
			return nil, fmt.Errorf("error consultando movimientos Formato B para auditoría: %w", err)
		}
		defer rowsSIAF.Close()

		type ygNetKey struct {
			ano, fecha, exp, rb, tr, cta string
			mes                          int
		}
		ygAggMap := make(map[ygNetKey]*libroauxiliar.MovimientoSIAF)
		var ygAggOrder []ygNetKey

		for rowsSIAF.Next() {
			m := &libroauxiliar.MovimientoSIAF{}
			if err := rowsSIAF.Scan(
				&m.ID, &m.AnoEje, &m.Mes, &m.FechaDocB, &m.Expediente,
				&m.Rubro, &m.TipoRecurso, &m.Clasificador, &m.CuentaSIAF,
				&m.Bnc, &m.TipoOperacion, &m.CodDocB, &m.NumDocB, &m.Monto, &m.EstRegistro,
			); err != nil {
				return nil, err
			}

			esYGCUT := (m.Rubro == "08" || m.Rubro == "09") && m.Bnc == "999" && strings.EqualFold(m.TipoOperacion, "YG")
			trEfectivo := m.TipoRecurso
			if esYGCUT {
				trEfectivo = "7"
				m.TipoRecurso = "7"
			}

			// Filtrar por Concepto si el usuario seleccionó sólo ASIGNACION o INTERESES
			conceptoMov := libroauxiliar.InferirConceptoDesdeClasificadorSIAF(m.Clasificador)
			if esYGCUT {
				conceptoMov = "ASIGNACION"
			}
			if f.Concepto != "" && !strings.EqualFold(f.Concepto, "todos") && !strings.EqualFold(conceptoMov, f.Concepto) {
				continue
			}

			// Verificar que el movimiento pertenezca a uno de los scopes (Ano, Mes, Rubro, TR) auditados
			skExact := scopeKey{ano: m.AnoEje, mes: m.Mes, rb: m.Rubro, tr: trEfectivo}
			skWildcardTR := scopeKey{ano: m.AnoEje, mes: m.Mes, rb: m.Rubro, tr: ""}
			ctaEsperada, okExact := scopesAuditados[skExact]
			_, okWild := scopesAuditados[skWildcardTR]
			if !okExact && !okWild {
				continue
			}

			// En RB 08 y 09 TR 7, las asignaciones CUT ingresan por 2013-999-999 (bnc='999') y los intereses por la subcuenta CUT (ej. 2021-001-066 / 2022-001-067).
			// Para otros rubros (07, 18, etc.), descartar cuentas distintas a ctaEsperada.
			esCuentaCUT0809 := (m.Rubro == "08" || m.Rubro == "09") && trEfectivo == "7" && m.Bnc == "999"
			if ctaEsperada != "" && m.CuentaSIAF != "" && m.CuentaSIAF != ctaEsperada && !esCuentaCUT0809 {
				continue
			}

			// Consolidar reversiones/anulaciones del mismo día en YG (ej. +X, -X, +X en un mismo expediente)
			if esYGCUT {
				yk := ygNetKey{ano: m.AnoEje, mes: m.Mes, fecha: m.FechaDocB, exp: m.Expediente, rb: m.Rubro, tr: trEfectivo, cta: m.CuentaSIAF}
				if existing, exists := ygAggMap[yk]; exists {
					existing.Monto = math.Round((existing.Monto+m.Monto)*100) / 100
				} else {
					ygAggMap[yk] = m
					ygAggOrder = append(ygAggOrder, yk)
				}
				continue
			}

			listSIAF = append(listSIAF, m)
		}

		for _, yk := range ygAggOrder {
			m := ygAggMap[yk]
			if math.Abs(m.Monto) > 0.009 {
				listSIAF = append(listSIAF, m)
			}
		}
	}

	// 3. Algoritmo de emparejamiento 1 a 1 en 5 pasadas
	usedCUT := make([]bool, len(listCUT))
	usedSIAF := make([]bool, len(listSIAF))

	type matchPair struct {
		cutIdx  int
		siafIdx int
		estado  string
		etiqueta string
		obs     string
	}
	var pairs []matchPair

	// Pasada 1: Coincidencia exacta en (AnoEje, Mes, Rubro, TR, Fecha, Concepto, Monto)
	for i, c := range listCUT {
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if c.AnoEje == s.AnoEje && c.Mes == s.Mes && c.Rubro == s.Rubro && c.TipoRecurso == s.TipoRecurso {
				concSIAF := libroauxiliar.InferirConceptoDesdeClasificadorSIAF(s.Clasificador)
				if c.Fecha == s.FechaDocB && c.Concepto == concSIAF && math.Abs(c.Monto-s.Monto) < 0.009 {
					usedCUT[i] = true
					usedSIAF[j] = true
					if s.EsEstadoDistintoA() {
						pairs = append(pairs, matchPair{
							cutIdx:   i,
							siafIdx:  j,
							estado:   libroauxiliar.EstadoAuditoriaObservadoEstado,
							etiqueta: "OBSERVADO (EST. REG != A)",
							obs:      fmt.Sprintf("Coincide en fecha, monto y concepto, pero Est. Registro en SIAF es '%s' (distinto de A)", s.EstRegistro),
						})
					} else {
						pairs = append(pairs, matchPair{
							cutIdx:   i,
							siafIdx:  j,
							estado:   libroauxiliar.EstadoAuditoriaCoincidente,
							etiqueta: "COINCIDENTE",
							obs:      "Coincidencia exacta en fecha, monto, concepto, cuenta SIAF, rubro y TR",
						})
					}
					break
				}
			}
		}
	}

	// Pasada 2: Coincidencia en (AnoEje, Mes, Rubro, TR, Concepto, Monto), pero diferente Fecha en el mes
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if c.AnoEje == s.AnoEje && c.Mes == s.Mes && c.Rubro == s.Rubro && c.TipoRecurso == s.TipoRecurso {
				concSIAF := libroauxiliar.InferirConceptoDesdeClasificadorSIAF(s.Clasificador)
				if c.Concepto == concSIAF && math.Abs(c.Monto-s.Monto) < 0.009 {
					usedCUT[i] = true
					usedSIAF[j] = true
					pairs = append(pairs, matchPair{
						cutIdx:   i,
						siafIdx:  j,
						estado:   libroauxiliar.EstadoAuditoriaDesajusteFecha,
						etiqueta: "DESAJUSTE DE FECHA",
						obs: fmt.Sprintf(
							"Coincide en monto y concepto, pero la fecha CUT (%s) difiere de Fecha Doc. B en SIAF (%s)",
							libroauxiliar.FormatearFechaVisual(c.Fecha),
							libroauxiliar.FormatearFechaVisual(s.FechaDocB),
						),
					})
					break
				}
			}
		}
	}

	// Pasada 3: Coincidencia en (AnoEje, Mes, Rubro, TR, Fecha, Monto), pero diferente Concepto/Clasificador
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if c.AnoEje == s.AnoEje && c.Mes == s.Mes && c.Rubro == s.Rubro && c.TipoRecurso == s.TipoRecurso {
				if c.Fecha == s.FechaDocB && math.Abs(c.Monto-s.Monto) < 0.009 {
					concSIAF := libroauxiliar.InferirConceptoDesdeClasificadorSIAF(s.Clasificador)
					usedCUT[i] = true
					usedSIAF[j] = true
					pairs = append(pairs, matchPair{
						cutIdx:   i,
						siafIdx:  j,
						estado:   libroauxiliar.EstadoAuditoriaDesajusteConcepto,
						etiqueta: "DESAJUSTE DE CONCEPTO",
						obs: fmt.Sprintf(
							"Coincide en fecha y monto, pero el concepto CUT (%s) difiere del clasificador SIAF (%s -> %s)",
							c.Concepto, s.Clasificador, concSIAF,
						),
					})
					break
				}
			}
		}
	}

	// Pasada 4: Coincidencia en (AnoEje, Mes, Rubro, TR, Fecha, Concepto), pero diferente Monto
	for i, c := range listCUT {
		if usedCUT[i] {
			continue
		}
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if c.AnoEje == s.AnoEje && c.Mes == s.Mes && c.Rubro == s.Rubro && c.TipoRecurso == s.TipoRecurso {
				concSIAF := libroauxiliar.InferirConceptoDesdeClasificadorSIAF(s.Clasificador)
				if c.Fecha == s.FechaDocB && c.Concepto == concSIAF {
					usedCUT[i] = true
					usedSIAF[j] = true
					dif := math.Round((c.Monto-s.Monto)*100) / 100
					pairs = append(pairs, matchPair{
						cutIdx:   i,
						siafIdx:  j,
						estado:   libroauxiliar.EstadoAuditoriaDesajusteMonto,
						etiqueta: "DESAJUSTE DE MONTO",
						obs:      fmt.Sprintf("Coincide en fecha y concepto, pero existe diferencia de monto (Dif: S/. %.2f)", dif),
					})
					break
				}
			}
		}
	}

	// Pasada 5a: Registros en CUT sin par en Libro Auxiliar SIAF
	for i := range listCUT {
		if !usedCUT[i] {
			pairs = append(pairs, matchPair{
				cutIdx:   i,
				siafIdx:  -1,
				estado:   libroauxiliar.EstadoAuditoriaFaltanteEnSIAF,
				etiqueta: "FALTANTE EN LIBRO AUXILIAR",
				obs:      "Registrado en Techos Financieros CUT, pero no figura en el Libro Auxiliar SIAF (Formato B)",
			})
		}
	}

	// Pasada 5b: Registros en Libro Auxiliar SIAF sin par en CUT
	for j := range listSIAF {
		if !usedSIAF[j] {
			pairs = append(pairs, matchPair{
				cutIdx:   -1,
				siafIdx:  j,
				estado:   libroauxiliar.EstadoAuditoriaFaltanteEnCUT,
				etiqueta: "FALTANTE EN CUT",
				obs:      "Registrado en el Libro Auxiliar SIAF (Formato B), pero no figura en el Reporte de Techos Financieros CUT",
			})
		}
	}

	// Construir ítems de resultado y calcular KPIs globales
	rep := &libroauxiliar.ReporteAuditoriaTechosData{
		AnoEje:          ano,
		Mes:             f.Mes,
		NombreMes:       libroauxiliar.NombreMesEspanol(f.Mes),
		Filtro:          f,
		FiltroDesc:      construirDescripcionFiltroAuditoria(f),
		TieneDatosCUT:   len(matriz) > 0,
		MatrizCobertura: matriz,
	}

	var todosItems []*libroauxiliar.ItemAuditoriaTechoCUT
	for _, p := range pairs {
		item := &libroauxiliar.ItemAuditoriaTechoCUT{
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
			item.ConceptoCUT = c.Concepto
			item.MontoCUT = c.Monto
			item.ArchivoCUT = c.NombreArchivo
		}

		if p.siafIdx >= 0 {
			s := listSIAF[p.siafIdx]
			item.TieneSIAF = true
			if item.AnoEje == "" {
				item.AnoEje = s.AnoEje
				item.Mes = s.Mes
				item.NombreMes = libroauxiliar.NombreMesEspanol(s.Mes)
				item.Rubro = s.Rubro
				item.TipoRecurso = s.TipoRecurso
				item.RubroTR = fmt.Sprintf("%s-%s", s.Rubro, s.TipoRecurso)
			}
			if s.CuentaSIAF != "" {
				item.CuentaSIAF = s.CuentaSIAF
			}
			item.FechaISOSIAF = s.FechaDocB
			item.FechaSIAF = libroauxiliar.FormatearFechaVisual(s.FechaDocB)
			item.ExpedienteSIAF = s.Expediente
			item.ClasificadorSIAF = s.Clasificador
			item.ConceptoSIAF = libroauxiliar.InferirConceptoDesdeClasificadorSIAF(s.Clasificador)
			item.EstRegistroSIAF = s.EstRegistro
			item.MontoSIAF = s.Monto
		}

		item.Diferencia = math.Round((item.MontoCUT-item.MontoSIAF)*100) / 100

		// Contabilizar KPIs antes de aplicar filtro de EstadoAuditoria (o sobre el conjunto evaluado)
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

		// Filtrar por EstadoAuditoria si fue solicitado en la vista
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

	// Ordenar cronológicamente por fecha (CUT o SIAF), Rubro/TR y Concepto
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
			return fi < fj
		}
		if todosItems[i].RubroTR != todosItems[j].RubroTR {
			return todosItems[i].RubroTR < todosItems[j].RubroTR
		}
		return todosItems[i].ConceptoCUT < todosItems[j].ConceptoCUT
	})

	for idx, it := range todosItems {
		it.NumeroOrden = idx + 1
	}

	rep.Items = todosItems
	rep.DiferenciaNeta = math.Round((rep.TotalMontoCUT-rep.TotalMontoSIAF)*100) / 100

	return rep, nil
}

func cumpleFiltroEstadoAuditoria(estadoItem, filtroEstado string) bool {
	fe := strings.ToUpper(strings.TrimSpace(filtroEstado))
	if fe == "" || fe == "TODOS" {
		return true
	}
	switch fe {
	case "COINCIDENTE", "COINCIDENTES":
		return estadoItem == libroauxiliar.EstadoAuditoriaCoincidente
	case "DESAJUSTES", "OBSERVADOS":
		return estadoItem == libroauxiliar.EstadoAuditoriaDesajusteFecha ||
			estadoItem == libroauxiliar.EstadoAuditoriaDesajusteConcepto ||
			estadoItem == libroauxiliar.EstadoAuditoriaDesajusteMonto ||
			estadoItem == libroauxiliar.EstadoAuditoriaObservadoEstado
	case "DISCREPANCIAS":
		return estadoItem != libroauxiliar.EstadoAuditoriaCoincidente
	case "FALTANTE_EN_SIAF":
		return estadoItem == libroauxiliar.EstadoAuditoriaFaltanteEnSIAF
	case "FALTANTE_EN_CUT":
		return estadoItem == libroauxiliar.EstadoAuditoriaFaltanteEnCUT
	default:
		return estadoItem == fe
	}
}

func construirDescripcionFiltroAuditoria(f libroauxiliar.FiltroAuditoriaLibroAuxiliar) string {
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
	if f.Concepto != "" && f.Concepto != "todos" {
		partes = append(partes, "Concepto: "+strings.ToUpper(f.Concepto))
	}
	if f.EstadoAuditoria != "" && f.EstadoAuditoria != "todos" {
		partes = append(partes, "Estado: "+strings.ToUpper(f.EstadoAuditoria))
	}
	if strings.EqualFold(strings.TrimSpace(f.AlcanceSIAF), "TODOS") {
		partes = append(partes, "SIAF: Incluir en trámite (A, X, V, F, B)")
	} else {
		partes = append(partes, "SIAF: Solo Aprobados (A y X)")
	}
	return strings.Join(partes, " | ")
}
