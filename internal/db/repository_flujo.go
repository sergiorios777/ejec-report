package db

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// ItemIngresoFlujo representa un registro desagregado de ingreso por mes y categoría
type ItemIngresoFlujo struct {
	Rubro        string
	TipoRecurso  string
	NombreRubro  string
	Categoria    string // "corriente", "capital", "deuda"
	Mes          int
	Monto        float64
	EsProyectado bool
	TipoIngreso  string // "A", "I", "S"
}

// ItemGastoFlujo representa un registro desagregado de gasto por mes y categoría
type ItemGastoFlujo struct {
	Rubro       string
	TipoRecurso string
	NombreRubro string
	Categoria   string // "corriente", "capital", "deuda"
	Mes         int
	Monto       float64
	Fase        string
}

// ConsultarIngresosParaFlujo obtiene los ingresos agrupados por Rubro, TR, Categoría y Mes (filtrable por fuente)
func (r *Repository) ConsultarIngresosParaFlujo(
	ctx context.Context,
	anoEje, rubro, tipoRecurso, categoria string,
	fuenteOpt ...string,
) ([]*ItemIngresoFlujo, error) {
	// Mapa auxiliar para nombres de rubros oficiales
	mapaNombresRubro := r.obtenerMapaNombresRubro(ctx)

	var items []*ItemIngresoFlujo

	// Consultamos de ingresos_municipales
	baseWhere := "WHERE 1=1"
	var args []interface{}
	if anoEje != "" && anoEje != "todos" {
		baseWhere += " AND ano_eje = ?"
		args = append(args, anoEje)
	}
	if rubro != "" && rubro != "todos" {
		baseWhere += " AND rubro = ?"
		args = append(args, rubro)
	}
	if tipoRecurso != "" && tipoRecurso != "todos" {
		baseWhere += " AND tipo_recurso = ?"
		args = append(args, tipoRecurso)
	}

	fuente := ""
	if len(fuenteOpt) > 0 {
		fuente = strings.TrimSpace(strings.ToLower(fuenteOpt[0]))
	}
	if fuente != "" && fuente != "todos" {
		baseWhere += " AND fuente = ?"
		args = append(args, fuente)
	}
	if len(fuenteOpt) > 1 && strings.EqualFold(strings.TrimSpace(fuenteOpt[1]), "solo_ax") {
		baseWhere += " AND COALESCE(NULLIF(grupo_estado, ''), 'AX') = 'AX'"
	}

	query := fmt.Sprintf(`
		SELECT 
			rubro, tipo_recurso, mes, tipo_ingreso,
			monto_corriente, monto_capital, monto_deuda,
			es_proyectado
		FROM ingresos_municipales
		%s
		ORDER BY rubro, tipo_recurso, mes
	`, baseWhere)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando ingresos para flujo: %w", err)
	}
	defer rows.Close()

	catFiltro := strings.ToLower(strings.TrimSpace(categoria))

	for rows.Next() {
		var rb, tr, tipoIng string
		var mes int
		var mCte, mCap, mDeuda float64
		var esProy int
		if err := rows.Scan(&rb, &tr, &mes, &tipoIng, &mCte, &mCap, &mDeuda, &esProy); err != nil {
			return nil, err
		}

		nombreRb := mapaNombresRubro[rb]
		if nombreRb == "" {
			nombreRb = fmt.Sprintf("Rubro %s", rb)
		}

		isProy := (esProy == 1)

		// Dividir según categoría solicitada
		if (catFiltro == "" || catFiltro == "todos" || catFiltro == "corriente") && mCte != 0 {
			items = append(items, &ItemIngresoFlujo{
				Rubro:        rb,
				TipoRecurso:  tr,
				NombreRubro:  nombreRb,
				Categoria:    "corriente",
				Mes:          mes,
				Monto:        mCte,
				EsProyectado: isProy,
				TipoIngreso:  tipoIng,
			})
		}
		if (catFiltro == "" || catFiltro == "todos" || catFiltro == "capital") && mCap != 0 {
			items = append(items, &ItemIngresoFlujo{
				Rubro:        rb,
				TipoRecurso:  tr,
				NombreRubro:  nombreRb,
				Categoria:    "capital",
				Mes:          mes,
				Monto:        mCap,
				EsProyectado: isProy,
				TipoIngreso:  tipoIng,
			})
		}
		if (catFiltro == "" || catFiltro == "todos" || catFiltro == "deuda") && mDeuda != 0 {
			items = append(items, &ItemIngresoFlujo{
				Rubro:        rb,
				TipoRecurso:  tr,
				NombreRubro:  nombreRb,
				Categoria:    "deuda",
				Mes:          mes,
				Monto:        mDeuda,
				EsProyectado: isProy,
				TipoIngreso:  tipoIng,
			})
		}
	}

	return items, nil
}

