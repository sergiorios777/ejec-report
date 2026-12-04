package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"ejec-report/internal/presupuesto"
)

// GuardarPresupuestoMEF reemplaza atómicamente los registros presupuestales del año indicado
func (r *Repository) GuardarPresupuestoMEF(ctx context.Context, anoEje string, registros []*presupuesto.RegistroPresupuesto) error {
	if len(registros) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error iniciando transacción de presupuesto: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM presupuesto_gastos WHERE ano_eje = ?", anoEje); err != nil {
		return fmt.Errorf("error limpiando presupuesto previo del año %s: %w", anoEje, err)
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO presupuesto_gastos (
			ano_eje, departamento, provincia, pliego, sec_ejec,
			cod_programa, desc_programa,
			cod_tipo_prod, desc_tipo_prod,
			cod_prod_proy, desc_prod_proy,
			cod_tipo_act, desc_tipo_act,
			cod_act_obra, desc_act_obra,
			cod_funcion, desc_funcion,
			cod_division_fn, desc_division_fn,
			cod_grupo_fn, desc_grupo_fn,
			meta, cod_finalidad, desc_finalidad,
			cod_unidad_medida, desc_unidad_medida,
			cant_meta_anual, cant_meta_sem, avan_fisico_anual, avan_fisico_sem,
			sec_func, departamento_meta, provincia_meta, distrito_meta,
			cod_fuente_financ, desc_fuente_financ, rubro, nombre_rubro,
			cod_categoria, desc_categoria,
			cod_tipo_trans, desc_tipo_trans,
			cod_generica, generica, nombre_generica,
			cod_subgenerica, desc_subgenerica,
			cod_subgenerica_det, desc_subgenerica_det,
			cod_especifica, desc_especifica,
			cod_especifica_det, desc_especifica_det,
			clasificador,
			pia, modificaciones, pim, certificado, compromiso_anual,
			compromiso, devengado, girado, pagado,
			saldo_pim_ce, saldo_ce_ca, saldo_ca_c, saldo_c_d, saldo_d_g, saldo_pim_d
		) VALUES (
			?, ?, ?, ?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?, ?,
			?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?,
			?, ?,
			?, ?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?, ?, ?
		)
	`)
	if err != nil {
		return fmt.Errorf("error preparando sentencia de presupuesto: %w", err)
	}
	defer stmt.Close()

	for _, reg := range registros {
		_, err := stmt.ExecContext(ctx,
			reg.AnoEje, reg.Departamento, reg.Provincia, reg.Pliego, reg.SecEjec,
			reg.CodPrograma, reg.DescPrograma,
			reg.CodTipoProd, reg.DescTipoProd,
			reg.CodProdProy, reg.DescProdProy,
			reg.CodTipoAct, reg.DescTipoAct,
			reg.CodActObra, reg.DescActObra,
			reg.CodFuncion, reg.DescFuncion,
			reg.CodDivisionFn, reg.DescDivisionFn,
			reg.CodGrupoFn, reg.DescGrupoFn,
			reg.Meta, reg.CodFinalidad, reg.DescFinalidad,
			reg.CodUnidadMedida, reg.DescUnidadMedida,
			reg.CantMetaAnual, reg.CantMetaSem, reg.AvanFisicoAnual, reg.AvanFisicoSem,
			reg.SecFunc, reg.DepartamentoMeta, reg.ProvinciaMeta, reg.DistritoMeta,
			reg.CodFuenteFinanc, reg.DescFuenteFinanc, reg.Rubro, reg.NombreRubro,
			reg.CodCategoria, reg.DescCategoria,
			reg.CodTipoTrans, reg.DescTipoTrans,
			reg.CodGenerica, reg.Generica, reg.NombreGenerica,
			reg.CodSubgenerica, reg.DescSubgenerica,
			reg.CodSubgenericaDet, reg.DescSubgenericaDet,
			reg.CodEspecifica, reg.DescEspecifica,
			reg.CodEspecificaDet, reg.DescEspecificaDet,
			reg.Clasificador,
			reg.PIA, reg.Modificaciones, reg.PIM, reg.Certificado, reg.CompromisoAnual,
			reg.Compromiso, reg.Devengado, reg.Girado, reg.Pagado,
			reg.SaldoPIM_CE, reg.SaldoCE_CA, reg.SaldoCA_C, reg.SaldoC_D, reg.SaldoD_G, reg.SaldoPIM_D,
		)
		if err != nil {
			return fmt.Errorf("error insertando fila de presupuesto (sec_func %s, clasif %s): %w", reg.SecFunc, reg.Clasificador, err)
		}
	}

	return tx.Commit()
}

// TieneDatosPresupuesto verifica si existen registros en presupuesto_gastos y devuelve el año más reciente
func (r *Repository) TieneDatosPresupuesto(ctx context.Context) (bool, string, error) {
	var count int
	var maxAno sql.NullString
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*), MAX(ano_eje) FROM presupuesto_gastos").Scan(&count, &maxAno)
	if err != nil {
		return false, "", err
	}
	return count > 0, maxAno.String, nil
}

// ObtenerMatrizPresupuestoRubroGenerica devuelve la matriz consolidada por Rubro y Genérica junto con los totales globales
func (r *Repository) ObtenerMatrizPresupuestoRubroGenerica(ctx context.Context, anoEje string) ([]*presupuesto.FilaMatrizPresupuesto, presupuesto.TotalesPresupuesto, error) {
	var args []interface{}
	where := ""
	if strings.TrimSpace(anoEje) != "" {
		where = "WHERE ano_eje = ?"
		args = append(args, strings.TrimSpace(anoEje))
	}

	query := fmt.Sprintf(`
		SELECT
			rubro,
			MAX(nombre_rubro),
			MAX(cod_categoria),
			MAX(desc_categoria),
			generica,
			MAX(nombre_generica),
			COALESCE(SUM(pia), 0),
			COALESCE(SUM(modificaciones), 0),
			COALESCE(SUM(pim), 0),
			COALESCE(SUM(certificado), 0),
			COALESCE(SUM(compromiso_anual), 0),
			COALESCE(SUM(compromiso), 0),
			COALESCE(SUM(devengado), 0),
			COALESCE(SUM(girado), 0),
			COALESCE(SUM(pagado), 0),
			COALESCE(SUM(saldo_pim_ce), 0),
			COALESCE(SUM(saldo_ce_ca), 0),
			COALESCE(SUM(saldo_ca_c), 0),
			COALESCE(SUM(saldo_c_d), 0),
			COALESCE(SUM(saldo_d_g), 0),
			COALESCE(SUM(saldo_pim_d), 0)
		FROM presupuesto_gastos
		%s
		GROUP BY rubro, generica
		ORDER BY rubro ASC, generica ASC
	`, where)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, presupuesto.TotalesPresupuesto{}, err
	}
	defer rows.Close()

	var resultado []*presupuesto.FilaMatrizPresupuesto
	var tot presupuesto.TotalesPresupuesto

	for rows.Next() {
		f := &presupuesto.FilaMatrizPresupuesto{}
		if err := rows.Scan(
			&f.Rubro, &f.NombreRubro, &f.CodCategoria, &f.DescCategoria,
			&f.Generica, &f.NombreGenerica,
			&f.PIA, &f.Modificaciones, &f.PIM, &f.Certificado, &f.CompromisoAnual,
			&f.Compromiso, &f.Devengado, &f.Girado, &f.Pagado,
			&f.SaldoPIM_CE, &f.SaldoCE_CA, &f.SaldoCA_C, &f.SaldoC_D, &f.SaldoD_G, &f.SaldoPIM_D,
		); err != nil {
			return nil, tot, err
		}
		f.PIA = presupuesto.Redondear2(f.PIA)
		f.Modificaciones = presupuesto.Redondear2(f.Modificaciones)
		f.PIM = presupuesto.Redondear2(f.PIM)
		f.Certificado = presupuesto.Redondear2(f.Certificado)
		f.CompromisoAnual = presupuesto.Redondear2(f.CompromisoAnual)
		f.Compromiso = presupuesto.Redondear2(f.Compromiso)
		f.Devengado = presupuesto.Redondear2(f.Devengado)
		f.Girado = presupuesto.Redondear2(f.Girado)
		f.Pagado = presupuesto.Redondear2(f.Pagado)
		f.SaldoPIM_CE = presupuesto.Redondear2(f.SaldoPIM_CE)
		f.SaldoCE_CA = presupuesto.Redondear2(f.SaldoCE_CA)
		f.SaldoCA_C = presupuesto.Redondear2(f.SaldoCA_C)
		f.SaldoC_D = presupuesto.Redondear2(f.SaldoC_D)
		f.SaldoD_G = presupuesto.Redondear2(f.SaldoD_G)
		f.SaldoPIM_D = presupuesto.Redondear2(f.SaldoPIM_D)
		f.AvancePIM = presupuesto.CalcularPorcentaje(f.Devengado, f.PIM)

		resultado = append(resultado, f)

		tot.PIA = presupuesto.Redondear2(tot.PIA + f.PIA)
		tot.Modificaciones = presupuesto.Redondear2(tot.Modificaciones + f.Modificaciones)
		tot.PIM = presupuesto.Redondear2(tot.PIM + f.PIM)
		tot.Certificado = presupuesto.Redondear2(tot.Certificado + f.Certificado)
		tot.CompromisoAnual = presupuesto.Redondear2(tot.CompromisoAnual + f.CompromisoAnual)
		tot.Compromiso = presupuesto.Redondear2(tot.Compromiso + f.Compromiso)
		tot.Devengado = presupuesto.Redondear2(tot.Devengado + f.Devengado)
		tot.Girado = presupuesto.Redondear2(tot.Girado + f.Girado)
		tot.Pagado = presupuesto.Redondear2(tot.Pagado + f.Pagado)
		tot.SaldoPIM_CE = presupuesto.Redondear2(tot.SaldoPIM_CE + f.SaldoPIM_CE)
		tot.SaldoCE_CA = presupuesto.Redondear2(tot.SaldoCE_CA + f.SaldoCE_CA)
		tot.SaldoCA_C = presupuesto.Redondear2(tot.SaldoCA_C + f.SaldoCA_C)
		tot.SaldoC_D = presupuesto.Redondear2(tot.SaldoC_D + f.SaldoC_D)
		tot.SaldoD_G = presupuesto.Redondear2(tot.SaldoD_G + f.SaldoD_G)
		tot.SaldoPIM_D = presupuesto.Redondear2(tot.SaldoPIM_D + f.SaldoPIM_D)
	}

	tot.AvancePIM = presupuesto.CalcularPorcentaje(tot.Devengado, tot.PIM)
	tot.PorcentajeLibreDisp = presupuesto.CalcularPorcentaje(tot.SaldoPIM_CE, tot.PIM)
	return resultado, tot, nil
}

// ObtenerDatosGraficoPresupuesto obtiene los montos consolidados para el gráfico comparativo
func (r *Repository) ObtenerDatosGraficoPresupuesto(ctx context.Context, anoEje, rubro, generica string) (presupuesto.TotalesPresupuesto, error) {
	var conds []string
	var args []interface{}

	if strings.TrimSpace(anoEje) != "" {
		conds = append(conds, "ano_eje = ?")
		args = append(args, strings.TrimSpace(anoEje))
	}
	if strings.TrimSpace(rubro) != "" && rubro != "TODOS" {
		conds = append(conds, "rubro = ?")
		args = append(args, strings.TrimSpace(rubro))
	}
	if strings.TrimSpace(generica) != "" && generica != "TODAS" {
		conds = append(conds, "generica = ?")
		args = append(args, strings.TrimSpace(generica))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT
			COALESCE(SUM(pia), 0),
			COALESCE(SUM(modificaciones), 0),
			COALESCE(SUM(pim), 0),
			COALESCE(SUM(certificado), 0),
			COALESCE(SUM(compromiso_anual), 0),
			COALESCE(SUM(compromiso), 0),
			COALESCE(SUM(devengado), 0),
			COALESCE(SUM(girado), 0),
			COALESCE(SUM(pagado), 0),
			COALESCE(SUM(saldo_pim_ce), 0),
			COALESCE(SUM(saldo_ce_ca), 0),
			COALESCE(SUM(saldo_ca_c), 0),
			COALESCE(SUM(saldo_c_d), 0),
			COALESCE(SUM(saldo_d_g), 0)
		FROM presupuesto_gastos
		%s
	`, where)

	var t presupuesto.TotalesPresupuesto
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&t.PIA, &t.Modificaciones, &t.PIM, &t.Certificado, &t.CompromisoAnual,
		&t.Compromiso, &t.Devengado, &t.Girado, &t.Pagado,
		&t.SaldoPIM_CE, &t.SaldoCE_CA, &t.SaldoCA_C, &t.SaldoC_D, &t.SaldoD_G,
	)
	if err != nil {
		return t, err
	}
	t.PIA = presupuesto.Redondear2(t.PIA)
	t.Modificaciones = presupuesto.Redondear2(t.Modificaciones)
	t.PIM = presupuesto.Redondear2(t.PIM)
	t.Certificado = presupuesto.Redondear2(t.Certificado)
	t.CompromisoAnual = presupuesto.Redondear2(t.CompromisoAnual)
	t.Compromiso = presupuesto.Redondear2(t.Compromiso)
	t.Devengado = presupuesto.Redondear2(t.Devengado)
	t.Girado = presupuesto.Redondear2(t.Girado)
	t.Pagado = presupuesto.Redondear2(t.Pagado)
	t.SaldoPIM_CE = presupuesto.Redondear2(t.SaldoPIM_CE)
	t.SaldoCE_CA = presupuesto.Redondear2(t.SaldoCE_CA)
	t.SaldoCA_C = presupuesto.Redondear2(t.SaldoCA_C)
	t.SaldoC_D = presupuesto.Redondear2(t.SaldoC_D)
	t.SaldoD_G = presupuesto.Redondear2(t.SaldoD_G)
	t.AvancePIM = presupuesto.CalcularPorcentaje(t.Devengado, t.PIM)
	t.PorcentajeLibreDisp = presupuesto.CalcularPorcentaje(t.SaldoPIM_CE, t.PIM)
	return t, nil
}

