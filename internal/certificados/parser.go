package certificados

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"ejec-report/internal/parser"
)

type csvColIndices struct {
	ColAnoEje             int
	ColSectorDpto         int
	ColPliegoProvincia    int
	ColEjecutora          int
	ColDescEjecutora      int
	ColSecEjec            int
	ColCertificado        int
	ColSecuencia          int
	ColCorrelativo        int
	ColRubro              int
	ColNombreRubro        int
	ColCodDoc             int
	ColNumDoc             int
	ColFechaDoc           int
	ColProveedor          int
	ColClasificador       int
	ColNombreClasificador int
	ColSecFunc            int
	ColMoneda             int
	ColTipoCambio         int
	ColFechaProceso       int
	ColMonto              int
	ColTipoCertificado    int
	ColTipoRegistro       int
	ColGlosa              int
}

func detectarCabecerasCSV(header []string) *csvColIndices {
	idx := &csvColIndices{
		ColAnoEje:             -1,
		ColSectorDpto:         -1,
		ColPliegoProvincia:    -1,
		ColEjecutora:          -1,
		ColDescEjecutora:      -1,
		ColSecEjec:            -1,
		ColCertificado:        -1,
		ColSecuencia:          -1,
		ColCorrelativo:        -1,
		ColRubro:              -1,
		ColNombreRubro:        -1,
		ColCodDoc:             -1,
		ColNumDoc:             -1,
		ColFechaDoc:           -1,
		ColProveedor:          -1,
		ColClasificador:       -1,
		ColNombreClasificador: -1,
		ColSecFunc:            -1,
		ColMoneda:             -1,
		ColTipoCambio:         -1,
		ColFechaProceso:       -1,
		ColMonto:              -1,
		ColTipoCertificado:    -1,
		ColTipoRegistro:       -1,
		ColGlosa:              -1,
	}

	for i, h := range header {
		norm := strings.ToLower(strings.TrimSpace(h))
		norm = strings.ReplaceAll(norm, "_", "")
		norm = strings.ReplaceAll(norm, " ", "")
		norm = strings.ReplaceAll(norm, "ñ", "n")

		switch norm {
		case "anoeje":
			idx.ColAnoEje = i
		case "sectordpto":
			idx.ColSectorDpto = i
		case "pliegoprovincia":
			idx.ColPliegoProvincia = i
		case "ejecutora":
			idx.ColEjecutora = i
		case "descejecutora":
			idx.ColDescEjecutora = i
		case "secejec":
			idx.ColSecEjec = i
		case "certificado":
			idx.ColCertificado = i
		case "secuencia":
			idx.ColSecuencia = i
		case "correlativo":
			idx.ColCorrelativo = i
		case "rubro":
			idx.ColRubro = i
		case "nombrerubro":
			idx.ColNombreRubro = i
		case "coddoc":
			idx.ColCodDoc = i
		case "numdoc":
			idx.ColNumDoc = i
		case "fechadoc":
			idx.ColFechaDoc = i
		case "proveedor":
			idx.ColProveedor = i
		case "clasificador":
			idx.ColClasificador = i
		case "nombreclasificador":
			idx.ColNombreClasificador = i
		case "secfunc":
			idx.ColSecFunc = i
		case "moneda":
			idx.ColMoneda = i
		case "tipocambio":
			idx.ColTipoCambio = i
		case "fechaproceso":
			idx.ColFechaProceso = i
		case "monto":
			idx.ColMonto = i
		case "tipocertificado":
			idx.ColTipoCertificado = i
		case "tiporegistro":
			idx.ColTipoRegistro = i
		case "glosa":
			idx.ColGlosa = i
		}
	}

	return idx
}