// ConsultarGastosParaFlujo obtiene los gastos agrupados por Rubro, TR, Categoría y Mes según la fase seleccionada
func (r *Repository) ConsultarGastosParaFlujo(
	ctx context.Context,
	anoEje, rubro, tipoRecurso, categoria, fase string,
	alcanceOpt ...string,
) ([]*ItemGastoFlujo, error) {
	mapaNombresRubro := r.obtenerMapaNombresRubro(ctx)

	faseLimpia := strings.ToUpper(strings.TrimSpace(fase))
	if faseLimpia != "D" && faseLimpia != "G" {
		faseLimpia = "G" // Default: Girado
	}

	baseWhere := "WHERE fase = ?"
	args := []interface{}{faseLimpia}

	if anoEje != "" && anoEje != "todos" {
		baseWhere += " AND ano_eje = ?"
		args = append(args, anoEje)
	}
	if rubro != "" && rubro != "todos" {
		baseWhere += " AND rubro = ?"
		args = append(args, rubro)
	}
	if tipoRecurso != "" && tipoRecurso != "todos" {
		baseWhere += " AND tipo_recurso = ?"
		args = append(args, tipoRecurso)
	}
	catFiltro := strings.ToLower(strings.TrimSpace(categoria))
	if catFiltro != "" && catFiltro != "todos" {
		baseWhere += " AND categoria = ?"
		args = append(args, catFiltro)
	}
	if len(alcanceOpt) > 0 && strings.EqualFold(strings.TrimSpace(alcanceOpt[0]), "solo_ax") {
		baseWhere += " AND COALESCE(NULLIF(grupo_estado, ''), 'AX') = 'AX'"
	}

	query := fmt.Sprintf(`
		SELECT 
			rubro, tipo_recurso, categoria, mes, COALESCE(SUM(monto), 0)
		FROM gastos_mensuales
		%s
		GROUP BY rubro, tipo_recurso, categoria, mes
		ORDER BY rubro, tipo_recurso, categoria, mes
	`, baseWhere)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error consultando gastos para flujo: %w", err)
	}
	defer rows.Close()

	var items []*ItemGastoFlujo
	for rows.Next() {
		var rb, tr, cat string
		var mes int
		var monto float64
		if err := rows.Scan(&rb, &tr, &cat, &mes, &monto); err != nil {
			return nil, err
		}
		nombreRb := mapaNombresRubro[rb]
		if nombreRb == "" {
			nombreRb = fmt.Sprintf("Rubro %s", rb)
		}
		items = append(items, &ItemGastoFlujo{
			Rubro:       rb,
			TipoRecurso: tr,
			NombreRubro: nombreRb,
			Categoria:   cat,
			Mes:         mes,
			Monto:       monto,
			Fase:        faseLimpia,
		})
	}

	return items, nil
}

// ObtenerAnosFlujo retorna la lista combinada y ordenada de años presentes en ingresos o gastos
func (r *Repository) ObtenerAnosFlujo(ctx context.Context) ([]string, error) {
	query := `
		SELECT DISTINCT ano_eje FROM (
			SELECT ano_eje FROM ingresos_municipales WHERE ano_eje != ''
			UNION
			SELECT ano_eje FROM gastos_mensuales WHERE ano_eje != ''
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
	if len(anos) == 0 {
		anos = []string{"2026"}
	}
	return anos, nil
}

// ObtenerRubrosYTiposRecursoFlujo retorna los rubros y tipos de recursos disponibles para el año
func (r *Repository) ObtenerRubrosYTiposRecursoFlujo(ctx context.Context, anoEje string) ([]string, []string, error) {
	where := "WHERE 1=1"
	var args []interface{}
	if anoEje != "" && anoEje != "todos" {
		where += " AND ano_eje = ?"
		args = append(args, anoEje)
	}

	query := fmt.Sprintf(`
		SELECT DISTINCT rubro, tipo_recurso FROM ingresos_municipales %s
		UNION
		SELECT DISTINCT rubro, tipo_recurso FROM gastos_mensuales %s
		ORDER BY rubro, tipo_recurso
	`, where, where)

	allArgs := append(args, args...)
	rows, err := r.db.QueryContext(ctx, query, allArgs...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	rubroSet := make(map[string]bool)
	trSet := make(map[string]bool)

	for rows.Next() {
		var rb, tr string
		if err := rows.Scan(&rb, &tr); err == nil {
			if rb != "" {
				rubroSet[rb] = true
			}
			if tr != "" {
				trSet[tr] = true
			}
		}
	}

	var rubros []string
	for rb := range rubroSet {
		rubros = append(rubros, rb)
	}
	sort.Strings(rubros)

	var trs []string
	for tr := range trSet {
		trs = append(trs, tr)
	}
	sort.Strings(trs)

	return rubros, trs, nil
}

func (r *Repository) obtenerMapaNombresRubro(ctx context.Context) map[string]string {
	mapa := make(map[string]string)
	rows, err := r.db.QueryContext(ctx, "SELECT DISTINCT rubro, nombre_rubro FROM catalogo_recursos_mef")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var rb, nom string
			if err := rows.Scan(&rb, &nom); err == nil && rb != "" {
				mapa[rb] = nom
			}
		}
	}
	return mapa
}