// ObtenerOpcionesFiltrosPresupuesto carga los catálogos disponibles de las cadenas funcional, programática y clasificador
func (r *Repository) ObtenerOpcionesFiltrosPresupuesto(ctx context.Context, anoEje string) (*presupuesto.OpcionesFiltrosPresupuesto, error) {
	op := &presupuesto.OpcionesFiltrosPresupuesto{}

	// Años disponibles
	rowsAnos, err := r.db.QueryContext(ctx, "SELECT DISTINCT ano_eje FROM presupuesto_gastos ORDER BY ano_eje DESC")
	if err == nil {
		for rowsAnos.Next() {
			var a string
			if rowsAnos.Scan(&a) == nil && a != "" {
				op.Anos = append(op.Anos, a)
			}
		}
		rowsAnos.Close()
	}

	whereAno := ""
	var args []interface{}
	if strings.TrimSpace(anoEje) != "" {
		whereAno = "WHERE ano_eje = ?"
		args = append(args, strings.TrimSpace(anoEje))
	}

	cargarPar := func(colCod, colDesc, orderBy string) []presupuesto.OpcionCatalogo {
		q := fmt.Sprintf(`
			SELECT %s, MAX(%s)
			FROM presupuesto_gastos
			%s
			GROUP BY %s
			ORDER BY %s
		`, colCod, colDesc, whereAno, colCod, orderBy)
		rows, err := r.db.QueryContext(ctx, q, args...)
		if err != nil {
			return nil
		}
		defer rows.Close()
		var lista []presupuesto.OpcionCatalogo
		for rows.Next() {
			var c, d string
			if rows.Scan(&c, &d) == nil && c != "" {
				lista = append(lista, presupuesto.OpcionCatalogo{Codigo: c, Descripcion: d})
			}
		}
		return lista
	}

	op.FuentesFinanc = cargarPar("cod_fuente_financ", "desc_fuente_financ", "CAST(cod_fuente_financ AS INTEGER) ASC, cod_fuente_financ ASC")
	op.Rubros = cargarPar("rubro", "nombre_rubro", "rubro ASC")
	op.CategoriasGasto = cargarPar("cod_categoria", "desc_categoria", "cod_categoria ASC")
	op.Genericas = cargarPar("generica", "nombre_generica", "generica ASC")
	op.Subgenericas = cargarPar("cod_subgenerica", "desc_subgenerica", "CAST(cod_subgenerica AS INTEGER) ASC")
	op.SubgenericasDet = cargarPar("cod_subgenerica_det", "desc_subgenerica_det", "CAST(cod_subgenerica_det AS INTEGER) ASC")
	op.Especificas = cargarPar("cod_especifica", "desc_especifica", "CAST(cod_especifica AS INTEGER) ASC")
	op.EspecificasDet = cargarPar("cod_especifica_det", "desc_especifica_det", "CAST(cod_especifica_det AS INTEGER) ASC")

	// Cadena Programática
	op.Programas = cargarPar("cod_programa", "desc_programa", "cod_programa ASC")
	op.TiposProdProy = cargarPar("cod_tipo_prod", "desc_tipo_prod", "cod_tipo_prod ASC")
	op.ProductosProyectos = cargarPar("cod_prod_proy", "desc_prod_proy", "cod_prod_proy ASC")
	op.TiposActObra = cargarPar("cod_tipo_act", "desc_tipo_act", "cod_tipo_act ASC")
	op.ActividadesObras = cargarPar("cod_act_obra", "desc_act_obra", "cod_act_obra ASC")
	op.Finalidades = cargarPar("cod_finalidad", "desc_finalidad", "cod_finalidad ASC")
	op.SecFuncs = cargarPar("sec_func", "desc_finalidad", "CAST(sec_func AS INTEGER) ASC")

	// Cadena Funcional
	op.Funciones = cargarPar("cod_funcion", "desc_funcion", "cod_funcion ASC")
	op.DivisionesFn = cargarPar("cod_division_fn", "desc_division_fn", "cod_division_fn ASC")
	op.GruposFn = cargarPar("cod_grupo_fn", "desc_grupo_fn", "cod_grupo_fn ASC")

	return op, nil
}

