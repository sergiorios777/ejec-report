package db

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"

	"ejec-report/internal/libroauxiliar"
)

func normalizarRubroSaldoCUT(rb string) string {
	rb = strings.TrimSpace(rb)
	if len(rb) == 1 {
		return "0" + rb
	}
	return rb
}

func normalizarTRSaldoCUT(tr string) string {
	return strings.ToUpper(strings.TrimSpace(tr))
}

// identificarCuentaSIAFParaSaldoCUT busca la cuenta SIAF asociada a (anoEje, rubro, tr)
// priorizando los movimientos de Formato A/B y, para RB 08/09 TR 7, recurriendo a eee_cuentas_mapa.
func (r *Repository) identificarCuentaSIAFParaSaldoCUT(ctx context.Context, anoEje, rubro, tr string) string {
	cta := r.IdentificarCuentaSIAFPorRubroTR(ctx, anoEje, rubro, tr)
	if cta != "" {
		return cta
	}
	if (rubro == "08" || rubro == "09") && tr == "7" {
		var ctaCUT string
		err := r.db.QueryRowContext(ctx, `
			SELECT cuenta_siaf_cut
			FROM eee_cuentas_mapa
			WHERE rubro = ? AND cuenta_siaf_cut != ''
			LIMIT 1
		`, rubro).Scan(&ctaCUT)
		if err == nil && ctaCUT != "" {
			return ctaCUT
		}
	}
	return ""
}

func (r *Repository) buscarNombresCatalogoRubroTR(ctx context.Context, rubro, tr string) (string, string) {
	var nomRB, nomTR string
	_ = r.db.QueryRowContext(ctx, `
		SELECT nombre_rubro, nombre_recurso_mef
		FROM catalogo_recursos_mef
		WHERE rubro = ? AND UPPER(tipo_recurso) = UPPER(?)
		LIMIT 1
	`, rubro, tr).Scan(&nomRB, &nomTR)
	if nomRB == "" {
		_ = r.db.QueryRowContext(ctx, `
			SELECT nombre_rubro
			FROM catalogo_recursos_mef
			WHERE rubro = ?
			LIMIT 1
		`, rubro).Scan(&nomRB)
	}
	return nomRB, nomTR
}

