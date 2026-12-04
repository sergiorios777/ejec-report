package db

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"ejec-report/internal/certificados"
	"ejec-report/internal/parser"
)

// redondear2 decimales
func redondear2(val float64) float64 {
	return math.Round(val*100) / 100
}

// GuardarCertificadosMEF limpia los registros previos del año e inserta los nuevos registros en una transacción única
func (r *Repository) GuardarCertificadosMEF(ctx context.Context, anoEje string, registros []*certificados.RegistroCertificadoMEF) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error al iniciar transacción: %w", err)
	}
	defer tx.Rollback()

	if anoEje != "" {
		if _, err := tx.ExecContext(ctx, "DELETE FROM certificados_mef WHERE ano_eje = ?", anoEje); err != nil {
			return fmt.Errorf("error al limpiar certificados previos para el año %s: %w", anoEje, err)
		}
	} else {
		if _, err := tx.ExecContext(ctx, "DELETE FROM certificados_mef"); err != nil {
			return fmt.Errorf("error al limpiar certificados previos: %w", err)
		}
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO certificados_mef (
			ano_eje, sec_ejec, certificado, secuencia, correlativo,
			rubro, nombre_rubro, cod_doc, num_doc, fecha_doc,
			proveedor, clasificador, nombre_clasificador, generica, sec_func,
			moneda, tipo_cambio, fecha_proceso, monto,
			tipo_certificado, tipo_registro, glosa
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("error al preparar inserción de certificados: %w", err)
	}
	defer stmt.Close()

	for _, reg := range registros {
		_, err := stmt.ExecContext(ctx,
			reg.AnoEje, reg.SecEjec, reg.Certificado, reg.Secuencia, reg.Correlativo,
			reg.Rubro, reg.NombreRubro, reg.CodDoc, reg.NumDoc, reg.FechaDoc,
			reg.Proveedor, reg.Clasificador, reg.NombreClasificador, reg.Generica, reg.SecFunc,
			reg.Moneda, reg.TipoCambio, reg.FechaProceso, reg.Monto,
			reg.TipoCertificado, reg.TipoRegistro, reg.Glosa,
		)
		if err != nil {
			return fmt.Errorf("error al insertar certificado %d (sec %d, corr %d): %w", reg.Certificado, reg.Secuencia, reg.Correlativo, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error al confirmar transacción de certificados: %w", err)
	}

	return nil
}

// TieneDatosCertificados indica si existen certificados registrados y devuelve el año más reciente
func (r *Repository) TieneDatosCertificados(ctx context.Context) (bool, string, error) {
	var count int
	var anoEje sql.NullString
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*), MAX(ano_eje) FROM certificados_mef").Scan(&count, &anoEje)
	if err != nil {
		return false, "", err
	}
	if count > 0 && anoEje.Valid {
		return true, anoEje.String, nil
	}
	return false, "", nil
}

// colsOperacionesDetalleCert retorna las columnas C, D, G y condición extra para operaciones_detalle según alcance ("solo_ax" vs prospectivo).
func colsOperacionesDetalleCert(alcance string) (colC, colD, colG, extraWhere string) {
	if strings.EqualFold(strings.TrimSpace(alcance), "solo_ax") {
		return "compromiso_ax", "devengado_ax", "girado_ax",
			" AND NOT (tiene_estado_vf = 1 AND ABS(compromiso_ax) < 0.0001 AND ABS(devengado_ax) < 0.0001 AND ABS(girado_ax) < 0.0001)"
	}
	return "compromiso", "devengado", "girado", ""
}

// ObtenerResumenAnualRubroGenerica calcula la matriz Rubro x Genérica con las 10 columnas de fases y saldos
func (r *Repository) ObtenerResumenAnualRubroGenerica(ctx context.Context, anoEje string, alcanceOpt ...string) ([]*certificados.FilaMatrizRubroGenerica, error) {
	alcance := ""
	if len(alcanceOpt) > 0 {
		alcance = alcanceOpt[0]
	}
	colC, colD, colG, extraWhere := colsOperacionesDetalleCert(alcance)

	query := fmt.Sprintf(`
	WITH certs AS (
		SELECT 
			ano_eje,
			rubro,
			MAX(nombre_rubro) AS nombre_rubro,
			generica,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%%%' THEN monto ELSE 0 END) AS ce,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%%%%' THEN monto ELSE 0 END) AS ca
		FROM certificados_mef
		WHERE (? = '' OR ano_eje = ?)
		GROUP BY ano_eje, rubro, generica
	),
	ops AS (
		SELECT 
			ano_eje,
			rubro,
			generica,
			SUM(%s) AS c,
			SUM(%s) AS d,
			SUM(%s) AS g
		FROM operaciones_detalle
		WHERE (? = '' OR ano_eje = ?)%s
		GROUP BY ano_eje, rubro, generica
	),
	keys AS (
		SELECT rubro, generica FROM certs
		UNION
		SELECT rubro, generica FROM ops
	)
	SELECT 
		COALESCE(certs.ano_eje, ops.ano_eje, ?) AS ano_eje,
		keys.rubro,
		COALESCE(certs.nombre_rubro, '') AS nombre_rubro,
		keys.generica,
		COALESCE(certs.ce, 0) AS ce,
		COALESCE(certs.ca, 0) AS ca,
		COALESCE(ops.c, 0) AS c,
		COALESCE(ops.d, 0) AS d,
		COALESCE(ops.g, 0) AS g
	FROM keys
	LEFT JOIN certs ON keys.rubro = certs.rubro AND keys.generica = certs.generica
	LEFT JOIN ops ON keys.rubro = ops.rubro AND keys.generica = ops.generica
	WHERE keys.rubro != '' AND keys.generica != ''
	ORDER BY keys.rubro ASC, keys.generica ASC
	`, colC, colD, colG, extraWhere)

	rows, err := r.db.QueryContext(ctx, query, anoEje, anoEje, anoEje, anoEje, anoEje)
	if err != nil {
		return nil, fmt.Errorf("error al consultar matriz anual rubro x genérica: %w", err)
	}
	defer rows.Close()

	var resultado []*certificados.FilaMatrizRubroGenerica
	for rows.Next() {
		item := &certificados.FilaMatrizRubroGenerica{}
		err := rows.Scan(
			&item.AnoEje,
			&item.Rubro,
			&item.NombreRubro,
			&item.Generica,
			&item.MontoCertificado,
			&item.CompromisoAnual,
			&item.Compromiso,
			&item.Devengado,
			&item.Girado,
		)
		if err != nil {
			return nil, fmt.Errorf("error al leer fila de matriz anual: %w", err)
		}

		item.MontoCertificado = redondear2(item.MontoCertificado)
		item.CompromisoAnual = redondear2(item.CompromisoAnual)
		item.Compromiso = redondear2(item.Compromiso)
		item.Devengado = redondear2(item.Devengado)
		item.Girado = redondear2(item.Girado)

		item.SaldoCE_CA = redondear2(item.MontoCertificado - item.CompromisoAnual)
		item.SaldoCA_C = redondear2(item.CompromisoAnual - item.Compromiso)
		item.SaldoC_D = redondear2(item.Compromiso - item.Devengado)
		item.SaldoD_G = redondear2(item.Devengado - item.Girado)
		item.TotalSaldo = redondear2(item.SaldoCE_CA + item.SaldoCA_C + item.SaldoC_D + item.SaldoD_G)

		resultado = append(resultado, item)
	}

	return resultado, nil
}

func construirCondicionSecFunc(secFunc string) (string, []interface{}) {
	sf := strings.TrimSpace(secFunc)
	if sf == "" {
		return "", nil
	}
	sfNorm := strings.TrimLeft(sf, "0")
	sfPad := ""
	if sfNorm != "" {
		if num, err := strconv.Atoi(sfNorm); err == nil {
			sfPad = fmt.Sprintf("%04d", num)
		}
	}
	return " AND (sec_func = ? OR sec_func = ? OR sec_func = ?)", []interface{}{sf, sfNorm, sfPad}
}

// construirCondicionCadenaProgramatica genera las cláusulas SQL y argumentos para filtrar
// por Programa Presupuestal, Producto/Proyecto y/o Actividad/Obra/Acción de Inversión
// cruzando vía sec_func contra presupuesto_gastos (con respaldo en operaciones_detalle.prod_pry
// cuando solo se filtra por ProdPry y no existen datos presupuestales).
func construirCondicionCadenaProgramatica(filtro certificados.FiltroCertificados) (string, []interface{}, string, []interface{}) {
	prog := strings.TrimSpace(filtro.Programa)
	prod := strings.TrimSpace(filtro.ProdPry)
	act := strings.TrimSpace(filtro.ActObra)
	if prog == "" && prod == "" && act == "" {
		return "", nil, "", nil
	}

	ano := strings.TrimSpace(filtro.AnoEje)
	var pgConds []string
	var pgArgs []interface{}
	if ano != "" {
		pgConds = append(pgConds, "ano_eje = ?")
		pgArgs = append(pgArgs, ano)
	}
	if prog != "" {
		pgConds = append(pgConds, "cod_programa = ?")
		pgArgs = append(pgArgs, prog)
	}
	if prod != "" {
		pgConds = append(pgConds, "cod_prod_proy LIKE ?")
		pgArgs = append(pgArgs, "%"+prod+"%")
	}
	if act != "" {
		pgConds = append(pgConds, "cod_act_obra = ?")
		pgArgs = append(pgArgs, act)
	}
	pgWhere := strings.Join(pgConds, " AND ")

	subqPG := fmt.Sprintf(`sec_func IN (
		SELECT DISTINCT sec_func FROM presupuesto_gastos WHERE %s
		UNION
		SELECT DISTINCT CAST(CAST(sec_func AS INTEGER) AS TEXT) FROM presupuesto_gastos WHERE %s AND CAST(sec_func AS INTEGER) > 0
	)`, pgWhere, pgWhere)

	var argsPGDoble []interface{}
	argsPGDoble = append(argsPGDoble, pgArgs...)
	argsPGDoble = append(argsPGDoble, pgArgs...)

	// Si incluye Programa o Actividad/Obra, el cruce obligatorio es contra presupuesto_gastos
	if prog != "" || act != "" {
		clause := " AND (" + subqPG + ")"
		argsCerts := append([]interface{}{}, argsPGDoble...)
		argsOps := append([]interface{}{}, argsPGDoble...)
		return clause, argsCerts, clause, argsOps
	}

	// Solo ProdPry: cruzar vía presupuesto_gastos con respaldo en operaciones_detalle.prod_pry
	prodLike := "%" + prod + "%"
	sqlCerts := " AND (" + subqPG + " OR sec_func IN (SELECT DISTINCT sec_func FROM operaciones_detalle WHERE (? = '' OR ano_eje = ?) AND prod_pry LIKE ?))"
	argsCerts := append([]interface{}{}, argsPGDoble...)
	argsCerts = append(argsCerts, ano, ano, prodLike)

	sqlOps := " AND (" + subqPG + " OR prod_pry LIKE ?)"
	argsOps := append([]interface{}{}, argsPGDoble...)
	argsOps = append(argsOps, prodLike)

	return sqlCerts, argsCerts, sqlOps, argsOps
}

func construirCertsQueryBase(filtro certificados.FiltroCertificados) (string, []interface{}) {
	secFuncNorm := strings.TrimLeft(strings.TrimSpace(filtro.SecFunc), "0")
	secFuncPad := ""
	if secFuncNorm != "" {
		if num, err := strconv.Atoi(secFuncNorm); err == nil {
			secFuncPad = fmt.Sprintf("%04d", num)
		}
	}

	busquedaLike := ""
	if strings.TrimSpace(filtro.Busqueda) != "" {
		busquedaLike = "%" + strings.TrimSpace(filtro.Busqueda) + "%"
	}

	clasifLike := ""
	if strings.TrimSpace(filtro.Clasificador) != "" {
		clasifLike = "%" + strings.TrimSpace(filtro.Clasificador) + "%"
	}

	provLike := ""
	if strings.TrimSpace(filtro.Proveedor) != "" {
		provLike = "%" + strings.TrimSpace(filtro.Proveedor) + "%"
	}

	topExact := strings.TrimSpace(filtro.TipoOperacion)
	if topExact == "todos" {
		topExact = ""
	}

	fDesde := strings.TrimSpace(filtro.FechaDesde)
	fHasta := strings.TrimSpace(filtro.FechaHasta)

	glosaLike := ""
	if strings.TrimSpace(filtro.Glosa) != "" {
		glosaLike = "%" + strings.TrimSpace(filtro.Glosa) + "%"
	}

	sqlCadenaCerts, argsCadenaCerts, sqlCadenaOps, argsCadenaOps := construirCondicionCadenaProgramatica(filtro)

	// Parsing de lista de expedientes (hasta 10)
	var expSQLCerts string
	var expSQLOps string
	var expArgs []interface{}
	if rawExp := strings.TrimSpace(filtro.Expedientes); rawExp != "" {
		exps := parser.ParsearListaExpedientes(rawExp)
		if len(exps) > 0 {
			var conds []string
			for _, e := range exps {
				clean := strings.TrimLeft(e, "0")
				if num, err := strconv.Atoi(clean); err == nil && num >= 0 {
					conds = append(conds, "(expediente = ? OR CAST(expediente AS INTEGER) = ?)")
					expArgs = append(expArgs, e, num)
				} else {
					conds = append(conds, "expediente = ?")
					expArgs = append(expArgs, e)
				}
			}
			expSQLOps = " AND (" + strings.Join(conds, " OR ") + ")"
			expSQLCerts = " AND certificado IN (SELECT DISTINCT certificado FROM operaciones_detalle WHERE " + strings.Join(conds, " OR ") + ")"
		}
	}

	colC, colD, colG, extraWhere := colsOperacionesDetalleCert(filtro.AlcanceEstado)

	queryBase := fmt.Sprintf(`
	WITH certs AS (
		SELECT 
			ano_eje,
			certificado,
			rubro,
			MAX(nombre_rubro) AS nombre_rubro,
			COALESCE(MAX(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%%%' AND TRIM(COALESCE(glosa, '')) <> '' THEN glosa END), '') AS glosa_cert,
			COALESCE(MAX(glosa), '') AS glosa_any,
			generica,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%%%' THEN monto ELSE 0 END) AS ce,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%%%%' THEN monto ELSE 0 END) AS ca
		FROM certificados_mef
		WHERE (? = '' OR ano_eje = ?)
		  AND (? = '' OR rubro = ?)
		  AND (? = '' OR sec_func = ? OR sec_func = ? OR sec_func = ?)
		  AND (? = '' OR generica = ?)
		  AND (? = '' OR CAST(certificado AS TEXT) LIKE ?)
		  AND (? = '' OR clasificador LIKE ?)
		  AND (? = '' OR proveedor LIKE ? OR certificado IN (SELECT DISTINCT certificado FROM operaciones_detalle WHERE ruc_proveedor LIKE ? OR nombre_proveedor LIKE ?))
		  AND (? = '' OR certificado IN (SELECT DISTINCT certificado FROM operaciones_detalle WHERE tipo_operacion = ?))
		  AND (? = '' OR fecha_proceso >= ?)
		  AND (? = '' OR fecha_proceso <= ?)
		  AND (? = '' OR LOWER(glosa) LIKE LOWER(?))
		  %s
		  %s
		GROUP BY ano_eje, certificado, rubro, generica
	),
	ops AS (
		SELECT 
			ano_eje,
			certificado,
			rubro,
			generica,
			SUM(%s) AS c,
			SUM(%s) AS d,
			SUM(%s) AS g
		FROM operaciones_detalle
		WHERE (? = '' OR ano_eje = ?)
		  AND (? = '' OR rubro = ?)
		  AND (? = '' OR sec_func = ? OR sec_func = ? OR sec_func = ?)
		  AND (? = '' OR generica = ?)
		  AND (? = '' OR CAST(certificado AS TEXT) LIKE ?)
		  AND (? = '' OR clasificador LIKE ?)
		  AND (? = '' OR ruc_proveedor LIKE ? OR nombre_proveedor LIKE ?)
		  AND (? = '' OR tipo_operacion = ?)
		  AND (? = '' OR fecha_aprobacion >= ?)
		  AND (? = '' OR fecha_aprobacion <= ?)
		  AND (? = '' OR certificado IN (SELECT DISTINCT certificado FROM certificados_mef WHERE LOWER(glosa) LIKE LOWER(?)))
		  AND certificado > 0
		  %s
		  %s
		  %s
		GROUP BY ano_eje, certificado, rubro, generica
	),
	keys AS (
		SELECT certificado, rubro, generica FROM certs
		UNION
		SELECT certificado, rubro, generica FROM ops
	),
	consolidado AS (
		SELECT 
			COALESCE(certs.ano_eje, ops.ano_eje, ?) AS ano_eje,
			keys.certificado,
			keys.rubro,
			COALESCE(certs.nombre_rubro, '') AS nombre_rubro,
			COALESCE(
				NULLIF(certs.glosa_cert, ''),
				(
					SELECT MAX(cm.glosa)
					FROM certificados_mef cm
					WHERE (COALESCE(certs.ano_eje, ops.ano_eje, ?) = '' OR cm.ano_eje = COALESCE(certs.ano_eje, ops.ano_eje, ?))
					  AND cm.certificado = keys.certificado
					  AND LOWER(cm.tipo_certificado) LIKE 'certifica%%%%'
					  AND TRIM(COALESCE(cm.glosa, '')) <> ''
				),
				NULLIF(certs.glosa_any, ''),
				''
			) AS glosa,
			keys.generica,
			COALESCE(certs.ce, 0) AS ce,
			COALESCE(certs.ca, 0) AS ca,
			COALESCE(ops.c, 0) AS c,
			COALESCE(ops.d, 0) AS d,
			COALESCE(ops.g, 0) AS g
		FROM keys
		LEFT JOIN certs ON keys.certificado = certs.certificado AND keys.rubro = certs.rubro AND keys.generica = certs.generica
		LEFT JOIN ops ON keys.certificado = ops.certificado AND keys.rubro = ops.rubro AND keys.generica = ops.generica
	)
	`, expSQLCerts, sqlCadenaCerts, colC, colD, colG, extraWhere, expSQLOps, sqlCadenaOps)

	var argsFiltros []interface{}
	// certs args:
	argsFiltros = append(argsFiltros,
		filtro.AnoEje, filtro.AnoEje,
		filtro.Rubro, filtro.Rubro,
		filtro.SecFunc, filtro.SecFunc, secFuncNorm, secFuncPad,
		filtro.Generica, filtro.Generica,
		busquedaLike, busquedaLike,
		clasifLike, clasifLike,
		provLike, provLike, provLike, provLike,
		topExact, topExact,
		fDesde, fDesde,
		fHasta, fHasta,
		glosaLike, glosaLike,
	)
	argsFiltros = append(argsFiltros, expArgs...)
	argsFiltros = append(argsFiltros, argsCadenaCerts...)

	// ops args:
	argsFiltros = append(argsFiltros,
		filtro.AnoEje, filtro.AnoEje,
		filtro.Rubro, filtro.Rubro,
		filtro.SecFunc, filtro.SecFunc, secFuncNorm, secFuncPad,
		filtro.Generica, filtro.Generica,
		busquedaLike, busquedaLike,
		clasifLike, clasifLike,
		provLike, provLike, provLike,
		topExact, topExact,
		fDesde, fDesde,
		fHasta, fHasta,
		glosaLike, glosaLike,
	)
	argsFiltros = append(argsFiltros, expArgs...)
	argsFiltros = append(argsFiltros, argsCadenaOps...)

	// consolidado COALESCE ano_eje args (ano_eje + fallback de glosa de certificación):
	argsFiltros = append(argsFiltros, filtro.AnoEje, filtro.AnoEje, filtro.AnoEje)

	return queryBase, argsFiltros
}

// ObtenerCertificadosPaginados consulta y pagina los certificados por combinación Certificado - Rubro - Genérica
func (r *Repository) ObtenerCertificadosPaginados(ctx context.Context, filtro certificados.FiltroCertificados) (*certificados.ResultadoConsultaCertificados, error) {
	if filtro.PorPagina <= 0 {
		filtro.PorPagina = 100
	}
	if filtro.Pagina <= 0 {
		filtro.Pagina = 1
	}

	queryBase, argsFiltros := construirCertsQueryBase(filtro)

	var whereSaldo string
	switch strings.ToLower(strings.TrimSpace(filtro.Saldo)) {
	case "ce_ca":
		whereSaldo = " AND ROUND(ABS(ce - ca), 2) > 0"
	case "ca_c":
		whereSaldo = " AND ROUND(ABS(ca - c), 2) > 0"
	case "c_d":
		whereSaldo = " AND ROUND(ABS(c - d), 2) > 0"
	case "d_g":
		whereSaldo = " AND ROUND(ABS(d - g), 2) > 0"
	case "con_saldo":
		whereSaldo = " AND (ROUND(ABS(ce - ca), 2) > 0 OR ROUND(ABS(ca - c), 2) > 0 OR ROUND(ABS(c - d), 2) > 0 OR ROUND(ABS(d - g), 2) > 0)"
	}

	// 1. Contar y sumar totales generales
	queryTotales := queryBase + `
	SELECT 
		COUNT(*),
		COALESCE(SUM(ce), 0),
		COALESCE(SUM(ca), 0),
		COALESCE(SUM(c), 0),
		COALESCE(SUM(d), 0),
		COALESCE(SUM(g), 0)
	FROM consolidado
	WHERE 1=1
	` + whereSaldo

	var totalRegistros int
	var totCE, totCA, totC, totD, totG float64
	err := r.db.QueryRowContext(ctx, queryTotales, argsFiltros...).Scan(
		&totalRegistros, &totCE, &totCA, &totC, &totD, &totG,
	)
	if err != nil {
		return nil, fmt.Errorf("error al calcular totales de certificados: %w", err)
	}

	totalPaginas := 0
	if totalRegistros > 0 {
		totalPaginas = int(math.Ceil(float64(totalRegistros) / float64(filtro.PorPagina)))
	}
	if filtro.Pagina > totalPaginas && totalPaginas > 0 {
		filtro.Pagina = totalPaginas
	}
	offset := (filtro.Pagina - 1) * filtro.PorPagina
	if offset < 0 {
		offset = 0
	}

	// 2. Consulta paginada
	queryItems := queryBase + `
	SELECT 
		ano_eje,
		certificado,
		rubro,
		nombre_rubro,
		glosa,
		generica,
		ce,
		ca,
		c,
		d,
		g
	FROM consolidado
	WHERE 1=1
	` + whereSaldo + `
	ORDER BY certificado ASC, rubro ASC, generica ASC
	LIMIT ? OFFSET ?
	`
	argsItems := append(argsFiltros, filtro.PorPagina, offset)

	rows, err := r.db.QueryContext(ctx, queryItems, argsItems...)
	if err != nil {
		return nil, fmt.Errorf("error al consultar página de certificados: %w", err)
	}
	defer rows.Close()

	var items []*certificados.CertificadoResumen
	for rows.Next() {
		item := &certificados.CertificadoResumen{}
		err := rows.Scan(
			&item.AnoEje,
			&item.Certificado,
			&item.Rubro,
			&item.NombreRubro,
			&item.Glosa,
			&item.Generica,
			&item.MontoCertificado,
			&item.CompromisoAnual,
			&item.Compromiso,
			&item.Devengado,
			&item.Girado,
		)
		if err != nil {
			return nil, fmt.Errorf("error al leer certificado paginado: %w", err)
		}

		item.MontoCertificado = redondear2(item.MontoCertificado)
		item.CompromisoAnual = redondear2(item.CompromisoAnual)
		item.Compromiso = redondear2(item.Compromiso)
		item.Devengado = redondear2(item.Devengado)
		item.Girado = redondear2(item.Girado)

		item.SaldoCE_CA = redondear2(item.MontoCertificado - item.CompromisoAnual)
		item.SaldoCA_C = redondear2(item.CompromisoAnual - item.Compromiso)
		item.SaldoC_D = redondear2(item.Compromiso - item.Devengado)
		item.SaldoD_G = redondear2(item.Devengado - item.Girado)
		item.TotalSaldo = redondear2(item.SaldoCE_CA + item.SaldoCA_C + item.SaldoC_D + item.SaldoD_G)

		items = append(items, item)
	}

	desde := 0
	hasta := 0
	if totalRegistros > 0 {
		desde = offset + 1
		hasta = offset + len(items)
	}

	totales := certificados.TotalesCertificados{
		MontoCertificado: redondear2(totCE),
		CompromisoAnual:  redondear2(totCA),
		Compromiso:       redondear2(totC),
		Devengado:        redondear2(totD),
		Girado:           redondear2(totG),
		SaldoCE_CA:       redondear2(totCE - totCA),
		SaldoCA_C:        redondear2(totCA - totC),
		SaldoC_D:         redondear2(totC - totD),
		SaldoD_G:         redondear2(totD - totG),
		TotalSaldo:       redondear2((totCE - totCA) + (totCA - totC) + (totC - totD) + (totD - totG)),
	}

	resultado := &certificados.ResultadoConsultaCertificados{
		Items:   items,
		Totales: totales,
		Paginacion: parser.Paginacion{
			PaginaActual:   filtro.Pagina,
			PorPagina:      filtro.PorPagina,
			TotalRegistros: totalRegistros,
			TotalPaginas:   totalPaginas,
			Desde:          desde,
			Hasta:          hasta,
			TienePrev:      filtro.Pagina > 1,
			TieneNext:      filtro.Pagina < totalPaginas,
			PrevPagina:     filtro.Pagina - 1,
			NextPagina:     filtro.Pagina + 1,
		},
	}

	return resultado, nil
}

// ObtenerTodosCertificados consulta la lista completa de certificados que cumplen los filtros (sin paginar) para exportación
func (r *Repository) ObtenerTodosCertificados(ctx context.Context, filtro certificados.FiltroCertificados) ([]*certificados.CertificadoResumen, certificados.TotalesCertificados, error) {
	queryBase, argsFiltros := construirCertsQueryBase(filtro)

	var whereSaldo string
	switch strings.ToLower(strings.TrimSpace(filtro.Saldo)) {
	case "ce_ca":
		whereSaldo = " AND ROUND(ABS(ce - ca), 2) > 0"
	case "ca_c":
		whereSaldo = " AND ROUND(ABS(ca - c), 2) > 0"
	case "c_d":
		whereSaldo = " AND ROUND(ABS(c - d), 2) > 0"
	case "d_g":
		whereSaldo = " AND ROUND(ABS(d - g), 2) > 0"
	case "con_saldo":
		whereSaldo = " AND (ROUND(ABS(ce - ca), 2) > 0 OR ROUND(ABS(ca - c), 2) > 0 OR ROUND(ABS(c - d), 2) > 0 OR ROUND(ABS(d - g), 2) > 0)"
	}

	queryItems := queryBase + `
	SELECT 
		ano_eje,
		certificado,
		rubro,
		nombre_rubro,
		glosa,
		generica,
		ce,
		ca,
		c,
		d,
		g
	FROM consolidado
	WHERE 1=1
	` + whereSaldo + `
	ORDER BY certificado ASC, rubro ASC, generica ASC
	`

	rows, err := r.db.QueryContext(ctx, queryItems, argsFiltros...)
	if err != nil {
		return nil, certificados.TotalesCertificados{}, fmt.Errorf("error al consultar todos los certificados: %w", err)
	}
	defer rows.Close()

	var items []*certificados.CertificadoResumen
	var totCE, totCA, totC, totD, totG float64

	for rows.Next() {
		item := &certificados.CertificadoResumen{}
		err := rows.Scan(
			&item.AnoEje,
			&item.Certificado,
			&item.Rubro,
			&item.NombreRubro,
			&item.Glosa,
			&item.Generica,
			&item.MontoCertificado,
			&item.CompromisoAnual,
			&item.Compromiso,
			&item.Devengado,
			&item.Girado,
		)
		if err != nil {
			return nil, certificados.TotalesCertificados{}, fmt.Errorf("error al leer certificado para reporte: %w", err)
		}

		item.MontoCertificado = redondear2(item.MontoCertificado)
		item.CompromisoAnual = redondear2(item.CompromisoAnual)
		item.Compromiso = redondear2(item.Compromiso)
		item.Devengado = redondear2(item.Devengado)
		item.Girado = redondear2(item.Girado)

		item.SaldoCE_CA = redondear2(item.MontoCertificado - item.CompromisoAnual)
		item.SaldoCA_C = redondear2(item.CompromisoAnual - item.Compromiso)
		item.SaldoC_D = redondear2(item.Compromiso - item.Devengado)
		item.SaldoD_G = redondear2(item.Devengado - item.Girado)
		item.TotalSaldo = redondear2(item.SaldoCE_CA + item.SaldoCA_C + item.SaldoC_D + item.SaldoD_G)

		totCE += item.MontoCertificado
		totCA += item.CompromisoAnual
		totC += item.Compromiso
		totD += item.Devengado
		totG += item.Girado

		items = append(items, item)
	}

	totales := certificados.TotalesCertificados{
		MontoCertificado: redondear2(totCE),
		CompromisoAnual:  redondear2(totCA),
		Compromiso:       redondear2(totC),
		Devengado:        redondear2(totD),
		Girado:           redondear2(totG),
		SaldoCE_CA:       redondear2(totCE - totCA),
		SaldoCA_C:        redondear2(totCA - totC),
		SaldoC_D:         redondear2(totC - totD),
		SaldoD_G:         redondear2(totD - totG),
		TotalSaldo:       redondear2((totCE - totCA) + (totCA - totC) + (totC - totD) + (totD - totG)),
	}

	return items, totales, nil
}

// ObtenerDetalleCertificado retorna el desglose por Rubro, SecFunc y Clasificador para el modal
func (r *Repository) ObtenerDetalleCertificado(ctx context.Context, anoEje string, certificado int, alcanceOpt ...string) (*certificados.CertificadoDetalleModalResponse, error) {
	alcance := ""
	if len(alcanceOpt) > 0 {
		alcance = alcanceOpt[0]
	}
	colC, colD, colG, extraWhere := colsOperacionesDetalleCert(alcance)

	// Consultar cabecera del certificado (Documento, Glosa, Rubro) desde certificados_mef
	var docCert, glosaCert, anoEjeCert, rubroCert, nombreRubroCert string
	_ = r.db.QueryRowContext(ctx, `
		SELECT 
			COALESCE(MAX(ano_eje), ''),
			COALESCE(MAX(rubro), ''),
			COALESCE(MAX(nombre_rubro), ''),
			COALESCE(MAX(cod_doc || ' ' || num_doc), ''),
			COALESCE(MAX(glosa), '')
		FROM certificados_mef
		WHERE certificado = ?
		  AND (? = '' OR ano_eje = ?)
	`, certificado, anoEje, anoEje).Scan(&anoEjeCert, &rubroCert, &nombreRubroCert, &docCert, &glosaCert)

	query := fmt.Sprintf(`
	WITH certs AS (
		SELECT 
			ano_eje,
			rubro,
			MAX(nombre_rubro) AS nombre_rubro,
			generica,
			PRINTF('%%04d', CAST(sec_func AS INTEGER)) AS sec_func,
			clasificador,
			MAX(nombre_clasificador) AS nombre_clasificador,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%%%' THEN monto ELSE 0 END) AS ce,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%%%%' THEN monto ELSE 0 END) AS ca
		FROM certificados_mef
		WHERE certificado = ?
		  AND (? = '' OR ano_eje = ?)
		GROUP BY ano_eje, rubro, PRINTF('%%04d', CAST(sec_func AS INTEGER)), clasificador
	),
	ops AS (
		SELECT 
			ano_eje,
			rubro,
			generica,
			PRINTF('%%04d', CAST(sec_func AS INTEGER)) AS sec_func,
			clasificador,
			SUM(%s) AS c,
			SUM(%s) AS d,
			SUM(%s) AS g
		FROM operaciones_detalle
		WHERE certificado = ?
		  AND (? = '' OR ano_eje = ?)%s
		GROUP BY ano_eje, rubro, PRINTF('%%04d', CAST(sec_func AS INTEGER)), clasificador
	),
	keys AS (
		SELECT rubro, sec_func, clasificador FROM certs
		UNION
		SELECT rubro, sec_func, clasificador FROM ops
	)
	SELECT 
		keys.rubro,
		keys.sec_func,
		keys.clasificador,
		COALESCE(certs.nombre_clasificador, '') AS nombre_clasificador,
		COALESCE(certs.ce, 0) AS ce,
		COALESCE(certs.ca, 0) AS ca,
		COALESCE(ops.c, 0) AS c,
		COALESCE(ops.d, 0) AS d,
		COALESCE(ops.g, 0) AS g
	FROM keys
	LEFT JOIN certs ON keys.rubro = certs.rubro AND keys.sec_func = certs.sec_func AND keys.clasificador = certs.clasificador
	LEFT JOIN ops ON keys.rubro = ops.rubro AND keys.sec_func = ops.sec_func AND keys.clasificador = ops.clasificador
	ORDER BY keys.rubro ASC, keys.sec_func ASC, keys.clasificador ASC
	`, colC, colD, colG, extraWhere)

	rows, err := r.db.QueryContext(ctx, query, certificado, anoEje, anoEje, certificado, anoEje, anoEje)
	if err != nil {
		return nil, fmt.Errorf("error al consultar detalle de certificado %d: %w", certificado, err)
	}
	defer rows.Close()

	var items []*certificados.CertificadoDetalleItem
	totales := &certificados.CertificadoDetalleItem{}
	rubroPrincipal := ""

	for rows.Next() {
		item := &certificados.CertificadoDetalleItem{}
		err := rows.Scan(
			&item.Rubro,
			&item.SecFunc,
			&item.Clasificador,
			&item.NombreClasificador,
			&item.MontoCertificado,
			&item.CompromisoAnual,
			&item.Compromiso,
			&item.Devengado,
			&item.Girado,
		)
		if err != nil {
			return nil, fmt.Errorf("error al leer detalle de certificado: %w", err)
		}

		if rubroPrincipal == "" && item.Rubro != "" {
			rubroPrincipal = item.Rubro
		}

		item.MontoCertificado = redondear2(item.MontoCertificado)
		item.CompromisoAnual = redondear2(item.CompromisoAnual)
		item.Compromiso = redondear2(item.Compromiso)
		item.Devengado = redondear2(item.Devengado)
		item.Girado = redondear2(item.Girado)

		item.SaldoCE_CA = redondear2(item.MontoCertificado - item.CompromisoAnual)
		item.SaldoCA_C = redondear2(item.CompromisoAnual - item.Compromiso)
		item.SaldoC_D = redondear2(item.Compromiso - item.Devengado)
		item.SaldoD_G = redondear2(item.Devengado - item.Girado)
		item.TotalSaldo = redondear2(item.SaldoCE_CA + item.SaldoCA_C + item.SaldoC_D + item.SaldoD_G)

		totales.MontoCertificado += item.MontoCertificado
		totales.CompromisoAnual += item.CompromisoAnual
		totales.Compromiso += item.Compromiso
		totales.Devengado += item.Devengado
		totales.Girado += item.Girado

		items = append(items, item)
	}

	totales.MontoCertificado = redondear2(totales.MontoCertificado)
	totales.CompromisoAnual = redondear2(totales.CompromisoAnual)
	totales.Compromiso = redondear2(totales.Compromiso)
	totales.Devengado = redondear2(totales.Devengado)
	totales.Girado = redondear2(totales.Girado)
	totales.SaldoCE_CA = redondear2(totales.MontoCertificado - totales.CompromisoAnual)
	totales.SaldoCA_C = redondear2(totales.CompromisoAnual - totales.Compromiso)
	totales.SaldoC_D = redondear2(totales.Compromiso - totales.Devengado)
	totales.SaldoD_G = redondear2(totales.Devengado - totales.Girado)
	totales.TotalSaldo = redondear2(totales.SaldoCE_CA + totales.SaldoCA_C + totales.SaldoC_D + totales.SaldoD_G)

	if rubroPrincipal == "" {
		rubroPrincipal = rubroCert
	}
	if anoEje == "" {
		anoEje = anoEjeCert
	}

	return &certificados.CertificadoDetalleModalResponse{
		Certificado: certificado,
		AnoEje:      anoEje,
		Rubro:       rubroPrincipal,
		NombreRubro: nombreRubroCert,
		Documento:   docCert,
		Glosa:       glosaCert,
		Items:       items,
		Totales:     *totales,
	}, nil
}

// ObtenerCompromisosAnualesPorCertificado consulta los Compromisos Anuales (CA) y sus acumulados para la Pestaña 2
func (r *Repository) ObtenerCompromisosAnualesPorCertificado(ctx context.Context, anoEje string, certificado int, alcanceOpt ...string) (*certificados.CompromisosAnualesResponse, error) {
	alcance := ""
	if len(alcanceOpt) > 0 {
		alcance = alcanceOpt[0]
	}
	colC, colD, colG, extraWhere := colsOperacionesDetalleCert(alcance)

	// 1. Obtener metadatos y sumatorias globales del certificado
	queryCab := fmt.Sprintf(`
	WITH cert_sum AS (
		SELECT 
			MAX(ano_eje) AS ano_eje,
			MAX(rubro) AS rubro,
			MAX(nombre_rubro) AS nombre_rubro,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%%%' THEN monto ELSE 0 END) AS ce,
			SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%%%%' THEN monto ELSE 0 END) AS ca,
			MAX(glosa) AS glosa,
			MAX(cod_doc || ' ' || num_doc) AS documento
		FROM certificados_mef
		WHERE certificado = ? AND (? = '' OR ano_eje = ?)
	),
	ops_sum AS (
		SELECT 
			SUM(%s) AS c,
			SUM(%s) AS d,
			SUM(%s) AS g
		FROM operaciones_detalle
		WHERE certificado = ? AND (? = '' OR ano_eje = ?)%s
	)
	SELECT 
		COALESCE(c.ano_eje, ?),
		COALESCE(c.rubro, ''),
		COALESCE(c.nombre_rubro, ''),
		COALESCE(c.ce, 0),
		COALESCE(c.ca, 0),
		COALESCE(o.c, 0),
		COALESCE(o.d, 0),
		COALESCE(o.g, 0),
		COALESCE(c.glosa, ''),
		COALESCE(c.documento, '')
	FROM cert_sum c
	LEFT JOIN ops_sum o ON 1=1
	`, colC, colD, colG, extraWhere)

	res := &certificados.CompromisosAnualesResponse{
		Certificado: certificado,
		AnoEje:      anoEje,
		Items:       make([]*certificados.CompromisoAnualItem, 0),
	}

	err := r.db.QueryRowContext(ctx, queryCab, certificado, anoEje, anoEje, certificado, anoEje, anoEje, anoEje).Scan(
		&res.AnoEje,
		&res.Rubro,
		&res.NombreRubro,
		&res.MontoCertificado,
		&res.CompromisoAnual,
		&res.Compromiso,
		&res.Devengado,
		&res.Girado,
		&res.Glosa,
		&res.Documento,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("error al obtener cabecera de CAs para certificado %d: %w", certificado, err)
	}

	res.MontoCertificado = redondear2(res.MontoCertificado)
	res.CompromisoAnual = redondear2(res.CompromisoAnual)
	res.Compromiso = redondear2(res.Compromiso)
	res.Devengado = redondear2(res.Devengado)
	res.Girado = redondear2(res.Girado)

	res.SaldoCE_CA = redondear2(res.MontoCertificado - res.CompromisoAnual)
	res.SaldoCA_C = redondear2(res.CompromisoAnual - res.Compromiso)
	res.SaldoC_D = redondear2(res.Compromiso - res.Devengado)
	res.SaldoD_G = redondear2(res.Devengado - res.Girado)
	res.TotalSaldo = redondear2(res.SaldoCE_CA + res.SaldoCA_C + res.SaldoC_D + res.SaldoD_G)

	// 2. Consulta de lista de CAs agrupados por secuencia
	queryCAs := fmt.Sprintf(`
	WITH ca_mef AS (
		SELECT 
			secuencia,
			MAX(rubro) AS rubro,
			MAX(nombre_rubro) AS nombre_rubro,
			MAX(cod_doc || ' ' || num_doc) AS documento,
			MAX(fecha_doc) AS fecha_doc,
			MAX(proveedor) AS proveedor_mef,
			MAX(glosa) AS glosa,
			SUM(monto) AS monto_ca
		FROM certificados_mef
		WHERE certificado = ?
		  AND (? = '' OR ano_eje = ?)
		  AND LOWER(tipo_certificado) LIKE 'compromiso anual%%%%'
		GROUP BY secuencia
	),
	ca_ops AS (
		SELECT 
			secuencia_cert AS secuencia,
			MAX(rubro) AS rubro,
			MAX(tipo_operacion) AS tipo_operacion,
			MAX(ruc_proveedor) AS ruc_proveedor,
			MAX(nombre_proveedor) AS nombre_proveedor,
			SUM(%s) AS c,
			SUM(%s) AS d,
			SUM(%s) AS g,
			COUNT(DISTINCT expediente) AS total_expedientes
		FROM operaciones_detalle
		WHERE certificado = ?
		  AND (? = '' OR ano_eje = ?)
		  AND secuencia_cert > 0%s
		GROUP BY secuencia_cert
	),
	ca_keys AS (
		SELECT secuencia FROM ca_mef
		UNION
		SELECT secuencia FROM ca_ops
	)
	SELECT 
		k.secuencia,
		COALESCE(m.rubro, o.rubro, '') AS rubro,
		COALESCE(m.nombre_rubro, '') AS nombre_rubro,
		COALESCE(o.tipo_operacion, '') AS tipo_operacion,
		COALESCE(o.ruc_proveedor, m.proveedor_mef, '') AS ruc_proveedor,
		COALESCE(o.nombre_proveedor, '') AS nombre_proveedor,
		COALESCE(m.documento, '') AS documento,
		COALESCE(m.fecha_doc, '') AS fecha_doc,
		COALESCE(m.glosa, '') AS glosa,
		COALESCE(m.monto_ca, 0) AS monto_ca,
		COALESCE(o.c, 0) AS c,
		COALESCE(o.d, 0) AS d,
		COALESCE(o.g, 0) AS g,
		COALESCE(o.total_expedientes, 0) AS total_expedientes
	FROM ca_keys k
	LEFT JOIN ca_mef m ON k.secuencia = m.secuencia
	LEFT JOIN ca_ops o ON k.secuencia = o.secuencia
	ORDER BY k.secuencia ASC
	`, colC, colD, colG, extraWhere)

	rows, err := r.db.QueryContext(ctx, queryCAs, certificado, anoEje, anoEje, certificado, anoEje, anoEje)
	if err != nil {
		return nil, fmt.Errorf("error al consultar compromisos anuales del certificado %d: %w", certificado, err)
	}
	defer rows.Close()

	var totCA, totC, totD, totG, totSaldoCAC, totSaldoCD, totSaldoDG, totGeneral float64
	for rows.Next() {
		item := &certificados.CompromisoAnualItem{
			Certificado: certificado,
		}
		err := rows.Scan(
			&item.Secuencia,
			&item.Rubro,
			&item.NombreRubro,
			&item.TipoOperacion,
			&item.RUCProveedor,
			&item.NombreProveedor,
			&item.Documento,
			&item.FechaDoc,
			&item.Glosa,
			&item.MontoCA,
			&item.Compromiso,
			&item.Devengado,
			&item.Girado,
			&item.TotalExpedientes,
		)
		if err != nil {
			return nil, fmt.Errorf("error al leer compromiso anual: %w", err)
		}

		item.CANum = fmt.Sprintf("%d-%03d", certificado, item.Secuencia)
		item.MontoCA = redondear2(item.MontoCA)
		item.Compromiso = redondear2(item.Compromiso)
		item.Devengado = redondear2(item.Devengado)
		item.Girado = redondear2(item.Girado)

		item.SaldoCA_C = redondear2(item.MontoCA - item.Compromiso)
		item.SaldoC_D = redondear2(item.Compromiso - item.Devengado)
		item.SaldoD_G = redondear2(item.Devengado - item.Girado)
		item.TotalSaldo = redondear2(item.SaldoCA_C + item.SaldoC_D + item.SaldoD_G)

		totCA += item.MontoCA
		totC += item.Compromiso
		totD += item.Devengado
		totG += item.Girado
		totSaldoCAC += item.SaldoCA_C
		totSaldoCD += item.SaldoC_D
		totSaldoDG += item.SaldoD_G
		totGeneral += item.TotalSaldo

		res.Items = append(res.Items, item)
	}

	res.Totales = certificados.CompromisoAnualTotales{
		MontoCA:    redondear2(totCA),
		Compromiso: redondear2(totC),
		Devengado:  redondear2(totD),
		Girado:     redondear2(totG),
		SaldoCA_C:  redondear2(totSaldoCAC),
		SaldoC_D:   redondear2(totSaldoCD),
		SaldoD_G:   redondear2(totSaldoDG),
		TotalSaldo: redondear2(totGeneral),
	}
	res.TotalCAs = len(res.Items)

	return res, nil
}

// ObtenerExpedientesPorCertificado consulta la información del certificado y sus expedientes SIAF vinculados (Pestaña 3)
// Si secuenciaCA > 0, filtra únicamente los expedientes asociados a ese Compromiso Anual específico.
func (r *Repository) ObtenerExpedientesPorCertificado(ctx context.Context, anoEje string, certificado int, secuenciaCA int, alcanceOpt ...string) (*certificados.CertificadoExpedientesResponse, error) {
	alcance := ""
	if len(alcanceOpt) > 0 {
		alcance = alcanceOpt[0]
	}
	colC, colD, colG, extraWhere := colsOperacionesDetalleCert(alcance)
	// 1. Obtener metadatos y sumatorias del certificado desde certificados_mef
	queryCert := `
	SELECT 
		COALESCE(MAX(ano_eje), ''),
		COALESCE(MAX(rubro), ''),
		COALESCE(MAX(nombre_rubro), ''),
		COALESCE(SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%' THEN monto ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%' AND (? = 0 OR secuencia = ?) THEN monto ELSE 0 END), 0),
		COALESCE(MAX(glosa), ''),
		COALESCE(MAX(cod_doc || ' ' || num_doc), '')
	FROM certificados_mef
	WHERE certificado = ?
	  AND (? = '' OR ano_eje = ?)
	`

	res := &certificados.CertificadoExpedientesResponse{
		Certificado: certificado,
		AnoEje:      anoEje,
		SecuenciaCA: secuenciaCA,
		Items:       make([]*certificados.ExpedienteRelacionadoItem, 0),
	}
	if secuenciaCA > 0 {
		res.CANum = fmt.Sprintf("%d-%03d", certificado, secuenciaCA)
	}

	err := r.db.QueryRowContext(ctx, queryCert, secuenciaCA, secuenciaCA, certificado, anoEje, anoEje).Scan(
		&res.AnoEje,
		&res.Rubro,
		&res.NombreRubro,
		&res.MontoCertificado,
		&res.CompromisoAnual,
		&res.Glosa,
		&res.Documento,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("error al obtener cabecera de certificado %d: %w", certificado, err)
	}

	// 2. Obtener expedientes SIAF vinculados desde operaciones_detalle
	queryExp := fmt.Sprintf(`
	SELECT 
		expediente,
		secuencia_cert,
		rubro,
		tipo_recurso,
		clasificador,
		sec_func,
		MAX(tipo_operacion) AS tipo_operacion,
		MAX(ruc_proveedor) AS ruc_proveedor,
		MAX(nombre_proveedor) AS nombre_proveedor,
		SUM(%s) AS compromiso,
		SUM(%s) AS devengado,
		SUM(%s) AS girado
	FROM operaciones_detalle
	WHERE certificado = ?
	  AND (? = '' OR ano_eje = ?)
	  AND (? = 0 OR secuencia_cert = ?)%s
	GROUP BY expediente, secuencia_cert, rubro, tipo_recurso, clasificador, sec_func
	ORDER BY expediente ASC, secuencia_cert ASC, tipo_recurso ASC
	`, colC, colD, colG, extraWhere)

	rows, err := r.db.QueryContext(ctx, queryExp, certificado, anoEje, anoEje, secuenciaCA, secuenciaCA)
	if err != nil {
		return nil, fmt.Errorf("error al consultar expedientes SIAF del certificado %d: %w", certificado, err)
	}
	defer rows.Close()

	expedientesSet := make(map[string]bool)
	for rows.Next() {
		item := &certificados.ExpedienteRelacionadoItem{}
		err := rows.Scan(
			&item.Expediente,
			&item.SecuenciaCert,
			&item.Rubro,
			&item.TipoRecurso,
			&item.Clasificador,
			&item.SecFunc,
			&item.TipoOperacion,
			&item.RUCProveedor,
			&item.NombreProv,
			&item.Compromiso,
			&item.Devengado,
			&item.Girado,
		)
		if err != nil {
			return nil, fmt.Errorf("error al leer expediente relacionado: %w", err)
		}

		if item.SecuenciaCert > 0 {
			item.CANum = fmt.Sprintf("%d-%03d", certificado, item.SecuenciaCert)
		} else {
			item.CANum = "-"
		}

		item.Compromiso = redondear2(item.Compromiso)
		item.Devengado = redondear2(item.Devengado)
		item.Girado = redondear2(item.Girado)

		item.SaldoC_D = redondear2(item.Compromiso - item.Devengado)
		item.SaldoD_G = redondear2(item.Devengado - item.Girado)
		item.TotalSaldo = redondear2(item.SaldoC_D + item.SaldoD_G)

		res.Compromiso += item.Compromiso
		res.Devengado += item.Devengado
		res.Girado += item.Girado

		expedientesSet[item.Expediente] = true
		res.Items = append(res.Items, item)
	}

	res.MontoCertificado = redondear2(res.MontoCertificado)
	res.CompromisoAnual = redondear2(res.CompromisoAnual)
	res.Compromiso = redondear2(res.Compromiso)
	res.Devengado = redondear2(res.Devengado)
	res.Girado = redondear2(res.Girado)

	res.SaldoCE_CA = redondear2(res.MontoCertificado - res.CompromisoAnual)
	res.SaldoCA_C = redondear2(res.CompromisoAnual - res.Compromiso)
	res.SaldoC_D = redondear2(res.Compromiso - res.Devengado)
	res.SaldoD_G = redondear2(res.Devengado - res.Girado)
	res.TotalSaldo = redondear2(res.SaldoCE_CA + res.SaldoCA_C + res.SaldoC_D + res.SaldoD_G)
	res.TotalExpedientes = len(expedientesSet)

	return res, nil
}

// ObtenerAnosCertificados devuelve la lista de años disponibles en certificados_mef y operaciones_detalle
func (r *Repository) ObtenerAnosCertificados(ctx context.Context) ([]string, error) {
	query := `
		SELECT DISTINCT ano_eje FROM (
			SELECT ano_eje FROM certificados_mef WHERE ano_eje != ''
			UNION
			SELECT ano_eje FROM operaciones_detalle WHERE ano_eje != ''
		)
		ORDER BY ano_eje DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var anos []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err == nil && a != "" {
			anos = append(anos, a)
		}
	}
	return anos, nil
}

// ObtenerFiltrosDisponiblesCertificados devuelve los valores únicos disponibles para los selectores
func (r *Repository) ObtenerFiltrosDisponiblesCertificados(ctx context.Context, anoEje string) ([]string, []string, []string, error) {
	// Rubros
	queryRubros := `
		SELECT DISTINCT rubro FROM certificados_mef WHERE (? = '' OR ano_eje = ?) AND rubro != ''
		UNION
		SELECT DISTINCT rubro FROM operaciones_detalle WHERE (? = '' OR ano_eje = ?) AND rubro != '' AND certificado > 0
		ORDER BY 1 ASC
	`
	rowsR, err := r.db.QueryContext(ctx, queryRubros, anoEje, anoEje, anoEje, anoEje)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rowsR.Close()
	var rubros []string
	for rowsR.Next() {
		var rb string
		if err := rowsR.Scan(&rb); err == nil && rb != "" {
			rubros = append(rubros, rb)
		}
	}

	// SecFuncs (Metas)
	querySec := `
		SELECT DISTINCT sec_func FROM certificados_mef WHERE (? = '' OR ano_eje = ?) AND sec_func != ''
		UNION
		SELECT DISTINCT sec_func FROM operaciones_detalle WHERE (? = '' OR ano_eje = ?) AND sec_func != '' AND certificado > 0
		ORDER BY 1 ASC
	`
	rowsS, err := r.db.QueryContext(ctx, querySec, anoEje, anoEje, anoEje, anoEje)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rowsS.Close()
	var secFuncs []string
	seenSec := make(map[string]bool)
	for rowsS.Next() {
		var sf string
		if err := rowsS.Scan(&sf); err == nil && sf != "" {
			norm := parser.NormalizarSecFunc(sf)
			if norm != "" && !seenSec[norm] {
				seenSec[norm] = true
				secFuncs = append(secFuncs, norm)
			}
		}
	}
	sort.Strings(secFuncs)

	// Genéricas
	queryGen := `
		SELECT DISTINCT generica FROM certificados_mef WHERE (? = '' OR ano_eje = ?) AND generica != ''
		UNION
		SELECT DISTINCT generica FROM operaciones_detalle WHERE (? = '' OR ano_eje = ?) AND generica != '' AND certificado > 0
		ORDER BY 1 ASC
	`
	rowsG, err := r.db.QueryContext(ctx, queryGen, anoEje, anoEje, anoEje, anoEje)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rowsG.Close()
	var genericas []string
	for rowsG.Next() {
		var gn string
		if err := rowsG.Scan(&gn); err == nil && gn != "" {
			genericas = append(genericas, gn)
		}
	}

	return rubros, secFuncs, genericas, nil
}

// ObtenerNombresRubros retorna un mapa rubro -> nombre_rubro consultando catalogo_recursos_mef y certificados_mef
func (r *Repository) ObtenerNombresRubros(ctx context.Context) map[string]string {
	nombres := make(map[string]string)

	// Catálogo MEF estándar
	rowsCat, err := r.db.QueryContext(ctx, "SELECT DISTINCT rubro, nombre_rubro FROM catalogo_recursos_mef WHERE rubro != ''")
	if err == nil {
		defer rowsCat.Close()
		for rowsCat.Next() {
			var rb, nom string
			if err := rowsCat.Scan(&rb, &nom); err == nil && rb != "" {
				nombres[rb] = strings.TrimSpace(nom)
			}
		}
	}

	// Certificados MEF (sobreescribe o complementa con el nombre del CSV oficial)
	rowsCert, err := r.db.QueryContext(ctx, "SELECT DISTINCT rubro, nombre_rubro FROM certificados_mef WHERE rubro != '' AND nombre_rubro != ''")
	if err == nil {
		defer rowsCert.Close()
		for rowsCert.Next() {
			var rb, nom string
			if err := rowsCert.Scan(&rb, &nom); err == nil && rb != "" {
				nombres[rb] = strings.TrimSpace(nom)
			}
		}
	}

	return nombres
}

// ObtenerDatosGraficoCertificados retorna los montos de CE, CA, C, D, G para el Rubro y Genérica seleccionados
func (r *Repository) ObtenerDatosGraficoCertificados(ctx context.Context, anoEje, rubro, generica string, alcanceOpt ...string) (ce, ca, c, d, g float64, err error) {
	alcance := ""
	if len(alcanceOpt) > 0 {
		alcance = alcanceOpt[0]
	}
	colC, colD, colG, extraWhere := colsOperacionesDetalleCert(alcance)

	queryCert := `
	SELECT 
		COALESCE(SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%' THEN monto ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%' THEN monto ELSE 0 END), 0)
	FROM certificados_mef
	WHERE (? = '' OR ano_eje = ?)
	  AND rubro = ?
	  AND generica = ?
	`
	err = r.db.QueryRowContext(ctx, queryCert, anoEje, anoEje, rubro, generica).Scan(&ce, &ca)
	if err != nil {
		return 0, 0, 0, 0, 0, fmt.Errorf("error al consultar CE/CA para gráfico: %w", err)
	}

	queryOps := fmt.Sprintf(`
	SELECT 
		COALESCE(SUM(%s), 0),
		COALESCE(SUM(%s), 0),
		COALESCE(SUM(%s), 0)
	FROM operaciones_detalle
	WHERE (? = '' OR ano_eje = ?)
	  AND rubro = ?
	  AND generica = ?%s
	`, colC, colD, colG, extraWhere)
	err = r.db.QueryRowContext(ctx, queryOps, anoEje, anoEje, rubro, generica).Scan(&c, &d, &g)
	if err != nil {
		return 0, 0, 0, 0, 0, fmt.Errorf("error al consultar C/D/G para gráfico: %w", err)
	}

	ce = redondear2(ce)
	ca = redondear2(ca)
	c = redondear2(c)
	d = redondear2(d)
	g = redondear2(g)

	return ce, ca, c, d, g, nil
}

// ObtenerReporteCascada construye la estructura jerárquica de 3 niveles para el reporte en cascada
func (r *Repository) ObtenerReporteCascada(ctx context.Context, filtro certificados.FiltroCertificados) (*certificados.ReporteCascadaData, error) {
	queryBase, argsFiltros := construirCertsQueryBase(filtro)

	var whereSaldo string
	switch strings.ToLower(strings.TrimSpace(filtro.Saldo)) {
	case "ce_ca":
		whereSaldo = " AND ROUND(ABS(ce - ca), 2) > 0"
	case "ca_c":
		whereSaldo = " AND ROUND(ABS(ca - c), 2) > 0"
	case "c_d":
		whereSaldo = " AND ROUND(ABS(c - d), 2) > 0"
	case "d_g":
		whereSaldo = " AND ROUND(ABS(d - g), 2) > 0"
	case "con_saldo":
		whereSaldo = " AND (ROUND(ABS(ce - ca), 2) > 0 OR ROUND(ABS(ca - c), 2) > 0 OR ROUND(ABS(c - d), 2) > 0 OR ROUND(ABS(d - g), 2) > 0)"
	}

	queryCerts := queryBase + `
	SELECT DISTINCT
		ano_eje,
		certificado,
		rubro,
		nombre_rubro
	FROM consolidado
	WHERE 1=1 ` + whereSaldo + `
	ORDER BY certificado ASC, rubro ASC
	`

	rows, err := r.db.QueryContext(ctx, queryCerts, argsFiltros...)
	if err != nil {
		return nil, fmt.Errorf("error al consultar certificados para reporte en cascada: %w", err)
	}

	type certKey struct {
		anoEje      string
		certificado int
		rubro       string
	}

	var orderedKeys []certKey
	certMap := make(map[certKey]*certificados.ItemReporteCertificado)
	certByNum := make(map[int]*certificados.ItemReporteCertificado)

	for rows.Next() {
		var ck certKey
		var nombreRubro string
		if err := rows.Scan(&ck.anoEje, &ck.certificado, &ck.rubro, &nombreRubro); err == nil {
			orderedKeys = append(orderedKeys, ck)
			itemCert := &certificados.ItemReporteCertificado{
				Certificado: ck.certificado,
				AnoEje:      ck.anoEje,
				Rubro:       ck.rubro,
				NombreRubro: nombreRubro,
				Compromisos: make([]*certificados.ItemReporteCA, 0),
			}
			certMap[ck] = itemCert
			certByNum[ck.certificado] = itemCert
		}
	}
	rows.Close()

	if len(orderedKeys) == 0 {
		return &certificados.ReporteCascadaData{
			AnoEje: filtro.AnoEje,
			Items:  make([]*certificados.ItemReporteCertificado, 0),
		}, nil
	}

	// Condiciones estrictas de Secuencia Funcional y Cadena Programática (Opción B)
	// aplicadas de forma consistente a los 3 niveles: CE, CA y Expedientes SIAF.
	sqlSecFuncCasc, argsSecFuncCasc := construirCondicionSecFunc(filtro.SecFunc)
	sqlCadenaCertsCasc, argsCadenaCertsCasc, sqlCadenaOpsCasc, argsCadenaOpsCasc := construirCondicionCadenaProgramatica(filtro)

	// 1. Bulk query CEs (Glosa, Documento, Fechas, Monto CE)
	queryCEs := fmt.Sprintf(`
	SELECT 
		ano_eje,
		certificado,
		rubro,
		COALESCE(MAX(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%' THEN glosa END), '') AS glosa,
		COALESCE(MAX(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%' THEN cod_doc || ' ' || num_doc END), '') AS doc_ce,
		COALESCE(MAX(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%' THEN fecha_proceso END), '') AS fecha_aprob_ce,
		COALESCE(SUM(CASE WHEN LOWER(tipo_certificado) LIKE 'certifica%%' THEN monto ELSE 0 END), 0) AS monto_ce,
		COALESCE(MAX(CASE WHEN LOWER(tipo_certificado) LIKE 'compromiso anual%%' THEN fecha_proceso END), '') AS ult_fecha_ca
	FROM certificados_mef
	WHERE (? = '' OR ano_eje = ?)
	  AND (? = '' OR rubro = ?)%s%s
	GROUP BY ano_eje, certificado, rubro
	`, sqlSecFuncCasc, sqlCadenaCertsCasc)
	argsCE := []interface{}{filtro.AnoEje, filtro.AnoEje, filtro.Rubro, filtro.Rubro}
	argsCE = append(argsCE, argsSecFuncCasc...)
	argsCE = append(argsCE, argsCadenaCertsCasc...)
	rowsCE, errCE := r.db.QueryContext(ctx, queryCEs, argsCE...)
	if errCE == nil {
		for rowsCE.Next() {
			var ck certKey
			var glosa, docCE, fechaAprobCE, ultFechaCA string
			var montoCE float64
			if errScan := rowsCE.Scan(&ck.anoEje, &ck.certificado, &ck.rubro, &glosa, &docCE, &fechaAprobCE, &montoCE, &ultFechaCA); errScan == nil {
				if item, ok := certMap[ck]; ok {
					item.Glosa = glosa
					item.Documento = docCE
					item.FechaAprobacion = fechaAprobCE
					item.MontoCE = redondear2(montoCE)
					item.UltimaFechaCA = ultFechaCA
				} else if item, ok := certByNum[ck.certificado]; ok && item.Glosa == "" {
					item.Glosa = glosa
					item.Documento = docCE
					item.FechaAprobacion = fechaAprobCE
					item.MontoCE = redondear2(montoCE)
					item.UltimaFechaCA = ultFechaCA
				}
			}
		}
		rowsCE.Close()
	}

	// 2. Bulk query CAs (MEF + Operaciones Detalle)
	type caKey struct {
		anoEje      string
		certificado int
		secuencia   int
	}

	queryCAs := fmt.Sprintf(`
	WITH ca_mef AS (
		SELECT 
			ano_eje,
			certificado,
			secuencia,
			MAX(rubro) AS rubro,
			MAX(cod_doc || ' ' || num_doc) AS documento,
			MAX(fecha_proceso) AS fecha_aprobacion,
			MAX(proveedor) AS proveedor_mef,
			MAX(glosa) AS glosa,
			SUM(monto) AS monto_ca
		FROM certificados_mef
		WHERE LOWER(tipo_certificado) LIKE 'compromiso anual%%'
		  AND (? = '' OR ano_eje = ?)
		  AND (? = '' OR rubro = ?)%s%s
		GROUP BY ano_eje, certificado, secuencia
	),
	ca_ops AS (
		SELECT 
			ano_eje,
			certificado,
			secuencia_cert AS secuencia,
			MAX(rubro) AS rubro,
			MAX(tipo_operacion) AS tipo_operacion,
			MAX(ruc_proveedor) AS ruc_proveedor,
			MAX(nombre_proveedor) AS nombre_proveedor,
			MAX(CASE WHEN fecha_c != '' THEN fecha_c ELSE fecha_aprobacion END) AS ultima_fecha_c
		FROM operaciones_detalle
		WHERE secuencia_cert > 0
		  AND certificado > 0
		  AND (? = '' OR ano_eje = ?)
		  AND (? = '' OR rubro = ?)%s%s
		GROUP BY ano_eje, certificado, secuencia_cert
	),
	ca_keys AS (
		SELECT ano_eje, certificado, secuencia, rubro FROM ca_mef
		UNION
		SELECT ano_eje, certificado, secuencia, rubro FROM ca_ops
	)
	SELECT 
		k.ano_eje,
		k.certificado,
		k.secuencia,
		COALESCE(m.rubro, o.rubro, k.rubro, '') AS rubro,
		COALESCE(o.ruc_proveedor, '') AS ruc_prov,
		COALESCE(o.nombre_proveedor, m.proveedor_mef, '') AS nombre_prov,
		COALESCE(o.tipo_operacion, '') AS tipo_op,
		COALESCE(m.glosa, '') AS glosa,
		COALESCE(m.documento, '') AS documento,
		COALESCE(m.fecha_aprobacion, '') AS fecha_aprob,
		COALESCE(o.ultima_fecha_c, '') AS ult_fecha_c,
		COALESCE(m.monto_ca, 0) AS monto_ca
	FROM ca_keys k
	LEFT JOIN ca_mef m ON k.ano_eje = m.ano_eje AND k.certificado = m.certificado AND k.secuencia = m.secuencia
	LEFT JOIN ca_ops o ON k.ano_eje = o.ano_eje AND k.certificado = o.certificado AND k.secuencia = o.secuencia
	ORDER BY k.certificado ASC, k.secuencia ASC
	`, sqlSecFuncCasc, sqlCadenaCertsCasc, sqlSecFuncCasc, sqlCadenaOpsCasc)
	caMap := make(map[caKey]*certificados.ItemReporteCA)

	argsCA := []interface{}{filtro.AnoEje, filtro.AnoEje, filtro.Rubro, filtro.Rubro}
	argsCA = append(argsCA, argsSecFuncCasc...)
	argsCA = append(argsCA, argsCadenaCertsCasc...)
	argsCA = append(argsCA, filtro.AnoEje, filtro.AnoEje, filtro.Rubro, filtro.Rubro)
	argsCA = append(argsCA, argsSecFuncCasc...)
	argsCA = append(argsCA, argsCadenaOpsCasc...)
	rowsCA, errCA := r.db.QueryContext(ctx, queryCAs, argsCA...)
	if errCA == nil {
		for rowsCA.Next() {
			var cak caKey
			var rubro, rucProv, nombreProv, tipoOp, glosa, doc, fechaAprob, ultFechaC string
			var montoCA float64
			errScan := rowsCA.Scan(
				&cak.anoEje, &cak.certificado, &cak.secuencia,
				&rubro, &rucProv, &nombreProv, &tipoOp, &glosa, &doc, &fechaAprob, &ultFechaC, &montoCA,
			)
			if errScan != nil {
				continue
			}

			// Asociar al certificado correspondiente
			ck := certKey{anoEje: cak.anoEje, certificado: cak.certificado, rubro: rubro}
			itemCert, okCert := certMap[ck]
			if !okCert {
				itemCert = certByNum[cak.certificado]
			}
			if itemCert == nil {
				continue
			}

			itemCA := &certificados.ItemReporteCA{
				Certificado:           cak.certificado,
				Secuencia:             cak.secuencia,
				CANum:                 fmt.Sprintf("%d-%03d", cak.certificado, cak.secuencia),
				Rubro:                 rubro,
				RUCProveedor:          rucProv,
				NombreProveedor:       nombreProv,
				TipoOperacion:         tipoOp,
				Glosa:                 glosa,
				Documento:             doc,
				FechaAprobacion:       fechaAprob,
				UltimaFechaCompromiso: ultFechaC,
				MontoCA:               redondear2(montoCA),
				Expedientes:           make([]*certificados.ItemReporteExpediente, 0),
			}

			caMap[cak] = itemCA
			itemCert.Compromisos = append(itemCert.Compromisos, itemCA)
		}
		rowsCA.Close()
	}

	// 3. Bulk query Expedientes SIAF
	colCCasc, colDCasc, colGCasc, extraWhereCasc := colsOperacionesDetalleCert(filtro.AlcanceEstado)
	queryExp := fmt.Sprintf(`
	SELECT 
		ano_eje,
		certificado,
		secuencia_cert,
		expediente,
		rubro,
		tipo_recurso,
		COALESCE(MAX(cod_doc_c), '') AS cod_doc_c,
		COALESCE(MAX(num_doc_c), '') AS num_doc_c,
		COALESCE(MAX(cod_doc_d), '') AS cod_doc_d,
		COALESCE(MAX(num_doc_d), '') AS num_doc_d,
		COALESCE(MAX(fecha_aprobacion), '') AS fecha_aprobacion,
		COALESCE(MAX(fecha_mas_reciente), '') AS fecha_mas_reciente,
		SUM(%s) AS compromiso,
		SUM(%s) AS devengado,
		SUM(%s) AS girado
	FROM operaciones_detalle
	WHERE certificado > 0
	  AND (? = '' OR ano_eje = ?)
	  AND (? = '' OR rubro = ?)%s%s%s
	GROUP BY ano_eje, certificado, secuencia_cert, expediente, rubro, tipo_recurso
	ORDER BY certificado ASC, secuencia_cert ASC, expediente ASC
	`, colCCasc, colDCasc, colGCasc, extraWhereCasc, sqlSecFuncCasc, sqlCadenaOpsCasc)
	caTotalComp := make(map[caKey]float64)
	caTotalDev := make(map[caKey]float64)
	caTotalGir := make(map[caKey]float64)

	argsExp := []interface{}{filtro.AnoEje, filtro.AnoEje, filtro.Rubro, filtro.Rubro}
	argsExp = append(argsExp, argsSecFuncCasc...)
	argsExp = append(argsExp, argsCadenaOpsCasc...)
	rowsExp, errExp := r.db.QueryContext(ctx, queryExp, argsExp...)
	if errExp == nil {
		for rowsExp.Next() {
			var cak caKey
			var exp, rubro, tr, codDocC, numDocC, codDocD, numDocD, fechaAprob, fechaMasRec string
			var comp, dev, gir float64
			errScanExp := rowsExp.Scan(
				&cak.anoEje, &cak.certificado, &cak.secuencia,
				&exp, &rubro, &tr, &codDocC, &numDocC, &codDocD, &numDocD, &fechaAprob, &fechaMasRec,
				&comp, &dev, &gir,
			)
			if errScanExp != nil {
				continue
			}

			// Acumular los totales de la CA independientemente de si el expediente individual tiene saldo pendiente
			caTotalComp[cak] += redondear2(comp)
			caTotalDev[cak] += redondear2(dev)
			caTotalGir[cak] += redondear2(gir)

			itemCA, okCA := caMap[cak]
			if !okCA {
				continue
			}

			saldoCD := redondear2(comp - dev)
			saldoDG := redondear2(dev - gir)

			incluirExp := true
			switch strings.ToLower(strings.TrimSpace(filtro.Saldo)) {
			case "c_d":
				incluirExp = math.Abs(saldoCD) > 0.009
			case "d_g":
				incluirExp = math.Abs(saldoDG) > 0.009
			case "con_saldo":
				incluirExp = math.Abs(saldoCD) > 0.009 || math.Abs(saldoDG) > 0.009
			default:
				// "", "todos", "ce_ca", "ca_c": incluir todos los expedientes (incluso saldo 0.00)
				incluirExp = true
			}

			if !incluirExp {
				continue
			}

			itemExp := &certificados.ItemReporteExpediente{
				Expediente:        exp,
				Rubro:             rubro,
				TipoRecurso:       tr,
				CodDocC:           codDocC,
				NumDocC:           numDocC,
				CodDocD:           codDocD,
				NumDocD:           numDocD,
				FechaAprobacion:   fechaAprob,
				FechaMasReciente:  fechaMasRec,
				Compromiso:        redondear2(comp),
				Devengado:         redondear2(dev),
				Girado:            redondear2(gir),
				SaldoC_D:          saldoCD,
				SaldoD_G:          saldoDG,
			}

			if codDocC != "" || numDocC != "" {
				itemExp.DocFaseC = strings.TrimSpace(codDocC + " " + numDocC)
			}
			if codDocD != "" || numDocD != "" {
				itemExp.DocFaseD = strings.TrimSpace(codDocD + " " + numDocD)
			}

			itemCA.Expedientes = append(itemCA.Expedientes, itemExp)
		}
		rowsExp.Close()
	}

	// 4. Calcular saldos acumulados y totales en memoria
	var dataCertificados []*certificados.ItemReporteCertificado
	var totCE, totCA, totC, totD, totG float64
	var totSaldoCECA, totSaldoCAC, totSaldoCD, totSaldoDG float64

	for _, ck := range orderedKeys {
		itemCert := certMap[ck]
		var sumMontoCA, sumCertC, sumCertD, sumCertG float64

		for _, itemCA := range itemCert.Compromisos {
			cak := caKey{
				anoEje:      itemCert.AnoEje,
				certificado: itemCert.Certificado,
				secuencia:   itemCA.Secuencia,
			}

			// Totales de Nivel 2 (CA)
			itemCA.Compromiso = redondear2(caTotalComp[cak])
			itemCA.Devengado = redondear2(caTotalDev[cak])
			itemCA.Girado = redondear2(caTotalGir[cak])

			itemCA.SaldoCA_C = redondear2(itemCA.MontoCA - itemCA.Compromiso)
			itemCA.SaldoC_D = redondear2(itemCA.Compromiso - itemCA.Devengado)
			itemCA.SaldoD_G = redondear2(itemCA.Devengado - itemCA.Girado)

			sumMontoCA += itemCA.MontoCA
			sumCertC += itemCA.Compromiso
			sumCertD += itemCA.Devengado
			sumCertG += itemCA.Girado
		}

		// Totales de Nivel 1 (Certificado)
		itemCert.MontoCA = redondear2(sumMontoCA)
		itemCert.Compromiso = redondear2(sumCertC)
		itemCert.Devengado = redondear2(sumCertD)
		itemCert.Girado = redondear2(sumCertG)

		itemCert.SaldoCE_CA = redondear2(itemCert.MontoCE - itemCert.MontoCA)
		itemCert.SaldoCA_C = redondear2(itemCert.MontoCA - itemCert.Compromiso)
		itemCert.SaldoC_D = redondear2(itemCert.Compromiso - itemCert.Devengado)
		itemCert.SaldoD_G = redondear2(itemCert.Devengado - itemCert.Girado)

		// Acumular a los totales globales del reporte
		totCE += itemCert.MontoCE
		totCA += itemCert.MontoCA
		totC += itemCert.Compromiso
		totD += itemCert.Devengado
		totG += itemCert.Girado

		totSaldoCECA += itemCert.SaldoCE_CA
		totSaldoCAC += itemCert.SaldoCA_C
		totSaldoCD += itemCert.SaldoC_D
		totSaldoDG += itemCert.SaldoD_G

		dataCertificados = append(dataCertificados, itemCert)
	}

	totCE = redondear2(totCE)
	totCA = redondear2(totCA)
	totC = redondear2(totC)
	totD = redondear2(totD)
	totG = redondear2(totG)
	totSaldoCECA = redondear2(totSaldoCECA)
	totSaldoCAC = redondear2(totSaldoCAC)
	totSaldoCD = redondear2(totSaldoCD)
	totSaldoDG = redondear2(totSaldoDG)

	resumenSaldos := certificados.SaldosResumenCascada{
		SaldoCE_CA: totSaldoCECA,
		SaldoCE_C:  redondear2(totSaldoCECA + totSaldoCAC),
		SaldoCE_D:  redondear2(totSaldoCECA + totSaldoCAC + totSaldoCD),
		SaldoCE_G:  redondear2(totSaldoCECA + totSaldoCAC + totSaldoCD + totSaldoDG),
	}

	// Construir descripción de filtro para la cabecera
	var descParts []string
	if filtro.Rubro != "" {
		descParts = append(descParts, "Rubro: "+filtro.Rubro)
	}
	if filtro.Programa != "" {
		descParts = append(descParts, "Programa: "+filtro.Programa)
	}
	if filtro.ProdPry != "" {
		descParts = append(descParts, "Prod/Proy: "+filtro.ProdPry)
	}
	if filtro.ActObra != "" {
		descParts = append(descParts, "Act/Obra: "+filtro.ActObra)
	}
	if filtro.SecFunc != "" {
		descParts = append(descParts, "Sec.Func: "+filtro.SecFunc)
	}
	if filtro.Generica != "" {
		descParts = append(descParts, "Genérica: "+filtro.Generica)
	}
	if filtro.Saldo != "" && filtro.Saldo != "todos" {
		descParts = append(descParts, "Saldo: "+filtro.Saldo)
	}
	if filtro.Busqueda != "" {
		descParts = append(descParts, "Búsqueda: "+filtro.Busqueda)
	}
	if strings.EqualFold(strings.TrimSpace(filtro.AlcanceEstado), "solo_ax") {
		descParts = append(descParts, "Estado SIAF: Solo Aprobados (A y X)")
	} else {
		descParts = append(descParts, "Estado SIAF: Prospectivo (A, X, V, F)")
	}

	return &certificados.ReporteCascadaData{
		AnoEje:     filtro.AnoEje,
		FiltroDesc: strings.Join(descParts, " | "),
		Items:      dataCertificados,
		Totales: certificados.TotalesReporteCascada{
			CE:         totCE,
			CA:         totCA,
			C:          totC,
			D:          totD,
			G:          totG,
			SaldoCE_CA: totSaldoCECA,
			SaldoCA_C:  totSaldoCAC,
			SaldoC_D:   totSaldoCD,
			SaldoD_G:   totSaldoDG,
		},
		Resumen: resumenSaldos,
	}, nil
}