// ObtenerRelacionesCadenaPresupuesto retorna las combinaciones únicas (Programa, Prod/Proy, Act/Obra, Finalidad, SecFunc)
// desde presupuesto_gastos para permitir el filtrado en cascada de los selectores en la interfaz.
func (r *Repository) ObtenerRelacionesCadenaPresupuesto(ctx context.Context, anoEje string) ([]presupuesto.RelacionCadenaProgramatica, error) {
	ano := strings.TrimSpace(anoEje)
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT cod_programa, cod_prod_proy, cod_act_obra, cod_finalidad, sec_func
		FROM presupuesto_gastos
		WHERE (? = '' OR ano_eje = ?)
		ORDER BY cod_programa ASC, cod_prod_proy ASC, cod_act_obra ASC, cod_finalidad ASC, CAST(sec_func AS INTEGER) ASC
	`, ano, ano)
	if err != nil {
		return nil, fmt.Errorf("error al consultar relaciones de cadena programática: %w", err)
	}
	defer rows.Close()

	var res []presupuesto.RelacionCadenaProgramatica
	for rows.Next() {
		var item presupuesto.RelacionCadenaProgramatica
		if err := rows.Scan(&item.CodPrograma, &item.CodProdProy, &item.CodActObra, &item.CodFinalidad, &item.SecFunc); err == nil {
			res = append(res, item)
		}
	}
	return res, nil
}

func construirWherePresupuesto(f presupuesto.FiltroPresupuesto) (string, []interface{}) {
	var conds []string
	var args []interface{}

	addEq := func(col, val string) {
		val = strings.TrimSpace(val)
		if val != "" {
			conds = append(conds, col+" = ?")
			args = append(args, val)
		}
	}

	addEq("ano_eje", f.AnoEje)
	addEq("cod_fuente_financ", f.FuenteFinanc)
	addEq("rubro", f.Rubro)
	addEq("cod_categoria", f.CategoriaGasto)
	addEq("generica", f.Generica)
	addEq("cod_subgenerica", f.Subgenerica)
	addEq("cod_subgenerica_det", f.SubgenericaDet)
	addEq("cod_especifica", f.Especifica)
	addEq("cod_especifica_det", f.EspecificaDet)

	// Cadena Programática
	addEq("cod_programa", f.Programa)
	addEq("cod_tipo_prod", f.TipoProdProy)
	addEq("cod_prod_proy", f.ProdProy)
	addEq("cod_tipo_act", f.TipoActObra)
	addEq("cod_act_obra", f.ActObra)
	addEq("cod_finalidad", f.Finalidad)

	// Cadena Funcional
	addEq("cod_funcion", f.Funcion)
	addEq("cod_division_fn", f.DivisionFn)
	addEq("cod_grupo_fn", f.GrupoFn)

	// Búsqueda flexible de SecFunc ("1" o "0001", o lista separada por comas)
	if sfRaw := strings.TrimSpace(f.SecFunc); sfRaw != "" {
		partes := strings.Split(sfRaw, ",")
		var sfValidas []string
		for _, p := range partes {
			norm := presupuesto.NormalizarSecFunc(p)
			if norm != "" {
				sfValidas = append(sfValidas, norm)
			}
		}
		if len(sfValidas) == 1 {
			conds = append(conds, "sec_func = ?")
			args = append(args, sfValidas[0])
		} else if len(sfValidas) > 1 {
			placeholders := make([]string, len(sfValidas))
			for i, v := range sfValidas {
				placeholders[i] = "?"
				args = append(args, v)
			}
			conds = append(conds, fmt.Sprintf("sec_func IN (%s)", strings.Join(placeholders, ",")))
		}
	}

	// Búsqueda por Clasificador (código o descripción de específica)
	if cl := strings.TrimSpace(f.Clasificador); cl != "" {
		like := "%" + strings.ToUpper(cl) + "%"
		conds = append(conds, "(UPPER(clasificador) LIKE ? OR UPPER(desc_especifica_det) LIKE ? OR UPPER(desc_especifica) LIKE ?)")
		args = append(args, like, like, like)
	}

	// Filtro por Estado de Saldo
	switch strings.TrimSpace(f.EstadoSaldo) {
	case "libre_disp":
		conds = append(conds, "saldo_pim_ce > 0.009")
	case "sin_libre_disp":
		conds = append(conds, "saldo_pim_ce <= 0.009")
	case "sobrecertificado":
		conds = append(conds, "saldo_pim_ce < -0.009")
	case "ce_ca":
		conds = append(conds, "saldo_ce_ca > 0.009")
	case "ca_c":
		conds = append(conds, "saldo_ca_c > 0.009")
	case "c_d":
		conds = append(conds, "saldo_c_d > 0.009")
	case "d_g":
		conds = append(conds, "saldo_d_g > 0.009")
	}

	if len(conds) == 0 {
		return "", nil
	}
	return "WHERE " + strings.Join(conds, " AND "), args
}

// ConsultarPresupuesto ejecuta la consulta filtrada y agrupada según ModoAgrupacion ("detalle", "meta", "programa")
func (r *Repository) ConsultarPresupuesto(ctx context.Context, f presupuesto.FiltroPresupuesto, sinPaginar bool) (*presupuesto.ResultadoConsultaPresupuesto, error) {
	modo := strings.ToLower(strings.TrimSpace(f.Agrupacion))
	if modo != "meta" && modo != "programa" {
		modo = "detalle"
	}

	if f.Pagina <= 0 {
		f.Pagina = 1
	}
	if f.PorPagina <= 0 {
		f.PorPagina = 100
	}

	where, args := construirWherePresupuesto(f)

	res := &presupuesto.ResultadoConsultaPresupuesto{
		ModoAgrupacion: modo,
		PaginaActual:   f.Pagina,
		PorPagina:      f.PorPagina,
	}

	// 1. Obtener Totales Generales del Filtro Activo
	qTotales := fmt.Sprintf(`
		SELECT
			COUNT(*),
			COUNT(DISTINCT sec_func),
			COALESCE(SUM(pia), 0),
			COALESCE(SUM(modificaciones), 0),
			COALESCE(SUM(pim), 0),
			COALESCE(SUM(certificado), 0),
			COALESCE(SUM(compromiso_anual), 0),
			COALESCE(SUM(compromiso), 0),
			COALESCE(SUM(devengado), 0),
			COALESCE(SUM(girado), 0),
			COALESCE(SUM(pagado), 0),
			COALESCE(SUM(saldo_pim_ce), 0),
			COALESCE(SUM(saldo_ce_ca), 0),
			COALESCE(SUM(saldo_ca_c), 0),
			COALESCE(SUM(saldo_c_d), 0),
			COALESCE(SUM(saldo_d_g), 0),
			COALESCE(SUM(saldo_pim_d), 0)
		FROM presupuesto_gastos
		%s
	`, where)

	var tot presupuesto.TotalesPresupuesto
	err := r.db.QueryRowContext(ctx, qTotales, args...).Scan(
		&tot.TotalRegistros, &tot.TotalMetas,
		&tot.PIA, &tot.Modificaciones, &tot.PIM, &tot.Certificado, &tot.CompromisoAnual,
		&tot.Compromiso, &tot.Devengado, &tot.Girado, &tot.Pagado,
		&tot.SaldoPIM_CE, &tot.SaldoCE_CA, &tot.SaldoCA_C, &tot.SaldoC_D, &tot.SaldoD_G, &tot.SaldoPIM_D,
	)
	if err != nil {
		return nil, fmt.Errorf("error calculando totales de presupuesto: %w", err)
	}
	tot.PIA = presupuesto.Redondear2(tot.PIA)
	tot.Modificaciones = presupuesto.Redondear2(tot.Modificaciones)
	tot.PIM = presupuesto.Redondear2(tot.PIM)
	tot.Certificado = presupuesto.Redondear2(tot.Certificado)
	tot.CompromisoAnual = presupuesto.Redondear2(tot.CompromisoAnual)
	tot.Compromiso = presupuesto.Redondear2(tot.Compromiso)
	tot.Devengado = presupuesto.Redondear2(tot.Devengado)
	tot.Girado = presupuesto.Redondear2(tot.Girado)
	tot.Pagado = presupuesto.Redondear2(tot.Pagado)
	tot.SaldoPIM_CE = presupuesto.Redondear2(tot.SaldoPIM_CE)
	tot.SaldoCE_CA = presupuesto.Redondear2(tot.SaldoCE_CA)
	tot.SaldoCA_C = presupuesto.Redondear2(tot.SaldoCA_C)
	tot.SaldoC_D = presupuesto.Redondear2(tot.SaldoC_D)
	tot.SaldoD_G = presupuesto.Redondear2(tot.SaldoD_G)
	tot.SaldoPIM_D = presupuesto.Redondear2(tot.SaldoPIM_D)
	tot.AvancePIM = presupuesto.CalcularPorcentaje(tot.Devengado, tot.PIM)
	tot.PorcentajeLibreDisp = presupuesto.CalcularPorcentaje(tot.SaldoPIM_CE, tot.PIM)
	res.Totales = tot

	// 2. Ejecutar consulta según modo de agrupación
	switch modo {
	case "meta":
		res.TotalRegistros = tot.TotalMetas
		res.TotalPaginas = (res.TotalRegistros + f.PorPagina - 1) / f.PorPagina
		if res.TotalPaginas == 0 {
			res.TotalPaginas = 1
		}

		limitClause := ""
		queryArgs := append([]interface{}{}, args...)
		if !sinPaginar {
			offset := (f.Pagina - 1) * f.PorPagina
			limitClause = "LIMIT ? OFFSET ?"
			queryArgs = append(queryArgs, f.PorPagina, offset)
		}

		qMeta := fmt.Sprintf(`
			SELECT
				MAX(ano_eje),
				sec_func,
				MAX(meta),
				MAX(cod_programa), MAX(desc_programa),
				MAX(cod_prod_proy), MAX(desc_prod_proy),
				MAX(cod_act_obra), MAX(desc_act_obra),
				MAX(cod_funcion), MAX(desc_funcion),
				MAX(cod_finalidad), MAX(desc_finalidad),
				MAX(desc_unidad_medida),
				MAX(cant_meta_anual),
				MAX(avan_fisico_anual),
				COUNT(*),
				GROUP_CONCAT(DISTINCT rubro),
				COALESCE(SUM(pia), 0),
				COALESCE(SUM(modificaciones), 0),
				COALESCE(SUM(pim), 0),
				COALESCE(SUM(certificado), 0),
				COALESCE(SUM(compromiso_anual), 0),
				COALESCE(SUM(compromiso), 0),
				COALESCE(SUM(devengado), 0),
				COALESCE(SUM(girado), 0),
				COALESCE(SUM(pagado), 0),
				COALESCE(SUM(saldo_pim_ce), 0),
				COALESCE(SUM(saldo_ce_ca), 0),
				COALESCE(SUM(saldo_ca_c), 0),
				COALESCE(SUM(saldo_c_d), 0),
				COALESCE(SUM(saldo_d_g), 0),
				COALESCE(SUM(saldo_pim_d), 0)
			FROM presupuesto_gastos
			%s
			GROUP BY sec_func
			ORDER BY CAST(sec_func AS INTEGER) ASC, sec_func ASC
			%s
		`, where, limitClause)

		rows, err := r.db.QueryContext(ctx, qMeta, queryArgs...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			it := &presupuesto.FilaAgrupadaMeta{}
			if err := rows.Scan(
				&it.AnoEje, &it.SecFunc, &it.Meta,
				&it.CodPrograma, &it.DescPrograma,
				&it.CodProdProy, &it.DescProdProy,
				&it.CodActObra, &it.DescActObra,
				&it.CodFuncion, &it.DescFuncion,
				&it.CodFinalidad, &it.DescFinalidad,
				&it.DescUnidadMedida, &it.CantMetaAnual, &it.AvanFisicoAnual,
				&it.TotalClasificadores, &it.RubrosTexto,
				&it.PIA, &it.Modificaciones, &it.PIM, &it.Certificado, &it.CompromisoAnual,
				&it.Compromiso, &it.Devengado, &it.Girado, &it.Pagado,
				&it.SaldoPIM_CE, &it.SaldoCE_CA, &it.SaldoCA_C, &it.SaldoC_D, &it.SaldoD_G, &it.SaldoPIM_D,
			); err != nil {
				return nil, err
			}
			it.PIA = presupuesto.Redondear2(it.PIA)
			it.Modificaciones = presupuesto.Redondear2(it.Modificaciones)
			it.PIM = presupuesto.Redondear2(it.PIM)
			it.Certificado = presupuesto.Redondear2(it.Certificado)
			it.CompromisoAnual = presupuesto.Redondear2(it.CompromisoAnual)
			it.Compromiso = presupuesto.Redondear2(it.Compromiso)
			it.Devengado = presupuesto.Redondear2(it.Devengado)
			it.Girado = presupuesto.Redondear2(it.Girado)
			it.Pagado = presupuesto.Redondear2(it.Pagado)
			it.SaldoPIM_CE = presupuesto.Redondear2(it.SaldoPIM_CE)
			it.SaldoCE_CA = presupuesto.Redondear2(it.SaldoCE_CA)
			it.SaldoCA_C = presupuesto.Redondear2(it.SaldoCA_C)
			it.SaldoC_D = presupuesto.Redondear2(it.SaldoC_D)
			it.SaldoD_G = presupuesto.Redondear2(it.SaldoD_G)
			it.SaldoPIM_D = presupuesto.Redondear2(it.SaldoPIM_D)
			it.AvancePIM = presupuesto.CalcularPorcentaje(it.Devengado, it.PIM)
			res.ItemsMeta = append(res.ItemsMeta, it)
		}

	case "programa":
		qCountProg := fmt.Sprintf(`
			SELECT COUNT(*) FROM (
				SELECT 1 FROM presupuesto_gastos %s
				GROUP BY cod_programa, cod_prod_proy, cod_act_obra
			)
		`, where)
		_ = r.db.QueryRowContext(ctx, qCountProg, args...).Scan(&res.TotalRegistros)
		res.TotalPaginas = (res.TotalRegistros + f.PorPagina - 1) / f.PorPagina
		if res.TotalPaginas == 0 {
			res.TotalPaginas = 1
		}

		limitClause := ""
		queryArgs := append([]interface{}{}, args...)
		if !sinPaginar {
			offset := (f.Pagina - 1) * f.PorPagina
			limitClause = "LIMIT ? OFFSET ?"
			queryArgs = append(queryArgs, f.PorPagina, offset)
		}

		qProg := fmt.Sprintf(`
			SELECT
				MAX(ano_eje),
				cod_programa, MAX(desc_programa),
				MAX(cod_tipo_prod), MAX(desc_tipo_prod),
				cod_prod_proy, MAX(desc_prod_proy),
				MAX(cod_tipo_act), MAX(desc_tipo_act),
				cod_act_obra, MAX(desc_act_obra),
				COUNT(DISTINCT sec_func),
				COUNT(*),
				COALESCE(SUM(pia), 0),
				COALESCE(SUM(modificaciones), 0),
				COALESCE(SUM(pim), 0),
				COALESCE(SUM(certificado), 0),
				COALESCE(SUM(compromiso_anual), 0),
				COALESCE(SUM(compromiso), 0),
				COALESCE(SUM(devengado), 0),
				COALESCE(SUM(girado), 0),
				COALESCE(SUM(pagado), 0),
				COALESCE(SUM(saldo_pim_ce), 0),
				COALESCE(SUM(saldo_ce_ca), 0),
				COALESCE(SUM(saldo_ca_c), 0),
				COALESCE(SUM(saldo_c_d), 0),
				COALESCE(SUM(saldo_d_g), 0),
				COALESCE(SUM(saldo_pim_d), 0)
			FROM presupuesto_gastos
			%s
			GROUP BY cod_programa, cod_prod_proy, cod_act_obra
			ORDER BY cod_programa ASC, cod_prod_proy ASC, cod_act_obra ASC
			%s
		`, where, limitClause)

		rows, err := r.db.QueryContext(ctx, qProg, queryArgs...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			it := &presupuesto.FilaAgrupadaPrograma{}
			if err := rows.Scan(
				&it.AnoEje,
				&it.CodPrograma, &it.DescPrograma,
				&it.CodTipoProd, &it.DescTipoProd,
				&it.CodProdProy, &it.DescProdProy,
				&it.CodTipoAct, &it.DescTipoAct,
				&it.CodActObra, &it.DescActObra,
				&it.TotalMetas, &it.TotalClasificadores,
				&it.PIA, &it.Modificaciones, &it.PIM, &it.Certificado, &it.CompromisoAnual,
				&it.Compromiso, &it.Devengado, &it.Girado, &it.Pagado,
				&it.SaldoPIM_CE, &it.SaldoCE_CA, &it.SaldoCA_C, &it.SaldoC_D, &it.SaldoD_G, &it.SaldoPIM_D,
			); err != nil {
				return nil, err
			}
			it.PIA = presupuesto.Redondear2(it.PIA)
			it.Modificaciones = presupuesto.Redondear2(it.Modificaciones)
			it.PIM = presupuesto.Redondear2(it.PIM)
			it.Certificado = presupuesto.Redondear2(it.Certificado)
			it.CompromisoAnual = presupuesto.Redondear2(it.CompromisoAnual)
			it.Compromiso = presupuesto.Redondear2(it.Compromiso)
			it.Devengado = presupuesto.Redondear2(it.Devengado)
			it.Girado = presupuesto.Redondear2(it.Girado)
			it.Pagado = presupuesto.Redondear2(it.Pagado)
			it.SaldoPIM_CE = presupuesto.Redondear2(it.SaldoPIM_CE)
			it.SaldoCE_CA = presupuesto.Redondear2(it.SaldoCE_CA)
			it.SaldoCA_C = presupuesto.Redondear2(it.SaldoCA_C)
			it.SaldoC_D = presupuesto.Redondear2(it.SaldoC_D)
			it.SaldoD_G = presupuesto.Redondear2(it.SaldoD_G)
			it.SaldoPIM_D = presupuesto.Redondear2(it.SaldoPIM_D)
			it.AvancePIM = presupuesto.CalcularPorcentaje(it.Devengado, it.PIM)
			res.ItemsPrograma = append(res.ItemsPrograma, it)
		}

	default: // "detalle"
		res.TotalRegistros = tot.TotalRegistros
		res.TotalPaginas = (res.TotalRegistros + f.PorPagina - 1) / f.PorPagina
		if res.TotalPaginas == 0 {
			res.TotalPaginas = 1
		}

		limitClause := ""
		queryArgs := append([]interface{}{}, args...)
		if !sinPaginar {
			offset := (f.Pagina - 1) * f.PorPagina
			limitClause = "LIMIT ? OFFSET ?"
			queryArgs = append(queryArgs, f.PorPagina, offset)
		}

		qDet := fmt.Sprintf(`
			SELECT
				id, ano_eje, departamento, provincia, pliego, sec_ejec,
				cod_programa, desc_programa,
				cod_tipo_prod, desc_tipo_prod,
				cod_prod_proy, desc_prod_proy,
				cod_tipo_act, desc_tipo_act,
				cod_act_obra, desc_act_obra,
				cod_funcion, desc_funcion,
				cod_division_fn, desc_division_fn,
				cod_grupo_fn, desc_grupo_fn,
				meta, cod_finalidad, desc_finalidad,
				cod_unidad_medida, desc_unidad_medida,
				cant_meta_anual, cant_meta_sem, avan_fisico_anual, avan_fisico_sem,
				sec_func, departamento_meta, provincia_meta, distrito_meta,
				cod_fuente_financ, desc_fuente_financ, rubro, nombre_rubro,
				cod_categoria, desc_categoria,
				cod_tipo_trans, desc_tipo_trans,
				cod_generica, generica, nombre_generica,
				cod_subgenerica, desc_subgenerica,
				cod_subgenerica_det, desc_subgenerica_det,
				cod_especifica, desc_especifica,
				cod_especifica_det, desc_especifica_det,
				clasificador,
				pia, modificaciones, pim, certificado, compromiso_anual,
				compromiso, devengado, girado, pagado,
				saldo_pim_ce, saldo_ce_ca, saldo_ca_c, saldo_c_d, saldo_d_g, saldo_pim_d
			FROM presupuesto_gastos
			%s
			ORDER BY CAST(sec_func AS INTEGER) ASC, rubro ASC, clasificador ASC
			%s
		`, where, limitClause)

		rows, err := r.db.QueryContext(ctx, qDet, queryArgs...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			reg, err := scanRegistroPresupuesto(rows)
			if err != nil {
				return nil, err
			}
			res.ItemsDetalle = append(res.ItemsDetalle, reg)
		}
	}

	if res.TotalRegistros > 0 {
		res.Desde = (f.Pagina-1)*f.PorPagina + 1
		res.Hasta = res.Desde + f.PorPagina - 1
		if res.Hasta > res.TotalRegistros {
			res.Hasta = res.TotalRegistros
		}
		if f.Pagina > 1 {
			res.TienePrev = true
			res.PrevPagina = f.Pagina - 1
		}
		if f.Pagina < res.TotalPaginas {
			res.TieneNext = true
			res.NextPagina = f.Pagina + 1
		}
	}

	return res, nil
}

// ObtenerRegistroPresupuestoPorID recupera una fila presupuestal específica por su ID para el modal de ficha completa
func (r *Repository) ObtenerRegistroPresupuestoPorID(ctx context.Context, id int64) (*presupuesto.RegistroPresupuesto, error) {
	q := `
		SELECT
			id, ano_eje, departamento, provincia, pliego, sec_ejec,
			cod_programa, desc_programa,
			cod_tipo_prod, desc_tipo_prod,
			cod_prod_proy, desc_prod_proy,
			cod_tipo_act, desc_tipo_act,
			cod_act_obra, desc_act_obra,
			cod_funcion, desc_funcion,
			cod_division_fn, desc_division_fn,
			cod_grupo_fn, desc_grupo_fn,
			meta, cod_finalidad, desc_finalidad,
			cod_unidad_medida, desc_unidad_medida,
			cant_meta_anual, cant_meta_sem, avan_fisico_anual, avan_fisico_sem,
			sec_func, departamento_meta, provincia_meta, distrito_meta,
			cod_fuente_financ, desc_fuente_financ, rubro, nombre_rubro,
			cod_categoria, desc_categoria,
			cod_tipo_trans, desc_tipo_trans,
			cod_generica, generica, nombre_generica,
			cod_subgenerica, desc_subgenerica,
			cod_subgenerica_det, desc_subgenerica_det,
			cod_especifica, desc_especifica,
			cod_especifica_det, desc_especifica_det,
			clasificador,
			pia, modificaciones, pim, certificado, compromiso_anual,
			compromiso, devengado, girado, pagado,
			saldo_pim_ce, saldo_ce_ca, saldo_ca_c, saldo_c_d, saldo_d_g, saldo_pim_d
		FROM presupuesto_gastos
		WHERE id = ?
	`
	row := r.db.QueryRowContext(ctx, q, id)
	return scanRegistroPresupuesto(row)
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanRegistroPresupuesto(s rowScanner) (*presupuesto.RegistroPresupuesto, error) {
	reg := &presupuesto.RegistroPresupuesto{}
	err := s.Scan(
		&reg.ID, &reg.AnoEje, &reg.Departamento, &reg.Provincia, &reg.Pliego, &reg.SecEjec,
		&reg.CodPrograma, &reg.DescPrograma,
		&reg.CodTipoProd, &reg.DescTipoProd,
		&reg.CodProdProy, &reg.DescProdProy,
		&reg.CodTipoAct, &reg.DescTipoAct,
		&reg.CodActObra, &reg.DescActObra,
		&reg.CodFuncion, &reg.DescFuncion,
		&reg.CodDivisionFn, &reg.DescDivisionFn,
		&reg.CodGrupoFn, &reg.DescGrupoFn,
		&reg.Meta, &reg.CodFinalidad, &reg.DescFinalidad,
		&reg.CodUnidadMedida, &reg.DescUnidadMedida,
		&reg.CantMetaAnual, &reg.CantMetaSem, &reg.AvanFisicoAnual, &reg.AvanFisicoSem,
		&reg.SecFunc, &reg.DepartamentoMeta, &reg.ProvinciaMeta, &reg.DistritoMeta,
		&reg.CodFuenteFinanc, &reg.DescFuenteFinanc, &reg.Rubro, &reg.NombreRubro,
		&reg.CodCategoria, &reg.DescCategoria,
		&reg.CodTipoTrans, &reg.DescTipoTrans,
		&reg.CodGenerica, &reg.Generica, &reg.NombreGenerica,
		&reg.CodSubgenerica, &reg.DescSubgenerica,
		&reg.CodSubgenericaDet, &reg.DescSubgenericaDet,
		&reg.CodEspecifica, &reg.DescEspecifica,
		&reg.CodEspecificaDet, &reg.DescEspecificaDet,
		&reg.Clasificador,
		&reg.PIA, &reg.Modificaciones, &reg.PIM, &reg.Certificado, &reg.CompromisoAnual,
		&reg.Compromiso, &reg.Devengado, &reg.Girado, &reg.Pagado,
		&reg.SaldoPIM_CE, &reg.SaldoCE_CA, &reg.SaldoCA_C, &reg.SaldoC_D, &reg.SaldoD_G, &reg.SaldoPIM_D,
	)
	if err != nil {
		return nil, err
	}
	reg.AvancePIM = presupuesto.CalcularPorcentaje(reg.Devengado, reg.PIM)
	return reg, nil
}