// GuardarSaldoOficialCUT identifica Rubro, Tipo de Recurso y Cuenta SIAF de un "REPORTE DE SALDOS" CUT
// y realiza upsert de las columnas oficiales sin sobrescribir un eventual saldo manual ya registrado.
func (r *Repository) GuardarSaldoOficialCUT(
	ctx context.Context,
	res *libroauxiliar.ResultadoParseoSaldoCUT,
	rubroManual, trManual string,
) (*libroauxiliar.SaldoInicialCUT, error) {
	if res == nil {
		return nil, fmt.Errorf("no hay datos de Saldo Oficial CUT para guardar")
	}
	if res.MesProceso != 12 {
		return nil, fmt.Errorf("el reporte de saldo CUT debe corresponder al mes de Diciembre (mes 12), se recibió mes %d", res.MesProceso)
	}
	if strings.TrimSpace(res.AnoEjeAnalisis) == "" {
		return nil, fmt.Errorf("no se determinó el año fiscal de análisis para el saldo CUT")
	}

	catalogo, _ := r.ObtenerCatalogoParaCUT(ctx)
	rubroAuto, trAuto := libroauxiliar.ResolverRubroYTipoRecursoCUT(res.NombreRubro, res.NombreTipoRecurso, catalogo)

	rubro := normalizarRubroSaldoCUT(rubroManual)
	if rubro == "" {
		rubro = normalizarRubroSaldoCUT(rubroAuto)
	}
	tr := normalizarTRSaldoCUT(trManual)
	if tr == "" {
		tr = normalizarTRSaldoCUT(trAuto)
	}

	if rubro == "" || tr == "" {
		return nil, fmt.Errorf(
			"no se pudo identificar automáticamente el Rubro (%q) o Tipo de Recurso (%q); selecciónalos manualmente al cargar",
			res.NombreRubro, res.NombreTipoRecurso,
		)
	}

	cuentaSIAF := r.identificarCuentaSIAFParaSaldoCUT(ctx, res.AnoEjeAnalisis, rubro, tr)
	saldoRedondeado := math.Round(res.SaldoOficial*100) / 100

	res.Rubro = rubro
	res.TipoRecurso = tr
	res.CuentaSIAF = cuentaSIAF
	res.SaldoOficial = saldoRedondeado

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO cut_saldos_iniciales (
			ano_eje, rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso, cuenta_siaf,
			tiene_saldo_oficial, saldo_oficial, ano_proceso, mes_proceso, entidad,
			fecha_generacion, hora_generacion, nombre_archivo, fecha_carga
		) VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(ano_eje, rubro, tipo_recurso) DO UPDATE SET
			nombre_rubro = CASE WHEN excluded.nombre_rubro != '' THEN excluded.nombre_rubro ELSE cut_saldos_iniciales.nombre_rubro END,
			nombre_tipo_recurso = CASE WHEN excluded.nombre_tipo_recurso != '' THEN excluded.nombre_tipo_recurso ELSE cut_saldos_iniciales.nombre_tipo_recurso END,
			cuenta_siaf = CASE WHEN excluded.cuenta_siaf != '' THEN excluded.cuenta_siaf ELSE cut_saldos_iniciales.cuenta_siaf END,
			tiene_saldo_oficial = 1,
			saldo_oficial = excluded.saldo_oficial,
			ano_proceso = excluded.ano_proceso,
			mes_proceso = excluded.mes_proceso,
			entidad = excluded.entidad,
			fecha_generacion = excluded.fecha_generacion,
			hora_generacion = excluded.hora_generacion,
			nombre_archivo = excluded.nombre_archivo,
			fecha_carga = CURRENT_TIMESTAMP
	`,
		res.AnoEjeAnalisis, rubro, strings.TrimSpace(res.NombreRubro), tr, strings.TrimSpace(res.NombreTipoRecurso), cuentaSIAF,
		saldoRedondeado, res.AnoProceso, res.MesProceso, strings.TrimSpace(res.Entidad),
		strings.TrimSpace(res.FechaGeneracion), strings.TrimSpace(res.HoraGeneracion), strings.TrimSpace(res.NombreArchivo),
	)
	if err != nil {
		return nil, fmt.Errorf("error guardando Saldo Oficial CUT (%s RB %s TR %s): %w", res.AnoEjeAnalisis, rubro, tr, err)
	}

	return r.ObtenerSaldoInicialCUTPorClave(ctx, res.AnoEjeAnalisis, rubro, tr)
}

// GuardarSaldoManualCUT registra o actualiza el monto manual para un (anoEje, rubro, tr) sin sobrescribir
// un saldo oficial CUT ya importado. Un monto de 0.00 se considera explícitamente definido (tiene_saldo_manual = 1).
func (r *Repository) GuardarSaldoManualCUT(
	ctx context.Context,
	anoEje, rubro, tr string,
	monto float64,
	observacion string,
) (*libroauxiliar.SaldoInicialCUT, error) {
	ano := strings.TrimSpace(anoEje)
	rb := normalizarRubroSaldoCUT(rubro)
	trNorm := normalizarTRSaldoCUT(tr)
	if ano == "" || rb == "" || trNorm == "" {
		return nil, fmt.Errorf("año fiscal, rubro y tipo de recurso son obligatorios para registrar un saldo manual")
	}

	nomRB, nomTR := r.buscarNombresCatalogoRubroTR(ctx, rb, trNorm)
	cta := r.identificarCuentaSIAFParaSaldoCUT(ctx, ano, rb, trNorm)
	montoRed := math.Round(monto*100) / 100
	obs := strings.TrimSpace(observacion)

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO cut_saldos_iniciales (
			ano_eje, rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso, cuenta_siaf,
			tiene_saldo_manual, saldo_manual, observacion_manual, fecha_actualizacion_manual
		) VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(ano_eje, rubro, tipo_recurso) DO UPDATE SET
			nombre_rubro = CASE WHEN cut_saldos_iniciales.nombre_rubro = '' THEN excluded.nombre_rubro ELSE cut_saldos_iniciales.nombre_rubro END,
			nombre_tipo_recurso = CASE WHEN cut_saldos_iniciales.nombre_tipo_recurso = '' THEN excluded.nombre_tipo_recurso ELSE cut_saldos_iniciales.nombre_tipo_recurso END,
			cuenta_siaf = CASE WHEN cut_saldos_iniciales.cuenta_siaf = '' THEN excluded.cuenta_siaf ELSE cut_saldos_iniciales.cuenta_siaf END,
			tiene_saldo_manual = 1,
			saldo_manual = excluded.saldo_manual,
			observacion_manual = excluded.observacion_manual,
			fecha_actualizacion_manual = CURRENT_TIMESTAMP
	`, ano, rb, nomRB, trNorm, nomTR, cta, montoRed, obs)
	if err != nil {
		return nil, fmt.Errorf("error guardando Saldo Manual CUT (%s RB %s TR %s): %w", ano, rb, trNorm, err)
	}

	return r.ObtenerSaldoInicialCUTPorClave(ctx, ano, rb, trNorm)
}

