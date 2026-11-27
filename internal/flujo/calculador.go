package flujo

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"ejec-report/internal/db"
)

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

var nombresMeses = []string{"", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Setiembre", "Octubre", "Noviembre", "Diciembre"}

// ConstruirMatrizFlujo consolida los ingresos y gastos en las 4 secciones y genera las alertas
func ConstruirMatrizFlujo(
	ingresos []*db.ItemIngresoFlujo,
	gastos []*db.ItemGastoFlujo,
	filtro FiltroFlujo,
) *MatrizFlujoResponse {
	mesLimite := filtro.MesLimite
	if mesLimite < 1 || mesLimite > 12 {
		mesLimite = 12
	}

	faseDesc := "Girado (G)"
	if strings.ToUpper(filtro.FaseGasto) == "D" {
		faseDesc = "Devengado (D)"
	}

	fuenteIng := strings.ToLower(strings.TrimSpace(filtro.FuenteIngreso))
	if fuenteIng == "" {
		fuenteIng = "propia"
	}
	fuenteDesc := "Propia"
	if fuenteIng == "formato_b" {
		fuenteDesc = "Formato B (SIAF)"
	}

	// 1. Estructura para acumular liquidez inicial (Saldo de balance 'S') y montos mensuales
	type keyRow struct {
		categoria   string
		rubro       string
		tipoRecurso string
	}

	nombresRubro := make(map[string]string)
	keysMap := make(map[keyRow]bool)

	// Ingresos mensuales y proyectados
	ingresosMap := make(map[keyRow]*[12]float64)
	proyectadoMap := make(map[keyRow]*[12]bool)
	liquidezInicialMap := make(map[keyRow]float64)
	var totalLiquidezInicial float64

	for _, it := range ingresos {
		k := keyRow{categoria: it.Categoria, rubro: it.Rubro, tipoRecurso: it.TipoRecurso}
		keysMap[k] = true
		if it.NombreRubro != "" {
			nombresRubro[it.Rubro] = it.NombreRubro
		}

		if it.TipoIngreso == "S" {
			// Saldo de balance se considera liquidez inicial
			liquidezInicialMap[k] = round2(liquidezInicialMap[k] + it.Monto)
			totalLiquidezInicial = round2(totalLiquidezInicial + it.Monto)
		} else {
			// Ingresos de operación mensual (A e I)
			if it.Mes >= 1 && it.Mes <= 12 {
				idx := it.Mes - 1
				if ingresosMap[k] == nil {
					ingresosMap[k] = &[12]float64{}
				}
				ingresosMap[k][idx] = round2(ingresosMap[k][idx] + it.Monto)

				if it.EsProyectado {
					if proyectadoMap[k] == nil {
						proyectadoMap[k] = &[12]bool{}
					}
					proyectadoMap[k][idx] = true
				}
			}
		}
	}

	// Gastos mensuales
	gastosMap := make(map[keyRow]*[12]float64)
	for _, it := range gastos {
		k := keyRow{categoria: it.Categoria, rubro: it.Rubro, tipoRecurso: it.TipoRecurso}
		keysMap[k] = true
		if it.NombreRubro != "" && nombresRubro[it.Rubro] == "" {
			nombresRubro[it.Rubro] = it.NombreRubro
		}

		if it.Mes >= 1 && it.Mes <= 12 {
			idx := it.Mes - 1
			if gastosMap[k] == nil {
				gastosMap[k] = &[12]float64{}
			}
			gastosMap[k][idx] = round2(gastosMap[k][idx] + it.Monto)
		}
	}

	// Orden canónico de categorías
	ordenCategorias := []string{"corriente", "capital", "deuda"}
	categoriaTitulo := map[string]string{
		"corriente": "Gasto Corriente",
		"capital":   "Gasto de Capital",
		"deuda":     "Servicio de la Deuda",
	}

	// Obtener lista ordenada de claves
	var sortedKeys []keyRow
	for k := range keysMap {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Slice(sortedKeys, func(i, j int) bool {
		catRank := func(c string) int {
			switch c {
			case "corriente":
				return 1
			case "capital":
				return 2
			case "deuda":
				return 3
			default:
				return 4
			}
		}
		if catRank(sortedKeys[i].categoria) != catRank(sortedKeys[j].categoria) {
			return catRank(sortedKeys[i].categoria) < catRank(sortedKeys[j].categoria)
		}
		if sortedKeys[i].rubro != sortedKeys[j].rubro {
			return sortedKeys[i].rubro < sortedKeys[j].rubro
		}
		return sortedKeys[i].tipoRecurso < sortedKeys[j].tipoRecurso
	})

	// 2. Construcción de los 4 Bloques
	bloqueIng := &BloqueFlujo{ID: "ingresos", Titulo: "Sección 1. Ingresos", Subtitulo: fmt.Sprintf("Ingresos de operación (Fuente: %s) por Categoría, Rubro y Tipo de Recurso", fuenteDesc)}
	bloqueGas := &BloqueFlujo{ID: "gastos", Titulo: "Sección 2. Gastos", Subtitulo: fmt.Sprintf("Gastos ejecutados (Fase %s) por Categoría, Rubro y Tipo de Recurso", faseDesc)}
	bloqueSal := &BloqueFlujo{ID: "saldos", Titulo: "Sección 3. Saldos Mensuales", Subtitulo: "Resultado mensual (Ingresos menos Gastos)"}
	bloqueFlu := &BloqueFlujo{ID: "flujo", Titulo: "Sección 4. Flujo Acumulado", Subtitulo: "Liquidez acumulada progresiva incorporando Saldo de Balance inicial"}

	var alertas []*AlertaFlujo

	// Agruparemos por Categoría y Rubro para insertar subtotales
	for _, cat := range ordenCategorias {
		// Filtrar claves para esta categoría
		var catKeys []keyRow
		for _, k := range sortedKeys {
			if k.categoria == cat {
				catKeys = append(catKeys, k)
			}
		}
		if len(catKeys) == 0 {
			continue
		}

		// Agrupar por rubro dentro de la categoría
		rubrosEnCat := make(map[string][]keyRow)
		var rubrosOrdenados []string
		for _, k := range catKeys {
			if len(rubrosEnCat[k.rubro]) == 0 {
				rubrosOrdenados = append(rubrosOrdenados, k.rubro)
			}
			rubrosEnCat[k.rubro] = append(rubrosEnCat[k.rubro], k)
		}

		var subtotalCatIng [12]float64
		var subtotalCatGas [12]float64
		var subtotalCatSal [12]float64
		var liqCat float64

		for _, rb := range rubrosOrdenados {
			rowsInRb := rubrosEnCat[rb]
			var subtotalRbIng [12]float64
			var subtotalRbGas [12]float64
			var subtotalRbSal [12]float64
			var liqRb float64

			for _, k := range rowsInRb {
				nomRb := nombresRubro[k.rubro]
				liqRow := liquidezInicialMap[k]
				liqRb = round2(liqRb + liqRow)

				// Fila Ingresos
				fIng := &FilaFlujo{
					Categoria:   k.categoria,
					Rubro:       k.rubro,
					TipoRecurso: k.tipoRecurso,
					NombreRubro: nomRb,
				}
				if m, ok := ingresosMap[k]; ok {
					fIng.Meses = *m
				}
				if p, ok := proyectadoMap[k]; ok {
					fIng.EsProyectado = *p
				}
				for m := 0; m < 12; m++ {
					fIng.Total = round2(fIng.Total + fIng.Meses[m])
					subtotalRbIng[m] = round2(subtotalRbIng[m] + fIng.Meses[m])
				}
				bloqueIng.Filas = append(bloqueIng.Filas, fIng)

				// Fila Gastos
				fGas := &FilaFlujo{
					Categoria:   k.categoria,
					Rubro:       k.rubro,
					TipoRecurso: k.tipoRecurso,
					NombreRubro: nomRb,
				}
				if m, ok := gastosMap[k]; ok {
					fGas.Meses = *m
				}
				for m := 0; m < 12; m++ {
					fGas.Total = round2(fGas.Total + fGas.Meses[m])
					subtotalRbGas[m] = round2(subtotalRbGas[m] + fGas.Meses[m])
				}
				bloqueGas.Filas = append(bloqueGas.Filas, fGas)

				// Fila Saldos (Ingreso - Gasto)
				fSal := &FilaFlujo{
					Categoria:   k.categoria,
					Rubro:       k.rubro,
					TipoRecurso: k.tipoRecurso,
					NombreRubro: nomRb,
				}
				for m := 0; m < 12; m++ {
					fSal.Meses[m] = round2(fIng.Meses[m] - fGas.Meses[m])
					fSal.Total = round2(fSal.Total + fSal.Meses[m])
					subtotalRbSal[m] = round2(subtotalRbSal[m] + fSal.Meses[m])
				}
				bloqueSal.Filas = append(bloqueSal.Filas, fSal)

				// Fila Flujo Acumulado
				fFlu := &FilaFlujo{
					Categoria:   k.categoria,
					Rubro:       k.rubro,
					TipoRecurso: k.tipoRecurso,
					NombreRubro: nomRb,
				}
				flujoAcum := liqRow
				ingAcumFila := liqRow
				gasAcumFila := 0.0

				for m := 0; m < 12; m++ {
					flujoAcum = round2(flujoAcum + fSal.Meses[m])
					fFlu.Meses[m] = flujoAcum

					ingAcumFila = round2(ingAcumFila + fIng.Meses[m])
					gasAcumFila = round2(gasAcumFila + fGas.Meses[m])

					// Evaluación de Alerta (si mes <= mesLimite)
					if (m + 1) <= mesLimite {
						if gasAcumFila > ingAcumFila {
							deficit := round2(gasAcumFila - ingAcumFila)
							alertas = append(alertas, &AlertaFlujo{
								Mes:              m + 1,
								NombreMes:        nombresMeses[m+1],
								Rubro:            k.rubro,
								TipoRecurso:      k.tipoRecurso,
								Categoria:        k.categoria,
								IngresoAcumulado: ingAcumFila,
								GastoAcumulado:   gasAcumFila,
								Deficit:          deficit,
							})
						}
					}
				}
				// Total del flujo acumulado es el saldo acumulado en el mes límite
				if mesLimite >= 1 && mesLimite <= 12 {
					fFlu.Total = fFlu.Meses[mesLimite-1]
				} else {
					fFlu.Total = fFlu.Meses[11]
				}
				bloqueFlu.Filas = append(bloqueFlu.Filas, fFlu)
			}

			// Subtotal por Rubro (si tiene más de 1 TR)
			if len(rowsInRb) > 1 {
				nomRb := nombresRubro[rb]
				titSub := fmt.Sprintf("Subtotal Rubro %s - %s", rb, nomRb)

				subIng := &FilaFlujo{EsSubtotal: true, TituloFila: titSub, Categoria: cat, Rubro: rb}
				subGas := &FilaFlujo{EsSubtotal: true, TituloFila: titSub, Categoria: cat, Rubro: rb}
				subSal := &FilaFlujo{EsSubtotal: true, TituloFila: titSub, Categoria: cat, Rubro: rb}
				subFlu := &FilaFlujo{EsSubtotal: true, TituloFila: titSub, Categoria: cat, Rubro: rb}

				acumRbFlu := liqRb
				for m := 0; m < 12; m++ {
					subIng.Meses[m] = subtotalRbIng[m]
					subIng.Total = round2(subIng.Total + subtotalRbIng[m])

					subGas.Meses[m] = subtotalRbGas[m]
					subGas.Total = round2(subGas.Total + subtotalRbGas[m])

					subSal.Meses[m] = subtotalRbSal[m]
					subSal.Total = round2(subSal.Total + subtotalRbSal[m])

					acumRbFlu = round2(acumRbFlu + subtotalRbSal[m])
					subFlu.Meses[m] = acumRbFlu
				}
				if mesLimite >= 1 && mesLimite <= 12 {
					subFlu.Total = subFlu.Meses[mesLimite-1]
				} else {
					subFlu.Total = subFlu.Meses[11]
				}

				bloqueIng.Filas = append(bloqueIng.Filas, subIng)
				bloqueGas.Filas = append(bloqueGas.Filas, subGas)
				bloqueSal.Filas = append(bloqueSal.Filas, subSal)
				bloqueFlu.Filas = append(bloqueFlu.Filas, subFlu)
			}

			// Acumular a nivel Categoría
			liqCat = round2(liqCat + liqRb)
			for m := 0; m < 12; m++ {
				subtotalCatIng[m] = round2(subtotalCatIng[m] + subtotalRbIng[m])
				subtotalCatGas[m] = round2(subtotalCatGas[m] + subtotalRbGas[m])
				subtotalCatSal[m] = round2(subtotalCatSal[m] + subtotalRbSal[m])
			}
		}

		// Subtotal Categoría
		titCat := fmt.Sprintf("TOTAL %s", strings.ToUpper(categoriaTitulo[cat]))
		subCatIng := &FilaFlujo{EsSubtotal: true, TituloFila: titCat, Categoria: cat}
		subCatGas := &FilaFlujo{EsSubtotal: true, TituloFila: titCat, Categoria: cat}
		subCatSal := &FilaFlujo{EsSubtotal: true, TituloFila: titCat, Categoria: cat}
		subCatFlu := &FilaFlujo{EsSubtotal: true, TituloFila: titCat, Categoria: cat}

		acumCatFlu := liqCat
		for m := 0; m < 12; m++ {
			subCatIng.Meses[m] = subtotalCatIng[m]
			subCatIng.Total = round2(subCatIng.Total + subtotalCatIng[m])

			subCatGas.Meses[m] = subtotalCatGas[m]
			subCatGas.Total = round2(subCatGas.Total + subtotalCatGas[m])

			subCatSal.Meses[m] = subtotalCatSal[m]
			subCatSal.Total = round2(subCatSal.Total + subtotalCatSal[m])

			acumCatFlu = round2(acumCatFlu + subtotalCatSal[m])
			subCatFlu.Meses[m] = acumCatFlu

			// Acumular a Totales Generales de cada Bloque
			bloqueIng.Totales[m] = round2(bloqueIng.Totales[m] + subtotalCatIng[m])
			bloqueGas.Totales[m] = round2(bloqueGas.Totales[m] + subtotalCatGas[m])
			bloqueSal.Totales[m] = round2(bloqueSal.Totales[m] + subtotalCatSal[m])
		}
		if mesLimite >= 1 && mesLimite <= 12 {
			subCatFlu.Total = subCatFlu.Meses[mesLimite-1]
		} else {
			subCatFlu.Total = subCatFlu.Meses[11]
		}

		bloqueIng.Filas = append(bloqueIng.Filas, subCatIng)
		bloqueGas.Filas = append(bloqueGas.Filas, subCatGas)
		bloqueSal.Filas = append(bloqueSal.Filas, subCatSal)
		bloqueFlu.Filas = append(bloqueFlu.Filas, subCatFlu)
	}

	// 3. Totales Generales de los Bloques
	acumGenFlu := totalLiquidezInicial
	for m := 0; m < 12; m++ {
		bloqueIng.TotalGeneral = round2(bloqueIng.TotalGeneral + bloqueIng.Totales[m])
		bloqueGas.TotalGeneral = round2(bloqueGas.TotalGeneral + bloqueGas.Totales[m])
		bloqueSal.TotalGeneral = round2(bloqueSal.TotalGeneral + bloqueSal.Totales[m])

		acumGenFlu = round2(acumGenFlu + bloqueSal.Totales[m])
		bloqueFlu.Totales[m] = acumGenFlu
	}
	if mesLimite >= 1 && mesLimite <= 12 {
		bloqueFlu.TotalGeneral = bloqueFlu.Totales[mesLimite-1]
	} else {
		bloqueFlu.TotalGeneral = bloqueFlu.Totales[11]
	}

	// Ordenar alertas por Mes, Rubro, TR
	sort.Slice(alertas, func(i, j int) bool {
		if alertas[i].Mes != alertas[j].Mes {
			return alertas[i].Mes < alertas[j].Mes
		}
		if alertas[i].Rubro != alertas[j].Rubro {
			return alertas[i].Rubro < alertas[j].Rubro
		}
		return alertas[i].TipoRecurso < alertas[j].TipoRecurso
	})

	alcanceEst := strings.ToLower(strings.TrimSpace(filtro.AlcanceEstado))
	if alcanceEst != "solo_ax" {
		alcanceEst = "todos"
	}
	alcanceDesc := "Prospectivo (A, X, V, F)"
	if alcanceEst == "solo_ax" {
		alcanceDesc = "Solo Aprobados (A y X)"
	}

	return &MatrizFlujoResponse{
		AnoEje:             filtro.AnoEje,
		MesLimite:          mesLimite,
		FaseGasto:          filtro.FaseGasto,
		FaseDescripcion:    faseDesc,
		FuenteIngreso:      fuenteIng,
		FuenteDescripcion:  fuenteDesc,
		AlcanceEstado:      alcanceEst,
		AlcanceDescripcion: alcanceDesc,
		LiquidezInicial:    totalLiquidezInicial,
		Ingresos:           bloqueIng,
		Gastos:             bloqueGas,
		Saldos:             bloqueSal,
		FlujoAcumulado:     bloqueFlu,
		Alertas:            alertas,
	}
}
