package db

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/libroauxiliar"
	"ejec-report/internal/parser"
)

func insertarMovimientosLibroTx(ctx context.Context, tx *sql.Tx, movs []*libroauxiliar.MovimientoSIAF) error {
	if len(movs) == 0 {
		return nil
	}

	stmtMov, err := tx.PrepareContext(ctx, `
		INSERT INTO libro_auxiliar_movimientos (
			fuente, tipo_movimiento, ano_eje, mes, fecha_doc_b,
			expediente, fase, secuencia, correlativo, tipo_operacion, tipo_giro,
			rubro, tipo_recurso, clasificador, generica,
			ano_cta, bnc, cta, cuenta_siaf,
			cod_doc_b, num_doc_b, ruc_proveedor, nombre_beneficiario, detalle,
			monto, est_registro, estado_envio, es_saldo_balance, es_sin_clasificador
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("error preparando sentencia de libro_auxiliar_movimientos: %w", err)
	}
	defer stmtMov.Close()

	stmtCuenta, err := tx.PrepareContext(ctx, `
		INSERT OR IGNORE INTO cuentas_bancarias_siaf (ano_cta, bnc, cta, origen, nombre_cuenta)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("error preparando sentencia de cuentas_bancarias_siaf: %w", err)
	}
	defer stmtCuenta.Close()

	for _, m := range movs {
		esSB := 0
		if m.EsSaldoBalance {
			esSB = 1
		}
		esSC := 0
		if m.EsSinClasificador {
			esSC = 1
		}

		estRegNorm := strings.ToUpper(strings.TrimSpace(m.EstRegistro))
		if estRegNorm == "" {
			estRegNorm = "A"
		}

		_, err := stmtMov.ExecContext(ctx,
			m.Fuente, m.TipoMovimiento, m.AnoEje, m.Mes, m.FechaDocB,
			m.Expediente, m.Fase, m.Secuencia, m.Correlativo, m.TipoOperacion, m.TipoGiro,
			m.Rubro, m.TipoRecurso, m.Clasificador, m.Generica,
			m.AnoCta, m.Bnc, m.Cta, m.CuentaSIAF,
			m.CodDocB, m.NumDocB, m.RUCProveedor, m.NombreBeneficiario, m.Detalle,
			m.Monto, estRegNorm, m.EstadoEnvio, esSB, esSC,
		)
		if err != nil {
			return fmt.Errorf("error insertando movimiento en libro auxiliar (exp %s): %w", m.Expediente, err)
		}

		if m.AnoCta != "" || m.Bnc != "" || m.Cta != "" {
			origen := "BN"
			switch strings.TrimSpace(m.Bnc) {
			case "999", "000", "":
				origen = "CUT"
			case "001":
				origen = "BN"
			default:
				origen = "BP"
			}
			nombreCta := fmt.Sprintf("SIAF %s", m.CuentaSIAF)
			_, _ = stmtCuenta.ExecContext(ctx, m.AnoCta, m.Bnc, m.Cta, origen, nombreCta)
		}
	}

	return nil
}

// GuardarMovimientosLibroFormatoA almacena los movimientos individuales de Fase G del Formato A para el Libro Auxiliar SIAF
func (r *Repository) GuardarMovimientosLibroFormatoA(ctx context.Context, movs []*libroauxiliar.MovimientoSIAF) (int, error) {
	if len(movs) == 0 {
		return 0, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción de Libro Auxiliar (Formato A): %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM libro_auxiliar_movimientos WHERE fuente = 'formato_a'"); err != nil {
		return 0, fmt.Errorf("error limpiando movimientos previos de Formato A: %w", err)
	}

	if err := insertarMovimientosLibroTx(ctx, tx, movs); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando transacción de Libro Auxiliar (Formato A): %w", err)
	}

	return len(movs), nil
}

// GuardarMovimientosLibroFormatoB almacena los movimientos individuales de Fase R del Formato B para el Libro Auxiliar SIAF
func (r *Repository) GuardarMovimientosLibroFormatoB(ctx context.Context, movs []*libroauxiliar.MovimientoSIAF, modo string) (int, error) {
	if len(movs) == 0 {
		return 0, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción de Libro Auxiliar (Formato B): %w", err)
	}
	defer tx.Rollback()

	if modo == "" || modo == "reemplazar" {
		if _, err := tx.ExecContext(ctx, "DELETE FROM libro_auxiliar_movimientos WHERE fuente = 'formato_b'"); err != nil {
			return 0, fmt.Errorf("error limpiando movimientos previos de Formato B: %w", err)
		}
	}

	if err := insertarMovimientosLibroTx(ctx, tx, movs); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando transacción de Libro Auxiliar (Formato B): %w", err)
	}

	return len(movs), nil
}