// EliminarSaldoInicialCUT permite eliminar solo el saldo "oficial", solo el saldo "manual" o "todo" el registro.
// Si tras limpiar una de las partes ambas quedan en 0, elimina la fila completa para evitar registros huérfanos.
func (r *Repository) EliminarSaldoInicialCUT(ctx context.Context, anoEje, rubro, tr, tipo string) error {
	ano := strings.TrimSpace(anoEje)
	rb := normalizarRubroSaldoCUT(rubro)
	trNorm := normalizarTRSaldoCUT(tr)
	if ano == "" || rb == "" || trNorm == "" {
		return fmt.Errorf("parámetros incompletos para eliminar saldo inicial CUT")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	switch strings.ToLower(strings.TrimSpace(tipo)) {
	case "oficial":
		_, err = tx.ExecContext(ctx, `
			UPDATE cut_saldos_iniciales
			SET tiene_saldo_oficial = 0,
				saldo_oficial = 0.0,
				ano_proceso = '',
				mes_proceso = 0,
				entidad = '',
				fecha_generacion = '',
				hora_generacion = '',
				nombre_archivo = '',
				fecha_carga = NULL
			WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
		`, ano, rb, trNorm)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			DELETE FROM cut_saldos_iniciales
			WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
			  AND tiene_saldo_oficial = 0 AND tiene_saldo_manual = 0
		`, ano, rb, trNorm)
	case "manual":
		_, err = tx.ExecContext(ctx, `
			UPDATE cut_saldos_iniciales
			SET tiene_saldo_manual = 0,
				saldo_manual = 0.0,
				observacion_manual = '',
				fecha_actualizacion_manual = NULL
			WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
		`, ano, rb, trNorm)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			DELETE FROM cut_saldos_iniciales
			WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
			  AND tiene_saldo_oficial = 0 AND tiene_saldo_manual = 0
		`, ano, rb, trNorm)
	default:
		_, err = tx.ExecContext(ctx, `
			DELETE FROM cut_saldos_iniciales
			WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
		`, ano, rb, trNorm)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func escanearSaldoInicialCUT(scanner interface {
	Scan(dest ...interface{}) error
}) (*libroauxiliar.SaldoInicialCUT, error) {
	var s libroauxiliar.SaldoInicialCUT
	var tieneOf, tieneMan int
	var fechaCarga, fechaActMan sql.NullString
	err := scanner.Scan(
		&s.ID, &s.AnoEje, &s.Rubro, &s.NombreRubro, &s.TipoRecurso, &s.NombreTipoRecurso, &s.CuentaSIAF,
		&tieneOf, &s.SaldoOficial, &s.AnoProceso, &s.MesProceso, &s.Entidad,
		&s.FechaGeneracion, &s.HoraGeneracion, &s.NombreArchivo, &fechaCarga,
		&tieneMan, &s.SaldoManual, &s.ObservacionManual, &fechaActMan,
	)
	if err != nil {
		return nil, err
	}
	s.TieneSaldoOficial = tieneOf == 1
	s.TieneSaldoManual = tieneMan == 1
	if fechaCarga.Valid {
		s.FechaCarga = fechaCarga.String
	}
	if fechaActMan.Valid {
		s.FechaActualizacionManual = fechaActMan.String
	}
	s.SaldoOficial = math.Round(s.SaldoOficial*100) / 100
	s.SaldoManual = math.Round(s.SaldoManual*100) / 100
	return &s, nil
}

// ObtenerSaldoInicialCUTPorClave retorna el registro de saldo inicial CUT para un (anoEje, rubro, tr), o nil si no existe.
func (r *Repository) ObtenerSaldoInicialCUTPorClave(ctx context.Context, anoEje, rubro, tr string) (*libroauxiliar.SaldoInicialCUT, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT
			id, ano_eje, rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso, cuenta_siaf,
			tiene_saldo_oficial, saldo_oficial, ano_proceso, mes_proceso, entidad,
			fecha_generacion, hora_generacion, nombre_archivo, COALESCE(fecha_carga, ''),
			tiene_saldo_manual, saldo_manual, observacion_manual, COALESCE(fecha_actualizacion_manual, '')
		FROM cut_saldos_iniciales
		WHERE ano_eje = ? AND rubro = ? AND tipo_recurso = ?
	`, strings.TrimSpace(anoEje), normalizarRubroSaldoCUT(rubro), normalizarTRSaldoCUT(tr))

	s, err := escanearSaldoInicialCUT(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if s.CuentaSIAF == "" {
		s.CuentaSIAF = r.identificarCuentaSIAFParaSaldoCUT(ctx, s.AnoEje, s.Rubro, s.TipoRecurso)
	}
	return s, nil
}

// ObtenerSaldosInicialesCUTMapa retorna todos los saldos iniciales CUT (oficiales o manuales) de un año dado,
// indexados por "RB|TR" y en lista ordenada.
func (r *Repository) ObtenerSaldosInicialesCUTMapa(ctx context.Context, anoEje string) (map[string]*libroauxiliar.SaldoInicialCUT, []*libroauxiliar.SaldoInicialCUT, error) {
	mapa := make(map[string]*libroauxiliar.SaldoInicialCUT)
	if anoEje == "" || strings.EqualFold(anoEje, "todos") {
		return mapa, nil, nil
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id, ano_eje, rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso, cuenta_siaf,
			tiene_saldo_oficial, saldo_oficial, ano_proceso, mes_proceso, entidad,
			fecha_generacion, hora_generacion, nombre_archivo, COALESCE(fecha_carga, ''),
			tiene_saldo_manual, saldo_manual, observacion_manual, COALESCE(fecha_actualizacion_manual, '')
		FROM cut_saldos_iniciales
		WHERE ano_eje = ?
		  AND (tiene_saldo_oficial = 1 OR tiene_saldo_manual = 1)
		ORDER BY rubro ASC, tipo_recurso ASC
	`, strings.TrimSpace(anoEje))
	if err != nil {
		return nil, nil, fmt.Errorf("error consultando cut_saldos_iniciales: %w", err)
	}
	defer rows.Close()

	var list []*libroauxiliar.SaldoInicialCUT
	for rows.Next() {
		s, err := escanearSaldoInicialCUT(rows)
		if err != nil {
			return nil, nil, err
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	// Resolver cuenta SIAF dinámicamente después de cerrar rows (MaxOpenConns=1)
	for _, s := range list {
		if s.CuentaSIAF == "" {
			s.CuentaSIAF = r.identificarCuentaSIAFParaSaldoCUT(ctx, s.AnoEje, s.Rubro, s.TipoRecurso)
		}
		mapa[s.Rubro+"|"+s.TipoRecurso] = s
	}

	return mapa, list, nil
}

// AuditarSaldosInicialesCUT compara todos los Saldos Oficiales CUT y Saldos Manuales del ejercicio
// frente a los Saldos de Balance 1.9 importados del Formato B, aplicando la precedencia en cascada excluyente.
func (r *Repository) AuditarSaldosInicialesCUT(
	ctx context.Context,
	f libroauxiliar.FiltroAuditoriaSaldosCUT,
) (*libroauxiliar.ReporteAuditoriaSaldosCUTData, error) {
	ano := strings.TrimSpace(f.AnoEje)
	if ano == "" {
		ano = "2026"
	}
	alcance := strings.ToUpper(strings.TrimSpace(f.AlcanceSIAF))
	if alcance != "TODOS" {
		alcance = "AX"
	}
	f.AnoEje = ano
	f.AlcanceSIAF = alcance

	// 1. Cargar saldos CUT (oficiales y/o manuales) del año
	var condsCUT []string
	var argsCUT []interface{}
	if !strings.EqualFold(ano, "todos") {
		condsCUT = append(condsCUT, "ano_eje = ?")
		argsCUT = append(argsCUT, ano)
	}
	whereCUT := ""
	if len(condsCUT) > 0 {
		whereCUT = "WHERE " + strings.Join(condsCUT, " AND ")
	}

	rowsCUT, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT
			id, ano_eje, rubro, nombre_rubro, tipo_recurso, nombre_tipo_recurso, cuenta_siaf,
			tiene_saldo_oficial, saldo_oficial, ano_proceso, mes_proceso, entidad,
			fecha_generacion, hora_generacion, nombre_archivo, COALESCE(fecha_carga, ''),
			tiene_saldo_manual, saldo_manual, observacion_manual, COALESCE(fecha_actualizacion_manual, '')
		FROM cut_saldos_iniciales
		%s
		ORDER BY ano_eje DESC, rubro ASC, tipo_recurso ASC
	`, whereCUT), argsCUT...)
	if err != nil {
		return nil, fmt.Errorf("error consultando saldos iniciales CUT para auditoría: %w", err)
	}

	type claveSaldo struct {
		ano string
		rb  string
		tr  string
	}
	cutByKey := make(map[claveSaldo]*libroauxiliar.SaldoInicialCUT)
	keysSet := make(map[claveSaldo]bool)

	for rowsCUT.Next() {
		s, err := escanearSaldoInicialCUT(rowsCUT)
		if err != nil {
			rowsCUT.Close()
			return nil, err
		}
		if !s.TieneSaldoOficial && !s.TieneSaldoManual {
			continue
		}
		k := claveSaldo{ano: s.AnoEje, rb: s.Rubro, tr: s.TipoRecurso}
		cutByKey[k] = s
		keysSet[k] = true
	}
	rowsCUT.Close()

	// 2. Cargar suma de Saldos de Balance 1.9 del Formato B agrupados por (ano_eje, rubro, tipo_recurso)
	condsFB := []string{
		"fuente = 'formato_b'",
		"es_saldo_balance = 1",
	}
	var argsFB []interface{}
	if !strings.EqualFold(ano, "todos") {
		condsFB = append(condsFB, "ano_eje = ?")
		argsFB = append(argsFB, ano)
	}
	if condEst := condicionAlcanceAuditoriaSIAF(alcance); condEst != "" {
		condsFB = append(condsFB, condEst)
	}

	rowsFB, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT ano_eje, rubro, tipo_recurso, COUNT(*), COALESCE(SUM(monto), 0), MAX(cuenta_siaf)
		FROM libro_auxiliar_movimientos
		WHERE %s
		GROUP BY ano_eje, rubro, tipo_recurso
		ORDER BY ano_eje DESC, rubro ASC, tipo_recurso ASC
	`, strings.Join(condsFB, " AND ")), argsFB...)
	if err != nil {
		return nil, fmt.Errorf("error consultando saldos de balance Formato B: %w", err)
	}

	type fbAgg struct {
		monto float64
		count int
		cta   string
	}
	fbByKey := make(map[claveSaldo]fbAgg)
	for rowsFB.Next() {
		var a, rb, tr, cta string
		var cnt int
		var sum float64
		if err := rowsFB.Scan(&a, &rb, &tr, &cnt, &sum, &cta); err != nil {
			rowsFB.Close()
			return nil, err
		}
		rb = normalizarRubroSaldoCUT(rb)
		tr = normalizarTRSaldoCUT(tr)
		k := claveSaldo{ano: strings.TrimSpace(a), rb: rb, tr: tr}
		prev := fbByKey[k]
		prev.monto = math.Round((prev.monto+sum)*100) / 100
		prev.count += cnt
		if prev.cta == "" && cta != "" {
			prev.cta = cta
		}
		fbByKey[k] = prev
		keysSet[k] = true
	}
	rowsFB.Close()

	// 3. Ordenar claves
	var claves []claveSaldo
	for k := range keysSet {
		claves = append(claves, k)
	}
	sort.Slice(claves, func(i, j int) bool {
		if claves[i].ano != claves[j].ano {
			return claves[i].ano > claves[j].ano
		}
		if claves[i].rb != claves[j].rb {
			return claves[i].rb < claves[j].rb
		}
		return claves[i].tr < claves[j].tr
	})

	// 4. Construir ítems y aplicar filtros
	rbFiltro := normalizarRubroSaldoCUT(f.Rubro)
	if strings.EqualFold(f.Rubro, "todos") {
		rbFiltro = ""
	}
	trFiltro := normalizarTRSaldoCUT(f.TipoRecurso)
	if strings.EqualFold(f.TipoRecurso, "TODOS") {
		trFiltro = ""
	}
	ctaFiltro := strings.TrimSpace(f.CuentaSIAF)
	if strings.EqualFold(ctaFiltro, "todos") {
		ctaFiltro = ""
	}
	estFiltro := strings.ToUpper(strings.TrimSpace(f.EstadoAuditoria))

	rep := &libroauxiliar.ReporteAuditoriaSaldosCUTData{
		AnoEje:     ano,
		Filtro:     f,
		FiltroDesc: construirDescripcionFiltroSaldosCUT(f),
	}

	for _, k := range claves {
		sc := cutByKey[k]
		fb, tieneFB := fbByKey[k]

		cta := ""
		nomRB := ""
		nomTR := ""
		if sc != nil {
			cta = sc.CuentaSIAF
			nomRB = sc.NombreRubro
			nomTR = sc.NombreTipoRecurso
		}
		if cta == "" && fb.cta != "" {
			cta = fb.cta
		}
		if cta == "" {
			cta = r.identificarCuentaSIAFParaSaldoCUT(ctx, k.ano, k.rb, k.tr)
		}
		if nomRB == "" || nomTR == "" {
			catRB, catTR := r.buscarNombresCatalogoRubroTR(ctx, k.rb, k.tr)
			if nomRB == "" {
				nomRB = catRB
			}
			if nomTR == "" {
				nomTR = catTR
			}
		}

		// Aplicar filtros de dimensión
		if rbFiltro != "" && k.rb != rbFiltro {
			continue
		}
		if trFiltro != "" && k.tr != trFiltro {
			continue
		}
		if ctaFiltro != "" && cta != ctaFiltro {
			continue
		}

		item := &libroauxiliar.ItemAuditoriaSaldoCUT{
			AnoEje:            k.ano,
			Rubro:             k.rb,
			NombreRubro:       nomRB,
			TipoRecurso:       k.tr,
			NombreTipoRecurso: nomTR,
			RubroTR:           fmt.Sprintf("%s / %s", k.rb, k.tr),
			CuentaSIAF:        cta,
			TieneFormatoB:     tieneFB,
			SaldoFormatoB:     fb.monto,
			CountRegFormatoB:  fb.count,
		}

		if sc != nil {
			item.TieneSaldoOficial = sc.TieneSaldoOficial
			item.SaldoOficial = sc.SaldoOficial
			item.AnoProceso = sc.AnoProceso
			item.MesProceso = sc.MesProceso
			item.FechaGeneracion = sc.FechaGeneracion
			item.HoraGeneracion = sc.HoraGeneracion
			item.NombreArchivo = sc.NombreArchivo
			item.Entidad = sc.Entidad
			item.TieneSaldoManual = sc.TieneSaldoManual
			item.SaldoManual = sc.SaldoManual
			item.ObservacionManual = sc.ObservacionManual
		}

		// Regla de precedencia en cascada excluyente: OFICIAL_CUT > MANUAL > FORMATO_B
		switch {
		case item.TieneSaldoOficial:
			item.FuenteActiva = libroauxiliar.FuenteSaldoInicialOficialCUT
			item.EtiquetaFuente = libroauxiliar.EtiquetaFuenteSaldoInicial(item.FuenteActiva)
			item.SaldoAplicado = item.SaldoOficial
		case item.TieneSaldoManual:
			item.FuenteActiva = libroauxiliar.FuenteSaldoInicialManual
			item.EtiquetaFuente = libroauxiliar.EtiquetaFuenteSaldoInicial(item.FuenteActiva)
			item.SaldoAplicado = item.SaldoManual
		default:
			item.FuenteActiva = libroauxiliar.FuenteSaldoInicialFormatoB
			item.EtiquetaFuente = libroauxiliar.EtiquetaFuenteSaldoInicial(item.FuenteActiva)
			item.SaldoAplicado = item.SaldoFormatoB
		}

		item.Diferencia = math.Round((item.SaldoAplicado-item.SaldoFormatoB)*100) / 100

		// Estado de conciliación frente al Saldo de Balance 1.9 del Formato B
		switch {
		case item.TieneSaldoOficial && item.TieneFormatoB:
			if math.Abs(item.Diferencia) < 0.01 {
				item.Estado = libroauxiliar.EstadoSaldoCUTCoincidente
				item.EtiquetaEstado = "COINCIDENTE"
				item.EsCoincidente = true
				item.Observacion = fmt.Sprintf("Saldo Oficial CUT (Dic %s) coincide exactamente con Saldo de Balance 1.9 del Formato B", item.AnoProceso)
			} else {
				item.Estado = libroauxiliar.EstadoSaldoCUTDiferencia
				item.EtiquetaEstado = "DIFERENCIA VS FMT. B"
				item.EsDiscrepancia = true
				item.Observacion = fmt.Sprintf("Saldo Oficial CUT (S/. %.2f) difiere del Saldo de Balance 1.9 Formato B (S/. %.2f) en S/. %.2f — Prevalece Oficial CUT",
					item.SaldoOficial, item.SaldoFormatoB, item.Diferencia)
			}
		case item.TieneSaldoOficial && !item.TieneFormatoB:
			if math.Abs(item.SaldoOficial) < 0.01 {
				item.Estado = libroauxiliar.EstadoSaldoCUTCoincidente
				item.EtiquetaEstado = "COINCIDENTE (S/. 0.00)"
				item.EsCoincidente = true
				item.Observacion = fmt.Sprintf("Saldo Oficial CUT (Dic %s) = S/. 0.00 sin registros 1.9 en Formato B", item.AnoProceso)
			} else {
				item.Estado = libroauxiliar.EstadoSaldoCUTSoloOficial
				item.EtiquetaEstado = "SIN BALANCE 1.9 EN FMT. B"
				item.EsDiscrepancia = true
				item.Observacion = fmt.Sprintf("Saldo Oficial CUT cargado (S/. %.2f, Dic %s), pero no registra Saldo de Balance 1.9 en Formato B — Prevalece Oficial CUT",
					item.SaldoOficial, item.AnoProceso)
			}
		case item.TieneSaldoManual && item.TieneFormatoB:
			if math.Abs(item.Diferencia) < 0.01 {
				item.Estado = libroauxiliar.EstadoSaldoCUTCoincidente
				item.EtiquetaEstado = "COINCIDENTE (MANUAL)"
				item.EsCoincidente = true
				item.Observacion = "Saldo Manual coincide exactamente con Saldo de Balance 1.9 del Formato B (sin archivo oficial CUT)"
			} else {
				item.Estado = libroauxiliar.EstadoSaldoCUTDiferencia
				item.EtiquetaEstado = "DIFERENCIA (MANUAL)"
				item.EsDiscrepancia = true
				item.Observacion = fmt.Sprintf("Saldo Manual (S/. %.2f) difiere de Formato B 1.9 (S/. %.2f) en S/. %.2f — Prevalece Manual al no haber Oficial CUT",
					item.SaldoManual, item.SaldoFormatoB, item.Diferencia)
			}
		case item.TieneSaldoManual && !item.TieneFormatoB:
			item.Estado = libroauxiliar.EstadoSaldoCUTSoloManual
			item.EtiquetaEstado = "SOLO SALDO MANUAL"
			item.EsDiscrepancia = true
			item.Observacion = fmt.Sprintf("Saldo Manual definido (S/. %.2f) sin archivo oficial CUT ni Balance 1.9 en Formato B", item.SaldoManual)
		default:
			item.Estado = libroauxiliar.EstadoSaldoCUTSoloFormatoB
			item.EtiquetaEstado = "SOLO FORMATO B (1.9)"
			item.Observacion = fmt.Sprintf("Sin Saldo Oficial CUT ni Manual cargado; el Libro Auxiliar utiliza el Saldo de Balance 1.9 del Formato B (%d reg.)", item.CountRegFormatoB)
		}

		// Filtrar por estado si el usuario seleccionó alguno
		if estFiltro != "" && estFiltro != "TODOS" {
			incluir := false
			switch estFiltro {
			case "COINCIDENTE":
				incluir = item.EsCoincidente
			case "DISCREPANCIAS":
				incluir = item.EsDiscrepancia
			case "SIN_OFICIAL":
				incluir = !item.TieneSaldoOficial
			case "OFICIAL_CUT":
				incluir = item.FuenteActiva == libroauxiliar.FuenteSaldoInicialOficialCUT
			case "MANUAL":
				incluir = item.FuenteActiva == libroauxiliar.FuenteSaldoInicialManual
			case "FORMATO_B":
				incluir = item.FuenteActiva == libroauxiliar.FuenteSaldoInicialFormatoB
			default:
				incluir = strings.EqualFold(item.Estado, estFiltro)
			}
			if !incluir {
				continue
			}
		}

		rep.TotalRegistros++
		switch item.FuenteActiva {
		case libroauxiliar.FuenteSaldoInicialOficialCUT:
			rep.CountOficialCUT++
		case libroauxiliar.FuenteSaldoInicialManual:
			rep.CountManual++
		default:
			rep.CountSoloFormatoB++
		}
		if item.EsCoincidente {
			rep.CountCoincidentes++
		}
		if item.EsDiscrepancia {
			rep.CountDiscrepancias++
		}
		if item.TieneSaldoOficial {
			rep.TotalSaldoOficial = math.Round((rep.TotalSaldoOficial+item.SaldoOficial)*100) / 100
		}
		if item.TieneSaldoManual {
			rep.TotalSaldoManual = math.Round((rep.TotalSaldoManual+item.SaldoManual)*100) / 100
		}
		rep.TotalSaldoFormatoB = math.Round((rep.TotalSaldoFormatoB+item.SaldoFormatoB)*100) / 100
		rep.TotalSaldoAplicado = math.Round((rep.TotalSaldoAplicado+item.SaldoAplicado)*100) / 100

		item.NumeroOrden = rep.TotalRegistros
		rep.Items = append(rep.Items, item)
	}

	rep.DiferenciaNeta = math.Round((rep.TotalSaldoAplicado-rep.TotalSaldoFormatoB)*100) / 100
	return rep, nil
}

func construirDescripcionFiltroSaldosCUT(f libroauxiliar.FiltroAuditoriaSaldosCUT) string {
	var partes []string
	if f.Rubro != "" && !strings.EqualFold(f.Rubro, "todos") {
		partes = append(partes, "RB: "+normalizarRubroSaldoCUT(f.Rubro))
	}
	if f.TipoRecurso != "" && !strings.EqualFold(f.TipoRecurso, "todos") {
		partes = append(partes, "TR: "+normalizarTRSaldoCUT(f.TipoRecurso))
	}
	if f.CuentaSIAF != "" && !strings.EqualFold(f.CuentaSIAF, "todos") {
		partes = append(partes, "Cuenta SIAF: "+f.CuentaSIAF)
	}
	if f.EstadoAuditoria != "" && !strings.EqualFold(f.EstadoAuditoria, "todos") {
		partes = append(partes, "Estado: "+strings.ToUpper(f.EstadoAuditoria))
	}
	if strings.EqualFold(strings.TrimSpace(f.AlcanceSIAF), "TODOS") {
		partes = append(partes, "Formato B: Incluir en trámite (A, X, V, F, B)")
	} else {
		partes = append(partes, "Formato B: Solo Aprobados (A y X)")
	}
	return strings.Join(partes, " | ")
}
