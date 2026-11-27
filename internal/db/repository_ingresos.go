package db

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"

	"ejec-report/internal/ingresos"
)

// GuardarOReemplazarIngresos inserta un lote de registros aplicando la estrategia de clave única
func (r *Repository) GuardarOReemplazarIngresos(ctx context.Context, items []*ingresos.IngresoItem, modo string) (int, error) {
	if len(items) == 0 {
		return 0, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción de ingresos: %w", err)
	}
	defer tx.Rollback()

	stmtFind, err := tx.PrepareContext(ctx, `
		SELECT id FROM ingresos_municipales
		WHERE ano_eje = ? AND mes = ? AND rubro = ? AND tipo_recurso = ? AND recurso_mef = ?
		  AND tipo_ingreso = ? AND origen = ? AND fuente = ? AND ano_cta = ? AND bnc = ? AND cta = ?
		  AND COALESCE(NULLIF(grupo_estado, ''), 'AX') = ?
		  AND ABS(porcentaje_corriente - ?) < 0.001
		  AND ABS(porcentaje_capital - ?) < 0.001
		  AND ABS(porcentaje_deuda - ?) < 0.001
		  AND nombre_cuenta = ?
		ORDER BY id ASC
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando búsqueda de ingresos: %w", err)
	}
	defer stmtFind.Close()

	stmtInsert, err := tx.PrepareContext(ctx, `
		INSERT INTO ingresos_municipales (
			ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
			monto_autorizado, monto_acreditado,
			porcentaje_corriente, porcentaje_capital, porcentaje_deuda,
			monto_corriente, monto_capital, monto_deuda,
			es_ajuste_manual, nombre_cuenta, esta_embargado, es_proyectado,
			fuente, ano_cta, bnc, cta, grupo_estado
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando sentencia de inserción de ingresos: %w", err)
	}
	defer stmtInsert.Close()

	stmtUpdate, err := tx.PrepareContext(ctx, `
		UPDATE ingresos_municipales SET
			monto_autorizado = ?,
			monto_acreditado = ?,
			porcentaje_corriente = ?,
			porcentaje_capital = ?,
			porcentaje_deuda = ?,
			monto_corriente = ?,
			monto_capital = ?,
			monto_deuda = ?,
			es_ajuste_manual = ?,
			nombre_cuenta = ?,
			esta_embargado = ?,
			es_proyectado = ?,
			fecha_registro = CURRENT_TIMESTAMP
		WHERE id = ?
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando sentencia de actualización de ingresos: %w", err)
	}
	defer stmtUpdate.Close()

	stmtCuenta, err := tx.PrepareContext(ctx, `
		INSERT OR IGNORE INTO cuentas_bancarias_siaf (ano_cta, bnc, cta, origen, nombre_cuenta)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando sentencia de catálogo de cuentas SIAF: %w", err)
	}
	defer stmtCuenta.Close()

	idsUsados := make(map[int64]bool)
	guardados := 0
	for _, it := range items {
		esAjuste := 0
		if it.EsAjusteManual {
			esAjuste = 1
		}
		estaEmbargado := 0
		if it.EstaEmbargado {
			estaEmbargado = 1
		}
		esProy := 0
		if it.EsProyectado {
			esProy = 1
		}
		fuente := strings.ToLower(strings.TrimSpace(it.Fuente))
		if fuente == "" {
			fuente = "propia"
		}
		grupoEst := strings.ToUpper(strings.TrimSpace(it.GrupoEstado))
		if grupoEst != "VF" {
			grupoEst = "AX"
		}

		if it.AnoCta != "" || it.Bnc != "" || it.Cta != "" {
			_, _ = stmtCuenta.ExecContext(ctx, it.AnoCta, it.Bnc, it.Cta, it.Origen, it.NombreCuenta)
		}

		var matchID int64
		rowsMatch, err := stmtFind.QueryContext(ctx,
			it.AnoEje, it.Mes, it.Rubro, it.TipoRecurso, it.RecursoMEF,
			it.TipoIngreso, it.Origen, fuente, it.AnoCta, it.Bnc, it.Cta, grupoEst,
			it.PorcentajeCorriente, it.PorcentajeCapital, it.PorcentajeDeuda, it.NombreCuenta,
		)
		if err == nil {
			for rowsMatch.Next() {
				var candID int64
				if err := rowsMatch.Scan(&candID); err == nil && !idsUsados[candID] {
					matchID = candID
					break
				}
			}
			rowsMatch.Close()
		}

		if matchID > 0 {
			idsUsados[matchID] = true
			if modo == "reemplazar" {
				res, err := stmtUpdate.ExecContext(ctx,
					it.MontoAutorizado, it.MontoAcreditado,
					it.PorcentajeCorriente, it.PorcentajeCapital, it.PorcentajeDeuda,
					it.MontoCorriente, it.MontoCapital, it.MontoDeuda,
					esAjuste, it.NombreCuenta, estaEmbargado, esProy,
					matchID,
				)
				if err != nil {
					return 0, fmt.Errorf("error actualizando ingreso ID %d: %w", matchID, err)
				}
				if rows, _ := res.RowsAffected(); rows > 0 {
					guardados++
				}
			}
			continue
		}

		res, err := stmtInsert.ExecContext(ctx,
			it.AnoEje, it.Mes, it.TipoIngreso, it.Rubro, it.TipoRecurso, it.RecursoMEF, it.Origen,
			it.MontoAutorizado, it.MontoAcreditado,
			it.PorcentajeCorriente, it.PorcentajeCapital, it.PorcentajeDeuda,
			it.MontoCorriente, it.MontoCapital, it.MontoDeuda,
			esAjuste, it.NombreCuenta, estaEmbargado, esProy,
			fuente, it.AnoCta, it.Bnc, it.Cta, grupoEst,
		)
		if err != nil {
			return 0, fmt.Errorf("error insertando ingreso (Año %s, Mes %d, RB %s, Rec %s, TR %s): %w", it.AnoEje, it.Mes, it.Rubro, it.RecursoMEF, it.TipoRecurso, err)
		}
		if newID, err := res.LastInsertId(); err == nil && newID > 0 {
			idsUsados[newID] = true
		}
		if rows, _ := res.RowsAffected(); rows > 0 {
			guardados++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error al confirmar transacción de ingresos: %w", err)
	}

	return guardados, nil
}

// ObtenerCatalogoRecursos retorna la lista y mapa de recursos MEF para mapeo rápido
func (r *Repository) ObtenerCatalogoRecursos(ctx context.Context) ([]*ingresos.RecursoMEF, map[string]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, rubro, nombre_rubro, recurso_mef, nombre_recurso_mef, tipo_recurso
		FROM catalogo_recursos_mef
		ORDER BY rubro, recurso_mef
	`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var lista []*ingresos.RecursoMEF
	mapa := make(map[string]string)

	for rows.Next() {
		var it ingresos.RecursoMEF
		if err := rows.Scan(&it.ID, &it.Rubro, &it.NombreRubro, &it.RecursoMEF, &it.NombreRecursoMEF, &it.TipoRecurso); err != nil {
			return nil, nil, err
		}
		lista = append(lista, &it)
		// Clave rubro_recurso, ej: "07_458" -> "A", "18_090" -> "H"
		clave := fmt.Sprintf("%s_%s", it.Rubro, it.RecursoMEF)
		mapa[clave] = it.TipoRecurso
	}

	return lista, mapa, nil
}

// ObtenerReglasDistribucion retorna las reglas de porcentaje y un mapa indexado por "rubro_tr"
func (r *Repository) ObtenerReglasDistribucion(ctx context.Context) ([]*ingresos.ReglaDistribucion, map[string]*ingresos.ReglaDistribucion, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, rubro, tipo_recurso, porcentaje_corriente, porcentaje_capital, porcentaje_deuda, descripcion
		FROM distribucion_reglas
		ORDER BY rubro, tipo_recurso
	`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var lista []*ingresos.ReglaDistribucion
	mapa := make(map[string]*ingresos.ReglaDistribucion)

	for rows.Next() {
		var it ingresos.ReglaDistribucion
		if err := rows.Scan(&it.ID, &it.Rubro, &it.TipoRecurso, &it.PorcentajeCorriente, &it.PorcentajeCapital, &it.PorcentajeDeuda, &it.Descripcion); err != nil {
			return nil, nil, err
		}
		lista = append(lista, &it)
		clave := fmt.Sprintf("%s_%s", it.Rubro, it.TipoRecurso)
		mapa[clave] = &it
	}

	return lista, mapa, nil
}

// GuardarReglaDistribucion inserta o actualiza una regla de porcentaje por Rubro y TR
func (r *Repository) GuardarReglaDistribucion(ctx context.Context, regla *ingresos.ReglaDistribucion) error {
	query := `
		INSERT INTO distribucion_reglas (rubro, tipo_recurso, porcentaje_corriente, porcentaje_capital, porcentaje_deuda, descripcion)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(rubro, tipo_recurso) DO UPDATE SET
			porcentaje_corriente = excluded.porcentaje_corriente,
			porcentaje_capital = excluded.porcentaje_capital,
			porcentaje_deuda = excluded.porcentaje_deuda,
			descripcion = excluded.descripcion
	`
	_, err := r.db.ExecContext(ctx, query, regla.Rubro, regla.TipoRecurso, regla.PorcentajeCorriente, regla.PorcentajeCapital, regla.PorcentajeDeuda, regla.Descripcion)
	return err
}

// RecalcularDistribucionIngresos recalcula los montos corriente, capital y deuda de los registros filtrados
// empleando la regla de distribución del Rubro y TR especificados. Solo afecta a tipos 'A' (Asignación) e 'I' (Interés),
// excluyendo siempre 'S' (Saldo de balance).
func (r *Repository) RecalcularDistribucionIngresos(ctx context.Context, f ingresos.FiltroIngresos, regla *ingresos.ReglaDistribucion) (int, error) {
	if regla == nil {
		return 0, fmt.Errorf("regla de distribución no especificada")
	}

	whereClauses := []string{
		"rubro = ?",
		"tipo_recurso = ?",
		"tipo_ingreso IN ('A', 'I')",
	}
	args := []interface{}{regla.Rubro, regla.TipoRecurso}

	if f.AnoEje != "" && f.AnoEje != "todos" {
		whereClauses = append(whereClauses, "ano_eje = ?")
		args = append(args, f.AnoEje)
	}
	if f.Mes > 0 && f.Mes <= 12 {
		whereClauses = append(whereClauses, "mes = ?")
		args = append(args, f.Mes)
	}
	if f.TipoIngreso == "A" || f.TipoIngreso == "I" {
		whereClauses = append(whereClauses, "tipo_ingreso = ?")
		args = append(args, f.TipoIngreso)
	}
	if f.Origen != "" && f.Origen != "todos" {
		whereClauses = append(whereClauses, "origen = ?")
		args = append(args, f.Origen)
	}
	if f.Fuente != "" && f.Fuente != "todos" {
		whereClauses = append(whereClauses, "fuente = ?")
		args = append(args, f.Fuente)
	}
	if strings.EqualFold(strings.TrimSpace(f.AlcanceEstado), "solo_ax") {
		whereClauses = append(whereClauses, "COALESCE(NULLIF(grupo_estado, ''), 'AX') = 'AX'")
	}
	if f.EstaEmbargado == "si" || f.EstaEmbargado == "1" || f.EstaEmbargado == "true" {
		whereClauses = append(whereClauses, "esta_embargado = 1")
	} else if f.EstaEmbargado == "no" || f.EstaEmbargado == "0" || f.EstaEmbargado == "false" {
		whereClauses = append(whereClauses, "esta_embargado = 0")
	}

	busq := strings.TrimSpace(f.Busqueda)
	if busq != "" {
		whereClauses = append(whereClauses, "(rubro LIKE ? OR tipo_recurso LIKE ? OR recurso_mef LIKE ? OR nombre_cuenta LIKE ? OR bnc LIKE ? OR cta LIKE ?)")
		args = append(args, "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%")
	}

	selectQuery := "SELECT id, monto_acreditado FROM ingresos_municipales WHERE " + strings.Join(whereClauses, " AND ")
	rows, err := r.db.QueryContext(ctx, selectQuery, args...)
	if err != nil {
		return 0, fmt.Errorf("error consultando ingresos para recalcular: %w", err)
	}

	type targetRow struct {
		id              int64
		montoAcreditado float64
	}
	var targets []targetRow
	for rows.Next() {
		var t targetRow
		if err := rows.Scan(&t.id, &t.montoAcreditado); err != nil {
			rows.Close()
			return 0, fmt.Errorf("error leyendo ingreso para recalcular: %w", err)
		}
		targets = append(targets, t)
	}
	rows.Close()

	if len(targets) == 0 {
		return 0, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción de recálculo: %w", err)
	}
	defer tx.Rollback()

	stmtUpd, err := tx.PrepareContext(ctx, `
		UPDATE ingresos_municipales SET
			porcentaje_corriente = ?,
			porcentaje_capital = ?,
			porcentaje_deuda = ?,
			monto_corriente = ?,
			monto_capital = ?,
			monto_deuda = ?,
			es_ajuste_manual = 0,
			fecha_registro = CURRENT_TIMESTAMP
		WHERE id = ? AND tipo_ingreso IN ('A', 'I')
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando actualización de recálculo: %w", err)
	}
	defer stmtUpd.Close()

	pctCte := regla.PorcentajeCorriente
	pctCap := regla.PorcentajeCapital
	pctDeuda := regla.PorcentajeDeuda
	sumaPct := pctCte + pctCap + pctDeuda

	actualizados := 0
	for _, t := range targets {
		mAcred := t.montoAcreditado
		mCte := math.Round(mAcred*(pctCte/100.0)*100) / 100
		mDeuda := math.Round(mAcred*(pctDeuda/100.0)*100) / 100
		var mCap float64
		if pctCap > 0 && math.Abs(sumaPct-100.0) < 0.01 {
			mCap = math.Round((mAcred-mCte-mDeuda)*100) / 100
		} else {
			mCap = math.Round(mAcred*(pctCap/100.0)*100) / 100
			if pctDeuda > 0 && pctCap == 0 && math.Abs(sumaPct-100.0) < 0.01 {
				mDeuda = math.Round((mAcred-mCte)*100) / 100
			}
		}

		res, err := stmtUpd.ExecContext(ctx, pctCte, pctCap, pctDeuda, mCte, mCap, mDeuda, t.id)
		if err != nil {
			return 0, fmt.Errorf("error actualizando ingreso ID %d: %w", t.id, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			actualizados++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando recálculo de ingresos: %w", err)
	}

	return actualizados, nil
}

// ObtenerFuentePredeterminadaIngresos retorna 'propia' si tiene datos, o 'formato_b' si solo Formato B tiene datos
func (r *Repository) ObtenerFuentePredeterminadaIngresos(ctx context.Context) string {
	var cntPropia, cntFB int
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ingresos_municipales WHERE fuente = 'propia'").Scan(&cntPropia)
	if cntPropia > 0 {
		return "propia"
	}
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ingresos_municipales WHERE fuente = 'formato_b'").Scan(&cntFB)
	if cntFB > 0 {
		return "formato_b"
	}
	return "propia"
}

// ConsultarMatrizIngresos construye el reporte matricial (Rubro + TR vs 12 Meses)
func (r *Repository) ConsultarMatrizIngresos(ctx context.Context, anoEje string, rubro string, fuenteOpt ...string) (*ingresos.MatrizIngresosResponse, error) {
	where := "WHERE 1=1"
	var args []interface{}

	fuente := ""
	if len(fuenteOpt) > 0 {
		fuente = strings.TrimSpace(fuenteOpt[0])
	}
	alcanceEstado := "todos"
	if len(fuenteOpt) > 1 && strings.TrimSpace(fuenteOpt[1]) != "" {
		alcanceEstado = strings.ToLower(strings.TrimSpace(fuenteOpt[1]))
	}

	if fuente != "" && fuente != "todos" {
		where += " AND i.fuente = ?"
		args = append(args, fuente)
	}
	if alcanceEstado == "solo_ax" {
		where += " AND COALESCE(NULLIF(i.grupo_estado, ''), 'AX') = 'AX'"
	}

	if anoEje != "" && anoEje != "todos" {
		where += " AND i.ano_eje = ?"
		args = append(args, anoEje)
	} else {
		// Tomar el año más reciente si no se especifica
		var maxAno sql.NullString
		_ = r.db.QueryRowContext(ctx, "SELECT MAX(ano_eje) FROM ingresos_municipales").Scan(&maxAno)
		if maxAno.Valid && maxAno.String != "" {
			anoEje = maxAno.String
			where += " AND i.ano_eje = ?"
			args = append(args, anoEje)
		}
	}

	if rubro != "" && rubro != "todos" {
		where += " AND i.rubro = ?"
		args = append(args, rubro)
	}

	query := `
		SELECT 
			i.rubro,
			i.tipo_recurso,
			COALESCE(MAX(c.nombre_rubro), i.rubro) as nombre_rubro,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 1 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m1,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 2 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m2,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 3 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m3,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 4 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m4,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 5 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m5,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 6 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m6,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 7 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m7,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 8 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m8,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 9 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m9,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 10 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m10,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 11 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m11,
			ROUND(COALESCE(SUM(CASE WHEN i.mes = 12 THEN i.monto_acreditado ELSE 0 END), 0), 2) as m12,
			ROUND(COALESCE(SUM(i.monto_acreditado), 0), 2) as total
		FROM ingresos_municipales i
		LEFT JOIN catalogo_recursos_mef c ON i.rubro = c.rubro AND (i.recurso_mef = c.recurso_mef OR i.tipo_recurso = c.tipo_recurso)
		` + where + `
		GROUP BY i.rubro, i.tipo_recurso
		ORDER BY i.rubro ASC, i.tipo_recurso ASC
	`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando matriz de ingresos: %w", err)
	}
	defer rows.Close()

	resp := &ingresos.MatrizIngresosResponse{
		AnoEje:        anoEje,
		Fuente:        fuente,
		AlcanceEstado: alcanceEstado,
		Filas:         make([]*ingresos.FilaMatriz, 0),
	}

	for rows.Next() {
		var fila ingresos.FilaMatriz
		err := rows.Scan(
			&fila.Rubro, &fila.TipoRecurso, &fila.NombreRubro,
			&fila.Meses[0], &fila.Meses[1], &fila.Meses[2], &fila.Meses[3],
			&fila.Meses[4], &fila.Meses[5], &fila.Meses[6], &fila.Meses[7],
			&fila.Meses[8], &fila.Meses[9], &fila.Meses[10], &fila.Meses[11],
			&fila.Total,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando fila de matriz: %w", err)
		}

		for m := 0; m < 12; m++ {
			resp.Totales.Meses[m] += fila.Meses[m]
		}
		resp.Totales.Total += fila.Total

		resp.Filas = append(resp.Filas, &fila)
	}

	for m := 0; m < 12; m++ {
		resp.Totales.Meses[m] = math.Round(resp.Totales.Meses[m]*100) / 100
	}
	resp.Totales.Total = math.Round(resp.Totales.Total*100) / 100

	return resp, nil
}

// ConsultarDatosGrafico genera la serie mensual para Chart.js para un Rubro y TR dados
func (r *Repository) ConsultarDatosGrafico(ctx context.Context, anoEje, rubro, tipoRecurso string, fuenteOpt ...string) (*ingresos.DatosGraficoResponse, error) {
	if anoEje == "" || anoEje == "todos" {
		var maxAno sql.NullString
		_ = r.db.QueryRowContext(ctx, "SELECT MAX(ano_eje) FROM ingresos_municipales").Scan(&maxAno)
		if maxAno.Valid && maxAno.String != "" {
			anoEje = maxAno.String
		}
	}

	// Por defecto Foncomun 07 - A
	if rubro == "" {
		rubro = "07"
	}
	if tipoRecurso == "" {
		tipoRecurso = "A"
	}

	fuente := ""
	if len(fuenteOpt) > 0 {
		fuente = strings.TrimSpace(fuenteOpt[0])
	}
	alcanceEstado := "todos"
	if len(fuenteOpt) > 1 && strings.TrimSpace(fuenteOpt[1]) != "" {
		alcanceEstado = strings.ToLower(strings.TrimSpace(fuenteOpt[1]))
	}

	where := "WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?"
	args := []interface{}{anoEje, rubro, tipoRecurso}
	if fuente != "" && fuente != "todos" {
		where += " AND fuente = ?"
		args = append(args, fuente)
	}
	if alcanceEstado == "solo_ax" {
		where += " AND COALESCE(NULLIF(grupo_estado, ''), 'AX') = 'AX'"
	}

	query := `
		SELECT 
			mes, 
			ROUND(COALESCE(SUM(monto_acreditado), 0), 2)
		FROM ingresos_municipales
		` + where + `
		GROUP BY mes
		ORDER BY mes ASC
	`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando gráfico de ingresos: %w", err)
	}
	defer rows.Close()

	valores := make([]float64, 12)
	total := 0.0

	for rows.Next() {
		var m int
		var monto float64
		if err := rows.Scan(&m, &monto); err == nil {
			if m >= 1 && m <= 12 {
				valores[m-1] = monto
				total += monto
			}
		}
	}

	return &ingresos.DatosGraficoResponse{
		AnoEje:        anoEje,
		Fuente:        fuente,
		AlcanceEstado: alcanceEstado,
		Rubro:         rubro,
		TipoRecurso:   tipoRecurso,
		Etiquetas:     []string{"Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Set", "Oct", "Nov", "Dic"},
		Valores:       valores,
		Total:         math.Round(total*100) / 100,
	}, nil
}

// ConsultarIngresosPaginados filtra y pagina los registros de ingresos a 100 por página
func (r *Repository) ConsultarIngresosPaginados(ctx context.Context, f ingresos.FiltroIngresos) (*ingresos.ResultadoPaginadoIngresos, error) {
	var whereClauses []string
	var args []interface{}

	if f.AnoEje != "" && f.AnoEje != "todos" {
		whereClauses = append(whereClauses, "ano_eje = ?")
		args = append(args, f.AnoEje)
	}
	if f.Mes > 0 && f.Mes <= 12 {
		whereClauses = append(whereClauses, "mes = ?")
		args = append(args, f.Mes)
	}
	if f.Rubro != "" && f.Rubro != "todos" {
		whereClauses = append(whereClauses, "rubro = ?")
		args = append(args, f.Rubro)
	}
	if f.TipoRecurso != "" && f.TipoRecurso != "todos" {
		whereClauses = append(whereClauses, "tipo_recurso = ?")
		args = append(args, f.TipoRecurso)
	}
	if f.TipoIngreso != "" && f.TipoIngreso != "todos" {
		whereClauses = append(whereClauses, "tipo_ingreso = ?")
		args = append(args, f.TipoIngreso)
	}
	if f.Origen != "" && f.Origen != "todos" {
		whereClauses = append(whereClauses, "origen = ?")
		args = append(args, f.Origen)
	}
	if f.Fuente != "" && f.Fuente != "todos" {
		whereClauses = append(whereClauses, "fuente = ?")
		args = append(args, f.Fuente)
	}
	if strings.EqualFold(strings.TrimSpace(f.AlcanceEstado), "solo_ax") {
		whereClauses = append(whereClauses, "COALESCE(NULLIF(grupo_estado, ''), 'AX') = 'AX'")
	}
	if f.EstaEmbargado == "si" || f.EstaEmbargado == "1" || f.EstaEmbargado == "true" {
		whereClauses = append(whereClauses, "esta_embargado = 1")
	} else if f.EstaEmbargado == "no" || f.EstaEmbargado == "0" || f.EstaEmbargado == "false" {
		whereClauses = append(whereClauses, "esta_embargado = 0")
	}

	if f.EsProyectado == "si" || f.EsProyectado == "1" || f.EsProyectado == "true" {
		whereClauses = append(whereClauses, "es_proyectado = 1")
	} else if f.EsProyectado == "no" || f.EsProyectado == "0" || f.EsProyectado == "false" {
		whereClauses = append(whereClauses, "es_proyectado = 0")
	}

	busq := strings.TrimSpace(f.Busqueda)
	if busq != "" {
		whereClauses = append(whereClauses, "(rubro LIKE ? OR tipo_recurso LIKE ? OR recurso_mef LIKE ? OR nombre_cuenta LIKE ? OR bnc LIKE ? OR cta LIKE ?)")
		args = append(args, "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%")
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	// 1. Totales acumulados
	totalsQuery := `
		SELECT 
			COUNT(*),
			COALESCE(SUM(monto_acreditado), 0),
			COALESCE(SUM(monto_corriente), 0),
			COALESCE(SUM(monto_capital), 0),
			COALESCE(SUM(monto_deuda), 0)
		FROM ingresos_municipales
	` + whereSQL

	var totalReg int
	var totAcred, totCte, totCap, totDeuda float64
	err := r.db.QueryRowContext(ctx, totalsQuery, args...).Scan(&totalReg, &totAcred, &totCte, &totCap, &totDeuda)
	if err != nil {
		return nil, fmt.Errorf("error calculando totales de ingresos: %w", err)
	}

	porPagina := f.PorPagina
	if porPagina <= 0 {
		porPagina = 100
	}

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
	if totalReg > 0 {
		desde = offset + 1
		hasta = offset + porPagina
		if hasta > totalReg {
			hasta = totalReg
		}
	}

	// 2. Consulta paginada
	query := `
		SELECT 
			id, ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
			monto_autorizado, monto_acreditado,
			porcentaje_corriente, porcentaje_capital, porcentaje_deuda,
			monto_corriente, monto_capital, monto_deuda,
			es_ajuste_manual, nombre_cuenta, esta_embargado, es_proyectado,
			fuente, ano_cta, bnc, cta, COALESCE(NULLIF(grupo_estado, ''), 'AX'), fecha_registro
		FROM ingresos_municipales
	` + whereSQL + " ORDER BY CAST(ano_eje AS INTEGER) DESC, mes DESC, rubro ASC, tipo_recurso ASC LIMIT ? OFFSET ?"

	pageArgs := append(append([]interface{}{}, args...), porPagina, offset)
	rows, err := r.db.QueryContext(ctx, query, pageArgs...)
	if err != nil {
		return nil, fmt.Errorf("error ejecutando consulta paginada de ingresos: %w", err)
	}
	defer rows.Close()

	var items []*ingresos.IngresoItem
	for rows.Next() {
		var it ingresos.IngresoItem
		var esAjuste int
		var estaEmbargado int
		var esProy int
		err := rows.Scan(
			&it.ID, &it.AnoEje, &it.Mes, &it.TipoIngreso, &it.Rubro, &it.TipoRecurso, &it.RecursoMEF, &it.Origen,
			&it.MontoAutorizado, &it.MontoAcreditado,
			&it.PorcentajeCorriente, &it.PorcentajeCapital, &it.PorcentajeDeuda,
			&it.MontoCorriente, &it.MontoCapital, &it.MontoDeuda,
			&esAjuste, &it.NombreCuenta, &estaEmbargado, &esProy,
			&it.Fuente, &it.AnoCta, &it.Bnc, &it.Cta, &it.GrupoEstado, &it.FechaRegistro,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando fila de ingreso: %w", err)
		}
		it.EsAjusteManual = (esAjuste == 1)
		it.EstaEmbargado = (estaEmbargado == 1)
		it.EsProyectado = (esProy == 1)
		items = append(items, &it)
	}

	return &ingresos.ResultadoPaginadoIngresos{
		Items:           items,
		TotalAcreditado: math.Round(totAcred*100) / 100,
		TotalCorriente:  math.Round(totCte*100) / 100,
		TotalCapital:    math.Round(totCap*100) / 100,
		TotalDeuda:      math.Round(totDeuda*100) / 100,
		Paginacion: ingresos.PaginacionIngresos{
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
		},
	}, nil
}

// ObtenerIngresoPorID obtiene un registro individual para edición
func (r *Repository) ObtenerIngresoPorID(ctx context.Context, id int64) (*ingresos.IngresoItem, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT 
			id, ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
			monto_autorizado, monto_acreditado,
			porcentaje_corriente, porcentaje_capital, porcentaje_deuda,
			monto_corriente, monto_capital, monto_deuda,
			es_ajuste_manual, nombre_cuenta, esta_embargado, es_proyectado,
			fuente, ano_cta, bnc, cta, COALESCE(NULLIF(grupo_estado, ''), 'AX'), fecha_registro
		FROM ingresos_municipales WHERE id = ?
	`, id)

	var it ingresos.IngresoItem
	var esAjuste int
	var estaEmbargado int
	var esProy int
	err := row.Scan(
		&it.ID, &it.AnoEje, &it.Mes, &it.TipoIngreso, &it.Rubro, &it.TipoRecurso, &it.RecursoMEF, &it.Origen,
		&it.MontoAutorizado, &it.MontoAcreditado,
		&it.PorcentajeCorriente, &it.PorcentajeCapital, &it.PorcentajeDeuda,
		&it.MontoCorriente, &it.MontoCapital, &it.MontoDeuda,
		&esAjuste, &it.NombreCuenta, &estaEmbargado, &esProy,
		&it.Fuente, &it.AnoCta, &it.Bnc, &it.Cta, &it.GrupoEstado, &it.FechaRegistro,
	)
	if err != nil {
		return nil, err
	}
	it.EsAjusteManual = (esAjuste == 1)
	it.EstaEmbargado = (estaEmbargado == 1)
	it.EsProyectado = (esProy == 1)
	return &it, nil
}

// GuardarIngresoManual actualiza o inserta un registro individual de ingreso
func (r *Repository) GuardarIngresoManual(ctx context.Context, it *ingresos.IngresoItem) error {
	esAjuste := 0
	if it.EsAjusteManual {
		esAjuste = 1
	}
	estaEmbargado := 0
	if it.EstaEmbargado {
		estaEmbargado = 1
	}
	esProy := 0
	if it.EsProyectado {
		esProy = 1
	}
	fuente := strings.ToLower(strings.TrimSpace(it.Fuente))
	if fuente == "" {
		fuente = "propia"
	}

	if it.AnoCta != "" || it.Bnc != "" || it.Cta != "" {
		_, _ = r.db.ExecContext(ctx, `
			INSERT OR IGNORE INTO cuentas_bancarias_siaf (ano_cta, bnc, cta, origen, nombre_cuenta)
			VALUES (?, ?, ?, ?, ?)
		`, it.AnoCta, it.Bnc, it.Cta, it.Origen, it.NombreCuenta)
	}

	if it.ID > 0 {
		query := `
			UPDATE ingresos_municipales SET
				ano_eje = ?, mes = ?, tipo_ingreso = ?, rubro = ?, tipo_recurso = ?, recurso_mef = ?, origen = ?,
				monto_autorizado = ?, monto_acreditado = ?,
				porcentaje_corriente = ?, porcentaje_capital = ?, porcentaje_deuda = ?,
				monto_corriente = ?, monto_capital = ?, monto_deuda = ?,
				es_ajuste_manual = ?, nombre_cuenta = ?, esta_embargado = ?, es_proyectado = ?,
				fuente = ?, ano_cta = ?, bnc = ?, cta = ?, fecha_registro = CURRENT_TIMESTAMP
			WHERE id = ?
		`
		_, err := r.db.ExecContext(ctx, query,
			it.AnoEje, it.Mes, it.TipoIngreso, it.Rubro, it.TipoRecurso, it.RecursoMEF, it.Origen,
			it.MontoAutorizado, it.MontoAcreditado,
			it.PorcentajeCorriente, it.PorcentajeCapital, it.PorcentajeDeuda,
			it.MontoCorriente, it.MontoCapital, it.MontoDeuda,
			esAjuste, it.NombreCuenta, estaEmbargado, esProy,
			fuente, it.AnoCta, it.Bnc, it.Cta, it.ID,
		)
		return err
	}

	// Insertar nuevo registro manual (independiente de otros ingresos del mismo mes/rubro/TR)
	query := `
		INSERT INTO ingresos_municipales (
			ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
			monto_autorizado, monto_acreditado,
			porcentaje_corriente, porcentaje_capital, porcentaje_deuda,
			monto_corriente, monto_capital, monto_deuda,
			es_ajuste_manual, nombre_cuenta, esta_embargado, es_proyectado,
			fuente, ano_cta, bnc, cta
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query,
		it.AnoEje, it.Mes, it.TipoIngreso, it.Rubro, it.TipoRecurso, it.RecursoMEF, it.Origen,
		it.MontoAutorizado, it.MontoAcreditado,
		it.PorcentajeCorriente, it.PorcentajeCapital, it.PorcentajeDeuda,
		it.MontoCorriente, it.MontoCapital, it.MontoDeuda,
		esAjuste, it.NombreCuenta, estaEmbargado, esProy,
		fuente, it.AnoCta, it.Bnc, it.Cta,
	)
	if err != nil {
		return err
	}
	if newID, err := res.LastInsertId(); err == nil {
		it.ID = newID
	}
	return nil
}

// EliminarIngreso suprime un registro por ID
func (r *Repository) EliminarIngreso(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ingresos_municipales WHERE id = ?", id)
	return err
}

// ObtenerAnosIngresos retorna los años disponibles con registros de ingresos
func (r *Repository) ObtenerAnosIngresos(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT DISTINCT ano_eje FROM ingresos_municipales ORDER BY ano_eje DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var anos []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err == nil {
			anos = append(anos, a)
		}
	}
	return anos, nil
}

// ObtenerRubrosYTiposRecursoIngresos retorna los rubros y TR con registros
func (r *Repository) ObtenerRubrosYTiposRecursoIngresos(ctx context.Context, anoEje string) ([]string, []string, error) {
	where := ""
	var args []interface{}
	if anoEje != "" && anoEje != "todos" {
		where = " WHERE ano_eje = ?"
		args = append(args, anoEje)
	}

	rubrosRows, err := r.db.QueryContext(ctx, "SELECT DISTINCT rubro FROM ingresos_municipales "+where+" ORDER BY rubro", args...)
	var rubros []string
	if err == nil {
		defer rubrosRows.Close()
		for rubrosRows.Next() {
			var rb string
			if err := rubrosRows.Scan(&rb); err == nil {
				rubros = append(rubros, rb)
			}
		}
	}

	trRows, err := r.db.QueryContext(ctx, "SELECT DISTINCT tipo_recurso FROM ingresos_municipales "+where+" ORDER BY tipo_recurso", args...)
	var trs []string
	if err == nil {
		defer trRows.Close()
		for trRows.Next() {
			var tr string
			if err := trRows.Scan(&tr); err == nil {
				trs = append(trs, tr)
			}
		}
	}

	return rubros, trs, nil
}

// ConsultarIngresosParaExportar retorna todos los registros de ingresos coincidentes sin paginar
func (r *Repository) ConsultarIngresosParaExportar(ctx context.Context, f ingresos.FiltroIngresos) ([]*ingresos.IngresoItem, error) {
	var whereClauses []string
	var args []interface{}

	if f.AnoEje != "" && f.AnoEje != "todos" {
		whereClauses = append(whereClauses, "ano_eje = ?")
		args = append(args, f.AnoEje)
	}
	if f.Mes > 0 && f.Mes <= 12 {
		whereClauses = append(whereClauses, "mes = ?")
		args = append(args, f.Mes)
	}
	if f.Rubro != "" && f.Rubro != "todos" {
		whereClauses = append(whereClauses, "rubro = ?")
		args = append(args, f.Rubro)
	}
	if f.TipoRecurso != "" && f.TipoRecurso != "todos" {
		whereClauses = append(whereClauses, "tipo_recurso = ?")
		args = append(args, f.TipoRecurso)
	}
	if f.TipoIngreso != "" && f.TipoIngreso != "todos" {
		whereClauses = append(whereClauses, "tipo_ingreso = ?")
		args = append(args, f.TipoIngreso)
	}
	if f.Origen != "" && f.Origen != "todos" {
		whereClauses = append(whereClauses, "origen = ?")
		args = append(args, f.Origen)
	}
	if f.Fuente != "" && f.Fuente != "todos" {
		whereClauses = append(whereClauses, "fuente = ?")
		args = append(args, f.Fuente)
	}
	if strings.EqualFold(strings.TrimSpace(f.AlcanceEstado), "solo_ax") {
		whereClauses = append(whereClauses, "COALESCE(NULLIF(grupo_estado, ''), 'AX') = 'AX'")
	}
	if f.EstaEmbargado == "si" || f.EstaEmbargado == "1" || f.EstaEmbargado == "true" {
		whereClauses = append(whereClauses, "esta_embargado = 1")
	} else if f.EstaEmbargado == "no" || f.EstaEmbargado == "0" || f.EstaEmbargado == "false" {
		whereClauses = append(whereClauses, "esta_embargado = 0")
	}

	if f.EsProyectado == "si" || f.EsProyectado == "1" || f.EsProyectado == "true" {
		whereClauses = append(whereClauses, "es_proyectado = 1")
	} else if f.EsProyectado == "no" || f.EsProyectado == "0" || f.EsProyectado == "false" {
		whereClauses = append(whereClauses, "es_proyectado = 0")
	}

	busq := strings.TrimSpace(f.Busqueda)
	if busq != "" {
		whereClauses = append(whereClauses, "(rubro LIKE ? OR tipo_recurso LIKE ? OR recurso_mef LIKE ? OR nombre_cuenta LIKE ? OR bnc LIKE ? OR cta LIKE ?)")
		args = append(args, "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%", "%"+busq+"%")
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := `
		SELECT 
			id, ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
			monto_autorizado, monto_acreditado,
			porcentaje_corriente, porcentaje_capital, porcentaje_deuda,
			monto_corriente, monto_capital, monto_deuda,
			es_ajuste_manual, nombre_cuenta, esta_embargado, es_proyectado,
			fuente, ano_cta, bnc, cta, COALESCE(NULLIF(grupo_estado, ''), 'AX'), fecha_registro
		FROM ingresos_municipales
	` + whereSQL + " ORDER BY CAST(ano_eje AS INTEGER) DESC, mes ASC, rubro ASC, tipo_recurso ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error ejecutando consulta de ingresos para exportar: %w", err)
	}
	defer rows.Close()

	var items []*ingresos.IngresoItem
	for rows.Next() {
		var it ingresos.IngresoItem
		var esAjuste int
		var estaEmbargado int
		var esProy int
		err := rows.Scan(
			&it.ID, &it.AnoEje, &it.Mes, &it.TipoIngreso, &it.Rubro, &it.TipoRecurso, &it.RecursoMEF, &it.Origen,
			&it.MontoAutorizado, &it.MontoAcreditado,
			&it.PorcentajeCorriente, &it.PorcentajeCapital, &it.PorcentajeDeuda,
			&it.MontoCorriente, &it.MontoCapital, &it.MontoDeuda,
			&esAjuste, &it.NombreCuenta, &estaEmbargado, &esProy,
			&it.Fuente, &it.AnoCta, &it.Bnc, &it.Cta, &it.GrupoEstado, &it.FechaRegistro,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando fila de ingreso para exportar: %w", err)
		}
		it.EsAjusteManual = (esAjuste == 1)
		it.EstaEmbargado = (estaEmbargado == 1)
		it.EsProyectado = (esProy == 1)
		items = append(items, &it)
	}

	return items, nil
}


// ObtenerCuentasBancariasSIAF retorna el catálogo de combinaciones (Año, Bnc, Cta.) del Formato B
func (r *Repository) ObtenerCuentasBancariasSIAF(ctx context.Context) ([]*ingresos.CuentaBancariaSIAF, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, ano_cta, bnc, cta, origen, nombre_banco, numero_cuenta, nombre_cuenta, esta_embargado
		FROM cuentas_bancarias_siaf
		ORDER BY ano_cta, bnc, cta
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []*ingresos.CuentaBancariaSIAF
	for rows.Next() {
		var c ingresos.CuentaBancariaSIAF
		var emb int
		if err := rows.Scan(&c.ID, &c.AnoCta, &c.Bnc, &c.Cta, &c.Origen, &c.NombreBanco, &c.NumeroCuenta, &c.NombreCuenta, &emb); err != nil {
			return nil, err
		}
		c.EstaEmbargado = (emb == 1)
		lista = append(lista, &c)
	}
	return lista, nil
}