// TieneMovimientosLibroAuxiliar verifica si existen registros en libro_auxiliar_movimientos para una fuente dada ("formato_a" o "formato_b")
func (r *Repository) TieneMovimientosLibroAuxiliar(ctx context.Context, fuente string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM libro_auxiliar_movimientos WHERE fuente = ?", fuente).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ObtenerFiltrosDisponiblesLibroAuxiliar retorna las listas de Años, Rubros, Tipos de Recurso y Cuentas SIAF disponibles
func (r *Repository) ObtenerFiltrosDisponiblesLibroAuxiliar(ctx context.Context, anoEje string) ([]string, []string, []string, []string, error) {
	anosMap := make(map[string]bool)
	rowsAnos, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT ano_eje FROM libro_auxiliar_movimientos WHERE ano_eje != ''
		UNION
		SELECT DISTINCT substr(fecha_doc_b, 1, 4) FROM libro_auxiliar_movimientos WHERE length(fecha_doc_b) >= 4
		UNION
		SELECT DISTINCT ano_eje FROM operaciones WHERE ano_eje != ''
		UNION
		SELECT DISTINCT ano_eje FROM ingresos_municipales WHERE ano_eje != ''
		UNION
		SELECT DISTINCT ano_eje FROM cut_saldos_iniciales WHERE ano_eje != ''
	`)
	if err == nil {
		defer rowsAnos.Close()
		for rowsAnos.Next() {
			var a string
			if err := rowsAnos.Scan(&a); err == nil && strings.TrimSpace(a) != "" {
				anosMap[strings.TrimSpace(a)] = true
			}
		}
	}
	var anos []string
	for a := range anosMap {
		anos = append(anos, a)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(anos)))

	whereAno := ""
	var argsAno []interface{}
	if anoEje != "" && anoEje != "todos" {
		whereAno = " AND (ano_eje = ? OR substr(fecha_doc_b, 1, 4) = ?)"
		argsAno = append(argsAno, anoEje, anoEje)
	}

	// Rubros
	rubrosMap := make(map[string]bool)
	rowsRB, err := r.db.QueryContext(ctx, "SELECT DISTINCT rubro FROM libro_auxiliar_movimientos WHERE rubro != ''"+whereAno+" ORDER BY rubro ASC", argsAno...)
	if err == nil {
		defer rowsRB.Close()
		for rowsRB.Next() {
			var rb string
			if err := rowsRB.Scan(&rb); err == nil && strings.TrimSpace(rb) != "" {
				rubrosMap[strings.TrimSpace(rb)] = true
			}
		}
	}
	if anoEje != "" && anoEje != "todos" {
		if rSC, errSC := r.db.QueryContext(ctx, "SELECT DISTINCT rubro FROM cut_saldos_iniciales WHERE rubro != '' AND ano_eje = ?", anoEje); errSC == nil {
			for rSC.Next() {
				var rb string
				if err := rSC.Scan(&rb); err == nil && strings.TrimSpace(rb) != "" {
					rubrosMap[strings.TrimSpace(rb)] = true
				}
			}
			rSC.Close()
		}
	} else {
		if rSC, errSC := r.db.QueryContext(ctx, "SELECT DISTINCT rubro FROM cut_saldos_iniciales WHERE rubro != ''"); errSC == nil {
			for rSC.Next() {
				var rb string
				if err := rSC.Scan(&rb); err == nil && strings.TrimSpace(rb) != "" {
					rubrosMap[strings.TrimSpace(rb)] = true
				}
			}
			rSC.Close()
		}
	}
	var rubros []string
	for rb := range rubrosMap {
		rubros = append(rubros, rb)
	}
	sort.Strings(rubros)

	// Tipos de Recurso
	trMap := make(map[string]bool)
	rowsTR, err := r.db.QueryContext(ctx, "SELECT DISTINCT tipo_recurso FROM libro_auxiliar_movimientos WHERE tipo_recurso != ''"+whereAno+" ORDER BY tipo_recurso ASC", argsAno...)
	if err == nil {
		defer rowsTR.Close()
		for rowsTR.Next() {
			var tr string
			if err := rowsTR.Scan(&tr); err == nil && strings.TrimSpace(tr) != "" {
				trMap[strings.TrimSpace(tr)] = true
			}
		}
	}
	if anoEje != "" && anoEje != "todos" {
		if rSC, errSC := r.db.QueryContext(ctx, "SELECT DISTINCT tipo_recurso FROM cut_saldos_iniciales WHERE tipo_recurso != '' AND ano_eje = ?", anoEje); errSC == nil {
			for rSC.Next() {
				var tr string
				if err := rSC.Scan(&tr); err == nil && strings.TrimSpace(tr) != "" {
					trMap[strings.TrimSpace(tr)] = true
				}
			}
			rSC.Close()
		}
	} else {
		if rSC, errSC := r.db.QueryContext(ctx, "SELECT DISTINCT tipo_recurso FROM cut_saldos_iniciales WHERE tipo_recurso != ''"); errSC == nil {
			for rSC.Next() {
				var tr string
				if err := rSC.Scan(&tr); err == nil && strings.TrimSpace(tr) != "" {
					trMap[strings.TrimSpace(tr)] = true
				}
			}
			rSC.Close()
		}
	}
	var tiposRecurso []string
	for tr := range trMap {
		tiposRecurso = append(tiposRecurso, tr)
	}
	sort.Strings(tiposRecurso)

	// Cuentas SIAF (Año-Bnc-Cta)
	cuentasMap := make(map[string]bool)
	rowsCta, err := r.db.QueryContext(ctx, "SELECT DISTINCT cuenta_siaf FROM libro_auxiliar_movimientos WHERE cuenta_siaf != ''"+whereAno+" ORDER BY cuenta_siaf ASC", argsAno...)
	if err == nil {
		defer rowsCta.Close()
		for rowsCta.Next() {
			var c string
			if err := rowsCta.Scan(&c); err == nil && strings.TrimSpace(c) != "" {
				cuentasMap[strings.TrimSpace(c)] = true
			}
		}
	}
	rowsCatCta, err := r.db.QueryContext(ctx, "SELECT ano_cta, bnc, cta FROM cuentas_bancarias_siaf WHERE ano_cta != '' OR bnc != '' OR cta != ''")
	if err == nil {
		defer rowsCatCta.Close()
		for rowsCatCta.Next() {
			var a, b, c string
			if err := rowsCatCta.Scan(&a, &b, &c); err == nil {
				_, _, _, cod := libroauxiliar.NormalizarCuentaSIAF(a, b, c)
				if cod != "" {
					cuentasMap[cod] = true
				}
			}
		}
	}

	var cuentas []string
	for c := range cuentasMap {
		cuentas = append(cuentas, c)
	}
	sort.Strings(cuentas)

	return anos, rubros, tiposRecurso, cuentas, nil
}

// ObtenerReporteLibroAuxiliar consulta y construye la estructura cronológica del Libro Auxiliar SIAF
func (r *Repository) ObtenerReporteLibroAuxiliar(ctx context.Context, f libroauxiliar.FiltroLibroAuxiliar) (*libroauxiliar.ReporteLibroAuxiliarData, error) {
	var baseWhereClauses []string
	var baseArgs []interface{}
	var filtroPartes []string

	ano := strings.TrimSpace(f.AnoEje)
	anoVisual := ano
	if anoVisual == "" || strings.EqualFold(anoVisual, "todos") {
		anoVisual = time.Now().Format("2006")
	}

	if ano != "" && !strings.EqualFold(ano, "todos") {
		baseWhereClauses = append(baseWhereClauses, "((fecha_doc_b != '' AND substr(fecha_doc_b, 1, 4) = ?) OR (fecha_doc_b = '' AND ano_eje = ?) OR ano_eje = ?)")
		baseArgs = append(baseArgs, ano, ano, ano)
	}

	if f.Mes >= 1 && f.Mes <= 12 {
		filtroPartes = append(filtroPartes, fmt.Sprintf("Mes: %s", libroauxiliar.NombreMesEspanol(f.Mes)))
	}

	if rb := strings.TrimSpace(f.Rubro); rb != "" && rb != "todos" {
		if len(rb) == 1 {
			rb = "0" + rb
		}
		baseWhereClauses = append(baseWhereClauses, "rubro = ?")
		baseArgs = append(baseArgs, rb)
		filtroPartes = append(filtroPartes, fmt.Sprintf("RB: %s", rb))
	}

	if tr := strings.ToUpper(strings.TrimSpace(f.TipoRecurso)); tr != "" && tr != "TODOS" {
		if tr == "0" || tr == "7" {
			baseWhereClauses = append(baseWhereClauses, "(tipo_recurso = ? OR (rubro IN ('08', '09') AND tipo_recurso IN ('0', '7')))")
			baseArgs = append(baseArgs, tr)
		} else {
			baseWhereClauses = append(baseWhereClauses, "tipo_recurso = ?")
			baseArgs = append(baseArgs, tr)
		}
		filtroPartes = append(filtroPartes, fmt.Sprintf("TR: %s", tr))
	}

	if cta := strings.TrimSpace(f.CuentaSIAF); cta != "" && cta != "todos" {
		partesCta := strings.Split(cta, "-")
		if len(partesCta) == 3 {
			_, _, _, ctaNorm := libroauxiliar.NormalizarCuentaSIAF(partesCta[0], partesCta[1], partesCta[2])
			baseWhereClauses = append(baseWhereClauses, "(cuenta_siaf = ? OR cuenta_siaf = ?)")
			baseArgs = append(baseArgs, cta, ctaNorm)
		} else {
			baseWhereClauses = append(baseWhereClauses, "cuenta_siaf LIKE ?")
			baseArgs = append(baseArgs, "%"+cta+"%")
		}
		filtroPartes = append(filtroPartes, fmt.Sprintf("Cuenta SIAF: %s", cta))
	}

	if rawExp := strings.TrimSpace(f.Expediente); rawExp != "" {
		exps := parser.ParsearListaExpedientes(rawExp)
		if len(exps) > 0 {
			var expConds []string
			for _, e := range exps {
				clean := strings.TrimLeft(e, "0")
				if num, err := strconv.Atoi(clean); err == nil && num >= 0 {
					expConds = append(expConds, "(expediente = ? OR CAST(expediente AS INTEGER) = ?)")
					baseArgs = append(baseArgs, e, num)
				} else {
					expConds = append(expConds, "expediente LIKE ?")
					baseArgs = append(baseArgs, "%"+e+"%")
				}
			}
			baseWhereClauses = append(baseWhereClauses, "("+strings.Join(expConds, " OR ")+")")
			filtroPartes = append(filtroPartes, fmt.Sprintf("Exp: %s", rawExp))
		}
	}

	ci := libroauxiliar.NormalizarClasificadorSIAF(f.ClasifIngreso)
	cg := libroauxiliar.NormalizarClasificadorSIAF(f.ClasifGasto)
	if ci != "" && cg != "" {
		baseWhereClauses = append(baseWhereClauses, "((tipo_movimiento = 'I' AND clasificador LIKE ?) OR (tipo_movimiento = 'G' AND clasificador LIKE ?))")
		baseArgs = append(baseArgs, "%"+ci+"%", "%"+cg+"%")
		filtroPartes = append(filtroPartes, fmt.Sprintf("Clasif. Ing: %s / Gasto: %s", ci, cg))
	} else if ci != "" {
		baseWhereClauses = append(baseWhereClauses, "(tipo_movimiento = 'I' AND clasificador LIKE ?)")
		baseArgs = append(baseArgs, "%"+ci+"%")
		filtroPartes = append(filtroPartes, fmt.Sprintf("Clasif. Ingreso: %s", ci))
	} else if cg != "" {
		baseWhereClauses = append(baseWhereClauses, "(tipo_movimiento = 'G' AND clasificador LIKE ?)")
		baseArgs = append(baseArgs, "%"+cg+"%")
		filtroPartes = append(filtroPartes, fmt.Sprintf("Clasif. Gasto: %s", cg))
	}

	if det := strings.TrimSpace(f.Detalle); det != "" {
		baseWhereClauses = append(baseWhereClauses, "(detalle LIKE ? OR cod_doc_b LIKE ? OR num_doc_b LIKE ? OR ruc_proveedor LIKE ? OR nombre_beneficiario LIKE ?)")
		likeDet := "%" + det + "%"
		baseArgs = append(baseArgs, likeDet, likeDet, likeDet, likeDet, likeDet)
		filtroPartes = append(filtroPartes, fmt.Sprintf("Detalle: '%s'", det))
	}

	switch strings.ToUpper(strings.TrimSpace(f.AlcanceEstado)) {
	case "AX", "SOLO_AX":
		baseWhereClauses = append(baseWhereClauses, "UPPER(COALESCE(NULLIF(TRIM(est_registro), ''), 'A')) IN ('A', 'X')")
		filtroPartes = append(filtroPartes, "Estado SIAF: Solo Aprobados (A y X)")
	case "VFB", "INMINENTES":
		baseWhereClauses = append(baseWhereClauses, "UPPER(TRIM(est_registro)) IN ('V', 'F', 'B')")
		filtroPartes = append(filtroPartes, "Estado SIAF: Solo en trámite (V, F, B)")
	}

	// Regla contable del Libro Auxiliar con precedencia de Saldos Iniciales CUT:
	// 1. Cascada excluyente por (Año, Rubro, TR): Saldo Oficial CUT > Saldo Manual > Saldo de Balance 1.9 (Formato B).
	// 2. Los saldos de apertura (Oficial CUT, Manual o Balance 1.9) pertenecen siempre al inicio de Enero (Mes efectivo = 1).
	// 3. Si un par (Rubro, TR) tiene Saldo Oficial CUT o Saldo Manual definido (incluso 0.00), sus filas es_saldo_balance = 1
	//    del Formato B se excluyen tanto en Enero/Todos los meses como en el arrastre de Saldo Inicial de meses M > 1.
	var saldosCUTAplicables []*libroauxiliar.SaldoInicialCUT
	var excluirSBClauses []string
	var excluirSBArgs []interface{}
	var sumaSaldosCUTAplicables float64

	alcanceUpper := strings.ToUpper(strings.TrimSpace(f.AlcanceEstado))
	puedeAplicarSaldoCUT := ano != "" && !strings.EqualFold(ano, "todos") &&
		strings.TrimSpace(f.Expediente) == "" &&
		ci == "" && cg == "" &&
		strings.TrimSpace(f.Detalle) == "" &&
		alcanceUpper != "VFB" && alcanceUpper != "INMINENTES"

	if puedeAplicarSaldoCUT {
		_, listaSC, errSC := r.ObtenerSaldosInicialesCUTMapa(ctx, ano)
		if errSC == nil && len(listaSC) > 0 {
			rbFilt := normalizarRubroSaldoCUT(f.Rubro)
			if strings.EqualFold(f.Rubro, "todos") {
				rbFilt = ""
			}
			trFilt := normalizarTRSaldoCUT(f.TipoRecurso)
			if strings.EqualFold(f.TipoRecurso, "TODOS") {
				trFilt = ""
			}
			ctaFilt := strings.TrimSpace(f.CuentaSIAF)
			ctaFiltNorm := ctaFilt
			if ctaFilt != "" && !strings.EqualFold(ctaFilt, "todos") {
				partes := strings.Split(ctaFilt, "-")
				if len(partes) == 3 {
					_, _, _, ctaFiltNorm = libroauxiliar.NormalizarCuentaSIAF(partes[0], partes[1], partes[2])
				}
			} else {
				ctaFilt = ""
				ctaFiltNorm = ""
			}

			for _, sc := range listaSC {
				montoEf, _, okDef := sc.SaldoEfectivoSiDefinido()
				if !okDef {
					continue
				}
				if rbFilt != "" && sc.Rubro != rbFilt {
					continue
				}
				if trFilt != "" {
					if trFilt == "0" || trFilt == "7" {
						if sc.TipoRecurso != trFilt && !((sc.Rubro == "08" || sc.Rubro == "09") && (sc.TipoRecurso == "0" || sc.TipoRecurso == "7")) {
							continue
						}
					} else if sc.TipoRecurso != trFilt {
						continue
					}
				}
				if ctaFilt != "" {
					if sc.CuentaSIAF == "" {
						continue
					}
					if sc.CuentaSIAF != ctaFilt && sc.CuentaSIAF != ctaFiltNorm && !strings.Contains(sc.CuentaSIAF, ctaFilt) {
						continue
					}
				}

				saldosCUTAplicables = append(saldosCUTAplicables, sc)
				sumaSaldosCUTAplicables = math.Round((sumaSaldosCUTAplicables+montoEf)*100) / 100
				excluirSBClauses = append(excluirSBClauses, "(rubro = ? AND UPPER(tipo_recurso) = ?)")
				excluirSBArgs = append(excluirSBArgs, sc.Rubro, sc.TipoRecurso)
			}
		}
	}

	if len(excluirSBClauses) > 0 {
		baseWhereClauses = append(baseWhereClauses, "NOT (es_saldo_balance = 1 AND ("+strings.Join(excluirSBClauses, " OR ")+"))")
		baseArgs = append(baseArgs, excluirSBArgs...)
	}

	tieneSaldoInicial := false
	saldoInicial := 0.0
	saldoOperativoPrev := 0.0

	if f.Mes > 1 && f.Mes <= 12 {
		tieneSaldoInicial = true
		prevClauses := append([]string{}, baseWhereClauses...)
		prevClauses = append(prevClauses, "(CASE WHEN es_saldo_balance = 1 THEN 1 ELSE mes END) >= 1 AND (CASE WHEN es_saldo_balance = 1 THEN 1 ELSE mes END) < ?")
		prevArgs := append(append([]interface{}{}, baseArgs...), f.Mes)

		prevWhere := " WHERE " + strings.Join(prevClauses, " AND ")
		prevQuery := `
			SELECT
				COALESCE(SUM(CASE WHEN tipo_movimiento = 'I' THEN monto ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN tipo_movimiento = 'G' THEN monto ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN tipo_movimiento = 'I' AND es_saldo_balance = 1 THEN monto ELSE 0 END), 0)
			FROM libro_auxiliar_movimientos
		` + prevWhere

		var ingPrev, salPrev, sbPrev float64
		if err := r.db.QueryRowContext(ctx, prevQuery, prevArgs...).Scan(&ingPrev, &salPrev, &sbPrev); err != nil {
			return nil, fmt.Errorf("error calculando saldo inicial acumulado del mes anterior: %w", err)
		}
		if len(saldosCUTAplicables) > 0 {
			ingPrev = math.Round((ingPrev+sumaSaldosCUTAplicables)*100) / 100
			sbPrev = math.Round((sbPrev+sumaSaldosCUTAplicables)*100) / 100
		}
		saldoInicial = math.Round((ingPrev-salPrev)*100) / 100
		saldoOperativoPrev = math.Round(((ingPrev-sbPrev)-salPrev)*100) / 100
	}

	// Construir cláusula WHERE para los movimientos propios del periodo consultado
	whereClauses := append([]string{}, baseWhereClauses...)
	args := append([]interface{}{}, baseArgs...)
	if f.Mes >= 1 && f.Mes <= 12 {
		whereClauses = append(whereClauses, "(CASE WHEN es_saldo_balance = 1 THEN 1 ELSE mes END) = ?")
		args = append(args, f.Mes)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = " WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Ordenamiento cronológico:
	// 1. Los Saldos de Balance (es_saldo_balance = 1) se ubican siempre al inicio absoluto de Enero
	// 2. Luego por fecha_doc_b ascendente
	// 3. En la misma fecha, primero Ingresos ('I') y luego Salidas ('G')
	// 4. Finalmente por expediente, documento B e id
	query := `
		SELECT
			id, fuente, tipo_movimiento, ano_eje, mes, fecha_doc_b,
			expediente, fase, secuencia, correlativo, tipo_operacion, tipo_giro,
			rubro, tipo_recurso, clasificador, generica,
			ano_cta, bnc, cta, cuenta_siaf,
			cod_doc_b, num_doc_b, ruc_proveedor, nombre_beneficiario, detalle,
			monto, est_registro, estado_envio, es_saldo_balance, es_sin_clasificador
		FROM libro_auxiliar_movimientos
	` + whereSQL + `
		ORDER BY
			CASE WHEN es_saldo_balance = 1 THEN 0 ELSE 1 END ASC,
			fecha_doc_b ASC,
			CASE WHEN tipo_movimiento = 'I' THEN 0 ELSE 1 END ASC,
			CAST(expediente AS INTEGER) ASC,
			expediente ASC,
			cod_doc_b ASC,
			num_doc_b ASC,
			id ASC
	`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando movimientos del Libro Auxiliar SIAF: %w", err)
	}
	defer rows.Close()

	var movs []*libroauxiliar.MovimientoSIAF
	for rows.Next() {
		var m libroauxiliar.MovimientoSIAF
		var esSB, esSC int
		err := rows.Scan(
			&m.ID, &m.Fuente, &m.TipoMovimiento, &m.AnoEje, &m.Mes, &m.FechaDocB,
			&m.Expediente, &m.Fase, &m.Secuencia, &m.Correlativo, &m.TipoOperacion, &m.TipoGiro,
			&m.Rubro, &m.TipoRecurso, &m.Clasificador, &m.Generica,
			&m.AnoCta, &m.Bnc, &m.Cta, &m.CuentaSIAF,
			&m.CodDocB, &m.NumDocB, &m.RUCProveedor, &m.NombreBeneficiario, &m.Detalle,
			&m.Monto, &m.EstRegistro, &m.EstadoEnvio, &esSB, &esSC,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando movimiento del Libro Auxiliar: %w", err)
		}
		m.EsSaldoBalance = (esSB == 1)
		m.EsSinClasificador = (esSC == 1)
		movs = append(movs, &m)
	}

	modoVista := strings.ToLower(strings.TrimSpace(f.ModoVista))
	if modoVista != "consolidado" {
		modoVista = "detallado"
	}

	var filas []*libroauxiliar.FilaLibroAuxiliar

	// Si es un mes M > 1, insertar la primera línea con el "Saldo Final Acumulado del mes anterior" (Enfoque Clásico - Opción A)
	if tieneSaldoInicial {
		mesAnteriorNombre := strings.ToUpper(libroauxiliar.NombreMesEspanol(f.Mes - 1))
		filas = append(filas, &libroauxiliar.FilaLibroAuxiliar{
			Fecha:          fmt.Sprintf("01/%02d/%s", f.Mes, anoVisual),
			FechaISO:       fmt.Sprintf("%s-%02d-01", anoVisual, f.Mes),
			Detalle:        fmt.Sprintf("SALDO FINAL ACUMULADO DEL MES ANTERIOR (AL CIERRE DE %s)", mesAnteriorNombre),
			TipoMovimiento: "SI",
			Ingreso:        0.00,
			Salida:         0.00,
			Saldo:          saldoInicial,
			EstRegistro:    "A",
			EsSaldoInicial: true,
		})
	} else if len(saldosCUTAplicables) > 0 && (f.Mes == 0 || f.Mes == 1) {
		// En Enero (Mes=1) o Todos los meses (Mes=0), anteponer las filas de apertura Oficial CUT / Manual
		for _, sc := range saldosCUTAplicables {
			montoEf, fuenteEf, okDef := sc.SaldoEfectivoSiDefinido()
			if !okDef {
				continue
			}
			rbTR := fmt.Sprintf("%s / %s", sc.Rubro, sc.TipoRecurso)
			clasif := "SALDO CUT"
			var det string
			if fuenteEf == libroauxiliar.FuenteSaldoInicialOficialCUT {
				det = fmt.Sprintf("[SALDO OFICIAL CUT - Cierre Dic %s]", sc.AnoProceso)
				var meta []string
				if sc.NombreTipoRecurso != "" {
					meta = append(meta, sc.NombreTipoRecurso)
				}
				if sc.NombreArchivo != "" {
					meta = append(meta, "Archivo: "+sc.NombreArchivo)
				}
				if sc.FechaGeneracion != "" {
					fg := sc.FechaGeneracion
					if sc.HoraGeneracion != "" {
						fg += " " + sc.HoraGeneracion
					}
					meta = append(meta, "Generado: "+fg)
				}
				if len(meta) > 0 {
					det += "\n" + strings.Join(meta, " | ")
				}
			} else {
				clasif = "SALDO MANUAL"
				det = fmt.Sprintf("[SALDO MANUAL - Apertura %s]", anoVisual)
				var meta []string
				if sc.NombreTipoRecurso != "" {
					meta = append(meta, sc.NombreTipoRecurso)
				}
				if sc.ObservacionManual != "" {
					meta = append(meta, "Obs: "+sc.ObservacionManual)
				}
				if len(meta) > 0 {
					det += "\n" + strings.Join(meta, " | ")
				}
			}

			filas = append(filas, &libroauxiliar.FilaLibroAuxiliar{
				Fecha:              fmt.Sprintf("01/01/%s", anoVisual),
				FechaISO:           fmt.Sprintf("%s-01-01", anoVisual),
				Expediente:         "-",
				CuentaSIAF:         sc.CuentaSIAF,
				Rubro:              sc.Rubro,
				TipoRecurso:        sc.TipoRecurso,
				RubroTR:            rbTR,
				Clasificador:       clasif,
				TipoGiro:           "SI",
				Detalle:            det,
				TipoMovimiento:     "I",
				Ingreso:            montoEf,
				Salida:             0.00,
				EstRegistro:        "A",
				EsSaldoBalance:     true,
				FuenteSaldoInicial: fuenteEf,
			})
		}
	}

	resolverFechasMovimiento := func(m *libroauxiliar.MovimientoSIAF) (fechaMostrada, fechaISO, fechaSIAFOrig string) {
		fechaOriginalVisual := libroauxiliar.FormatearFechaVisual(m.FechaDocB)
		if m.EsSaldoBalance {
			anoSB := m.AnoEje
			if anoSB == "" {
				anoSB = anoVisual
			}
			return fmt.Sprintf("01/01/%s", anoSB), fmt.Sprintf("%s-01-01", anoSB), fechaOriginalVisual
		}
		return fechaOriginalVisual, m.FechaDocB, ""
	}

	if modoVista == "consolidado" {
		type docBKey struct {
			fuente             string
			tipoMovimiento     string
			esSaldoBalance     bool
			fechaDocB          string
			expediente         string
			cuentaSIAF         string
			rubro              string
			tipoRecurso        string
			tipoGiro           string
			codDocB            string
			numDocB            string
			rucProveedor       string
			nombreBeneficiario string
			estRegistro        string
		}
		type grupoDocB struct {
			fila        *libroauxiliar.FilaLibroAuxiliar
			clasifSet   map[string]bool
			clasifOrden []string
		}

		gruposMap := make(map[docBKey]*grupoDocB)
		var ordenGrupos []*grupoDocB

		for _, m := range movs {
			k := docBKey{
				fuente:             m.Fuente,
				tipoMovimiento:     m.TipoMovimiento,
				esSaldoBalance:     m.EsSaldoBalance,
				fechaDocB:          m.FechaDocB,
				expediente:         m.Expediente,
				cuentaSIAF:         m.CuentaSIAF,
				rubro:              m.Rubro,
				tipoRecurso:        m.TipoRecurso,
				tipoGiro:           m.TipoGiro,
				codDocB:            m.CodDocB,
				numDocB:            m.NumDocB,
				rucProveedor:       m.RUCProveedor,
				nombreBeneficiario: m.NombreBeneficiario,
				estRegistro:        m.EstRegistro,
			}

			grp, existe := gruposMap[k]
			if !existe {
				rbTR := m.Rubro
				if m.TipoRecurso != "" {
					rbTR = fmt.Sprintf("%s / %s", m.Rubro, m.TipoRecurso)
				}
				fMostrada, fISO, fSIAFOrig := resolverFechasMovimiento(m)
				grp = &grupoDocB{
					fila: &libroauxiliar.FilaLibroAuxiliar{
						Fecha:              fMostrada,
						FechaISO:           fISO,
						FechaSIAFOriginal:  fSIAFOrig,
						Expediente:         m.Expediente,
						CuentaSIAF:         m.CuentaSIAF,
						Rubro:              m.Rubro,
						TipoRecurso:        m.TipoRecurso,
						RubroTR:            rbTR,
						TipoGiro:           m.TipoGiro,
						Detalle:            m.Detalle,
						CodDocB:            m.CodDocB,
						NumDocB:            m.NumDocB,
						RUCProveedor:       m.RUCProveedor,
						NombreBeneficiario: m.NombreBeneficiario,
						TipoMovimiento:     m.TipoMovimiento,
						EstRegistro:        m.EstRegistro,
						EsEstadoDistintoA:  m.EsEstadoDistintoA(),
						EsSaldoBalance:     m.EsSaldoBalance,
						EsSinClasificador:  m.EsSinClasificador,
						FuenteSaldoInicial: func() string {
							if m.EsSaldoBalance {
								return libroauxiliar.FuenteSaldoInicialFormatoB
							}
							return ""
						}(),
					},
					clasifSet: make(map[string]bool),
				}
				gruposMap[k] = grp
				ordenGrupos = append(ordenGrupos, grp)
			}

			if m.TipoMovimiento == "I" {
				grp.fila.Ingreso = math.Round((grp.fila.Ingreso+m.Monto)*100) / 100
			} else {
				grp.fila.Salida = math.Round((grp.fila.Salida+m.Monto)*100) / 100
			}
			if m.EsSaldoBalance {
				grp.fila.EsSaldoBalance = true
			}
			if m.EsSinClasificador {
				grp.fila.EsSinClasificador = true
			}
			if m.Clasificador != "" && !grp.clasifSet[m.Clasificador] {
				grp.clasifSet[m.Clasificador] = true
				grp.clasifOrden = append(grp.clasifOrden, m.Clasificador)
			}
		}

		for _, grp := range ordenGrupos {
			if len(grp.clasifOrden) == 1 {
				grp.fila.Clasificador = grp.clasifOrden[0]
			} else if len(grp.clasifOrden) > 1 {
				grp.fila.Clasificador = fmt.Sprintf("Varios (%d clasif.)", len(grp.clasifOrden))
			}
			filas = append(filas, grp.fila)
		}
	} else {
		for _, m := range movs {
			rbTR := m.Rubro
			if m.TipoRecurso != "" {
				rbTR = fmt.Sprintf("%s / %s", m.Rubro, m.TipoRecurso)
			}
			fMostrada, fISO, fSIAFOrig := resolverFechasMovimiento(m)
			fila := &libroauxiliar.FilaLibroAuxiliar{
				Fecha:              fMostrada,
				FechaISO:           fISO,
				FechaSIAFOriginal:  fSIAFOrig,
				Expediente:         m.Expediente,
				CuentaSIAF:         m.CuentaSIAF,
				Rubro:              m.Rubro,
				TipoRecurso:        m.TipoRecurso,
				RubroTR:            rbTR,
				Clasificador:       m.Clasificador,
				TipoGiro:           m.TipoGiro,
				Detalle:            m.Detalle,
				CodDocB:            m.CodDocB,
				NumDocB:            m.NumDocB,
				RUCProveedor:       m.RUCProveedor,
				NombreBeneficiario: m.NombreBeneficiario,
				TipoMovimiento:     m.TipoMovimiento,
				EstRegistro:        m.EstRegistro,
				EsEstadoDistintoA:  m.EsEstadoDistintoA(),
				EsSaldoBalance:     m.EsSaldoBalance,
				EsSinClasificador:  m.EsSinClasificador,
				FuenteSaldoInicial: func() string {
					if m.EsSaldoBalance {
						return libroauxiliar.FuenteSaldoInicialFormatoB
					}
					return ""
				}(),
			}
			if m.TipoMovimiento == "I" {
				fila.Ingreso = math.Round(m.Monto*100) / 100
			} else {
				fila.Salida = math.Round(m.Monto*100) / 100
			}
			filas = append(filas, fila)
		}
	}

	// Numerar correlativamente y calcular saldos acumulados y totales analíticos
	res := &libroauxiliar.ReporteLibroAuxiliarData{
		AnoEje:                  ano,
		Mes:                     f.Mes,
		NombreMes:               libroauxiliar.NombreMesEspanol(f.Mes),
		ModoVista:               modoVista,
		FiltroDesc:              strings.Join(filtroPartes, " | "),
		Items:                   filas,
		TieneSaldoInicial:       tieneSaldoInicial,
		SaldoInicialMesAnterior: saldoInicial,
	}

	saldoAcum := saldoInicial
	fuentesSBSet := make(map[string]bool)
	for i, fl := range filas {
		fl.NumeroOrden = i + 1
		if fl.EsSaldoInicial {
			fl.Saldo = saldoAcum
			continue
		}

		saldoAcum = math.Round((saldoAcum+fl.Ingreso-fl.Salida)*100) / 100
		fl.Saldo = saldoAcum

		res.TotalIngresos = math.Round((res.TotalIngresos+fl.Ingreso)*100) / 100
		res.TotalSalidas = math.Round((res.TotalSalidas+fl.Salida)*100) / 100

		if fl.EsSaldoBalance {
			res.TotalIngresosSaldoBalance = math.Round((res.TotalIngresosSaldoBalance+fl.Ingreso)*100) / 100
			res.CountSaldoBalance++
			if fl.FuenteSaldoInicial != "" {
				fuentesSBSet[fl.FuenteSaldoInicial] = true
			} else {
				fuentesSBSet[libroauxiliar.FuenteSaldoInicialFormatoB] = true
			}
		} else if fl.Ingreso != 0 {
			res.TotalIngresosOperativos = math.Round((res.TotalIngresosOperativos+fl.Ingreso)*100) / 100
		}

		if fl.EsEstadoDistintoA {
			res.CountEstadoDistintoA++
		}
		if fl.EsSinClasificador {
			res.CountSinClasificador++
		}
	}

	var fuentesOrden []string
	if fuentesSBSet[libroauxiliar.FuenteSaldoInicialOficialCUT] {
		fuentesOrden = append(fuentesOrden, "Saldo Oficial CUT")
	}
	if fuentesSBSet[libroauxiliar.FuenteSaldoInicialManual] {
		fuentesOrden = append(fuentesOrden, "Saldo Manual")
	}
	if fuentesSBSet[libroauxiliar.FuenteSaldoInicialFormatoB] {
		fuentesOrden = append(fuentesOrden, "Formato B 1.9")
	}
	res.FuenteSaldoInicialDesc = strings.Join(fuentesOrden, " + ")

	res.SaldoFinal = saldoAcum
	res.SaldoOperativo = math.Round((saldoOperativoPrev+res.TotalIngresosOperativos-res.TotalSalidas)*100) / 100

	return res, nil
}

// ConsultarLibroAuxiliarPaginado ejecuta ObtenerReporteLibroAuxiliar (manteniendo la secuencia exacta de saldos acumulados)
// y pagina el resultado a 100 registros por vez para el Módulo Libro Auxiliar.
func (r *Repository) ConsultarLibroAuxiliarPaginado(ctx context.Context, f libroauxiliar.FiltroLibroAuxiliar) (*libroauxiliar.ResultadoPaginadoLibroAuxiliar, error) {
	rep, err := r.ObtenerReporteLibroAuxiliar(ctx, f)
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
	var pageItems []*libroauxiliar.FilaLibroAuxiliar

	if totalReg > 0 && offset < totalReg {
		end := offset + porPagina
		if end > totalReg {
			end = totalReg
		}
		pageItems = rep.Items[offset:end]
		desde = offset + 1
		hasta = end
	}

	return &libroauxiliar.ResultadoPaginadoLibroAuxiliar{
		Reporte: rep,
		Items:   pageItems,
		Paginacion: libroauxiliar.PaginacionLibroAuxiliar{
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
		Filtro: f,
	}, nil
}
