package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"ejec-report/internal/parser"
)

// Repository gestiona las consultas, persistencia y limpieza de datos SIAF en SQLite
type Repository struct {
	db *DB
}

// NewRepository crea una nueva instancia de Repository
func NewRepository(db *DB) *Repository {
	return &Repository{db: db}
}

// GuardarResumen limpia los registros anteriores e inserta el nuevo resumen completo en una única transacción
func (r *Repository) GuardarResumen(ctx context.Context, resumen *parser.ResumenSIAF) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error iniciando transacción: %w", err)
	}
	defer tx.Rollback()

	// Limpiar datos previos
	if _, err := tx.ExecContext(ctx, "DELETE FROM metadatos"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM operaciones"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM operaciones_detalle"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM gastos_mensuales"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM ejecucion_mensual_detalle"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM libro_auxiliar_movimientos WHERE fuente = 'formato_a'"); err != nil {
		return err
	}

	// Insertar metadatos
	_, err = tx.ExecContext(ctx, `
		INSERT INTO metadatos (id, nombre_archivo, total_filas_leidas, filas_descartadas_dr, con_estado_v)
		VALUES (1, ?, ?, ?, ?)
	`, resumen.NombreArchivo, resumen.TotalFilasLeidas, resumen.FilasDescartadasDR, resumen.ConEstadoV)
	if err != nil {
		return fmt.Errorf("error guardando metadatos: %w", err)
	}

	// Inserción de operaciones preparadas
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO operaciones (
			ano_eje, expediente, rubro, tipo_recurso, generica,
			compromiso, devengado, girado, pagado,
			saldo_comp_dev, saldo_dev_gir,
			tiene_diferencia_comp_dev, tiene_diferencia_dev_gir,
			compromiso_ax, devengado_ax, girado_ax, pagado_ax,
			saldo_comp_dev_ax, saldo_dev_gir_ax,
			tiene_diferencia_comp_dev_ax, tiene_diferencia_dev_gir_ax,
			tiene_estado_v, estado_vf
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("error preparando sentencia de inserción: %w", err)
	}
	defer stmt.Close()

	for _, item := range resumen.Items {
		cDev := 0
		if item.TieneDiferenciaCompDev {
			cDev = 1
		}
		dGir := 0
		if item.TieneDiferenciaDevGir {
			dGir = 1
		}
		cDevAX := 0
		if item.TieneDiferenciaCompDevAX {
			cDevAX = 1
		}
		dGirAX := 0
		if item.TieneDiferenciaDevGirAX {
			dGirAX = 1
		}
		estV := 0
		if item.TieneEstadoV {
			estV = 1
		}

		_, err := stmt.ExecContext(ctx,
			item.AnoEje, item.Expediente, item.Rubro, item.TipoRecurso, item.Generica,
			item.Compromiso, item.Devengado, item.Girado, item.Pagado,
			item.SaldoCompDev, item.SaldoDevGir,
			cDev, dGir,
			item.CompromisoAX, item.DevengadoAX, item.GiradoAX, item.PagadoAX,
			item.SaldoCompDevAX, item.SaldoDevGirAX,
			cDevAX, dGirAX,
			estV, item.EstadoVF,
		)
		if err != nil {
			return fmt.Errorf("error insertando operación (exp %s): %w", item.Expediente, err)
		}
	}

	// Inserción de detalles preparados
	stmtDetalle, err := tx.PrepareContext(ctx, `
		INSERT INTO operaciones_detalle (
			ano_eje, expediente, rubro, tipo_recurso, generica,
			clasificador, sec_func, certificado, secuencia_cert, tipo_operacion, ruc_proveedor, nombre_proveedor,
			prod_pry, fecha_aprobacion,
			cod_doc_c, num_doc_c, cod_doc_d, num_doc_d, fecha_c, fecha_d, fecha_g, fecha_mas_reciente,
			monto, compromiso, devengado, girado,
			saldo_comp_dev, saldo_dev_gir,
			tiene_diferencia_comp_dev, tiene_diferencia_dev_gir,
			compromiso_ax, devengado_ax, girado_ax,
			saldo_comp_dev_ax, saldo_dev_gir_ax,
			tiene_diferencia_comp_dev_ax, tiene_diferencia_dev_gir_ax, tiene_estado_vf
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("error preparando sentencia de inserción de detalle: %w", err)
	}
	defer stmtDetalle.Close()

	for _, det := range resumen.Detalles {
		cDev := 0
		if det.TieneDiferenciaCompDev {
			cDev = 1
		}
		dGir := 0
		if det.TieneDiferenciaDevGir {
			dGir = 1
		}
		cDevAX := 0
		if det.TieneDiferenciaCompDevAX {
			cDevAX = 1
		}
		dGirAX := 0
		if det.TieneDiferenciaDevGirAX {
			dGirAX = 1
		}
		estVF := 0
		if det.TieneEstadoVF {
			estVF = 1
		}

		_, err := stmtDetalle.ExecContext(ctx,
			det.AnoEje, det.Expediente, det.Rubro, det.TipoRecurso, det.Generica,
			det.Clasificador, det.SecFunc, det.Certificado, det.SecuenciaCert, det.TipoOperacion, det.RUCProveedor, det.NombreProveedor,
			det.ProdPry, det.FechaAprobacion,
			det.CodDocC, det.NumDocC, det.CodDocD, det.NumDocD, det.FechaC, det.FechaD, det.FechaG, det.FechaMasReciente,
			det.Monto, det.Compromiso, det.Devengado, det.Girado,
			det.SaldoCompDev, det.SaldoDevGir,
			cDev, dGir,
			det.CompromisoAX, det.DevengadoAX, det.GiradoAX,
			det.SaldoCompDevAX, det.SaldoDevGirAX,
			cDevAX, dGirAX, estVF,
		)
		if err != nil {
			return fmt.Errorf("error insertando detalle (exp %s, clasif %s, sec %s): %w", det.Expediente, det.Clasificador, det.SecFunc, err)
		}
	}

	// Inserción de gastos mensuales preparados
	if len(resumen.GastosMensuales) > 0 {
		stmtGM, err := tx.PrepareContext(ctx, `
			INSERT INTO gastos_mensuales (
				ano_eje, mes, rubro, tipo_recurso, generica, categoria, fase, monto, grupo_estado
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`)
		if err != nil {
			return fmt.Errorf("error preparando sentencia de gastos mensuales: %w", err)
		}
		defer stmtGM.Close()

		for _, gm := range resumen.GastosMensuales {
			grupoEst := strings.ToUpper(strings.TrimSpace(gm.GrupoEstado))
			if grupoEst != "VF" {
				grupoEst = "AX"
			}
			_, err := stmtGM.ExecContext(ctx,
				gm.AnoEje, gm.Mes, gm.Rubro, gm.TipoRecurso, gm.Generica, gm.Categoria, gm.Fase, gm.Monto, grupoEst,
			)
			if err != nil {
				return fmt.Errorf("error insertando gasto mensual (mes %d, rb %s, tr %s): %w", gm.Mes, gm.Rubro, gm.TipoRecurso, err)
			}
		}
	}

	// Inserción de ejecución mensual detallada por SecFunc, Clasificador y TR
	if len(resumen.EjecucionMensualDetalle) > 0 {
		stmtEMD, err := tx.PrepareContext(ctx, `
			INSERT INTO ejecucion_mensual_detalle (
				ano_eje, mes, rubro, tipo_recurso, sec_func, clasificador, generica, prod_pry, act_obra, fase, monto, grupo_estado
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`)
		if err != nil {
			return fmt.Errorf("error preparando sentencia de ejecución mensual detalle: %w", err)
		}
		defer stmtEMD.Close()

		for _, emd := range resumen.EjecucionMensualDetalle {
			grupoEst := strings.ToUpper(strings.TrimSpace(emd.GrupoEstado))
			if grupoEst != "VF" {
				grupoEst = "AX"
			}
			_, err := stmtEMD.ExecContext(ctx,
				emd.AnoEje, emd.Mes, emd.Rubro, emd.TipoRecurso, emd.SecFunc, emd.Clasificador,
				emd.Generica, emd.ProdPry, emd.ActObra, emd.Fase, emd.Monto, grupoEst,
			)
			if err != nil {
				return fmt.Errorf("error insertando ejecución mensual detalle (mes %d, sf %s, cl %s): %w", emd.Mes, emd.SecFunc, emd.Clasificador, err)
			}
		}
	}

	// Inserción de movimientos de giro (Fase G) para el Libro Auxiliar SIAF
	if len(resumen.MovimientosLibro) > 0 {
		if err := insertarMovimientosLibroTx(ctx, tx, resumen.MovimientosLibro); err != nil {
			return fmt.Errorf("error insertando movimientos de Libro Auxiliar (Formato A): %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error al confirmar transacción: %w", err)
	}

	log.Printf("[DB] Guardadas %d operaciones, %d detalles y %d gastos mensuales en SQLite para archivo '%s'", len(resumen.Items), len(resumen.Detalles), len(resumen.GastosMensuales), resumen.NombreArchivo)
	return nil
}

// LimpiarBD vacía todas las operaciones y metadatos de la base de datos
func (r *Repository) LimpiarBD(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM metadatos"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM operaciones"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM operaciones_detalle"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM gastos_mensuales"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM ejecucion_mensual_detalle"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM libro_auxiliar_movimientos WHERE fuente = 'formato_a'"); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	// Compactar el archivo SQLite en segundo plano
	go func() {
		_, _ = r.db.Exec("VACUUM")
	}()

	log.Println("[DB] Base de datos limpiada correctamente.")
	return nil
}

// TieneDatos comprueba si la base de datos contiene operaciones cargadas
func (r *Repository) TieneDatos(ctx context.Context) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM operaciones").Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ObtenerResumen reconstruye el resumen estadístico y las opciones de filtro desde SQLite
func (r *Repository) ObtenerResumen(ctx context.Context) (*parser.ResumenSIAF, error) {
	resumen := &parser.ResumenSIAF{}

	// Leer metadatos
	err := r.db.QueryRowContext(ctx, `
		SELECT nombre_archivo, total_filas_leidas, filas_descartadas_dr, con_estado_v
		FROM metadatos WHERE id = 1
	`).Scan(&resumen.NombreArchivo, &resumen.TotalFilasLeidas, &resumen.FilasDescartadasDR, &resumen.ConEstadoV)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("error leyendo metadatos: %w", err)
	}

	// Métricas acumuladas
	row := r.db.QueryRowContext(ctx, `
		SELECT 
			COUNT(*),
			COALESCE(SUM(compromiso), 0),
			COALESCE(SUM(devengado), 0),
			COALESCE(SUM(girado), 0),
			COALESCE(SUM(saldo_comp_dev), 0),
			COALESCE(SUM(saldo_dev_gir), 0),
			COALESCE(SUM(CASE WHEN tiene_diferencia_comp_dev = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN tiene_diferencia_dev_gir = 1 THEN 1 ELSE 0 END), 0)
		FROM operaciones
	`)
	err = row.Scan(
		&resumen.TotalExpedientes,
		&resumen.TotalCompromiso,
		&resumen.TotalDevengado,
		&resumen.TotalGirado,
		&resumen.TotalSaldoCompDev,
		&resumen.TotalSaldoDevGir,
		&resumen.ConDiferenciaCompDev,
		&resumen.ConDiferenciaDevGir,
	)
	if err != nil {
		return nil, fmt.Errorf("error calculando métricas: %w", err)
	}

	resumen.TotalCompromiso = math.Round(resumen.TotalCompromiso*100) / 100
	resumen.TotalDevengado = math.Round(resumen.TotalDevengado*100) / 100
	resumen.TotalGirado = math.Round(resumen.TotalGirado*100) / 100
	resumen.TotalSaldoCompDev = math.Round(resumen.TotalSaldoCompDev*100) / 100
	resumen.TotalSaldoDevGir = math.Round(resumen.TotalSaldoDevGir*100) / 100

	// Rubros disponibles
	rubroRows, err := r.db.QueryContext(ctx, "SELECT DISTINCT rubro FROM operaciones WHERE rubro != '' ORDER BY rubro")
	if err == nil {
		defer rubroRows.Close()
		for rubroRows.Next() {
			var rb string
			if err := rubroRows.Scan(&rb); err == nil {
				resumen.RubrosDisponibles = append(resumen.RubrosDisponibles, rb)
			}
		}
	}

	// Tipos de recurso disponibles
	trRows, err := r.db.QueryContext(ctx, "SELECT DISTINCT tipo_recurso FROM operaciones WHERE tipo_recurso != '' ORDER BY tipo_recurso")
	if err == nil {
		defer trRows.Close()
		for trRows.Next() {
			var tr string
			if err := trRows.Scan(&tr); err == nil {
				resumen.TiposRecursoDisponibles = append(resumen.TiposRecursoDisponibles, tr)
			}
		}
	}

	// Genéricas disponibles
	genRows, err := r.db.QueryContext(ctx, "SELECT DISTINCT generica FROM operaciones WHERE generica != '' ORDER BY generica")
	if err == nil {
		defer genRows.Close()
		for genRows.Next() {
			var g string
			if err := genRows.Scan(&g); err == nil {
				resumen.GenericasDisponibles = append(resumen.GenericasDisponibles, g)
			}
		}
	}

	return resumen, nil
}

func construirWhere(f parser.FiltroConsulta) (string, []interface{}) {
	var whereClauses []string
	var args []interface{}

	if f.Rubro != "" && f.Rubro != "todos" {
		whereClauses = append(whereClauses, "rubro = ?")
		args = append(args, f.Rubro)
	}
	if f.TipoRecurso != "" && f.TipoRecurso != "todos" {
		whereClauses = append(whereClauses, "tipo_recurso = ?")
		args = append(args, f.TipoRecurso)
	}
	if f.Generica != "" && f.Generica != "todos" {
		whereClauses = append(whereClauses, "generica = ?")
		args = append(args, f.Generica)
	}
	soloAX := f.EstadoEnvio == "solo_ax"
	if f.EstadoEnvio == "con_v" || f.EstadoEnvio == "con_vf" {
		whereClauses = append(whereClauses, "tiene_estado_v = 1")
	} else if f.EstadoEnvio == "sin_v" || f.EstadoEnvio == "sin_vf" {
		whereClauses = append(whereClauses, "tiene_estado_v = 0")
	} else if soloAX {
		whereClauses = append(whereClauses, "NOT (tiene_estado_v = 1 AND ABS(compromiso_ax) < 0.0001 AND ABS(devengado_ax) < 0.0001 AND ABS(girado_ax) < 0.0001 AND ABS(pagado_ax) < 0.0001)")
	}

	busq := strings.TrimSpace(f.Busqueda)

	// Regla de Expediente Integral en Saldos (Opción 2) y Búsqueda Integral (Opción 1)
	colFlagCD := "tiene_diferencia_comp_dev"
	colFlagDG := "tiene_diferencia_dev_gir"
	if soloAX {
		colFlagCD = "tiene_diferencia_comp_dev_ax"
		colFlagDG = "tiene_diferencia_dev_gir_ax"
	}

	var saldoSubquery string
	switch f.TipoSaldo {
	case "c_gt_d":
		saldoSubquery = colFlagCD + " = 1"
	case "d_gt_g":
		saldoSubquery = colFlagDG + " = 1"
	case "ambos":
		saldoSubquery = colFlagCD + " = 1 AND " + colFlagDG + " = 1"
	case "con_diferencia":
		saldoSubquery = colFlagCD + " = 1 OR " + colFlagDG + " = 1"
	}

	if saldoSubquery != "" {
		if busq != "" {
			// Si hay búsqueda por texto, se muestran todas las operaciones del expediente coincidente
			// aun si sus saldos están en cero, o las de cualquier expediente con saldo pendiente
			whereClauses = append(whereClauses, fmt.Sprintf("(expediente IN (SELECT DISTINCT o2.expediente FROM operaciones o2 WHERE %s) OR expediente LIKE ?)", saldoSubquery))
			args = append(args, "%"+busq+"%")
		} else {
			whereClauses = append(whereClauses, fmt.Sprintf("expediente IN (SELECT DISTINCT o2.expediente FROM operaciones o2 WHERE %s)", saldoSubquery))
		}
	}

	if busq != "" {
		whereClauses = append(whereClauses, "(expediente LIKE ? OR generica LIKE ?)")
		args = append(args, "%"+busq+"%", "%"+busq+"%")
	}

	// 1. Filtro por conjunto de expedientes (hasta 10 números separados por comas)
	if rawExp := strings.TrimSpace(f.ExpedientesLista); rawExp != "" {
		exps := parser.ParsearListaExpedientes(rawExp)
		if len(exps) > 0 {
			var expConds []string
			for _, e := range exps {
				clean := strings.TrimLeft(e, "0")
				if num, err := strconv.Atoi(clean); err == nil && num >= 0 {
					expConds = append(expConds, "(expediente = ? OR CAST(expediente AS INTEGER) = ?)")
					args = append(args, e, num)
				} else {
					expConds = append(expConds, "expediente = ?")
					args = append(args, e)
				}
			}
			if len(expConds) > 0 {
				whereClauses = append(whereClauses, "("+strings.Join(expConds, " OR ")+")")
			}
		}
	}

	// 2. Filtros especiales aplicados a nivel de operaciones_detalle
	var detWheres []string
	var detArgs []interface{}

	if prov := strings.TrimSpace(f.Proveedor); prov != "" {
		detWheres = append(detWheres, "(d.ruc_proveedor LIKE ? OR d.nombre_proveedor LIKE ?)")
		detArgs = append(detArgs, "%"+prov+"%", "%"+prov+"%")
	}
	if clasif := strings.TrimSpace(f.Clasificador); clasif != "" {
		detWheres = append(detWheres, "d.clasificador LIKE ?")
		detArgs = append(detArgs, "%"+clasif+"%")
	}
	if top := strings.TrimSpace(f.TipoOperacion); top != "" && top != "todos" {
		detWheres = append(detWheres, "d.tipo_operacion = ?")
		detArgs = append(detArgs, top)
	}
	if prodPry := strings.TrimSpace(f.ProdPry); prodPry != "" {
		detWheres = append(detWheres, "d.prod_pry LIKE ?")
		detArgs = append(detArgs, "%"+prodPry+"%")
	}
	if secFunc := strings.TrimSpace(f.SecFunc); secFunc != "" {
		secFuncNorm := parser.NormalizarSecFunc(secFunc)
		detWheres = append(detWheres, "(d.sec_func = ? OR d.sec_func = ?)")
		detArgs = append(detArgs, secFunc, secFuncNorm)
	}
	if fDesde := strings.TrimSpace(f.FechaDesde); fDesde != "" {
		detWheres = append(detWheres, "d.fecha_aprobacion >= ?")
		detArgs = append(detArgs, fDesde)
	}
	if fHasta := strings.TrimSpace(f.FechaHasta); fHasta != "" {
		detWheres = append(detWheres, "d.fecha_aprobacion <= ?")
		detArgs = append(detArgs, fHasta)
	}

	if len(detWheres) > 0 {
		subq := fmt.Sprintf("(expediente, rubro, tipo_recurso, generica) IN (SELECT DISTINCT d.expediente, d.rubro, d.tipo_recurso, d.generica FROM operaciones_detalle d WHERE %s)", strings.Join(detWheres, " AND "))
		whereClauses = append(whereClauses, subq)
		args = append(args, detArgs...)
	}

	if len(whereClauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(whereClauses, " AND "), args
}

func selectColsOperaciones(f parser.FiltroConsulta) (colsMonto, colsTotales string) {
	if f.EstadoEnvio == "solo_ax" {
		return `compromiso_ax, devengado_ax, girado_ax, pagado_ax,
			saldo_comp_dev_ax, saldo_dev_gir_ax,
			tiene_diferencia_comp_dev_ax, tiene_diferencia_dev_gir_ax`,
			`COALESCE(SUM(compromiso_ax), 0),
			COALESCE(SUM(devengado_ax), 0),
			COALESCE(SUM(girado_ax), 0),
			COALESCE(SUM(saldo_comp_dev_ax), 0),
			COALESCE(SUM(saldo_dev_gir_ax), 0)`
	}
	return `compromiso, devengado, girado, pagado,
			saldo_comp_dev, saldo_dev_gir,
			tiene_diferencia_comp_dev, tiene_diferencia_dev_gir`,
		`COALESCE(SUM(compromiso), 0),
			COALESCE(SUM(devengado), 0),
			COALESCE(SUM(girado), 0),
			COALESCE(SUM(saldo_comp_dev), 0),
			COALESCE(SUM(saldo_dev_gir), 0)`
}

// ConsultarOperaciones filtra todas las operaciones directamente en SQLite sin límite (para exportación completa a Excel)
func (r *Repository) ConsultarOperaciones(ctx context.Context, f parser.FiltroConsulta) ([]*parser.OperacionSIAF, error) {
	whereSQL, args := construirWhere(f)
	colsMonto, _ := selectColsOperaciones(f)
	query := `
		SELECT 
			ano_eje, expediente, rubro, tipo_recurso, generica,
			` + colsMonto + `, tiene_estado_v, estado_vf
		FROM operaciones
	` + whereSQL + " ORDER BY CAST(expediente AS INTEGER) ASC, expediente ASC, rubro ASC, generica ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error ejecutando consulta de operaciones: %w", err)
	}
	defer rows.Close()

	var items []*parser.OperacionSIAF
	for rows.Next() {
		var op parser.OperacionSIAF
		var cDev, dGir, estV int
		err := rows.Scan(
			&op.AnoEje, &op.Expediente, &op.Rubro, &op.TipoRecurso, &op.Generica,
			&op.Compromiso, &op.Devengado, &op.Girado, &op.Pagado,
			&op.SaldoCompDev, &op.SaldoDevGir,
			&cDev, &dGir, &estV, &op.EstadoVF,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando fila: %w", err)
		}
		op.TieneDiferenciaCompDev = (cDev == 1)
		op.TieneDiferenciaDevGir = (dGir == 1)
		op.TieneEstadoV = (estV == 1)
		items = append(items, &op)
	}

	return items, nil
}

// ConsultarOperacionesPaginadas calcula totales monetarios y retorna los registros de la página solicitada (máx 100)
func (r *Repository) ConsultarOperacionesPaginadas(ctx context.Context, f parser.FiltroConsulta) (*parser.ResultadoConsulta, error) {
	whereSQL, args := construirWhere(f)
	colsMonto, colsTotales := selectColsOperaciones(f)

	// 1. Calcular totales acumulados y conteo de registros que cumplen los filtros
	totalsQuery := `
		SELECT 
			COUNT(*),
			` + colsTotales + `
		FROM operaciones
	` + whereSQL

	var totalRegistros int
	var tot parser.TotalesFiltro
	err := r.db.QueryRowContext(ctx, totalsQuery, args...).Scan(
		&totalRegistros,
		&tot.Compromiso,
		&tot.Devengado,
		&tot.Girado,
		&tot.SaldoCompDev,
		&tot.SaldoDevGir,
	)
	if err != nil {
		return nil, fmt.Errorf("error calculando totales de la consulta: %w", err)
	}

	tot.Compromiso = math.Round(tot.Compromiso*100) / 100
	tot.Devengado = math.Round(tot.Devengado*100) / 100
	tot.Girado = math.Round(tot.Girado*100) / 100
	tot.SaldoCompDev = math.Round(tot.SaldoCompDev*100) / 100
	tot.SaldoDevGir = math.Round(tot.SaldoDevGir*100) / 100

	// Configuración de paginación (100 registros por página por defecto)
	porPagina := f.PorPagina
	if porPagina <= 0 {
		porPagina = 100
	}

	totalPaginas := 1
	if totalRegistros > 0 {
		totalPaginas = int(math.Ceil(float64(totalRegistros) / float64(porPagina)))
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
	if totalRegistros > 0 {
		desde = offset + 1
		hasta = offset + porPagina
		if hasta > totalRegistros {
			hasta = totalRegistros
		}
	}

	paginacion := parser.Paginacion{
		PaginaActual:   pagina,
		PorPagina:      porPagina,
		TotalRegistros: totalRegistros,
		TotalPaginas:   totalPaginas,
		Desde:          desde,
		Hasta:          hasta,
		TienePrev:      pagina > 1,
		TieneNext:      pagina < totalPaginas,
		PrevPagina:     pagina - 1,
		NextPagina:     pagina + 1,
	}

	// 2. Consulta de registros paginados
	query := `
		SELECT 
			ano_eje, expediente, rubro, tipo_recurso, generica,
			` + colsMonto + `, tiene_estado_v, estado_vf
		FROM operaciones
	` + whereSQL + " ORDER BY CAST(expediente AS INTEGER) ASC, expediente ASC, rubro ASC, generica ASC LIMIT ? OFFSET ?"

	pageArgs := append(append([]interface{}{}, args...), porPagina, offset)

	rows, err := r.db.QueryContext(ctx, query, pageArgs...)
	if err != nil {
		return nil, fmt.Errorf("error ejecutando consulta paginada de operaciones: %w", err)
	}
	defer rows.Close()

	var items []*parser.OperacionSIAF
	for rows.Next() {
		var op parser.OperacionSIAF
		var cDev, dGir, estV int
		err := rows.Scan(
			&op.AnoEje, &op.Expediente, &op.Rubro, &op.TipoRecurso, &op.Generica,
			&op.Compromiso, &op.Devengado, &op.Girado, &op.Pagado,
			&op.SaldoCompDev, &op.SaldoDevGir,
			&cDev, &dGir, &estV, &op.EstadoVF,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando fila: %w", err)
		}
		op.TieneDiferenciaCompDev = (cDev == 1)
		op.TieneDiferenciaDevGir = (dGir == 1)
		op.TieneEstadoV = (estV == 1)
		items = append(items, &op)
	}

	return &parser.ResultadoConsulta{
		Items:      items,
		Totales:    tot,
		Paginacion: paginacion,
	}, nil
}

// ConsultarDetalleExpediente retorna el desglose por Clasificador y Meta de un Expediente SIAF específico,
// filtrado opcionalmente por Rubro, Tipo de Recurso (TR) y alcance de estado ("solo_ax").
func (r *Repository) ConsultarDetalleExpediente(ctx context.Context, expediente, rubro, tipoRecurso string, estadoEnvioOpt ...string) (*parser.DetalleExpedienteResponse, error) {
	where := "WHERE expediente = ?"
	args := []interface{}{expediente}

	if rubro != "" {
		where += " AND rubro = ?"
		args = append(args, rubro)
	}
	if tipoRecurso != "" {
		where += " AND tipo_recurso = ?"
		args = append(args, tipoRecurso)
	}

	soloAX := len(estadoEnvioOpt) > 0 && estadoEnvioOpt[0] == "solo_ax"
	colsDet := `monto, compromiso, devengado, girado,
			saldo_comp_dev, saldo_dev_gir,
			tiene_diferencia_comp_dev, tiene_diferencia_dev_gir`
	if soloAX {
		where += " AND NOT (tiene_estado_vf = 1 AND ABS(compromiso_ax) < 0.0001 AND ABS(devengado_ax) < 0.0001 AND ABS(girado_ax) < 0.0001)"
		colsDet = `compromiso_ax, compromiso_ax, devengado_ax, girado_ax,
			saldo_comp_dev_ax, saldo_dev_gir_ax,
			tiene_diferencia_comp_dev_ax, tiene_diferencia_dev_gir_ax`
	}

	query := `
		SELECT 
			ano_eje, expediente, rubro, tipo_recurso, generica,
			clasificador, sec_func, ` + colsDet + `
		FROM operaciones_detalle
		` + where + `
		ORDER BY clasificador ASC, sec_func ASC
	`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando detalle de expediente %s (RB:%s, TR:%s): %w", expediente, rubro, tipoRecurso, err)
	}
	defer rows.Close()

	resp := &parser.DetalleExpedienteResponse{
		Expediente:  expediente,
		Rubro:       rubro,
		TipoRecurso: tipoRecurso,
		Items:       make([]*parser.DetalleOperacionSIAF, 0),
	}

	for rows.Next() {
		var det parser.DetalleOperacionSIAF
		var cDev, dGir int
		err := rows.Scan(
			&det.AnoEje, &det.Expediente, &det.Rubro, &det.TipoRecurso, &det.Generica,
			&det.Clasificador, &det.SecFunc, &det.Monto, &det.Compromiso, &det.Devengado, &det.Girado,
			&det.SaldoCompDev, &det.SaldoDevGir,
			&cDev, &dGir,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando fila de detalle: %w", err)
		}
		det.TieneDiferenciaCompDev = (cDev == 1)
		det.TieneDiferenciaDevGir = (dGir == 1)

		if resp.AnoEje == "" {
			resp.AnoEje = det.AnoEje
		}
		if resp.Rubro == "" {
			resp.Rubro = det.Rubro
		}
		if resp.TipoRecurso == "" {
			resp.TipoRecurso = det.TipoRecurso
		}

		resp.Totales.Monto += det.Monto
		resp.Totales.Compromiso += det.Compromiso
		resp.Totales.Devengado += det.Devengado
		resp.Totales.Girado += det.Girado
		resp.Totales.SaldoCompDev += det.SaldoCompDev
		resp.Totales.SaldoDevGir += det.SaldoDevGir

		resp.Items = append(resp.Items, &det)
	}

	resp.Totales.Monto = math.Round(resp.Totales.Monto*100) / 100
	resp.Totales.Compromiso = math.Round(resp.Totales.Compromiso*100) / 100
	resp.Totales.Devengado = math.Round(resp.Totales.Devengado*100) / 100
	resp.Totales.Girado = math.Round(resp.Totales.Girado*100) / 100
	resp.Totales.SaldoCompDev = math.Round(resp.Totales.SaldoCompDev*100) / 100
	resp.Totales.SaldoDevGir = math.Round(resp.Totales.SaldoDevGir*100) / 100

	return resp, nil
}

// ConsultarResumenEjecutivo obtiene el resumen agregado por Año, Rubro, TR y Genérica
func (r *Repository) ConsultarResumenEjecutivo(ctx context.Context, estadoEnvioOpt ...string) (*parser.ResumenEjecutivoResponse, error) {
	resp := &parser.ResumenEjecutivoResponse{
		Items: make([]*parser.ItemResumenEjecutivo, 0),
	}

	soloAX := len(estadoEnvioOpt) > 0 && estadoEnvioOpt[0] == "solo_ax"
	if soloAX {
		resp.EstadoEnvio = "solo_ax"
	} else {
		resp.EstadoEnvio = "todos"
	}
	whereAX := ""
	colC, colD, colG := "compromiso", "devengado", "girado"
	if soloAX {
		whereAX = "WHERE NOT (tiene_estado_v = 1 AND ABS(compromiso_ax) < 0.0001 AND ABS(devengado_ax) < 0.0001 AND ABS(girado_ax) < 0.0001 AND ABS(pagado_ax) < 0.0001)"
		colC, colD, colG = "compromiso_ax", "devengado_ax", "girado_ax"
	}

	// Obtener nombre de archivo de metadatos
	_ = r.db.QueryRowContext(ctx, "SELECT nombre_archivo FROM metadatos WHERE id = 1").Scan(&resp.NombreArchivo)

	// Obtener total de expedientes únicos en toda la BD
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(DISTINCT expediente) FROM operaciones "+whereAX).Scan(&resp.TotalExpedientes)

	query := fmt.Sprintf(`
		SELECT 
			ano_eje,
			rubro,
			tipo_recurso,
			generica,
			ROUND(SUM(%s), 2),
			ROUND(SUM(%s), 2),
			ROUND(SUM(%s), 2),
			ROUND(SUM(%s) - SUM(%s), 2),
			ROUND(SUM(%s) - SUM(%s), 2),
			COUNT(DISTINCT expediente)
		FROM operaciones
		%s
		GROUP BY ano_eje, rubro, tipo_recurso, generica
		ORDER BY ano_eje DESC, rubro ASC, tipo_recurso ASC, generica ASC;
	`, colC, colD, colG, colC, colD, colD, colG, whereAX)

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error ejecutando consulta de resumen ejecutivo: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item parser.ItemResumenEjecutivo
		err := rows.Scan(
			&item.AnoEje,
			&item.Rubro,
			&item.TipoRecurso,
			&item.Generica,
			&item.Compromiso,
			&item.Devengado,
			&item.Girado,
			&item.SaldoCompDev,
			&item.SaldoDevGir,
			&item.TotalExpedientes,
		)
		if err != nil {
			return nil, fmt.Errorf("error escaneando fila de resumen ejecutivo: %w", err)
		}

		resp.TotalCompromiso += item.Compromiso
		resp.TotalDevengado += item.Devengado
		resp.TotalGirado += item.Girado
		resp.TotalSaldoCompDev += item.SaldoCompDev
		resp.TotalSaldoDevGir += item.SaldoDevGir

		resp.Items = append(resp.Items, &item)
	}

	resp.TotalLineas = len(resp.Items)
	resp.TotalCompromiso = math.Round(resp.TotalCompromiso*100) / 100
	resp.TotalDevengado = math.Round(resp.TotalDevengado*100) / 100
	resp.TotalGirado = math.Round(resp.TotalGirado*100) / 100
	resp.TotalSaldoCompDev = math.Round(resp.TotalSaldoCompDev*100) / 100
	resp.TotalSaldoDevGir = math.Round(resp.TotalSaldoDevGir*100) / 100

	return resp, nil
}

// RegistroCarga representa la auditoría de un archivo cargado en el sistema
type RegistroCarga struct {
	ID             int    `json:"id"`
	Modulo         string `json:"modulo"`
	NombreArchivo  string `json:"nombreArchivo"`
	FechaCargaStr  string `json:"fechaCargaStr"`
	TotalRegistros int    `json:"totalRegistros"`
	Estado         string `json:"estado"`
	MensajeError   string `json:"mensajeError"`
}

// RegistrarCarga guarda un registro en la tabla registro_cargas
func (r *Repository) RegistrarCarga(ctx context.Context, modulo, nombreArchivo string, totalRegistros int, estado, mensajeError string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO registro_cargas (modulo, nombre_archivo, total_registros, estado, mensaje_error)
		VALUES (?, ?, ?, ?, ?)
	`, modulo, nombreArchivo, totalRegistros, estado, mensajeError)
	return err
}

// ObtenerUltimasCargas obtiene el registro más reciente para cada módulo
func (r *Repository) ObtenerUltimasCargas(ctx context.Context) (map[string]*RegistroCarga, error) {
	query := `
		SELECT id, modulo, nombre_archivo, strftime('%d/%m/%Y %H:%M:%S', fecha_carga, 'localtime') as fecha_str, total_registros, estado, mensaje_error
		FROM registro_cargas
		WHERE id IN (
			SELECT MAX(id) FROM registro_cargas GROUP BY modulo
		)
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error consultando ultimas cargas: %w", err)
	}
	defer rows.Close()

	res := make(map[string]*RegistroCarga)
	for rows.Next() {
		item := &RegistroCarga{}
		if err := rows.Scan(&item.ID, &item.Modulo, &item.NombreArchivo, &item.FechaCargaStr, &item.TotalRegistros, &item.Estado, &item.MensajeError); err == nil {
			res[item.Modulo] = item
		}
	}
	return res, nil
}

