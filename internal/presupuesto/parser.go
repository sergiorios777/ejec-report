package presupuesto

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Firma mágica de contenedores OLE2 / Microsoft Compound File Binary (.xls Excel 97-2003)
var ole2MagicBytes = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

// SepararCodigoDescripcion divide una cadena con formato "<codigo>.<descripcion>" por el primer punto
func SepararCodigoDescripcion(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ""
	}
	idx := strings.IndexByte(raw, '.')
	if idx == -1 {
		return raw, ""
	}
	cod := strings.TrimSpace(raw[:idx])
	desc := strings.TrimSpace(raw[idx+1:])
	return cod, desc
}

// NormalizarSecFunc formatea la secuencia funcional a 4 dígitos (ej. "1" -> "0001")
func NormalizarSecFunc(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if n, err := strconv.Atoi(raw); err == nil && n > 0 {
		return fmt.Sprintf("%04d", n)
	}
	return raw
}

// NormalizarRubro asegura que los códigos de rubro numéricos tengan 2 dígitos (ej. "7" -> "07")
func NormalizarRubro(cod string) string {
	cod = strings.TrimSpace(cod)
	if len(cod) == 1 && cod[0] >= '0' && cod[0] <= '9' {
		return "0" + cod
	}
	return cod
}

func parseMontoExcel(raw string) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "-" {
		return 0
	}
	raw = strings.ReplaceAll(raw, ",", "")
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0
	}
	return val
}

func getColVal(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func leerHojasXLSX(data []byte, nombreArchivo string) ([]hojaExtraida, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("no se pudo abrir el archivo Excel '%s': %w", nombreArchivo, err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("el archivo Excel no contiene hojas de cálculo")
	}

	var hojas []hojaExtraida
	for _, sh := range sheets {
		filas, err := f.GetRows(sh)
		if err != nil {
			continue
		}
		hojas = append(hojas, hojaExtraida{
			Nombre: sh,
			Filas:  filas,
		})
	}
	return hojas, nil
}

// ProcesarReporteGastoExcel lee el archivo Excel (.xls, .xlsx o .xlsm) del Reporte de Gastos de "Operaciones en Línea" del MEF
func ProcesarReporteGastoExcel(r io.Reader, nombreArchivo string) ([]*RegistroPresupuesto, *ResumenImportacionPresupuesto, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, nil, fmt.Errorf("error leyendo contenido del archivo '%s': %w", nombreArchivo, err)
	}
	if len(data) == 0 {
		return nil, nil, fmt.Errorf("el archivo '%s' está vacío", nombreArchivo)
	}

	var hojas []hojaExtraida
	if bytes.HasPrefix(data, ole2MagicBytes) {
		hojas, err = leerHojasXLS(data)
		if err != nil {
			return nil, nil, fmt.Errorf("error procesando archivo Excel .xls '%s': %w", nombreArchivo, err)
		}
	} else {
		hojas, err = leerHojasXLSX(data, nombreArchivo)
		if err != nil {
			return nil, nil, err
		}
	}

	return procesarHojasReporteGasto(hojas, nombreArchivo)
}

