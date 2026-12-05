package db

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"ejec-report/internal/libroauxiliar"
)

// ObtenerMapaCuentasEEEBN retorna todas las equivalencias registradas entre cuentas BN (SIAFMIB) y cuentas SIAF.
func (r *Repository) ObtenerMapaCuentasEEEBN(ctx context.Context) ([]*libroauxiliar.MapaCuentaEEEBN, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, numero_cuenta_bn, nombre_cuenta_bn, rubro, tipo_recurso_bn, cuenta_siaf_bn, cuenta_siaf_cut, tipo_recurso_cut
		FROM eee_cuentas_mapa
		ORDER BY rubro ASC, numero_cuenta_bn ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*libroauxiliar.MapaCuentaEEEBN
	for rows.Next() {
		m := &libroauxiliar.MapaCuentaEEEBN{}
		if err := rows.Scan(
			&m.ID, &m.NumeroCuentaBN, &m.NombreCuentaBN, &m.Rubro,
			&m.TipoRecursoBN, &m.CuentaSIAFBN, &m.CuentaSIAFCUT, &m.TipoRecursoCUT,
		); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// GuardarMapaCuentaEEEBN registra o actualiza una equivalencia Cuenta BN <-> Cuenta SIAF.
func (r *Repository) GuardarMapaCuentaEEEBN(ctx context.Context, m *libroauxiliar.MapaCuentaEEEBN) error {
	if m == nil {
		return fmt.Errorf("mapa de cuenta EEE vacío")
	}
	numBN := libroauxiliar.NormalizarNumeroCuentaBN(m.NumeroCuentaBN)
	if numBN == "" {
		return fmt.Errorf("número de cuenta BN requerido")
	}
	rb := strings.TrimSpace(m.Rubro)
	if len(rb) == 1 {
		rb = "0" + rb
	}
	trBN := strings.ToUpper(strings.TrimSpace(m.TipoRecursoBN))
	if trBN == "" {
		trBN = "0"
	}
	trCUT := strings.ToUpper(strings.TrimSpace(m.TipoRecursoCUT))
	if trCUT == "" {
		trCUT = "7"
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO eee_cuentas_mapa (numero_cuenta_bn, nombre_cuenta_bn, rubro, tipo_recurso_bn, cuenta_siaf_bn, cuenta_siaf_cut, tipo_recurso_cut)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(numero_cuenta_bn) DO UPDATE SET
			nombre_cuenta_bn = CASE WHEN excluded.nombre_cuenta_bn != '' THEN excluded.nombre_cuenta_bn ELSE eee_cuentas_mapa.nombre_cuenta_bn END,
			rubro = excluded.rubro,
			tipo_recurso_bn = excluded.tipo_recurso_bn,
			cuenta_siaf_bn = excluded.cuenta_siaf_bn,
			cuenta_siaf_cut = CASE WHEN excluded.cuenta_siaf_cut != '' THEN excluded.cuenta_siaf_cut ELSE eee_cuentas_mapa.cuenta_siaf_cut END,
			tipo_recurso_cut = excluded.tipo_recurso_cut
	`, numBN, strings.TrimSpace(m.NombreCuentaBN), rb, trBN, strings.TrimSpace(m.CuentaSIAFBN), strings.TrimSpace(m.CuentaSIAFCUT), trCUT)
	return err
}

// TieneMovimientosEEEBN indica si existen registros cargados en eee_movimientos_bn.
func (r *Repository) TieneMovimientosEEEBN(ctx context.Context) (bool, error) {
	var cnt int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM eee_movimientos_bn`).Scan(&cnt)
	return cnt > 0, err
}

// GuardarMovimientosEEEBN resuelve la cuenta SIAF y Rubro asociados al número de cuenta BN,
// y reemplaza únicamente los registros de esa cuenta comprendidos en el rango [PeriodoDesde, PeriodoHasta] del archivo.
func (r *Repository) GuardarMovimientosEEEBN(
	ctx context.Context,
	res *libroauxiliar.ResultadoParseoEEEBN,
	rubroManual, cuentaSIAFManual string,
) (int, error) {
	if res == nil || len(res.Items) == 0 {
		return 0, fmt.Errorf("no hay movimientos EEE BN para guardar")
	}
	numBN := libroauxiliar.NormalizarNumeroCuentaBN(res.NumeroCuentaBN)
	if numBN == "" {
		return 0, fmt.Errorf("no se pudo identificar el número de cuenta BN en %q", res.NombreArchivo)
	}
	res.NumeroCuentaBN = numBN

	// 1. Buscar equivalencia en eee_cuentas_mapa
	var mapaFound libroauxiliar.MapaCuentaEEEBN
	errMapa := r.db.QueryRowContext(ctx, `
		SELECT id, numero_cuenta_bn, nombre_cuenta_bn, rubro, tipo_recurso_bn, cuenta_siaf_bn, cuenta_siaf_cut, tipo_recurso_cut
		FROM eee_cuentas_mapa WHERE numero_cuenta_bn = ?
	`, numBN).Scan(
		&mapaFound.ID, &mapaFound.NumeroCuentaBN, &mapaFound.NombreCuentaBN,
		&mapaFound.Rubro, &mapaFound.TipoRecursoBN, &mapaFound.CuentaSIAFBN,
		&mapaFound.CuentaSIAFCUT, &mapaFound.TipoRecursoCUT,
	)

	rubro := strings.TrimSpace(rubroManual)
	if len(rubro) == 1 {
		rubro = "0" + rubro
	}
	cuentaSIAF := strings.TrimSpace(cuentaSIAFManual)
	trBN := "0"

	if errMapa == nil {
		if rubro == "" {
			rubro = mapaFound.Rubro
		}
		if cuentaSIAF == "" {
			cuentaSIAF = mapaFound.CuentaSIAFBN
		}
		if mapaFound.TipoRecursoBN != "" {
			trBN = mapaFound.TipoRecursoBN
		}
	}

	// Inferencia por nombre de cuenta BN si aún no está mapeada
	if rubro == "" {
		upperNom := strings.ToUpper(res.NombreCuentaBN + " " + res.NombreArchivo)
		switch {
		case strings.Contains(upperNom, "RDR") || strings.Contains(upperNom, "RECURSOS DIRECTAMENTE"):
			rubro = "09"
		case strings.Contains(upperNom, "IMPUEST") || strings.Contains(upperNom, "_IM_"):
			rubro = "08"
		}
	}
	if cuentaSIAF == "" && rubro != "" {
		cuentaSIAF = r.IdentificarCuentaSIAFPorRubroTR(ctx, res.AnoEje, rubro, trBN)
	}

	// Si el usuario especificó mapeo manual o se resolvió una cuenta nueva, guardarlo en eee_cuentas_mapa
	if rubro != "" && cuentaSIAF != "" && (errMapa != nil || rubroManual != "" || cuentaSIAFManual != "") {
		_ = r.GuardarMapaCuentaEEEBN(ctx, &libroauxiliar.MapaCuentaEEEBN{
			NumeroCuentaBN: numBN,
			NombreCuentaBN: res.NombreCuentaBN,
			Rubro:          rubro,
			TipoRecursoBN:  trBN,
			CuentaSIAFBN:   cuentaSIAF,
			CuentaSIAFCUT:  mapaFound.CuentaSIAFCUT,
			TipoRecursoCUT: "7",
		})
	}

	res.Rubro = rubro
	res.TipoRecurso = trBN
	res.CuentaSIAF = cuentaSIAF

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción EEE BN: %w", err)
	}
	defer tx.Rollback()

	// Reemplazar solo los registros de esta cuenta BN en el rango de fechas del archivo subido
	if res.PeriodoDesde != "" && res.PeriodoHasta != "" {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM eee_movimientos_bn
			WHERE numero_cuenta_bn = ? AND fecha >= ? AND fecha <= ?
		`, numBN, res.PeriodoDesde, res.PeriodoHasta); err != nil {
			return 0, fmt.Errorf("error limpiando rango previo de EEE BN: %w", err)
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM eee_movimientos_bn WHERE numero_cuenta_bn = ? AND ano_eje = ?
		`, numBN, res.AnoEje); err != nil {
			return 0, fmt.Errorf("error limpiando año previo de EEE BN: %w", err)
		}
	}

	if res.TieneSaldoInicial && res.AnoEje != "" {
		_, _ = tx.ExecContext(ctx, `
			DELETE FROM eee_movimientos_bn WHERE numero_cuenta_bn = ? AND ano_eje = ? AND es_saldo_inicial = 1
		`, numBN, res.AnoEje)
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO eee_movimientos_bn (
			ano_eje, mes, dia, fecha, numero_cuenta_bn, nombre_cuenta_bn,
			codigo_entidad, entidad, rubro, tipo_recurso, cuenta_siaf,
			transaccion, codificacion, cheque_norm, cargo, abono, saldo,
			es_saldo_inicial, orden_archivo, periodo_desde, periodo_hasta, nombre_archivo
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("error preparando inserción EEE BN: %w", err)
	}
	defer stmt.Close()

	for _, it := range res.Items {
		it.Rubro = rubro
		it.TipoRecurso = trBN
		it.CuentaSIAF = cuentaSIAF
		esIni := 0
		if it.EsSaldoInicial {
			esIni = 1
		}
		if _, err := stmt.ExecContext(ctx,
			it.AnoEje, it.Mes, it.Dia, it.Fecha,
			numBN, it.NombreCuentaBN, it.CodigoEntidad, it.Entidad,
			rubro, trBN, cuentaSIAF,
			it.Transaccion, it.Codificacion, it.ChequeNorm,
			it.Cargo, it.Abono, it.Saldo,
			esIni, it.OrdenArchivo, res.PeriodoDesde, res.PeriodoHasta, res.NombreArchivo,
		); err != nil {
			return 0, fmt.Errorf("error insertando movimiento EEE BN: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando transacción EEE BN: %w", err)
	}

	return res.TotalMovimientos, nil
}

// EliminarMovimientosEEEBN elimina todos los movimientos cargados de una cuenta BN en un año fiscal.
func (r *Repository) EliminarMovimientosEEEBN(ctx context.Context, anoEje, numeroCuentaBN string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM eee_movimientos_bn WHERE ano_eje = ? AND numero_cuenta_bn = ?
	`, anoEje, libroauxiliar.NormalizarNumeroCuentaBN(numeroCuentaBN))
	return err
}

// ObtenerResumenCuentasEEECargadas devuelve el tablero resumen por cuenta BN cargada.
func (r *Repository) ObtenerResumenCuentasEEECargadas(ctx context.Context, anoEje string) ([]*libroauxiliar.ResumenCuentaEEECargada, error) {
	whereAno := ""
	var args []interface{}
	if anoEje != "" && !strings.EqualFold(anoEje, "todos") {
		whereAno = "WHERE e.ano_eje = ?"
		args = append(args, anoEje)
	}

	query := fmt.Sprintf(`
		SELECT
			e.ano_eje,
			e.numero_cuenta_bn,
			MAX(e.nombre_cuenta_bn),
			MAX(e.rubro),
			MAX(e.tipo_recurso),
			MAX(e.cuenta_siaf),
			COALESCE(MAX(m.cuenta_siaf_cut), ''),
			MIN(CASE WHEN e.periodo_desde != '' THEN e.periodo_desde ELSE e.fecha END),
			MAX(CASE WHEN e.periodo_hasta != '' THEN e.periodo_hasta ELSE e.fecha END),
			COALESCE(SUM(CASE WHEN e.es_saldo_inicial = 1 THEN e.saldo ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN e.es_saldo_inicial = 0 THEN e.abono ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN e.es_saldo_inicial = 0 THEN e.cargo ELSE 0 END), 0),
			SUM(CASE WHEN e.es_saldo_inicial = 0 THEN 1 ELSE 0 END),
			MAX(e.nombre_archivo)
		FROM eee_movimientos_bn e
		LEFT JOIN eee_cuentas_mapa m ON m.numero_cuenta_bn = e.numero_cuenta_bn
		%s
		GROUP BY e.ano_eje, e.numero_cuenta_bn
		ORDER BY e.ano_eje DESC, MAX(e.rubro) ASC, e.numero_cuenta_bn ASC
	`, whereAno)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*libroauxiliar.ResumenCuentaEEECargada
	for rows.Next() {
		rc := &libroauxiliar.ResumenCuentaEEECargada{}
		var pDesde, pHasta string
		if err := rows.Scan(
			&rc.AnoEje, &rc.NumeroCuentaBN, &rc.NombreCuentaBN,
			&rc.Rubro, &rc.TipoRecurso, &rc.CuentaSIAF, &rc.CuentaSIAFCUT,
			&pDesde, &pHasta, &rc.SaldoInicial, &rc.TotalAbonos, &rc.TotalCargos,
			&rc.TotalMovs, &rc.NombreArchivo,
		); err != nil {
			return nil, err
		}
		rc.PeriodoDesde = libroauxiliar.FormatearFechaVisual(pDesde)
		rc.PeriodoHasta = libroauxiliar.FormatearFechaVisual(pHasta)
		rc.TotalAbonos = math.Round(rc.TotalAbonos*100) / 100
		rc.TotalCargos = math.Round(rc.TotalCargos*100) / 100
		rc.SaldoFinal = math.Round((rc.SaldoInicial+rc.TotalAbonos-rc.TotalCargos)*100) / 100
		list = append(list, rc)
	}
	return list, rows.Err()
}

func diffDiasISO(f1, f2 string) int {
	t1, e1 := time.Parse("2006-01-02", f1)
	t2, e2 := time.Parse("2006-01-02", f2)
	if e1 != nil || e2 != nil {
		return 9999
	}
	d := t1.Sub(t2).Hours() / 24.0
	if d < 0 {
		d = -d
	}
	return int(math.Round(d))
}

func cumpleFiltroEstadoEEE(estado, filtro string) bool {
	f := strings.ToUpper(strings.TrimSpace(filtro))
	if f == "" || f == "TODOS" {
		return true
	}
	switch f {
	case "COINCIDENTE":
		return estado == libroauxiliar.EstadoAuditoriaCoincidente
	case "DISCREPANCIAS":
		return estado != libroauxiliar.EstadoAuditoriaCoincidente
	case "DESAJUSTES":
		return estado == libroauxiliar.EstadoAuditoriaDesajusteFecha ||
			estado == libroauxiliar.EstadoAuditoriaDesajusteMonto ||
			estado == libroauxiliar.EstadoAuditoriaObservadoEstado
	case "FALTANTE_EN_SIAF":
		return estado == libroauxiliar.EstadoAuditoriaFaltanteEnSIAF
	case "FALTANTE_EN_EEE":
		return estado == libroauxiliar.EstadoAuditoriaFaltanteEnEEE
	default:
		return estado == f
	}
}

// AuditarEEEBN ejecuta la conciliación completa de Estados Bancarios Electrónicos BN (Abonos vs Formato B,
// Cargos vs Formato A) y el tablero de auditoría integral de traslados 'YG' (BN <-> SIAF <-> CUT).
func (r *Repository) AuditarEEEBN(
	ctx context.Context,
	f libroauxiliar.FiltroAuditoriaEEEBN,
) (*libroauxiliar.ReporteAuditoriaEEEData, error) {
	ano := strings.TrimSpace(f.AnoEje)
	if ano == "" {
		ano = "2026"
	}
	if strings.TrimSpace(f.AlcanceSIAF) == "" {
		f.AlcanceSIAF = "AX"
	}

	cuentasCargadas, err := r.ObtenerResumenCuentasEEECargadas(ctx, ano)
	if err != nil {
		return nil, err
	}
	cuentasMapa, err := r.ObtenerMapaCuentasEEEBN(ctx)
	if err != nil {
		return nil, err
	}

	rep := &libroauxiliar.ReporteAuditoriaEEEData{
		AnoEje:          ano,
		Mes:             f.Mes,
		NombreMes:       libroauxiliar.NombreMesEspanol(f.Mes),
		Filtro:          f,
		FiltroDesc:      construirDescripcionFiltroAuditoriaEEE(f),
		TieneDatosEEE:   len(cuentasCargadas) > 0,
		CuentasCargadas: cuentasCargadas,
		CuentasMapa:     cuentasMapa,
	}

	// Mapa rápido de cuentaSIAF -> MapaCuentaEEEBN y rubro -> MapaCuentaEEEBN
	mapaByCtaBN := make(map[string]*libroauxiliar.MapaCuentaEEEBN)
	mapaByCtaSIAF := make(map[string]*libroauxiliar.MapaCuentaEEEBN)
	mapaByRubro := make(map[string]*libroauxiliar.MapaCuentaEEEBN)
	for _, m := range cuentasMapa {
		mapaByCtaBN[m.NumeroCuentaBN] = m
		if m.CuentaSIAFBN != "" {
			mapaByCtaSIAF[m.CuentaSIAFBN] = m
		}
		if m.Rubro != "" {
			mapaByRubro[m.Rubro] = m
		}
	}

	// 1. Cargar movimientos EEE BN (excluyendo saldo inicial) según filtro
	var condsEEE []string
	var argsEEE []interface{}
	condsEEE = append(condsEEE, "es_saldo_inicial = 0")
	if ano != "" && !strings.EqualFold(ano, "todos") {
		condsEEE = append(condsEEE, "ano_eje = ?")
		argsEEE = append(argsEEE, ano)
	}
	if f.Mes >= 1 && f.Mes <= 12 {
		condsEEE = append(condsEEE, "mes = ?")
		argsEEE = append(argsEEE, f.Mes)
	}
	if f.Rubro != "" && !strings.EqualFold(f.Rubro, "todos") {
		condsEEE = append(condsEEE, "rubro = ?")
		argsEEE = append(argsEEE, f.Rubro)
	}
	if f.NumeroCuentaBN != "" && !strings.EqualFold(f.NumeroCuentaBN, "todos") {
		condsEEE = append(condsEEE, "numero_cuenta_bn = ?")
		argsEEE = append(argsEEE, libroauxiliar.NormalizarNumeroCuentaBN(f.NumeroCuentaBN))
	}

	queryEEE := fmt.Sprintf(`
		SELECT
			id, ano_eje, mes, dia, fecha, numero_cuenta_bn, nombre_cuenta_bn,
			rubro, tipo_recurso, cuenta_siaf, transaccion, codificacion, cheque_norm,
			cargo, abono, saldo, periodo_desde, periodo_hasta, nombre_archivo
		FROM eee_movimientos_bn
		WHERE %s
		ORDER BY fecha ASC, orden_archivo ASC, id ASC
	`, strings.Join(condsEEE, " AND "))

	rowsEEE, err := r.db.QueryContext(ctx, queryEEE, argsEEE...)
	if err != nil {
		return nil, fmt.Errorf("error consultando movimientos EEE BN: %w", err)
	}
	defer rowsEEE.Close()

	var eeeAbonos []*libroauxiliar.MovimientoEEEBN
	var eeeCargos []*libroauxiliar.MovimientoEEEBN
	rangosPorCtaSIAF := make(map[string]*rangoCuentaEEE)
	rubrosAuditados := make(map[string]bool)

	for rowsEEE.Next() {
		m := &libroauxiliar.MovimientoEEEBN{}
		if err := rowsEEE.Scan(
			&m.ID, &m.AnoEje, &m.Mes, &m.Dia, &m.Fecha,
			&m.NumeroCuentaBN, &m.NombreCuentaBN, &m.Rubro, &m.TipoRecurso, &m.CuentaSIAF,
			&m.Transaccion, &m.Codificacion, &m.ChequeNorm,
			&m.Cargo, &m.Abono, &m.Saldo, &m.PeriodoDesde, &m.PeriodoHasta, &m.NombreArchivo,
		); err != nil {
			return nil, err
		}
		if m.CuentaSIAF != "" {
			rc, ok := rangosPorCtaSIAF[m.CuentaSIAF]
			if !ok {
				rc = &rangoCuentaEEE{minF: m.PeriodoDesde, maxF: m.PeriodoHasta, numBN: m.NumeroCuentaBN, rubro: m.Rubro}
				if rc.minF == "" {
					rc.minF = m.Fecha
				}
				if rc.maxF == "" {
					rc.maxF = m.Fecha
				}
				rangosPorCtaSIAF[m.CuentaSIAF] = rc
			} else {
				if m.Fecha < rc.minF {
					rc.minF = m.Fecha
				}
				if m.Fecha > rc.maxF {
					rc.maxF = m.Fecha
				}
			}
		}
		if m.Rubro != "" {
			rubrosAuditados[m.Rubro] = true
		}
		if m.Abono > 0 {
			eeeAbonos = append(eeeAbonos, m)
		}
		if m.Cargo > 0 {
			eeeCargos = append(eeeCargos, m)
		}
	}

	var todosItems []*libroauxiliar.ItemAuditoriaEEEBN

	// 2. Conciliar ABONOS BN vs. Ingresos Formato B en las cuentas SIAF BN auditadas
	if len(rangosPorCtaSIAF) > 0 && !strings.EqualFold(f.TipoMovimiento, "CARGO") {
		abonoItems := r.conciliarAbonosEEE(ctx, ano, f.Mes, f.AlcanceSIAF, eeeAbonos, rangosPorCtaSIAF)
		todosItems = append(todosItems, abonoItems...)
	}

	// 3. Conciliar CARGOS BN vs. Salidas Formato A en las cuentas SIAF BN auditadas
	if len(rangosPorCtaSIAF) > 0 && !strings.EqualFold(f.TipoMovimiento, "ABONO") {
		cargoItems := r.conciliarCargosEEE(ctx, ano, f.Mes, f.AlcanceSIAF, eeeCargos, rangosPorCtaSIAF, rubrosAuditados)
		todosItems = append(todosItems, cargoItems...)
	}

	// 4. Acumular KPIs globales y aplicar filtros de búsqueda y estado
	busqUpper := strings.ToUpper(strings.TrimSpace(f.Busqueda))
	busqCheque := libroauxiliar.NormalizarChequeBN(busqUpper)

	var filtrados []*libroauxiliar.ItemAuditoriaEEEBN
	for _, it := range todosItems {
		if it.Sentido == "ABONO" {
			if it.TieneEEE {
				rep.TotalAbonosEEEGlobal = math.Round((rep.TotalAbonosEEEGlobal+it.MontoEEE)*100) / 100
			}
			if it.TieneSIAF {
				rep.TotalIngresosSIAFGlobal = math.Round((rep.TotalIngresosSIAFGlobal+it.MontoSIAF)*100) / 100
			}
		} else {
			if it.TieneEEE {
				rep.TotalCargosEEEGlobal = math.Round((rep.TotalCargosEEEGlobal+it.MontoEEE)*100) / 100
			}
			if it.TieneSIAF {
				rep.TotalSalidasSIAFGlobal = math.Round((rep.TotalSalidasSIAFGlobal+it.MontoSIAF)*100) / 100
			}
		}

		switch it.Estado {
		case libroauxiliar.EstadoAuditoriaCoincidente:
			rep.CountCoincidentes++
		case libroauxiliar.EstadoAuditoriaFaltanteEnSIAF:
			rep.CountFaltantesSIAF++
		case libroauxiliar.EstadoAuditoriaFaltanteEnEEE:
			rep.CountFaltantesEEE++
		default:
			rep.CountDesajustes++
		}

		if !cumpleFiltroEstadoEEE(it.Estado, f.EstadoAuditoria) {
			continue
		}
		if busqUpper != "" {
			match := strings.Contains(strings.ToUpper(it.ExpedienteSIAF), busqUpper) ||
				strings.Contains(strings.ToUpper(it.CodificacionEEE), busqUpper) ||
				strings.Contains(strings.ToUpper(it.DocumentoBSIAF), busqUpper) ||
				strings.Contains(strings.ToUpper(it.TransaccionEEE), busqUpper) ||
				strings.Contains(strings.ToUpper(it.Observacion), busqUpper)
			if !match && busqCheque != "" {
				match = strings.Contains(libroauxiliar.NormalizarChequeBN(it.CodificacionEEE), busqCheque) ||
					strings.Contains(libroauxiliar.NormalizarChequeBN(it.DocumentoBSIAF), busqCheque)
			}
			if !match {
				continue
			}
		}

		if it.TieneEEE {
			rep.TotalMontoEEEFiltro = math.Round((rep.TotalMontoEEEFiltro+it.MontoEEE)*100) / 100
		}
		if it.TieneSIAF {
			rep.TotalMontoSIAFFiltro = math.Round((rep.TotalMontoSIAFFiltro+it.MontoSIAF)*100) / 100
		}
		filtrados = append(filtrados, it)
	}

	// Ordenar descendente por fecha y sentido
	sort.SliceStable(filtrados, func(i, j int) bool {
		fi := filtrados[i].FechaISOEEE
		if fi == "" {
			fi = filtrados[i].FechaISOSIAF
		}
		fj := filtrados[j].FechaISOEEE
		if fj == "" {
			fj = filtrados[j].FechaISOSIAF
		}
		if fi != fj {
			return fi > fj
		}
		if filtrados[i].Sentido != filtrados[j].Sentido {
			return filtrados[i].Sentido < filtrados[j].Sentido
		}
		return filtrados[i].MontoEEE > filtrados[j].MontoEEE
	})
	for idx, it := range filtrados {
		it.NumeroOrden = idx + 1
	}

	rep.DifAbonosGlobal = math.Round((rep.TotalAbonosEEEGlobal-rep.TotalIngresosSIAFGlobal)*100) / 100
	rep.DifCargosGlobal = math.Round((rep.TotalCargosEEEGlobal-rep.TotalSalidasSIAFGlobal)*100) / 100
	rep.DiferenciaNetaFiltro = math.Round((rep.TotalMontoEEEFiltro-rep.TotalMontoSIAFFiltro)*100) / 100
	rep.Items = filtrados

	desde, hasta := 0, 0
	if len(filtrados) > 0 {
		desde, hasta = 1, len(filtrados)
	}
	rep.Paginacion = libroauxiliar.PaginacionLibroAuxiliar{
		PaginaActual:   1,
		PorPagina:      len(filtrados),
		TotalRegistros: len(filtrados),
		TotalPaginas:   1,
		Desde:          desde,
		Hasta:          hasta,
	}

	// 5. Construir bloque de auditoría integral de traslados YG (BN <-> SIAF <-> CUT)
	// Se ejecuta siempre (incluso si aún no se cargó EEE) para que el auditor pueda ver los cruces YG en cualquier momento
	_ = mapaByCtaBN
	_ = mapaByCtaSIAF
	itemsYG, totGasto, totIng, cntCoincYG, cntDiscYG := r.construirAuditoriaPuenteYG(ctx, ano, f.Mes, f.Rubro, f.AlcanceSIAF, busqUpper, busqCheque, mapaByRubro)
	rep.ItemsYG = itemsYG
	rep.TotalYGGastoBN = totGasto
	rep.TotalYGIngresoCUT = totIng
	rep.DiferenciaYGGlobal = math.Round((totIng-totGasto)*100) / 100
	rep.CountYGCoincidentes = cntCoincYG
	rep.CountYGDiscrepancias = cntDiscYG

	// 6. Construir resumen mensual comparativo rápido de Ingresos BN (Abonos EEE vs Formato B Op. Y/YC)
	rep.ResumenMensualBN = r.construirResumenMensualIngresosBN(ctx, ano, f.Rubro, f.NumeroCuentaBN, f.AlcanceSIAF, cuentasMapa)

	return rep, nil
}

// AuditarEEEBNPaginado ejecuta AuditarEEEBN y pagina las filas visibles de la tabla principal en bloques de 100 registros.
func (r *Repository) AuditarEEEBNPaginado(
	ctx context.Context,
	f libroauxiliar.FiltroAuditoriaEEEBN,
) (*libroauxiliar.ReporteAuditoriaEEEData, error) {
	rep, err := r.AuditarEEEBN(ctx, f)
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
	if pagina > totalPaginas {
		pagina = totalPaginas
	}
	offset := (pagina - 1) * porPagina
	desde, hasta := 0, 0
	var pageItems []*libroauxiliar.ItemAuditoriaEEEBN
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

type rangoCuentaEEE struct {
	minF, maxF, numBN, rubro string
}

type siafIngresoCons struct {
	ano, fecha, exp, rb, tr, cta, top, docB, clasif, est string
	mes                                                  int
	monto                                                float64
}

func (r *Repository) conciliarAbonosEEE(
	ctx context.Context,
	ano string,
	mesFiltro int,
	alcanceSIAF string,
	eeeAbonos []*libroauxiliar.MovimientoEEEBN,
	rangos map[string]*rangoCuentaEEE,
) []*libroauxiliar.ItemAuditoriaEEEBN {
	var ctas []string
	var placeholders []string
	var args []interface{}
	for cta := range rangos {
		ctas = append(ctas, cta)
		placeholders = append(placeholders, "?")
		args = append(args, cta)
	}
	if len(ctas) == 0 {
		return nil
	}

	conds := []string{
		"fuente = 'formato_b'",
		"es_saldo_balance = 0",
		fmt.Sprintf("cuenta_siaf IN (%s)", strings.Join(placeholders, ",")),
	}
	if condEst := condicionAlcanceAuditoriaSIAF(alcanceSIAF); condEst != "" {
		conds = append(conds, condEst)
	}
	if ano != "" && !strings.EqualFold(ano, "todos") {
		conds = append(conds, "ano_eje = ?")
		args = append(args, ano)
	}
	if mesFiltro >= 1 && mesFiltro <= 12 {
		conds = append(conds, "mes = ?")
		args = append(args, mesFiltro)
	}

	query := fmt.Sprintf(`
		SELECT ano_eje, mes, fecha_doc_b, expediente, rubro, tipo_recurso, cuenta_siaf,
		       tipo_operacion, cod_doc_b, num_doc_b, clasificador, est_registro, monto
		FROM libro_auxiliar_movimientos
		WHERE %s
		ORDER BY fecha_doc_b ASC, expediente ASC, id ASC
	`, strings.Join(conds, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	// Consolidar Formato B por (ano, fecha, expediente, cuenta_siaf, docB) para sumar múltiples clasificadores de un mismo ingreso
	type aggKey struct {
		ano, fecha, exp, cta, docB, top string
	}
	aggMap := make(map[aggKey]*siafIngresoCons)
	var aggOrder []aggKey

	for rows.Next() {
		var s siafIngresoCons
		var codB, numB string
		if err := rows.Scan(&s.ano, &s.mes, &s.fecha, &s.exp, &s.rb, &s.tr, &s.cta, &s.top, &codB, &numB, &s.clasif, &s.est, &s.monto); err != nil {
			continue
		}
		// Respetar el rango de fechas cargado en el EEE de esa cuenta
		if rc := rangos[s.cta]; rc != nil && mesFiltro == 0 {
			if rc.minF != "" && s.fecha < rc.minF {
				continue
			}
			if rc.maxF != "" && s.fecha > rc.maxF {
				continue
			}
		}
		docB := strings.Trim(codB+"-"+numB, "-")
		s.docB = docB
		k := aggKey{ano: s.ano, fecha: s.fecha, exp: s.exp, cta: s.cta, docB: docB, top: strings.ToUpper(s.top)}
		if ex, ok := aggMap[k]; ok {
			ex.monto = math.Round((ex.monto+s.monto)*100) / 100
			if s.clasif != "" && !strings.Contains(ex.clasif, s.clasif) {
				if ex.clasif == "" {
					ex.clasif = s.clasif
				} else {
					ex.clasif += ", " + s.clasif
				}
			}
		} else {
			cp := s
			aggMap[k] = &cp
			aggOrder = append(aggOrder, k)
		}
	}

	var listSIAF []*siafIngresoCons
	for _, k := range aggOrder {
		if math.Abs(aggMap[k].monto) > 0.009 {
			listSIAF = append(listSIAF, aggMap[k])
		}
	}

	usedEEE := make([]bool, len(eeeAbonos))
	usedSIAF := make([]bool, len(listSIAF))
	var items []*libroauxiliar.ItemAuditoriaEEEBN

	makeItem := func(e *libroauxiliar.MovimientoEEEBN, s *siafIngresoCons, estado, etq, obs string) *libroauxiliar.ItemAuditoriaEEEBN {
		it := &libroauxiliar.ItemAuditoriaEEEBN{
			Estado:         estado,
			EtiquetaEstado: etq,
			EsCoincidente:  estado == libroauxiliar.EstadoAuditoriaCoincidente,
			EsDiscrepancia: estado != libroauxiliar.EstadoAuditoriaCoincidente,
			Sentido:        "ABONO",
			Observacion:    obs,
		}
		if e != nil {
			it.TieneEEE = true
			it.AnoEje = e.AnoEje
			it.Mes = e.Mes
			it.NombreMes = libroauxiliar.NombreMesEspanol(e.Mes)
			it.Rubro = e.Rubro
			it.TipoRecurso = e.TipoRecurso
			it.NumeroCuentaBN = e.NumeroCuentaBN
			it.CuentaSIAF = e.CuentaSIAF
			it.FechaISOEEE = e.Fecha
			it.FechaEEE = libroauxiliar.FormatearFechaVisual(e.Fecha)
			it.TransaccionEEE = e.Transaccion
			it.CodificacionEEE = e.Codificacion
			it.MontoEEE = e.Abono
		}
		if s != nil {
			it.TieneSIAF = true
			if it.AnoEje == "" {
				it.AnoEje = s.ano
				it.Mes = s.mes
				it.NombreMes = libroauxiliar.NombreMesEspanol(s.mes)
				it.Rubro = s.rb
				it.TipoRecurso = s.tr
				it.CuentaSIAF = s.cta
				if rc := rangos[s.cta]; rc != nil {
					it.NumeroCuentaBN = rc.numBN
				}
			}
			it.FechaISOSIAF = s.fecha
			it.FechaSIAF = libroauxiliar.FormatearFechaVisual(s.fecha)
			it.ExpedienteSIAF = s.exp
			it.TipoOpSIAF = s.top
			it.DocumentoBSIAF = s.docB
			it.Clasificador = s.clasif
			it.EstRegistroSIAF = s.est
			it.MontoSIAF = s.monto
		}
		it.Diferencia = math.Round((it.MontoEEE-it.MontoSIAF)*100) / 100
		return it
	}

	// Pasada A1: Coincidencia exacta 1 a 1 (cuenta_siaf, fecha, monto)
	for i, e := range eeeAbonos {
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if e.CuentaSIAF == s.cta && e.Fecha == s.fecha && math.Abs(e.Abono-s.monto) < 0.009 {
				usedEEE[i] = true
				usedSIAF[j] = true
				if s.est != "" && s.est != "A" {
					items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaObservadoEstado, "OBSERVADO (EST. SIAF != A)",
						fmt.Sprintf("Abono BN coincide en fecha y monto, pero Est. Registro en SIAF es '%s'", s.est)))
				} else {
					items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaCoincidente, "COINCIDENTE",
						"Abono BN coincide exactamente en fecha, monto y cuenta SIAF"))
				}
				break
			}
		}
	}

	// Pasada A2: Coincidencia agrupada en la misma fecha y cuenta (varios expedientes SIAF suman un abono BN, o varios abonos BN suman un expediente SIAF, o total diario coincide)
	type dayKey struct{ cta, fecha string }
	eeeByDay := make(map[dayKey][]int)
	siafByDay := make(map[dayKey][]int)
	for i, e := range eeeAbonos {
		if !usedEEE[i] {
			dk := dayKey{cta: e.CuentaSIAF, fecha: e.Fecha}
			eeeByDay[dk] = append(eeeByDay[dk], i)
		}
	}
	for j, s := range listSIAF {
		if !usedSIAF[j] {
			dk := dayKey{cta: s.cta, fecha: s.fecha}
			siafByDay[dk] = append(siafByDay[dk], j)
		}
	}
	for dk, eIdxs := range eeeByDay {
		sIdxs := siafByDay[dk]
		if len(sIdxs) == 0 {
			continue
		}
		var sumE, sumS float64
		for _, i := range eIdxs {
			sumE = math.Round((sumE+eeeAbonos[i].Abono)*100) / 100
		}
		for _, j := range sIdxs {
			sumS = math.Round((sumS+listSIAF[j].monto)*100) / 100
		}
		// Caso 1: Total remanente del día en BN == Total remanente del día en SIAF
		if math.Abs(sumE-sumS) < 0.01 {
			var exps []string
			for _, j := range sIdxs {
				usedSIAF[j] = true
				exps = append(exps, listSIAF[j].exp)
			}
			var trans []string
			for _, i := range eIdxs {
				usedEEE[i] = true
				trans = append(trans, eeeAbonos[i].Transaccion)
			}
			firstE := eeeAbonos[eIdxs[0]]
			firstS := listSIAF[sIdxs[0]]
			eAgg := *firstE
			eAgg.Abono = sumE
			if len(eIdxs) > 1 {
				eAgg.Transaccion = fmt.Sprintf("%d abonos BN (%s)", len(eIdxs), firstE.Transaccion)
			}
			sAgg := *firstS
			sAgg.monto = sumS
			if len(sIdxs) > 1 {
				sAgg.exp = strings.Join(exps, ", ")
			}
			items = append(items, makeItem(&eAgg, &sAgg, libroauxiliar.EstadoAuditoriaCoincidente, "COINCIDENTE",
				fmt.Sprintf("Coincidencia agrupada exacta en fecha %s (%d abono(s) BN ↔ %d exp. SIAF)",
					libroauxiliar.FormatearFechaVisual(dk.fecha), len(eIdxs), len(sIdxs))))
			_ = trans
			continue
		}
		// Caso 2: 1 abono BN coincide con la suma exacta de todos los SIAF remanentes del día (o viceversa)
		if len(sIdxs) > 1 {
			for _, i := range eIdxs {
				if usedEEE[i] {
					continue
				}
				if math.Abs(eeeAbonos[i].Abono-sumS) < 0.01 {
					usedEEE[i] = true
					var exps []string
					for _, j := range sIdxs {
						usedSIAF[j] = true
						exps = append(exps, listSIAF[j].exp)
					}
					sAgg := *listSIAF[sIdxs[0]]
					sAgg.monto = sumS
					sAgg.exp = strings.Join(exps, ", ")
					items = append(items, makeItem(eeeAbonos[i], &sAgg, libroauxiliar.EstadoAuditoriaCoincidente, "COINCIDENTE",
						fmt.Sprintf("Abono BN coincide con la suma de %d expedientes SIAF del día %s", len(sIdxs), libroauxiliar.FormatearFechaVisual(dk.fecha))))
					break
				}
			}
		}
	}

	// Pasada A3: Mismo monto y cuenta con desfase de fecha hasta ±7 días
	for i, e := range eeeAbonos {
		if usedEEE[i] {
			continue
		}
		bestJ := -1
		bestDays := 8
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if e.CuentaSIAF == s.cta && math.Abs(e.Abono-s.monto) < 0.009 {
				d := diffDiasISO(e.Fecha, s.fecha)
				if d < bestDays {
					bestDays = d
					bestJ = j
				}
			}
		}
		if bestJ >= 0 {
			usedEEE[i] = true
			usedSIAF[bestJ] = true
			s := listSIAF[bestJ]
			items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaDesajusteFecha, "DESAJUSTE DE FECHA",
				fmt.Sprintf("Coincide en monto y cuenta, pero fecha BN (%s) difiere en %d día(s) de Fecha Doc. B SIAF (%s)",
					libroauxiliar.FormatearFechaVisual(e.Fecha), bestDays, libroauxiliar.FormatearFechaVisual(s.fecha))))
		}
	}

	// Pasada A4: Mismo monto, misma cuenta y mismo mes (desfase > 7 días)
	for i, e := range eeeAbonos {
		if usedEEE[i] {
			continue
		}
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if e.CuentaSIAF == s.cta && e.Mes == s.mes && math.Abs(e.Abono-s.monto) < 0.009 {
				usedEEE[i] = true
				usedSIAF[j] = true
				items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaDesajusteFecha, "DESAJUSTE DE FECHA",
					fmt.Sprintf("Coincide en monto dentro del mes, pero fecha BN (%s) difiere de Fecha Doc. B SIAF (%s)",
						libroauxiliar.FormatearFechaVisual(e.Fecha), libroauxiliar.FormatearFechaVisual(s.fecha))))
				break
			}
		}
	}

	// Pasada A5: Faltantes en SIAF y Faltantes en EEE
	for i, e := range eeeAbonos {
		if usedEEE[i] {
			continue
		}
		obs := fmt.Sprintf("Abono registrado en Estado Bancario BN (%s / %s) sin ingreso equivalente en Formato B (%s)", e.Transaccion, e.Codificacion, e.CuentaSIAF)
		items = append(items, makeItem(e, nil, libroauxiliar.EstadoAuditoriaFaltanteEnSIAF, "FALTANTE EN SIAF", obs))
	}
	for j, s := range listSIAF {
		if usedSIAF[j] {
			continue
		}
		obs := fmt.Sprintf("Ingreso registrado en Formato B (Exp. %s, Op. %s, Cta %s) sin abono equivalente en Estado Bancario BN", s.exp, s.top, s.cta)
		items = append(items, makeItem(nil, s, libroauxiliar.EstadoAuditoriaFaltanteEnEEE, "FALTANTE EN EEE BN", obs))
	}

	return items
}

type siafSalidaCons struct {
	ano, fecha, exp, rb, tr, cta, top, docB, chequeNorm, clasif, est string
	mes                                                              int
	monto                                                            float64
}

func (r *Repository) conciliarCargosEEE(
	ctx context.Context,
	ano string,
	mesFiltro int,
	alcanceSIAF string,
	eeeCargos []*libroauxiliar.MovimientoEEEBN,
	rangos map[string]*rangoCuentaEEE,
	rubrosAuditados map[string]bool,
) []*libroauxiliar.ItemAuditoriaEEEBN {
	var ctas, rbs []string
	var ctaPH, rbPH []string
	var args []interface{}
	for cta := range rangos {
		ctas = append(ctas, cta)
		ctaPH = append(ctaPH, "?")
		args = append(args, cta)
	}
	for rb := range rubrosAuditados {
		rbs = append(rbs, rb)
		rbPH = append(rbPH, "?")
		args = append(args, rb)
	}
	if len(ctas) == 0 {
		return nil
	}

	// Consultar salidas Formato A en las cuentas BN auditadas + salidas YG de esos mismos rubros
	// (para detectar cheques cobrados en BN que fueron imputados por error a otra cuenta SIAF como 2010-001-045 o 2014-001-051)
	ctaOrYG := fmt.Sprintf("cuenta_siaf IN (%s)", strings.Join(ctaPH, ","))
	if len(rbs) > 0 {
		ctaOrYG = fmt.Sprintf("(cuenta_siaf IN (%s) OR (UPPER(tipo_operacion) = 'YG' AND rubro IN (%s)))",
			strings.Join(ctaPH, ","), strings.Join(rbPH, ","))
	}
	conds := []string{
		"fuente = 'formato_a'",
		ctaOrYG,
	}
	if condEst := condicionAlcanceAuditoriaSIAF(alcanceSIAF); condEst != "" {
		conds = append(conds, condEst)
	}
	if ano != "" && !strings.EqualFold(ano, "todos") {
		conds = append(conds, "ano_eje = ?")
		args = append(args, ano)
	}
	if mesFiltro >= 1 && mesFiltro <= 12 {
		conds = append(conds, "mes = ?")
		args = append(args, mesFiltro)
	}

	query := fmt.Sprintf(`
		SELECT ano_eje, mes, fecha_doc_b, expediente, rubro, tipo_recurso, cuenta_siaf,
		       tipo_operacion, cod_doc_b, num_doc_b, clasificador, est_registro, monto
		FROM libro_auxiliar_movimientos
		WHERE %s
		ORDER BY fecha_doc_b ASC, expediente ASC, id ASC
	`, strings.Join(conds, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	// Consolidar por (expediente, rubro, cuenta_siaf, tipo_operacion) para netear anulaciones (-monto) del mismo expediente (ej. Exp 379 o TC)
	type expKey struct {
		ano, exp, rb, cta, top string
	}
	aggMap := make(map[expKey]*siafSalidaCons)
	var aggOrder []expKey

	for rows.Next() {
		var s siafSalidaCons
		var codB, numB string
		if err := rows.Scan(&s.ano, &s.mes, &s.fecha, &s.exp, &s.rb, &s.tr, &s.cta, &s.top, &codB, &numB, &s.clasif, &s.est, &s.monto); err != nil {
			continue
		}
		if rc := rangos[s.cta]; rc != nil && mesFiltro == 0 {
			if rc.minF != "" && s.fecha < rc.minF {
				continue
			}
			if rc.maxF != "" && s.fecha > rc.maxF {
				continue
			}
		}
		docB := strings.Trim(codB+"-"+numB, "-")
		s.docB = docB
		if codB == "065" || len(libroauxiliar.NormalizarChequeBN(numB)) == 8 {
			s.chequeNorm = libroauxiliar.NormalizarChequeBN(numB)
		}
		k := expKey{ano: s.ano, exp: s.exp, rb: s.rb, cta: s.cta, top: strings.ToUpper(s.top)}
		if ex, ok := aggMap[k]; ok {
			ex.monto = math.Round((ex.monto+s.monto)*100) / 100
			if ex.chequeNorm == "" && s.chequeNorm != "" {
				ex.chequeNorm = s.chequeNorm
				ex.docB = s.docB
			}
		} else {
			cp := s
			aggMap[k] = &cp
			aggOrder = append(aggOrder, k)
		}
	}

	var listSIAF []*siafSalidaCons
	for _, k := range aggOrder {
		if math.Abs(aggMap[k].monto) > 0.009 {
			listSIAF = append(listSIAF, aggMap[k])
		}
	}

	usedEEE := make([]bool, len(eeeCargos))
	usedSIAF := make([]bool, len(listSIAF))
	var items []*libroauxiliar.ItemAuditoriaEEEBN

	makeItem := func(e *libroauxiliar.MovimientoEEEBN, s *siafSalidaCons, estado, etq, obs string) *libroauxiliar.ItemAuditoriaEEEBN {
		it := &libroauxiliar.ItemAuditoriaEEEBN{
			Estado:         estado,
			EtiquetaEstado: etq,
			EsCoincidente:  estado == libroauxiliar.EstadoAuditoriaCoincidente,
			EsDiscrepancia: estado != libroauxiliar.EstadoAuditoriaCoincidente,
			Sentido:        "CARGO",
			Observacion:    obs,
		}
		if e != nil {
			it.TieneEEE = true
			it.AnoEje = e.AnoEje
			it.Mes = e.Mes
			it.NombreMes = libroauxiliar.NombreMesEspanol(e.Mes)
			it.Rubro = e.Rubro
			it.TipoRecurso = e.TipoRecurso
			it.NumeroCuentaBN = e.NumeroCuentaBN
			it.CuentaSIAF = e.CuentaSIAF
			it.FechaISOEEE = e.Fecha
			it.FechaEEE = libroauxiliar.FormatearFechaVisual(e.Fecha)
			it.TransaccionEEE = e.Transaccion
			it.CodificacionEEE = e.Codificacion
			it.MontoEEE = e.Cargo
		}
		if s != nil {
			it.TieneSIAF = true
			if it.AnoEje == "" {
				it.AnoEje = s.ano
				it.Mes = s.mes
				it.NombreMes = libroauxiliar.NombreMesEspanol(s.mes)
				it.Rubro = s.rb
				it.TipoRecurso = s.tr
				it.CuentaSIAF = s.cta
				if rc := rangos[s.cta]; rc != nil {
					it.NumeroCuentaBN = rc.numBN
				}
			}
			it.FechaISOSIAF = s.fecha
			it.FechaSIAF = libroauxiliar.FormatearFechaVisual(s.fecha)
			it.ExpedienteSIAF = s.exp
			it.TipoOpSIAF = s.top
			it.DocumentoBSIAF = s.docB
			it.Clasificador = s.clasif
			it.EstRegistroSIAF = s.est
			it.MontoSIAF = s.monto
		}
		it.Diferencia = math.Round((it.MontoEEE-it.MontoSIAF)*100) / 100
		return it
	}

	// Pasada C1: Coincidencia por N° de Cheque normalizado (8 dígitos) + Monto
	for i, e := range eeeCargos {
		if e.ChequeNorm == "" {
			continue
		}
		for j, s := range listSIAF {
			if usedSIAF[j] || s.chequeNorm == "" {
				continue
			}
			if e.ChequeNorm == s.chequeNorm && math.Abs(e.Cargo-s.monto) < 0.009 {
				usedEEE[i] = true
				usedSIAF[j] = true
				if e.CuentaSIAF != "" && s.cta != e.CuentaSIAF {
					items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaObservadoEstado, "OBSERVADO (CUENTA SIAF ERRÓNEA)",
						fmt.Sprintf("Cheque %s cobrado en BN %s (%s), pero registrado en SIAF Exp. %s bajo cuenta %s",
							e.Codificacion, e.NumeroCuentaBN, e.CuentaSIAF, s.exp, s.cta)))
				} else {
					d := diffDiasISO(e.Fecha, s.fecha)
					if d <= 5 {
						obs := fmt.Sprintf("Cheque %s coincide en monto y cuenta SIAF (Exp. %s, Op. %s)", e.Codificacion, s.exp, s.top)
						if d > 0 {
							obs += fmt.Sprintf(" — cobrado en BN %d día(s) después de emisión SIAF", d)
						}
						items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaCoincidente, "COINCIDENTE", obs))
					} else {
						items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaDesajusteFecha, "DESAJUSTE DE FECHA",
							fmt.Sprintf("Cheque %s coincide en monto (Exp. %s), pero fecha cobro BN (%s) difiere en %d días de SIAF (%s)",
								e.Codificacion, s.exp, libroauxiliar.FormatearFechaVisual(e.Fecha), d, libroauxiliar.FormatearFechaVisual(s.fecha))))
					}
				}
				break
			}
		}
	}

	// Pasada C2: Coincidencia por N° de Cheque normalizado pero con monto diferente
	for i, e := range eeeCargos {
		if usedEEE[i] || e.ChequeNorm == "" {
			continue
		}
		for j, s := range listSIAF {
			if usedSIAF[j] || s.chequeNorm == "" {
				continue
			}
			if e.ChequeNorm == s.chequeNorm {
				usedEEE[i] = true
				usedSIAF[j] = true
				items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaDesajusteMonto, "DESAJUSTE DE MONTO",
					fmt.Sprintf("Cheque %s coincide con Exp. %s, pero monto BN (S/. %.2f) difiere de SIAF (S/. %.2f)",
						e.Codificacion, s.exp, e.Cargo, s.monto)))
				break
			}
		}
	}

	// Pasada C3: Coincidencia por Cuenta SIAF + Monto (ej. Notas de Cargo vs OG directos BN, o cheques sin número coincidente)
	for i, e := range eeeCargos {
		if usedEEE[i] {
			continue
		}
		bestJ := -1
		bestDays := 35
		for j, s := range listSIAF {
			if usedSIAF[j] {
				continue
			}
			if e.CuentaSIAF == s.cta && math.Abs(e.Cargo-s.monto) < 0.009 {
				d := diffDiasISO(e.Fecha, s.fecha)
				if d < bestDays {
					bestDays = d
					bestJ = j
				}
			}
		}
		if bestJ >= 0 {
			usedEEE[i] = true
			usedSIAF[bestJ] = true
			s := listSIAF[bestJ]
			if bestDays <= 5 {
				items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaCoincidente, "COINCIDENTE",
					fmt.Sprintf("Cargo BN (%s) coincide en monto y cuenta con Exp. %s (Op. %s)", e.Transaccion, s.exp, s.top)))
			} else {
				items = append(items, makeItem(e, s, libroauxiliar.EstadoAuditoriaDesajusteFecha, "DESAJUSTE DE FECHA",
					fmt.Sprintf("Cargo BN (%s) coincide en monto con Exp. %s, pero fecha BN (%s) difiere en %d días de SIAF (%s)",
						e.Transaccion, s.exp, libroauxiliar.FormatearFechaVisual(e.Fecha), bestDays, libroauxiliar.FormatearFechaVisual(s.fecha))))
			}
		}
	}

	// Pasada C4: Faltantes en SIAF y Faltantes en EEE (solo reportar SIAF de cuentas BN auditadas para no duplicar cruces)
	for i, e := range eeeCargos {
		if usedEEE[i] {
			continue
		}
		obs := fmt.Sprintf("Cargo bancario en EEE BN (%s / %s) sin salida registrada en Formato A para la cuenta %s",
			e.Transaccion, e.Codificacion, e.CuentaSIAF)
		items = append(items, makeItem(e, nil, libroauxiliar.EstadoAuditoriaFaltanteEnSIAF, "FALTANTE EN SIAF", obs))
	}
	for j, s := range listSIAF {
		if usedSIAF[j] {
			continue
		}
		if _, pertenece := rangos[s.cta]; !pertenece {
			continue
		}
		obs := fmt.Sprintf("Salida registrada en Formato A (Exp. %s, Op. %s, Doc.B %s) sin cargo cobrado en EEE BN", s.exp, s.top, s.docB)
		items = append(items, makeItem(nil, s, libroauxiliar.EstadoAuditoriaFaltanteEnEEE, "FALTANTE EN EEE BN", obs))
	}

	return items
}

// construirAuditoriaPuenteYG audita el puente completo de traslados 'YG' (Rubros 08 y 09):
// Cheque EEE BN <-> Salida Formato A (BN) <-> Ingreso Formato B (CUT 2013-999-999) <-> Techo CUT (ASIGNACION).
func (r *Repository) construirAuditoriaPuenteYG(
	ctx context.Context,
	ano string,
	mesFiltro int,
	rubroFiltro string,
	alcanceSIAF string,
	busqUpper, busqCheque string,
	mapaByRubro map[string]*libroauxiliar.MapaCuentaEEEBN,
) ([]*libroauxiliar.ItemAuditoriaPuenteYG, float64, float64, int, int) {
	conds := []string{
		"UPPER(tipo_operacion) = 'YG'",
		"rubro IN ('08', '09')",
	}
	if condEst := condicionAlcanceAuditoriaSIAF(alcanceSIAF); condEst != "" {
		conds = append(conds, condEst)
	}
	var args []interface{}
	if ano != "" && !strings.EqualFold(ano, "todos") {
		conds = append(conds, "ano_eje = ?")
		args = append(args, ano)
	}
	if mesFiltro >= 1 && mesFiltro <= 12 {
		conds = append(conds, "mes = ?")
		args = append(args, mesFiltro)
	}

	query := fmt.Sprintf(`
		SELECT ano_eje, mes, fecha_doc_b, expediente, fuente, tipo_movimiento,
		       rubro, cuenta_siaf, cod_doc_b, num_doc_b, monto
		FROM libro_auxiliar_movimientos
		WHERE %s
		ORDER BY expediente ASC, fecha_doc_b ASC, id ASC
	`, strings.Join(conds, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, 0, 0, 0
	}
	defer rows.Close()

	type ygExpAgg struct {
		ano, fecha, exp                        string
		mes                                    int
		rbGasto, ctaGasto, chequeRaw, chqNorm  string
		montoGasto                             float64
		tieneGastoRows                         bool
		rbIng, ctaIng, docBIng                 string
		montoIng                               float64
		tieneIngRows                           bool
	}
	byExp := make(map[string]*ygExpAgg)
	var expKeys []string

	for rows.Next() {
		var a, f, exp, fnt, mov, rb, cta, cb, nb string
		var mes int
		var m float64
		if err := rows.Scan(&a, &mes, &f, &exp, &fnt, &mov, &rb, &cta, &cb, &nb, &m); err != nil {
			continue
		}
		k := a + "|" + exp
		agg, ok := byExp[k]
		if !ok {
			agg = &ygExpAgg{ano: a, mes: mes, fecha: f, exp: exp}
			byExp[k] = agg
			expKeys = append(expKeys, k)
		}
		if agg.fecha == "" || (f != "" && f < agg.fecha) {
			agg.fecha = f
			agg.mes = mes
		}
		if fnt == "formato_a" || mov == "G" {
			agg.tieneGastoRows = true
			agg.montoGasto = math.Round((agg.montoGasto+m)*100) / 100
			if agg.rbGasto == "" {
				agg.rbGasto = rb
			}
			if agg.ctaGasto == "" && cta != "" {
				agg.ctaGasto = cta
			}
			if agg.chqNorm == "" && nb != "" {
				agg.chequeRaw = strings.Trim(cb+"-"+nb, "-")
				agg.chqNorm = libroauxiliar.NormalizarChequeBN(nb)
			}
		} else {
			agg.tieneIngRows = true
			agg.montoIng = math.Round((agg.montoIng+m)*100) / 100
			if agg.rbIng == "" {
				agg.rbIng = rb
			}
			if agg.ctaIng == "" && cta != "" {
				agg.ctaIng = cta
			}
			if agg.docBIng == "" && (cb != "" || nb != "") {
				agg.docBIng = strings.Trim(cb+"-"+nb, "-")
			}
		}
	}

	// Precargar cheques cobrados en eee_movimientos_bn para cruzar por ChequeNorm
	type eeeChqInfo struct {
		fecha, numBN, rubro string
		monto               float64
	}
	eeeCheques := make(map[string]eeeChqInfo)
	if rChq, err := r.db.QueryContext(ctx, `
		SELECT cheque_norm, fecha, numero_cuenta_bn, rubro, cargo
		FROM eee_movimientos_bn
		WHERE cheque_norm != '' AND cargo > 0
		  AND (? = '' OR ? = 'todos' OR ano_eje = ?)
	`, ano, ano, ano); err == nil {
		for rChq.Next() {
			var chq, f, nbn, rb string
			var c float64
			if err := rChq.Scan(&chq, &f, &nbn, &rb, &c); err == nil {
				eeeCheques[chq] = eeeChqInfo{fecha: f, numBN: nbn, rubro: rb, monto: c}
			}
		}
		rChq.Close()
	}

	// Precargar techos CUT (ASIGNACION) para RB 08 y 09 para validar acreditación en CUT
	type cutTechoInfo struct {
		fecha, rubro string
		monto        float64
		usado        bool
	}
	var cutTechos []*cutTechoInfo
	if rCut, err := r.db.QueryContext(ctx, `
		SELECT fecha, rubro, monto
		FROM cut_techos_financieros
		WHERE rubro IN ('08', '09') AND UPPER(concepto) = 'ASIGNACION'
		  AND (? = '' OR ? = 'todos' OR ano_eje = ?)
		ORDER BY fecha ASC
	`, ano, ano, ano); err == nil {
		for rCut.Next() {
			var t cutTechoInfo
			if err := rCut.Scan(&t.fecha, &t.rubro, &t.monto); err == nil {
				cutTechos = append(cutTechos, &t)
			}
		}
		rCut.Close()
	}

	var items []*libroauxiliar.ItemAuditoriaPuenteYG
	var totGasto, totIng float64
	var cntCoinc, cntDisc int

	for _, k := range expKeys {
		a := byExp[k]
		// Ignorar expedientes completamente anulados en ambos lados (0 vs 0)
		if math.Abs(a.montoGasto) < 0.009 && math.Abs(a.montoIng) < 0.009 {
			continue
		}
		// Aplicar filtro de rubro (incluye si cualquiera de los dos lados pertenece al rubro filtrado)
		if rubroFiltro != "" && !strings.EqualFold(rubroFiltro, "todos") {
			if a.rbGasto != rubroFiltro && a.rbIng != rubroFiltro {
				continue
			}
		}
		if busqUpper != "" {
			match := strings.Contains(strings.ToUpper(a.exp), busqUpper) ||
				strings.Contains(strings.ToUpper(a.chequeRaw), busqUpper) ||
				strings.Contains(strings.ToUpper(a.ctaGasto), busqUpper) ||
				strings.Contains(strings.ToUpper(a.docBIng), busqUpper)
			if !match && busqCheque != "" {
				match = strings.Contains(a.chqNorm, busqCheque)
			}
			if !match {
				continue
			}
		}

		it := &libroauxiliar.ItemAuditoriaPuenteYG{
			AnoEje:          a.ano,
			Mes:             a.mes,
			FechaISO:        a.fecha,
			FechaVisual:     libroauxiliar.FormatearFechaVisual(a.fecha),
			Expediente:      a.exp,
			RubroGasto:      a.rbGasto,
			CuentaGasto:     a.ctaGasto,
			ChequeSIAF:      a.chequeRaw,
			MontoGastoBN:    a.montoGasto,
			RubroIngreso:    a.rbIng,
			CuentaIngreso:   a.ctaIng,
			DocBIngreso:     a.docBIng,
			MontoIngresoCUT: a.montoIng,
			DiferenciaSIAF:  math.Round((a.montoIng-a.montoGasto)*100) / 100,
		}

		// Validar Cheque en EEE BN
		if a.chqNorm != "" {
			if chq, ok := eeeCheques[a.chqNorm]; ok {
				it.TieneChequeEEE = true
				it.FechaChequeEEE = libroauxiliar.FormatearFechaVisual(chq.fecha)
				it.MontoChequeEEE = chq.monto
			}
		}

		// Validar acreditación en Techo CUT (ASIGNACION) para el rubro correspondiente
		rbObj := a.rbIng
		if rbObj == "" {
			rbObj = a.rbGasto
		}
		montoObj := a.montoIng
		if montoObj == 0 {
			montoObj = a.montoGasto
		}
		bestCutIdx := -1
		bestCutDays := 15
		for idx, ct := range cutTechos {
			if ct.usado || ct.rubro != rbObj {
				continue
			}
			if math.Abs(ct.monto-montoObj) < 0.009 {
				d := diffDiasISO(a.fecha, ct.fecha)
				if d < bestCutDays {
					bestCutDays = d
					bestCutIdx = idx
				}
			}
		}
		if bestCutIdx >= 0 {
			cutTechos[bestCutIdx].usado = true
			it.TieneTechoCUT = true
			it.FechaTechoCUT = libroauxiliar.FormatearFechaVisual(cutTechos[bestCutIdx].fecha)
			it.MontoTechoCUT = cutTechos[bestCutIdx].monto
		}

		// Clasificar diagnóstico del puente YG
		ctaBNEsperada := ""
		if m := mapaByRubro[a.rbGasto]; m != nil {
			ctaBNEsperada = m.CuentaSIAFBN
		}

		switch {
		case a.tieneGastoRows && math.Abs(a.montoGasto) < 0.009 && math.Abs(a.montoIng) >= 0.01:
			it.Estado = libroauxiliar.EstadoAuditoriaDesajusteMonto
			it.EtiquetaEstado = "ANULACIÓN ASIMÉTRICA"
			it.EsDiscrepancia = true
			it.Observacion = fmt.Sprintf("Gasto YG en Formato A fue anulado (neto S/. 0.00), pero el ingreso YG en CUT (%s) sigue vigente por S/. %.2f", a.ctaIng, a.montoIng)
		case a.rbGasto != "" && a.rbIng != "" && a.rbGasto != a.rbIng:
			it.Estado = libroauxiliar.EstadoAuditoriaObservadoEstado
			it.EtiquetaEstado = "CRUCE DE RUBRO (08 ↔ 09)"
			it.EsDiscrepancia = true
			it.Observacion = fmt.Sprintf("Salida Formato A registrada en RB %s (S/. %.2f, Cta %s), pero ingreso Formato B entró en RB %s (S/. %.2f, Cta %s)",
				a.rbGasto, a.montoGasto, a.ctaGasto, a.rbIng, a.montoIng, a.ctaIng)
		case math.Abs(a.montoGasto) >= 0.01 && math.Abs(a.montoIng) < 0.009:
			it.Estado = libroauxiliar.EstadoAuditoriaFaltanteEnSIAF
			it.EtiquetaEstado = "FALTANTE INGRESO CUT"
			it.EsDiscrepancia = true
			it.Observacion = fmt.Sprintf("Salida YG de S/. %.2f en Formato A (RB %s, Cta %s) sin contrapartida de ingreso en CUT (2013-999-999)", a.montoGasto, a.rbGasto, a.ctaGasto)
		case math.Abs(a.montoIng) >= 0.01 && math.Abs(a.montoGasto) < 0.009:
			it.Estado = libroauxiliar.EstadoAuditoriaFaltanteEnSIAF
			it.EtiquetaEstado = "FALTANTE SALIDA BN"
			it.EsDiscrepancia = true
			it.Observacion = fmt.Sprintf("Ingreso YG de S/. %.2f en CUT (RB %s, %s) sin salida equivalente en Formato A", a.montoIng, a.rbIng, a.ctaIng)
		case math.Abs(a.montoIng-a.montoGasto) >= 0.01:
			it.Estado = libroauxiliar.EstadoAuditoriaDesajusteMonto
			it.EtiquetaEstado = "DESAJUSTE DE MONTO"
			it.EsDiscrepancia = true
			it.Observacion = fmt.Sprintf("Monto de salida BN (S/. %.2f) difiere del ingreso CUT (S/. %.2f)", a.montoGasto, a.montoIng)
		case ctaBNEsperada != "" && a.ctaGasto != "" && a.ctaGasto != ctaBNEsperada:
			it.Estado = libroauxiliar.EstadoAuditoriaObservadoEstado
			it.EtiquetaEstado = "CUENTA SIAF ERRÓNEA"
			it.EsDiscrepancia = true
			it.Observacion = fmt.Sprintf("Montos cuadran (S/. %.2f), pero la salida YG de RB %s se imputó a cuenta %s en lugar de %s",
				a.montoGasto, a.rbGasto, a.ctaGasto, ctaBNEsperada)
		default:
			it.Estado = libroauxiliar.EstadoAuditoriaCoincidente
			it.EtiquetaEstado = "COINCIDENTE"
			it.EsCoincidente = true
			var notas []string
			notas = append(notas, "Cuadre exacto Salida BN ↔ Ingreso CUT 2013-999-999")
			if it.TieneChequeEEE {
				notas = append(notas, "Cheque confirmado en EEE ("+it.FechaChequeEEE+")")
			}
			if it.TieneTechoCUT {
				notas = append(notas, "Acreditado en Techo CUT ("+it.FechaTechoCUT+")")
			}
			it.Observacion = strings.Join(notas, " | ")
		}

		totGasto = math.Round((totGasto+it.MontoGastoBN)*100) / 100
		totIng = math.Round((totIng+it.MontoIngresoCUT)*100) / 100
		if it.EsCoincidente {
			cntCoinc++
		} else {
			cntDisc++
		}
		items = append(items, it)
	}

	// Ordenar poniendo discrepancias primero, luego por fecha descendente
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].EsDiscrepancia != items[j].EsDiscrepancia {
			return items[i].EsDiscrepancia
		}
		if items[i].FechaISO != items[j].FechaISO {
			return items[i].FechaISO > items[j].FechaISO
		}
		return items[i].Expediente > items[j].Expediente
	})
	for idx, it := range items {
		it.NumeroOrden = idx + 1
	}

	return items, totGasto, totIng, cntCoinc, cntDisc
}

func construirDescripcionFiltroAuditoriaEEE(f libroauxiliar.FiltroAuditoriaEEEBN) string {
	var partes []string
	if f.Rubro != "" && !strings.EqualFold(f.Rubro, "todos") {
		partes = append(partes, "Rubro: "+f.Rubro)
	}
	if f.NumeroCuentaBN != "" && !strings.EqualFold(f.NumeroCuentaBN, "todos") {
		partes = append(partes, "Cuenta BN: "+f.NumeroCuentaBN)
	}
	if f.TipoMovimiento != "" && !strings.EqualFold(f.TipoMovimiento, "todos") {
		partes = append(partes, "Sentido: "+strings.ToUpper(f.TipoMovimiento))
	}
	if f.EstadoAuditoria != "" && !strings.EqualFold(f.EstadoAuditoria, "todos") {
		partes = append(partes, "Conciliación: "+strings.ToUpper(f.EstadoAuditoria))
	}
	if f.Busqueda != "" {
		partes = append(partes, "Búsqueda: "+f.Busqueda)
	}
	if strings.EqualFold(strings.TrimSpace(f.AlcanceSIAF), "TODOS") {
		partes = append(partes, "SIAF: Incluir en trámite (A, X, V, F, B)")
	} else {
		partes = append(partes, "SIAF: Solo Aprobados (A y X)")
	}
	return strings.Join(partes, " | ")
}

func nombreRubro0809(rb string) string {
	switch rb {
	case "08":
		return "IMPUESTOS MUNICIPALES"
	case "09":
		return "RECURSOS DIRECTAMENTE RECAUDADOS"
	default:
		return "RUBRO " + rb
	}
}

// construirResumenMensualIngresosBN genera el cuadro comparativo mensual (Ene..Dic + Acumulado)
// de Abonos EEE BN vs. Ingresos Formato B (Op. Y/YC) en cada cuenta corriente BN de los rubros 08 y 09.
func (r *Repository) construirResumenMensualIngresosBN(
	ctx context.Context,
	ano, rubroFiltro, cuentaBNFiltro, alcanceSIAF string,
	cuentasMapa []*libroauxiliar.MapaCuentaEEEBN,
) []*libroauxiliar.ResumenMensualCuentaBN {
	if ano == "" || strings.EqualFold(ano, "todos") {
		ano = "2026"
	}
	ctaFiltroNorm := libroauxiliar.NormalizarNumeroCuentaBN(cuentaBNFiltro)
	extraEstSQL := ""
	if condEst := condicionAlcanceAuditoriaSIAF(alcanceSIAF); condEst != "" {
		extraEstSQL = " AND " + condEst
	}

	var out []*libroauxiliar.ResumenMensualCuentaBN
	for _, m := range cuentasMapa {
		if rubroFiltro != "" && !strings.EqualFold(rubroFiltro, "todos") && m.Rubro != rubroFiltro {
			continue
		}
		if ctaFiltroNorm != "" && !strings.EqualFold(cuentaBNFiltro, "todos") && m.NumeroCuentaBN != ctaFiltroNorm {
			continue
		}

		resCta := &libroauxiliar.ResumenMensualCuentaBN{
			AnoEje:         ano,
			Rubro:          m.Rubro,
			NombreRubro:    nombreRubro0809(m.Rubro),
			NumeroCuentaBN: m.NumeroCuentaBN,
			CuentaSIAFBN:   m.CuentaSIAFBN,
			Meses:          make([]*libroauxiliar.FilaResumenMensualIngresoBN, 12),
		}
		for idx := 0; idx < 12; idx++ {
			mesNum := idx + 1
			resCta.Meses[idx] = &libroauxiliar.FilaResumenMensualIngresoBN{
				Mes:       mesNum,
				NombreMes: libroauxiliar.NombreMesEspanol(mesNum),
				AbrevMes:  abreviaturasMeses[mesNum],
			}
		}

		// 1. Saldo inicial y abonos mensuales en EEE BN
		_ = r.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(saldo), 0)
			FROM eee_movimientos_bn
			WHERE ano_eje = ? AND numero_cuenta_bn = ? AND es_saldo_inicial = 1
		`, ano, m.NumeroCuentaBN).Scan(&resCta.SaldoInicialEEE)

		rowsEEE, err := r.db.QueryContext(ctx, `
			SELECT mes, SUM(CASE WHEN abono > 0 THEN 1 ELSE 0 END), COALESCE(SUM(abono), 0)
			FROM eee_movimientos_bn
			WHERE ano_eje = ? AND numero_cuenta_bn = ? AND es_saldo_inicial = 0
			GROUP BY mes
		`, ano, m.NumeroCuentaBN)
		if err == nil {
			for rowsEEE.Next() {
				var mes, cnt int
				var ab float64
				if err := rowsEEE.Scan(&mes, &cnt, &ab); err == nil && mes >= 1 && mes <= 12 {
					resCta.TieneDatosEEE = true
					resCta.Meses[mes-1].CountAbonosEEE = cnt
					resCta.Meses[mes-1].MontoAbonosEEE = math.Round(ab*100) / 100
				}
			}
			rowsEEE.Close()
		}
		if resCta.SaldoInicialEEE > 0 {
			resCta.TieneDatosEEE = true
		}

		// 2. Saldo de Balance BN (1.9 con TR != '7') e ingresos mensuales Formato B en Cuenta SIAF BN
		_ = r.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(monto), 0)
			FROM libro_auxiliar_movimientos
			WHERE ano_eje = ? AND rubro = ? AND fuente = 'formato_b' AND es_saldo_balance = 1 AND tipo_recurso != '7'`+extraEstSQL,
			ano, m.Rubro).Scan(&resCta.SaldoBalanceSIAFBN)
		resCta.SaldoBalanceSIAFBN = math.Round(resCta.SaldoBalanceSIAFBN*100) / 100
		resCta.DifSaldoApertura = math.Round((resCta.SaldoInicialEEE-resCta.SaldoBalanceSIAFBN)*100) / 100

		rowsSIAF, err := r.db.QueryContext(ctx, `
			SELECT mes, COUNT(DISTINCT expediente), COALESCE(SUM(monto), 0)
			FROM libro_auxiliar_movimientos
			WHERE ano_eje = ? AND rubro = ? AND cuenta_siaf = ?
			  AND fuente = 'formato_b' AND es_saldo_balance = 0 AND UPPER(tipo_operacion) != 'YG'`+extraEstSQL+`
			GROUP BY mes
		`, ano, m.Rubro, m.CuentaSIAFBN)
		if err == nil {
			for rowsSIAF.Next() {
				var mes, cnt int
				var sum float64
				if err := rowsSIAF.Scan(&mes, &cnt, &sum); err == nil && mes >= 1 && mes <= 12 {
					resCta.Meses[mes-1].CountIngresosSIAF = cnt
					resCta.Meses[mes-1].MontoIngresosSIAF = math.Round(sum*100) / 100
				}
			}
			rowsSIAF.Close()
		}

		var acumDif float64
		tieneAlgunMov := resCta.TieneDatosEEE || resCta.SaldoBalanceSIAFBN != 0
		for _, fm := range resCta.Meses {
			fm.TieneMovimiento = fm.CountAbonosEEE > 0 || fm.CountIngresosSIAF > 0 || math.Abs(fm.MontoAbonosEEE) > 0.009 || math.Abs(fm.MontoIngresosSIAF) > 0.009
			if fm.TieneMovimiento {
				tieneAlgunMov = true
			}
			fm.DiferenciaMes = math.Round((fm.MontoAbonosEEE-fm.MontoIngresosSIAF)*100) / 100
			acumDif = math.Round((acumDif+fm.DiferenciaMes)*100) / 100
			if fm.TieneMovimiento {
				fm.DiferenciaAcumulada = acumDif
			}
			fm.CuadraExacto = fm.TieneMovimiento && math.Abs(fm.DiferenciaMes) < 0.01

			resCta.TotalCountEEE += fm.CountAbonosEEE
			resCta.TotalAbonosEEE = math.Round((resCta.TotalAbonosEEE+fm.MontoAbonosEEE)*100) / 100
			resCta.TotalCountSIAF += fm.CountIngresosSIAF
			resCta.TotalIngresosSIAF = math.Round((resCta.TotalIngresosSIAF+fm.MontoIngresosSIAF)*100) / 100
		}
		resCta.DiferenciaTotal = math.Round((resCta.TotalAbonosEEE-resCta.TotalIngresosSIAF)*100) / 100

		if tieneAlgunMov {
			out = append(out, resCta)
		}
	}

	return out
}

// ObtenerFlujoIntegradoBNCUT construye el reporte unificado mensual (con Saldos de Balance 1.9,
// Cuenta BN, Puente de Traslados YG y Subcuenta CUT + Techos CUT) para los rubros 08 y/o 09.
func (r *Repository) ObtenerFlujoIntegradoBNCUT(
	ctx context.Context,
	f libroauxiliar.FiltroFlujoIntegradoBNCUT,
) (*libroauxiliar.ReporteFlujoIntegradoBNCUTData, error) {
	ano := strings.TrimSpace(f.AnoEje)
	if ano == "" || strings.EqualFold(ano, "todos") {
		ano = "2026"
	}
	alcance := strings.ToUpper(strings.TrimSpace(f.AlcanceSIAF))
	if alcance != "TODOS" {
		alcance = "AX"
	}
	extraEstFlujo := ""
	if condEst := condicionAlcanceAuditoriaSIAF(alcance); condEst != "" {
		extraEstFlujo = " AND " + condEst
	}

	cuentasMapa, _ := r.ObtenerMapaCuentasEEEBN(ctx)
	mapaByRB := make(map[string]*libroauxiliar.MapaCuentaEEEBN)
	for _, m := range cuentasMapa {
		if m.Rubro != "" {
			mapaByRB[m.Rubro] = m
		}
	}

	rubrosTarget := []string{"08", "09"}
	if f.Rubro == "08" || f.Rubro == "09" {
		rubrosTarget = []string{f.Rubro}
	}

	rep := &libroauxiliar.ReporteFlujoIntegradoBNCUTData{
		AnoEje: ano,
		Filtro: libroauxiliar.FiltroFlujoIntegradoBNCUT{AnoEje: ano, Rubro: f.Rubro, AlcanceSIAF: alcance},
	}

	for _, rb := range rubrosTarget {
		numBN := "00521042133"
		ctaBN := "2010-001-043"
		ctaCUT := "2021-001-066"
		if rb == "09" {
			numBN = "00521049537"
			ctaBN = "2014-001-051"
			ctaCUT = "2022-001-067"
		}
		if m := mapaByRB[rb]; m != nil {
			if m.NumeroCuentaBN != "" {
				numBN = m.NumeroCuentaBN
			}
			if m.CuentaSIAFBN != "" {
				ctaBN = m.CuentaSIAFBN
			}
			if m.CuentaSIAFCUT != "" {
				ctaCUT = m.CuentaSIAFCUT
			}
		}

		rf := &libroauxiliar.RubroFlujoIntegradoBNCUT{
			AnoEje:         ano,
			Rubro:          rb,
			NombreRubro:    nombreRubro0809(rb),
			NumeroCuentaBN: numBN,
			CuentaSIAFBN:   ctaBN,
			CuentaSIAFCUT:  ctaCUT,
			Meses:          make([]*libroauxiliar.FilaMesFlujoIntegradoBNCUT, 12),
		}
		for i := 0; i < 12; i++ {
			rf.Meses[i] = &libroauxiliar.FilaMesFlujoIntegradoBNCUT{
				Mes:       i + 1,
				NombreMes: libroauxiliar.NombreMesEspanol(i + 1),
			}
		}

		// 1. Saldos iniciales / Saldos de Balance 1.9 (apertura del ejercicio en Enero)
		_ = r.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(saldo), 0)
			FROM eee_movimientos_bn
			WHERE ano_eje = ? AND numero_cuenta_bn = ? AND es_saldo_inicial = 1
		`, ano, numBN).Scan(&rf.SaldoInicialEEEBN)
		rf.SaldoInicialEEEBN = math.Round(rf.SaldoInicialEEEBN*100) / 100

		_ = r.db.QueryRowContext(ctx, `
			SELECT
				COALESCE(SUM(CASE WHEN tipo_recurso != '7' THEN monto ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN tipo_recurso = '7' THEN monto ELSE 0 END), 0)
			FROM libro_auxiliar_movimientos
			WHERE ano_eje = ? AND rubro = ? AND fuente = 'formato_b' AND es_saldo_balance = 1`+extraEstFlujo,
			ano, rb).Scan(&rf.SaldoBalanceBN, &rf.SaldoBalanceCUTFmtB)
		rf.SaldoBalanceBN = math.Round(rf.SaldoBalanceBN*100) / 100
		rf.SaldoBalanceCUTFmtB = math.Round(rf.SaldoBalanceCUTFmtB*100) / 100

		// Aplicar cascada excluyente para apertura de Subcuenta CUT (TR = 7): Oficial CUT > Manual > Formato B
		rf.SaldoBalanceCUT = rf.SaldoBalanceCUTFmtB
		rf.FuenteSaldoCUT = libroauxiliar.FuenteSaldoInicialFormatoB
		rf.EtiquetaFuenteSaldoCUT = libroauxiliar.EtiquetaFuenteSaldoInicial(rf.FuenteSaldoCUT)
		if scCUT, errSC := r.ObtenerSaldoInicialCUTPorClave(ctx, ano, rb, "7"); errSC == nil && scCUT != nil {
			if montoEf, fuenteEf, okDef := scCUT.SaldoEfectivoSiDefinido(); okDef {
				rf.SaldoBalanceCUT = math.Round(montoEf*100) / 100
				rf.FuenteSaldoCUT = fuenteEf
				rf.EtiquetaFuenteSaldoCUT = libroauxiliar.EtiquetaFuenteSaldoInicial(fuenteEf)
			}
		}
		rf.DifSaldoAperturaCUT = math.Round((rf.SaldoBalanceCUT-rf.SaldoBalanceCUTFmtB)*100) / 100
		rf.SaldoBalanceTotal = math.Round((rf.SaldoBalanceBN+rf.SaldoBalanceCUT)*100) / 100

		// 2. Abonos mensuales de referencia en EEE BN
		if rowsEEE, err := r.db.QueryContext(ctx, `
			SELECT mes, COALESCE(SUM(abono), 0)
			FROM eee_movimientos_bn
			WHERE ano_eje = ? AND numero_cuenta_bn = ? AND es_saldo_inicial = 0
			GROUP BY mes
		`, ano, numBN); err == nil {
			for rowsEEE.Next() {
				var mes int
				var ab float64
				if err := rowsEEE.Scan(&mes, &ab); err == nil && mes >= 1 && mes <= 12 {
					rf.TieneEEE = true
					rf.Meses[mes-1].RefAbonosEEEBN = math.Round(ab*100) / 100
				}
			}
			rowsEEE.Close()
		}
		if rf.SaldoInicialEEEBN > 0 {
			rf.TieneEEE = true
		}

		// 3. Movimientos mensuales SIAF (Formato B y Formato A) para el Rubro
		if rowsMov, err := r.db.QueryContext(ctx, `
			SELECT
				mes,
				COALESCE(SUM(CASE WHEN fuente = 'formato_b' AND es_saldo_balance = 0 AND UPPER(tipo_operacion) != 'YG' AND cuenta_siaf = ? THEN monto ELSE 0 END), 0) AS ing_bn,
				COALESCE(SUM(CASE WHEN fuente = 'formato_a' AND UPPER(tipo_operacion) = 'YG' THEN monto ELSE 0 END), 0) AS yg_out_bn,
				COALESCE(SUM(CASE WHEN fuente = 'formato_a' AND UPPER(tipo_operacion) != 'YG' AND tipo_recurso != '7' THEN monto ELSE 0 END), 0) AS otros_gasto_bn,
				COALESCE(SUM(CASE WHEN fuente = 'formato_b' AND es_saldo_balance = 0 AND UPPER(tipo_operacion) = 'YG' AND bnc = '999' THEN monto ELSE 0 END), 0) AS yg_in_cut,
				COALESCE(SUM(CASE WHEN fuente = 'formato_b' AND es_saldo_balance = 0 AND UPPER(tipo_operacion) != 'YG' AND bnc = '999' THEN monto ELSE 0 END), 0) AS dep_dir_cut,
				COALESCE(SUM(CASE WHEN fuente = 'formato_b' AND es_saldo_balance = 0 AND UPPER(tipo_operacion) != 'YG' AND bnc != '999' AND cuenta_siaf != ? THEN monto ELSE 0 END), 0) AS int_cut,
				COALESCE(SUM(CASE WHEN fuente = 'formato_a' AND UPPER(tipo_operacion) != 'YG' AND tipo_recurso = '7' THEN monto ELSE 0 END), 0) AS gasto_cut
			FROM libro_auxiliar_movimientos
			WHERE ano_eje = ? AND rubro = ?`+extraEstFlujo+`
			GROUP BY mes
		`, ctaBN, ctaBN, ano, rb); err == nil {
			for rowsMov.Next() {
				var mes int
				var ingBN, ygOut, otrosBN, ygIn, depDir, intCUT, gastoCUT float64
				if err := rowsMov.Scan(&mes, &ingBN, &ygOut, &otrosBN, &ygIn, &depDir, &intCUT, &gastoCUT); err == nil && mes >= 1 && mes <= 12 {
					fm := rf.Meses[mes-1]
					fm.IngresosBN = math.Round(ingBN*100) / 100
					fm.SalidaTrasladoYGBN = math.Round(ygOut*100) / 100
					fm.OtrosGastosDirectosBN = math.Round(otrosBN*100) / 100
					fm.EntradaTrasladoYGCUT = math.Round(ygIn*100) / 100
					fm.DepositosDirectosCUT = math.Round(depDir*100) / 100
					fm.InteresesAjustesCUT = math.Round(intCUT*100) / 100
					fm.GastosGiradosCUT = math.Round(gastoCUT*100) / 100
				}
			}
			rowsMov.Close()
		}

		// 4. Techos Financieros CUT mensuales para el Rubro
		if rowsCut, err := r.db.QueryContext(ctx, `
			SELECT mes, COALESCE(SUM(monto), 0)
			FROM cut_techos_financieros
			WHERE ano_eje = ? AND rubro = ?
			GROUP BY mes
		`, ano, rb); err == nil {
			for rowsCut.Next() {
				var mes int
				var tc float64
				if err := rowsCut.Scan(&mes, &tc); err == nil && mes >= 1 && mes <= 12 {
					rf.TieneTechosCUT = true
					rf.Meses[mes-1].RefTechosCUT = math.Round(tc*100) / 100
				}
			}
			rowsCut.Close()
		}

		// 5. Calcular variaciones, puente YG, saldos acumulados (arrancando desde Saldos de Balance 1.9) y totales anuales
		saldoBN := rf.SaldoBalanceBN
		saldoCUT := rf.SaldoBalanceCUT

		for _, fm := range rf.Meses {
			fm.TieneActividad = math.Abs(fm.RefAbonosEEEBN) > 0.009 ||
				math.Abs(fm.IngresosBN) > 0.009 ||
				math.Abs(fm.SalidaTrasladoYGBN) > 0.009 ||
				math.Abs(fm.OtrosGastosDirectosBN) > 0.009 ||
				math.Abs(fm.EntradaTrasladoYGCUT) > 0.009 ||
				math.Abs(fm.DepositosDirectosCUT) > 0.009 ||
				math.Abs(fm.InteresesAjustesCUT) > 0.009 ||
				math.Abs(fm.RefTechosCUT) > 0.009 ||
				math.Abs(fm.GastosGiradosCUT) > 0.009

			fm.VariacionNetaBN = math.Round((fm.IngresosBN-fm.SalidaTrasladoYGBN-fm.OtrosGastosDirectosBN)*100) / 100
			saldoBN = math.Round((saldoBN+fm.VariacionNetaBN)*100) / 100
			fm.SaldoAcumuladoBN = saldoBN

			fm.DiferenciaPuenteYG = math.Round((fm.EntradaTrasladoYGCUT-fm.SalidaTrasladoYGBN)*100) / 100
			fm.CuadraPuenteYG = math.Abs(fm.DiferenciaPuenteYG) < 0.01

			fm.TotalIngresosCUTSIAF = math.Round((fm.EntradaTrasladoYGCUT+fm.DepositosDirectosCUT+fm.InteresesAjustesCUT)*100) / 100
			fm.DiferenciaTechosCUT = math.Round((fm.RefTechosCUT-fm.TotalIngresosCUTSIAF)*100) / 100
			saldoCUT = math.Round((saldoCUT+fm.TotalIngresosCUTSIAF-fm.GastosGiradosCUT)*100) / 100
			fm.SaldoAcumuladoCUT = saldoCUT

			fm.RecaudacionNetaMes = math.Round((fm.IngresosBN+fm.DepositosDirectosCUT+fm.InteresesAjustesCUT)*100) / 100
			fm.SaldoTotalConsolidado = math.Round((fm.SaldoAcumuladoBN+fm.SaldoAcumuladoCUT)*100) / 100

			rf.TotalRefAbonosEEEBN = math.Round((rf.TotalRefAbonosEEEBN+fm.RefAbonosEEEBN)*100) / 100
			rf.TotalIngresosBN = math.Round((rf.TotalIngresosBN+fm.IngresosBN)*100) / 100
			rf.TotalSalidaTrasladoYGBN = math.Round((rf.TotalSalidaTrasladoYGBN+fm.SalidaTrasladoYGBN)*100) / 100
			rf.TotalOtrosGastosDirectosBN = math.Round((rf.TotalOtrosGastosDirectosBN+fm.OtrosGastosDirectosBN)*100) / 100
			rf.TotalEntradaTrasladoYGCUT = math.Round((rf.TotalEntradaTrasladoYGCUT+fm.EntradaTrasladoYGCUT)*100) / 100
			rf.TotalDepositosDirectosCUT = math.Round((rf.TotalDepositosDirectosCUT+fm.DepositosDirectosCUT)*100) / 100
			rf.TotalInteresesAjustesCUT = math.Round((rf.TotalInteresesAjustesCUT+fm.InteresesAjustesCUT)*100) / 100
			rf.TotalIngresosCUTSIAF = math.Round((rf.TotalIngresosCUTSIAF+fm.TotalIngresosCUTSIAF)*100) / 100
			rf.TotalRefTechosCUT = math.Round((rf.TotalRefTechosCUT+fm.RefTechosCUT)*100) / 100
			rf.TotalGastosGiradosCUT = math.Round((rf.TotalGastosGiradosCUT+fm.GastosGiradosCUT)*100) / 100
			rf.TotalRecaudacionNeta = math.Round((rf.TotalRecaudacionNeta+fm.RecaudacionNetaMes)*100) / 100
		}

		rf.SaldoFinalBN = saldoBN
		rf.SaldoFinalCUT = saldoCUT
		rf.TotalDiferenciaPuenteYG = math.Round((rf.TotalEntradaTrasladoYGCUT-rf.TotalSalidaTrasladoYGBN)*100) / 100
		rf.TotalDiferenciaTechosCUT = math.Round((rf.TotalRefTechosCUT-rf.TotalIngresosCUTSIAF)*100) / 100
		rf.TotalRecursosConSaldoBal = math.Round((rf.SaldoBalanceTotal+rf.TotalRecaudacionNeta)*100) / 100
		rf.SaldoFinalConsolidado = math.Round((rf.SaldoFinalBN+rf.SaldoFinalCUT)*100) / 100

		rep.Rubros = append(rep.Rubros, rf)
	}

	return rep, nil
}