// ProcesarCertificadosCSV analiza un archivo CSV descargado de HOGI MEF
func ProcesarCertificadosCSV(r io.Reader, nombreArchivo string) ([]*RegistroCertificadoMEF, *ResumenImportacionCSV, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1 // flexibilidad por si hay registros con número variable

	primeraFila, err := reader.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("error al leer encabezados del CSV de certificados: %w", err)
	}

	idx := detectarCabecerasCSV(primeraFila)
	if idx.ColCertificado == -1 || idx.ColMonto == -1 || idx.ColTipoCertificado == -1 {
		return nil, nil, fmt.Errorf("el archivo CSV no contiene las columnas mínimas requeridas ('certificado', 'monto', 'tipoCertificado')")
	}

	var registros []*RegistroCertificadoMEF
	certSet := make(map[int]bool)
	var totalMontoCertificado float64
	var totalCompromisoAnual float64
	anoEjePrincipal := ""
	filasLeidas := 0

	for {
		fila, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Continuar con siguientes filas en caso de línea con formato anormal
			continue
		}
		filasLeidas++

		get := func(col int) string {
			if col >= 0 && col < len(fila) {
				return strings.TrimSpace(fila[col])
			}
			return ""
		}

		certStr := get(idx.ColCertificado)
		if certStr == "" {
			continue
		}
		cleanCert := strings.TrimLeft(certStr, "0")
		certNum, err := strconv.Atoi(cleanCert)
		if err != nil && certStr != "0" {
			continue
		}

		ano := get(idx.ColAnoEje)
		if anoEjePrincipal == "" && ano != "" {
			anoEjePrincipal = ano
		}

		montoStr := get(idx.ColMonto)
		monto := parser.LimpiarMonto(montoStr)

		tipoCert := get(idx.ColTipoCertificado)
		tipoReg := get(idx.ColTipoRegistro)

		secuencia, _ := strconv.Atoi(get(idx.ColSecuencia))
		correlativo, _ := strconv.Atoi(get(idx.ColCorrelativo))
		tipoCambio, _ := strconv.ParseFloat(get(idx.ColTipoCambio), 64)

		rubro := get(idx.ColRubro)
		if len(rubro) == 1 {
			rubro = "0" + rubro
		}

		clasificador := strings.TrimSpace(get(idx.ColClasificador))
		clasificador = strings.ReplaceAll(clasificador, " ", "")
		generica := parser.ExtraerGenerica(clasificador)

		reg := &RegistroCertificadoMEF{
			AnoEje:             ano,
			SectorDpto:         get(idx.ColSectorDpto),
			PliegoProvincia:    get(idx.ColPliegoProvincia),
			Ejecutora:          get(idx.ColEjecutora),
			DescEjecutora:      get(idx.ColDescEjecutora),
			SecEjec:            get(idx.ColSecEjec),
			Certificado:        certNum,
			Secuencia:          secuencia,
			Correlativo:        correlativo,
			Rubro:              rubro,
			NombreRubro:        get(idx.ColNombreRubro),
			CodDoc:             get(idx.ColCodDoc),
			NumDoc:             get(idx.ColNumDoc),
			FechaDoc:           get(idx.ColFechaDoc),
			Proveedor:          get(idx.ColProveedor),
			Clasificador:       clasificador,
			NombreClasificador: get(idx.ColNombreClasificador),
			Generica:           generica,
			SecFunc:            parser.NormalizarSecFunc(get(idx.ColSecFunc)),
			Moneda:             get(idx.ColMoneda),
			TipoCambio:         tipoCambio,
			FechaProceso:       parser.NormalizarFecha(get(idx.ColFechaProceso)),
			Monto:              monto,
			TipoCertificado:    tipoCert,
			TipoRegistro:       tipoReg,
			Glosa:              get(idx.ColGlosa),
		}

		registros = append(registros, reg)
		certSet[certNum] = true

		if strings.EqualFold(tipoCert, "Certificación") || strings.EqualFold(tipoCert, "Certificacion") {
			totalMontoCertificado += monto
		} else if strings.EqualFold(tipoCert, "Compromiso Anual") {
			totalCompromisoAnual += monto
		}
	}

	resumen := &ResumenImportacionCSV{
		NombreArchivo:         nombreArchivo,
		TotalFilasLeidas:      filasLeidas,
		TotalCertificados:     len(certSet),
		TotalMontoCertificado: totalMontoCertificado,
		TotalCompromisoAnual:  totalCompromisoAnual,
		AnoEje:                anoEjePrincipal,
	}

	return registros, resumen, nil
}