func procesarHojasReporteGasto(hojas []hojaExtraida, nombreArchivo string) ([]*RegistroPresupuesto, *ResumenImportacionPresupuesto, error) {
	if len(hojas) == 0 {
		return nil, nil, fmt.Errorf("el archivo Excel '%s' no contiene hojas de cálculo legibles", nombreArchivo)
	}

	var targetSheet *hojaExtraida
	var headerRowIdx int
	var colMap map[string]int

	for i := range hojas {
		sh := &hojas[i]
		maxScan := 10
		if len(sh.Filas) < maxScan {
			maxScan = len(sh.Filas)
		}
		for rowIdx := 0; rowIdx < maxScan; rowIdx++ {
			cols := sh.Filas[rowIdx]
			if len(cols) >= 38 {
				tempMap := make(map[string]int, len(cols))
				for cIdx, c := range cols {
					key := strings.ToLower(strings.TrimSpace(c))
					if key != "" {
						tempMap[key] = cIdx
					}
				}
				if _, okAno := tempMap["ano_eje"]; okAno {
					if _, okPIM := tempMap["mto_pim"]; okPIM {
						targetSheet = sh
						headerRowIdx = rowIdx
						colMap = tempMap
						break
					}
				}
			}
		}
		if targetSheet != nil {
			break
		}
	}

	if targetSheet == nil {
		return nil, nil, fmt.Errorf("no se encontró la estructura del Reporte de Gastos MEF (columnas 'ano_eje', 'mto_pim', etc.) en ninguna hoja del archivo")
	}

	// Función auxiliar para obtener el índice de columna por nombre o posición por defecto (0-based)
	colIdx := func(name string, defaultIdx int) int {
		if idx, ok := colMap[strings.ToLower(name)]; ok {
			return idx
		}
		return defaultIdx
	}

	idxAnoEje := colIdx("ano_eje", 0)
	idxDepartamento := colIdx("departamento", 1)
	idxProvincia := colIdx("provincia", 2)
	idxPliego := colIdx("pliego", 3)
	idxSecEjec := colIdx("sec_ejec", 4)
	idxPrograma := colIdx("programa_pptal", 5)
	idxTipoProd := colIdx("tipo_prod_proy", 6)
	idxProdProy := colIdx("producto_proyecto", 7)
	idxTipoAct := colIdx("tipo_act_obra_ac", 8)
	idxActObra := colIdx("activ_obra_accinv", 9)
	idxFuncion := colIdx("funcion", 10)
	idxDivisionFn := colIdx("division_fn", 11)
	idxGrupoFn := colIdx("grupo_fn", 12)
	idxMeta := colIdx("meta", 13)
	idxFinalidad := colIdx("finalidad", 14)
	idxUnidadMedida := colIdx("unidad_medida", 15)
	idxCantMetaAnual := colIdx("cant_meta_anual", 16)
	idxCantMetaSem := colIdx("cant_meta_sem", 17)
	idxAvanFisicoAnual := colIdx("avan_fisico_anual", 18)
	idxAvanFisicoSem := colIdx("avan_fisico_sem", 19)
	idxSecFunc := colIdx("sec_func", 20)
	idxDptoMeta := colIdx("departamento_meta", 21)
	idxProvMeta := colIdx("provincia_meta", 22)
	idxDistMeta := colIdx("distrito_meta", 23)
	idxFuenteFinanc := colIdx("fuente_financ", 24)
	idxRubro := colIdx("rubro", 25)
	idxCategoriaGasto := colIdx("categoria_gasto", 26)
	idxTipoTrans := colIdx("tipo_transaccion", 27)
	idxGenerica := colIdx("generica", 28)
	idxSubgenerica := colIdx("subgenerica", 29)
	idxSubgenericaDet := colIdx("subgenerica_det", 30)
	idxEspecifica := colIdx("especifica", 31)
	idxEspecificaDet := colIdx("especifica_det", 32)
	idxPIA := colIdx("mto_pia", 33)
	idxModificaciones := colIdx("mto_modificaciones", 34)
	idxPIM := colIdx("mto_pim", 35)
	idxCertificado := colIdx("mto_certificado", 36)
	idxComproAnual := colIdx("mto_compro_anual", 37)

	var idxCompMes, idxDevMes, idxGirMes, idxPagMes [12]int
	for m := 0; m < 12; m++ {
		mesStr := fmt.Sprintf("%02d", m+1)
		idxCompMes[m] = colIdx("mto_at_comp_"+mesStr, 38+m)
		idxDevMes[m] = colIdx("mto_devenga_"+mesStr, 50+m)
		idxGirMes[m] = colIdx("mto_girado_"+mesStr, 62+m)
		idxPagMes[m] = colIdx("mto_pagado_"+mesStr, 74+m)
	}

	var registros []*RegistroPresupuesto
	resumen := &ResumenImportacionPresupuesto{
		NombreArchivo: nombreArchivo,
	}
	metasSet := make(map[string]bool)

	for rowIdx := headerRowIdx + 1; rowIdx < len(targetSheet.Filas); rowIdx++ {
		cols := targetSheet.Filas[rowIdx]
		if len(cols) == 0 {
			continue
		}

		anoEje := getColVal(cols, idxAnoEje)
		if anoEje == "" {
			continue
		}
		// Validar que anoEje sea numérico (ej. "2026") para ignorar posibles pies de página
		if _, err := strconv.Atoi(anoEje); err != nil {
			continue
		}

		if resumen.AnoEje == "" {
			resumen.AnoEje = anoEje
		}

		codProg, descProg := SepararCodigoDescripcion(getColVal(cols, idxPrograma))
		codTProd, descTProd := SepararCodigoDescripcion(getColVal(cols, idxTipoProd))
		codProd, descProd := SepararCodigoDescripcion(getColVal(cols, idxProdProy))
		codTAct, descTAct := SepararCodigoDescripcion(getColVal(cols, idxTipoAct))
		codAct, descAct := SepararCodigoDescripcion(getColVal(cols, idxActObra))

		codFunc, descFunc := SepararCodigoDescripcion(getColVal(cols, idxFuncion))
		codDivFn, descDivFn := SepararCodigoDescripcion(getColVal(cols, idxDivisionFn))
		codGrpFn, descGrpFn := SepararCodigoDescripcion(getColVal(cols, idxGrupoFn))

		codFin, descFin := SepararCodigoDescripcion(getColVal(cols, idxFinalidad))
		codUM, descUM := SepararCodigoDescripcion(getColVal(cols, idxUnidadMedida))

		secFunc := NormalizarSecFunc(getColVal(cols, idxSecFunc))
		if secFunc != "" {
			metasSet[secFunc] = true
		}

		codFF, descFF := SepararCodigoDescripcion(getColVal(cols, idxFuenteFinanc))
		codRubro, descRubro := SepararCodigoDescripcion(getColVal(cols, idxRubro))
		codRubro = NormalizarRubro(codRubro)

		codCat, descCat := SepararCodigoDescripcion(getColVal(cols, idxCategoriaGasto))
		codTT, descTT := SepararCodigoDescripcion(getColVal(cols, idxTipoTrans))
		codGen, descGen := SepararCodigoDescripcion(getColVal(cols, idxGenerica))
		codSubGen, descSubGen := SepararCodigoDescripcion(getColVal(cols, idxSubgenerica))
		codSubGenDet, descSubGenDet := SepararCodigoDescripcion(getColVal(cols, idxSubgenericaDet))
		codEsp, descEsp := SepararCodigoDescripcion(getColVal(cols, idxEspecifica))
		codEspDet, descEspDet := SepararCodigoDescripcion(getColVal(cols, idxEspecificaDet))

		genericaCompleta := codGen
		if codTT != "" && codGen != "" {
			genericaCompleta = codTT + "." + codGen
		}

		clasificador := fmt.Sprintf("%s.%s.%s.%s.%s.%s",
			codTT, codGen, codSubGen, codSubGenDet, codEsp, codEspDet)

		pia := Redondear2(parseMontoExcel(getColVal(cols, idxPIA)))
		modif := Redondear2(parseMontoExcel(getColVal(cols, idxModificaciones)))
		pim := Redondear2(parseMontoExcel(getColVal(cols, idxPIM)))
		cert := Redondear2(parseMontoExcel(getColVal(cols, idxCertificado)))
		compAnual := Redondear2(parseMontoExcel(getColVal(cols, idxComproAnual)))

		var compSum, devSum, girSum, pagSum float64
		for m := 0; m < 12; m++ {
			compSum += parseMontoExcel(getColVal(cols, idxCompMes[m]))
			devSum += parseMontoExcel(getColVal(cols, idxDevMes[m]))
			girSum += parseMontoExcel(getColVal(cols, idxGirMes[m]))
			pagSum += parseMontoExcel(getColVal(cols, idxPagMes[m]))
		}
		comp := Redondear2(compSum)
		dev := Redondear2(devSum)
		gir := Redondear2(girSum)
		pag := Redondear2(pagSum)

		saldoPIM_CE := Redondear2(pim - cert)
		saldoCE_CA := Redondear2(cert - compAnual)
		saldoCA_C := Redondear2(compAnual - comp)
		saldoC_D := Redondear2(comp - dev)
		saldoD_G := Redondear2(dev - gir)
		saldoPIM_D := Redondear2(pim - dev)

		reg := &RegistroPresupuesto{
			AnoEje:             anoEje,
			Departamento:       getColVal(cols, idxDepartamento),
			Provincia:          getColVal(cols, idxProvincia),
			Pliego:             getColVal(cols, idxPliego),
			SecEjec:            getColVal(cols, idxSecEjec),
			CodPrograma:        codProg,
			DescPrograma:       descProg,
			CodTipoProd:        codTProd,
			DescTipoProd:       descTProd,
			CodProdProy:        codProd,
			DescProdProy:       descProd,
			CodTipoAct:         codTAct,
			DescTipoAct:        descTAct,
			CodActObra:         codAct,
			DescActObra:        descAct,
			CodFuncion:         codFunc,
			DescFuncion:        descFunc,
			CodDivisionFn:      codDivFn,
			DescDivisionFn:     descDivFn,
			CodGrupoFn:         codGrpFn,
			DescGrupoFn:        descGrpFn,
			Meta:               getColVal(cols, idxMeta),
			CodFinalidad:       codFin,
			DescFinalidad:      descFin,
			CodUnidadMedida:    codUM,
			DescUnidadMedida:   descUM,
			CantMetaAnual:      parseMontoExcel(getColVal(cols, idxCantMetaAnual)),
			CantMetaSem:        parseMontoExcel(getColVal(cols, idxCantMetaSem)),
			AvanFisicoAnual:    parseMontoExcel(getColVal(cols, idxAvanFisicoAnual)),
			AvanFisicoSem:      parseMontoExcel(getColVal(cols, idxAvanFisicoSem)),
			SecFunc:            secFunc,
			DepartamentoMeta:   getColVal(cols, idxDptoMeta),
			ProvinciaMeta:      getColVal(cols, idxProvMeta),
			DistritoMeta:       getColVal(cols, idxDistMeta),
			CodFuenteFinanc:    codFF,
			DescFuenteFinanc:   descFF,
			Rubro:              codRubro,
			NombreRubro:        descRubro,
			CodCategoria:       codCat,
			DescCategoria:      descCat,
			CodTipoTrans:       codTT,
			DescTipoTrans:      descTT,
			CodGenerica:        codGen,
			Generica:           genericaCompleta,
			NombreGenerica:     descGen,
			CodSubgenerica:     codSubGen,
			DescSubgenerica:    descSubGen,
			CodSubgenericaDet:  codSubGenDet,
			DescSubgenericaDet: descSubGenDet,
			CodEspecifica:      codEsp,
			DescEspecifica:     descEsp,
			CodEspecificaDet:   codEspDet,
			DescEspecificaDet:  descEspDet,
			Clasificador:       clasificador,
			PIA:                pia,
			Modificaciones:     modif,
			PIM:                pim,
			Certificado:        cert,
			CompromisoAnual:    compAnual,
			Compromiso:         comp,
			Devengado:          dev,
			Girado:             gir,
			Pagado:             pag,
			SaldoPIM_CE:        saldoPIM_CE,
			SaldoCE_CA:         saldoCE_CA,
			SaldoCA_C:          saldoCA_C,
			SaldoC_D:           saldoC_D,
			SaldoD_G:           saldoD_G,
			SaldoPIM_D:         saldoPIM_D,
			AvancePIM:          CalcularPorcentaje(dev, pim),
		}

		registros = append(registros, reg)

		resumen.TotalFilas++
		resumen.TotalPIA = Redondear2(resumen.TotalPIA + pia)
		resumen.TotalModificaciones = Redondear2(resumen.TotalModificaciones + modif)
		resumen.TotalPIM = Redondear2(resumen.TotalPIM + pim)
		resumen.TotalCertificado = Redondear2(resumen.TotalCertificado + cert)
		resumen.TotalCompromisoAnual = Redondear2(resumen.TotalCompromisoAnual + compAnual)
		resumen.TotalCompromiso = Redondear2(resumen.TotalCompromiso + comp)
		resumen.TotalDevengado = Redondear2(resumen.TotalDevengado + dev)
		resumen.TotalGirado = Redondear2(resumen.TotalGirado + gir)
		resumen.TotalPagado = Redondear2(resumen.TotalPagado + pag)
		resumen.TotalSaldoPIM_CE = Redondear2(resumen.TotalSaldoPIM_CE + saldoPIM_CE)
	}

	if len(registros) == 0 {
		return nil, nil, fmt.Errorf("el archivo Excel no contiene filas de datos válidas en la hoja '%s'", targetSheet.Nombre)
	}

	resumen.TotalMetas = len(metasSet)
	return registros, resumen, nil
}
