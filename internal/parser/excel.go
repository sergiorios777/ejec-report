package parser

import (
	"fmt"
	"io"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/libroauxiliar"

	"github.com/xuri/excelize/v2"
)

// HeaderMap guarda los índices de columnas basados en el texto del encabezado
type HeaderMap struct {
	ColExpediente           int
	ColAnoEje               int
	ColFase                 int
	ColSecuencia            int
	ColCorrelativo          int
	ColRubro                int
	ColTipoRecurso          int
	ColClasif               int
	ColSecFunc              int
	ColMonto                int
	ColEstRegistro          int
	ColEstadoEnvio          int
	ColCertificado          int
	ColCertificadoSecuencia int
	ColTipoOperacion        int
	ColProveedor            int
	ColNombreProveedor      int
	ColCodDoc               int
	ColNumDoc               int
	ColAnoCta               int
	ColBnc                  int
	ColCta                  int
	ColTipoGiro             int
	ColCodDocB              int
	ColNumDocB              int
	ColNombreBeneficiario   int
	ColFechaDocB            int
	ColAnoProceso           int
	ColMesProceso           int
	ColDiaProceso           int
	ColProdPry              int
	ColActObra              int
	ColFechaAprobacion      int
}

// DeterminarCategoriaGasto clasifica la genérica presupuestal en corriente, capital o deuda
func DeterminarCategoriaGasto(generica string) string {
	gen := strings.TrimSpace(generica)
	switch {
	case strings.HasPrefix(gen, "2.6"):
		return "capital"
	case strings.HasPrefix(gen, "2.8"):
		return "deuda"
	case strings.HasPrefix(gen, "2.1"), strings.HasPrefix(gen, "2.2"), strings.HasPrefix(gen, "2.3"),
		strings.HasPrefix(gen, "2.4"), strings.HasPrefix(gen, "2.5"):
		return "corriente"
	default:
		return "corriente"
	}
}

// ExtraerGenerica extrae los primeros dos niveles del clasificador presupuestal (ej. "2.3. 1 5. 1 2" -> "2.3")
func ExtraerGenerica(clasificador string) string {
	limpio := strings.TrimSpace(strings.ReplaceAll(clasificador, " ", ""))
	if limpio == "" {
		return "S/G"
	}
	partes := strings.Split(limpio, ".")
	if len(partes) >= 2 {
		return fmt.Sprintf("%s.%s", partes[0], partes[1])
	}
	if len(limpio) >= 3 && strings.Contains(limpio, ".") {
		return limpio[:3]
	}
	if len(limpio) >= 2 && (limpio[0] == '2' || limpio[0] == '1') {
		return fmt.Sprintf("%c.%c", limpio[0], limpio[1])
	}
	return limpio
}

// LimpiarMonto convierte cadenas con formato moneda o contable a float64
func LimpiarMonto(val string) float64 {
	val = strings.TrimSpace(val)
	if val == "" || val == "-" {
		return 0.0
	}

	// Normalizar caracteres de guión / menos unicode a '-' estándar
	val = strings.ReplaceAll(val, "−", "-")
	val = strings.ReplaceAll(val, "–", "-")
	val = strings.ReplaceAll(val, "—", "-")

	// Limpiar símbolos de moneda, separadores de miles y espacios
	val = strings.ReplaceAll(val, "S/.", "")
	val = strings.ReplaceAll(val, "S/", "")
	val = strings.ReplaceAll(val, "$", "")
	val = strings.ReplaceAll(val, " ", "")
	val = strings.ReplaceAll(val, ",", "")

	if val == "" || val == "-" {
		return 0.0
	}

	esNegativo := false

	// Manejo de contabilidad negativa con paréntesis: (123.45) -> -123.45
	if strings.HasPrefix(val, "(") && strings.HasSuffix(val, ")") {
		esNegativo = true
		val = strings.TrimPrefix(strings.TrimSuffix(val, ")"), "(")
	}

	// Manejo de signo negativo al final (formato SIAF / contable ej: "100.00-")
	if strings.HasSuffix(val, "-") {
		esNegativo = true
		val = strings.TrimSuffix(val, "-")
	}

	// Manejo de signo negativo al inicio (formato estándar ej: "-100.00")
	if strings.HasPrefix(val, "-") {
		esNegativo = true
		val = strings.TrimPrefix(val, "-")
	}

	num, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0.0
	}
	if esNegativo {
		num = -math.Abs(num)
	}
	return num
}

func redondear(num float64) float64 {
	return math.Round(num*100) / 100
}

// NormalizarSecFunc estandariza la secuencia funcional (meta) al formato SIAF de 4 dígitos (ej. "9" -> "0009")
func NormalizarSecFunc(val string) string {
	val = strings.TrimSpace(val)
	if val == "" {
		return ""
	}
	clean := strings.TrimLeft(val, "0")
	if clean == "" {
		return "0000"
	}
	if num, err := strconv.Atoi(clean); err == nil && num >= 0 {
		return fmt.Sprintf("%04d", num)
	}
	return val
}

// NormalizarFecha convierte formatos habituales como "19/02/2026", "19-02-2026" o "19/02/2026 10:30:00" a "2026-02-19" (ISO 8601) para SQLite. Si no es válida o está vacía, retorna "".
func NormalizarFecha(val string) string {
	val = strings.TrimSpace(val)
	if val == "" {
		return ""
	}
	if idx := strings.Index(val, " "); idx != -1 {
		val = strings.TrimSpace(val[:idx])
	}

	formatos := []string{
		"2006-01-02",
		"02/01/2006",
		"02-01-2006",
		"2/1/2006",
		"02/1/2006",
		"2/01/2006",
		"2006/01/02",
	}
	for _, f := range formatos {
		if t, err := time.Parse(f, val); err == nil {
			if t.Year() >= 1900 && t.Year() <= 2100 {
				return t.Format("2006-01-02")
			}
		}
	}
	return ""
}

// detectarEncabezados busca los nombres de columnas en la fila de cabecera
func detectarEncabezados(cols []string) (*HeaderMap, bool) {
	hm := &HeaderMap{
		ColExpediente:           -1,
		ColAnoEje:               -1,
		ColFase:                 -1,
		ColSecuencia:            -1,
		ColCorrelativo:          -1,
		ColRubro:                -1,
		ColTipoRecurso:          -1,
		ColClasif:               -1,
		ColSecFunc:              -1,
		ColMonto:                -1,
		ColEstRegistro:          -1,
		ColEstadoEnvio:          -1,
		ColCertificado:          -1,
		ColCertificadoSecuencia: -1,
		ColTipoOperacion:        -1,
		ColProveedor:            -1,
		ColNombreProveedor:      -1,
		ColCodDoc:               -1,
		ColNumDoc:               -1,
		ColAnoCta:               -1,
		ColBnc:                  -1,
		ColCta:                  -1,
		ColTipoGiro:             -1,
		ColCodDocB:              -1,
		ColNumDocB:              -1,
		ColNombreBeneficiario:   -1,
		ColFechaDocB:            -1,
		ColAnoProceso:           -1,
		ColMesProceso:           -1,
		ColDiaProceso:           -1,
		ColProdPry:              -1,
		ColActObra:              -1,
		ColFechaAprobacion:      -1,
	}

	for i, col := range cols {
		norm := strings.ToUpper(strings.TrimSpace(col))
		norm = strings.ReplaceAll(norm, "\u00a0", " ")
		norm = strings.Join(strings.Fields(norm), " ")

		switch {
		case strings.Contains(norm, "EXPEDIENTE") || strings.Contains(norm, "EXP.") || norm == "EXP" || strings.Contains(norm, "SIAF"):
			if hm.ColExpediente == -1 {
				hm.ColExpediente = i
			}
		case (strings.Contains(norm, "AÑO") || strings.Contains(norm, "ANO")) && (strings.Contains(norm, "EJEC") || strings.Contains(norm, "EJE")) || norm == "AÑO" || norm == "ANO":
			if hm.ColAnoEje == -1 {
				hm.ColAnoEje = i
			} else if (norm == "AÑO" || norm == "ANO") && hm.ColAnoCta == -1 {
				hm.ColAnoCta = i
			}
		case strings.Contains(norm, "TIPO OP.") || strings.Contains(norm, "TIPO OP") || strings.Contains(norm, "TIPO OPERACION") || strings.Contains(norm, "TIPO OPERACIÓN"):
			if hm.ColTipoOperacion == -1 {
				hm.ColTipoOperacion = i
			}
		case strings.Contains(norm, "FASE"):
			if hm.ColFase == -1 {
				hm.ColFase = i
			}
		case norm == "SUB REG." || norm == "SUB REG" || norm == "SECUENCIA":
			if hm.ColSecuencia == -1 {
				hm.ColSecuencia = i
			}
		case norm == "CORR." || norm == "CORR" || norm == "CORRELATIVO":
			if hm.ColCorrelativo == -1 {
				hm.ColCorrelativo = i
			}
		case norm == "RB" || norm == "RUBRO" || strings.HasPrefix(norm, "RUBRO") || strings.HasPrefix(norm, "RB "):
			if hm.ColRubro == -1 {
				hm.ColRubro = i
			}
		case norm == "TR" || strings.Contains(norm, "RECURSO") || strings.HasPrefix(norm, "TR "):
			if hm.ColTipoRecurso == -1 {
				hm.ColTipoRecurso = i
			}
		case norm == "BNC" || norm == "BANCO":
			if hm.ColBnc == -1 {
				hm.ColBnc = i
			}
		case norm == "CTA." || norm == "CTA" || norm == "CUENTA":
			if hm.ColCta == -1 {
				hm.ColCta = i
			}
		case strings.Contains(norm, "BENEFICIARI"):
			if hm.ColNombreBeneficiario == -1 {
				hm.ColNombreBeneficiario = i
			}
		case strings.Contains(norm, "NOMBRE PROVEEDOR") || strings.Contains(norm, "RAZON SOCIAL") || strings.Contains(norm, "RAZÓN SOCIAL"):
			if hm.ColNombreProveedor == -1 {
				hm.ColNombreProveedor = i
			}
		case norm == "PROVEEDOR" || norm == "RUC" || norm == "DOC PROVEEDOR":
			if hm.ColProveedor == -1 {
				hm.ColProveedor = i
			}
		case strings.Contains(norm, "CLASIF") || strings.Contains(norm, "PARTIDA") || strings.Contains(norm, "ESPECIFICA"):
			if hm.ColClasif == -1 {
				hm.ColClasif = i
			}
		case strings.Contains(norm, "SEC. FUNC") || strings.Contains(norm, "SEC.FUNC") || strings.Contains(norm, "SECUENCIA FUNCIONAL") || strings.Contains(norm, "SEC FUNC"):
			if hm.ColSecFunc == -1 {
				hm.ColSecFunc = i
			}
		case strings.Contains(norm, "TIPO GIRO") || strings.Contains(norm, "TIPO DE GIRO"):
			if hm.ColTipoGiro == -1 {
				hm.ColTipoGiro = i
			}
		case strings.Contains(norm, "COD") && (strings.Contains(norm, "DOC. B") || strings.Contains(norm, "DOC B")):
			if hm.ColCodDocB == -1 {
				hm.ColCodDocB = i
			}
		case strings.Contains(norm, "NUM") && (strings.Contains(norm, "DOC. B") || strings.Contains(norm, "DOC B")):
			if hm.ColNumDocB == -1 {
				hm.ColNumDocB = i
			}
		case strings.Contains(norm, "FECHA") && (strings.Contains(norm, "DOC. B") || strings.Contains(norm, "DOC B")):
			if hm.ColFechaDocB == -1 {
				hm.ColFechaDocB = i
			}
		case strings.Contains(norm, "MONTO S") || strings.Contains(norm, "MONTO (S") || strings.Contains(norm, "MONTO SOLES"):
			if hm.ColMonto == -1 {
				hm.ColMonto = i
			}
		case hm.ColMonto == -1 && (norm == "MONTO" || norm == "MONTO TOTAL"):
			hm.ColMonto = i
		case strings.Contains(norm, "EST REGISTRO") || strings.Contains(norm, "EST. REGISTRO") || strings.Contains(norm, "EST REG"):
			if hm.ColEstRegistro == -1 {
				hm.ColEstRegistro = i
			}
		case (strings.Contains(norm, "ESTADO") && (strings.Contains(norm, "ENV") || strings.Contains(norm, "ENVIO") || strings.Contains(norm, "ENVÍO"))) || norm == "ESTADO ENVÍO" || norm == "ESTADO ENVIO":
			if hm.ColEstadoEnvio == -1 {
				hm.ColEstadoEnvio = i
			}
		case strings.Contains(norm, "CERTIFICADO SECUENCIA") || norm == "CERTIFICADO SEC" || norm == "CERT SEC":
			if hm.ColCertificadoSecuencia == -1 {
				hm.ColCertificadoSecuencia = i
			}
		case norm == "CERTIFICADO" || norm == "CERT" || norm == "N° CERTIFICADO" || norm == "NUM CERTIFICADO" || norm == "NUM. CERTIFICADO" || norm == "CERTIFICADO SIAF":
			if hm.ColCertificado == -1 {
				hm.ColCertificado = i
			}
		case (norm == "COD. DOC." || norm == "COD. DOC" || norm == "COD DOC" || norm == "COD_DOC" || norm == "COD.DOC" || norm == "CODIGO DOCUMENTO") && !strings.Contains(norm, "DOC. B") && !strings.Contains(norm, "DOC B"):
			if hm.ColCodDoc == -1 {
				hm.ColCodDoc = i
			}
		case (norm == "NUM. DOC." || norm == "NUM. DOC" || norm == "NUM DOC" || norm == "NUM_DOC" || norm == "NUM.DOC" || norm == "NUMERO DOCUMENTO") && !strings.Contains(norm, "DOC. B") && !strings.Contains(norm, "DOC B"):
			if hm.ColNumDoc == -1 {
				hm.ColNumDoc = i
			}
		case (strings.Contains(norm, "AÑO") || strings.Contains(norm, "ANO")) && (strings.Contains(norm, "PROCESO") || strings.Contains(norm, "PROC")):
			if hm.ColAnoProceso == -1 {
				hm.ColAnoProceso = i
			}
		case (strings.Contains(norm, "MES") && (strings.Contains(norm, "PROCESO") || strings.Contains(norm, "PROC"))) || norm == "MES PROCESO" || norm == "MES PROC":
			if hm.ColMesProceso == -1 {
				hm.ColMesProceso = i
			}
		case (strings.Contains(norm, "DÍA") || strings.Contains(norm, "DIA")) && (strings.Contains(norm, "PROCESO") || strings.Contains(norm, "PROC")):
			if hm.ColDiaProceso == -1 {
				hm.ColDiaProceso = i
			}
		case strings.Contains(norm, "PROD PRY") || strings.Contains(norm, "PROD. PRY") || strings.Contains(norm, "PROD/PRY") || norm == "PROD PRY" || strings.Contains(norm, "PRODUCTO"):
			if hm.ColProdPry == -1 {
				hm.ColProdPry = i
			}
		case strings.Contains(norm, "ACT AI OBRA") || strings.Contains(norm, "ACT/OBRA") || strings.Contains(norm, "ACT OBRA") || strings.Contains(norm, "ACTIVIDAD"):
			if hm.ColActObra == -1 {
				hm.ColActObra = i
			}
		case strings.Contains(norm, "FECHA APROB") || strings.Contains(norm, "FECHA APROBACION") || strings.Contains(norm, "FECHA APROBACIÓN"):
			if hm.ColFechaAprobacion == -1 {
				hm.ColFechaAprobacion = i
			}
		}
	}

	// Si encontramos al menos Expediente y Fase, asumimos que es la fila de encabezados
	if hm.ColExpediente != -1 && hm.ColFase != -1 {
		// Fallbacks basados en la estructura estándar del Formato A (fila 8/9, 67 columnas)
		if hm.ColAnoEje == -1 && len(cols) > 1 {
			hm.ColAnoEje = 1
		}
		if hm.ColTipoOperacion == -1 && len(cols) > 6 {
			hm.ColTipoOperacion = 6
		}
		if hm.ColSecuencia == -1 && len(cols) > 12 {
			hm.ColSecuencia = 12
		}
		if hm.ColCorrelativo == -1 && len(cols) > 13 {
			hm.ColCorrelativo = 13
		}
		if hm.ColRubro == -1 && len(cols) > 17 {
			hm.ColRubro = 17
		}
		if hm.ColCodDoc == -1 && len(cols) > 20 {
			hm.ColCodDoc = 20
		}
		if hm.ColNumDoc == -1 && len(cols) > 21 {
			hm.ColNumDoc = 21
		}
		if hm.ColTipoRecurso == -1 && len(cols) > 24 {
			hm.ColTipoRecurso = 24
		}
		if hm.ColAnoCta == -1 && len(cols) > 26 {
			hm.ColAnoCta = 26
		}
		if hm.ColBnc == -1 && len(cols) > 27 {
			hm.ColBnc = 27
		}
		if hm.ColCta == -1 && len(cols) > 28 {
			hm.ColCta = 28
		}
		if hm.ColProveedor == -1 && len(cols) > 30 {
			hm.ColProveedor = 30
		}
		if hm.ColNombreProveedor == -1 && len(cols) > 31 {
			hm.ColNombreProveedor = 31
		}
		if hm.ColClasif == -1 && len(cols) > 33 {
			hm.ColClasif = 33
		}
		if hm.ColSecFunc == -1 && len(cols) > 34 {
			hm.ColSecFunc = 34
		}
		if hm.ColTipoGiro == -1 && len(cols) > 35 {
			hm.ColTipoGiro = 35
		}
		if hm.ColCodDocB == -1 && len(cols) > 36 {
			hm.ColCodDocB = 36
		}
		if hm.ColNumDocB == -1 && len(cols) > 37 {
			hm.ColNumDocB = 37
		}
		if hm.ColNombreBeneficiario == -1 && len(cols) > 38 {
			hm.ColNombreBeneficiario = 38
		}
		if hm.ColFechaDocB == -1 && len(cols) > 39 {
			hm.ColFechaDocB = 39
		}
		if hm.ColMonto == -1 && len(cols) > 43 {
			hm.ColMonto = 43
		}
		if hm.ColFechaAprobacion == -1 && len(cols) > 44 {
			hm.ColFechaAprobacion = 44
		}
		if hm.ColEstRegistro == -1 && len(cols) > 47 {
			hm.ColEstRegistro = 47
		}
		if hm.ColCertificado == -1 && len(cols) > 48 {
			hm.ColCertificado = 48
		}
		if hm.ColCertificadoSecuencia == -1 && len(cols) > 49 {
			hm.ColCertificadoSecuencia = 49
		}
		if hm.ColProdPry == -1 && len(cols) > 53 {
			hm.ColProdPry = 53
		}
		if hm.ColActObra == -1 && len(cols) > 54 {
			hm.ColActObra = 54
		}
		if hm.ColAnoProceso == -1 && len(cols) > 61 {
			hm.ColAnoProceso = 61
		}
		if hm.ColMesProceso == -1 && len(cols) > 62 {
			hm.ColMesProceso = 62
		}
		if hm.ColDiaProceso == -1 && len(cols) > 63 {
			hm.ColDiaProceso = 63
		}
		if hm.ColEstadoEnvio == -1 && len(cols) > 65 {
			hm.ColEstadoEnvio = 65
		}
		return hm, true
	}

	return nil, false
}

// esFilaTotal determina si la fila corresponde al resumen o pie de página del reporte
func esFilaTotal(expediente string, cols []string) bool {
	expNorm := strings.ToUpper(strings.TrimSpace(expediente))
	if strings.Contains(expNorm, "TOTAL") {
		return true
	}
	// Inspeccionar celdas alrededor de AO (índice 40 aprox) para verificar si dice "Total"
	for _, c := range cols {
		cNorm := strings.ToUpper(strings.TrimSpace(c))
		if strings.HasPrefix(cNorm, "TOTAL GENERAL") || cNorm == "TOTAL" {
			return true
		}
	}
	return false
}

// esEstadoRechazadoLibroAuxiliar indica si una fila debe excluirse del Libro Auxiliar SIAF.
// Rechaza D (Descartado), R (Rechazado), I (Anulado) y P (Pendiente sin transmitir).
// Conserva A, X, V, F, B (y vacío -> 'A').
func esEstadoRechazadoLibroAuxiliar(estReg, estEnv string) bool {
	r := strings.ToUpper(strings.TrimSpace(estReg))
	e := strings.ToUpper(strings.TrimSpace(estEnv))
	for _, pref := range []string{"D", "R", "I", "P"} {
		if strings.HasPrefix(r, pref) || strings.HasPrefix(e, pref) {
			return true
		}
	}
	return false
}

// esEstadoRechazadoPresupuestal indica si una fila debe excluirse del seguimiento presupuestal y flujo de caja.
// Rechaza D, R, I, P y B. Conserva A, X, V, F (y vacío -> 'A').
func esEstadoRechazadoPresupuestal(estReg, estEnv string) bool {
	if esEstadoRechazadoLibroAuxiliar(estReg, estEnv) {
		return true
	}
	r := strings.ToUpper(strings.TrimSpace(estReg))
	e := strings.ToUpper(strings.TrimSpace(estEnv))
	return strings.HasPrefix(r, "B") || strings.HasPrefix(e, "B")
}

// ProcesarFormatoA lee el Excel en streaming y consolida las operaciones SIAF
func ProcesarFormatoA(r io.Reader, nombreArchivo string) (*ResumenSIAF, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir el archivo Excel: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("el archivo Excel no contiene hojas de cálculo")
	}

	targetSheet := sheets[0]
	// Si hay varias hojas, buscar cuál contiene los datos del Formato A
	if len(sheets) > 1 {
		for _, sName := range sheets {
			rws, err := f.Rows(sName)
			if err != nil {
				continue
			}
			found := false
			for rCount := 0; rCount < 25 && rws.Next(); rCount++ {
				c, err := rws.Columns()
				if err == nil {
					if _, ok := detectarEncabezados(c); ok {
						targetSheet = sName
						found = true
						break
					}
				}
			}
			rws.Close()
			if found {
				break
			}
		}
	}

	log.Printf("[PARSER] Procesando hoja '%s' del archivo '%s'", targetSheet, nombreArchivo)

	rows, err := f.Rows(targetSheet)
	if err != nil {
		return nil, fmt.Errorf("error al leer filas de la hoja '%s': %w", targetSheet, err)
	}
	defer rows.Close()

	var hm *HeaderMap
	filasLeidas := 0
	filasDescartadasDR := 0
	expedientesEstadosVF := make(map[string]map[string]bool)
	acumulador := make(map[string]*OperacionSIAF)
	acumuladorDetalle := make(map[string]*DetalleOperacionSIAF)
	gastosMensualesAcum := make(map[string]*GastoMensualItem)
	ejecMensualDetAcum := make(map[string]*EjecucionMensualDetalleItem)
	var movimientosLibro []*libroauxiliar.MovimientoSIAF
	rubrosSet := make(map[string]bool)
	trSet := make(map[string]bool)
	genericasSet := make(map[string]bool)

	for rows.Next() {
		filasLeidas++
		cols, err := rows.Columns()
		if err != nil || len(cols) == 0 {
			continue
		}

		// Si aún no hemos detectado las cabeceras, buscarlas
		if hm == nil {
			if detected, ok := detectarEncabezados(cols); ok {
				hm = detected
				log.Printf("[PARSER] Encabezados detectados en fila %d: Exp=%d, Año=%d, Fase=%d, RB=%d, TR=%d, Clasif=%d, SecFunc=%d, Monto=%d, EstReg=%d, EstadoEnvio=%d",
					filasLeidas, hm.ColExpediente, hm.ColAnoEje, hm.ColFase, hm.ColRubro, hm.ColTipoRecurso, hm.ColClasif, hm.ColSecFunc, hm.ColMonto, hm.ColEstRegistro, hm.ColEstadoEnvio)
			}
			continue
		}

		getCol := func(idx int) string {
			if idx >= 0 && idx < len(cols) {
				return strings.TrimSpace(cols[idx])
			}
			return ""
		}

		expediente := getCol(hm.ColExpediente)
		if expediente == "" || esFilaTotal(expediente, cols) {
			continue
		}

		// Validar que no sea fila de metadatos residual
		if strings.EqualFold(expediente, "Expediente SIAF") {
			continue
		}

		estadoEnvio := getCol(hm.ColEstadoEnvio)
		estRegistro := getCol(hm.ColEstRegistro)
		estEnvUpper := strings.ToUpper(strings.TrimSpace(estadoEnvio))
		estRegUpper := strings.ToUpper(strings.TrimSpace(estRegistro))
		faseRaw := strings.ToUpper(getCol(hm.ColFase))

		// Captura para Libro Auxiliar SIAF (Formato A - Fase G):
		// Incluye movimientos con Est Registro A, X, V, F y B (incluso clasificador 0.0.0.0.0.0),
		// descartando D (Descartado), R (Rechazado), I (Anulado) y P (Pendiente).
		if strings.HasPrefix(faseRaw, "G") && !esEstadoRechazadoLibroAuxiliar(estRegUpper, estEnvUpper) {
			montoLibro := redondear(LimpiarMonto(getCol(hm.ColMonto)))
			if math.Abs(montoLibro) > 0.0001 {
				estRegClean := strings.ToUpper(strings.TrimSpace(estRegistro))
				if estRegClean == "" {
					estRegClean = "A"
				}
				fechaDocB := NormalizarFecha(getCol(hm.ColFechaDocB))
				if fechaDocB == "" {
					fechaDocB = NormalizarFecha(getCol(hm.ColFechaAprobacion))
				}
				if fechaDocB == "" {
					a, _ := strconv.Atoi(libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColAnoProceso)))
					m, _ := strconv.Atoi(libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColMesProceso)))
					d, _ := strconv.Atoi(libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColDiaProceso)))
					if a >= 1900 && a <= 2100 && m >= 1 && m <= 12 && d >= 1 && d <= 31 {
						fechaDocB = fmt.Sprintf("%04d-%02d-%02d", a, m, d)
					}
				}
				mesLibro := 0
				if len(fechaDocB) >= 7 {
					mesLibro, _ = strconv.Atoi(fechaDocB[5:7])
				}
				if mesLibro < 1 || mesLibro > 12 {
					mesLibro, _ = strconv.Atoi(libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColMesProceso)))
				}
				anoLibro := libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColAnoEje))
				if anoLibro == "" && len(fechaDocB) >= 4 {
					anoLibro = fechaDocB[:4]
				}
				rbLibro := strings.TrimSpace(getCol(hm.ColRubro))
				if len(rbLibro) == 1 {
					rbLibro = "0" + rbLibro
				}
				trLibro := strings.ToUpper(libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColTipoRecurso)))
				if trLibro == "00" {
					trLibro = "0"
				}
				clasifRaw := getCol(hm.ColClasif)
				clasifLibro := libroauxiliar.NormalizarClasificadorSIAF(clasifRaw)
				genLibro := ExtraerGenerica(clasifRaw)
				esSinClasif := clasifLibro == "0.0.0.0.0.0" || strings.HasPrefix(clasifLibro, "0.0.0") || genLibro == "0.0"

				anoCta, bnc, cta, cuentaSIAF := libroauxiliar.NormalizarCuentaSIAF(
					getCol(hm.ColAnoCta),
					getCol(hm.ColBnc),
					getCol(hm.ColCta),
				)
				codDocB := libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColCodDocB))
				numDocB := libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColNumDocB))
				rucProv := libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColProveedor))
				nomBenef := strings.TrimSpace(getCol(hm.ColNombreBeneficiario))
				if nomBenef == "" {
					nomBenef = strings.TrimSpace(getCol(hm.ColNombreProveedor))
				}
				tipoOpLibro := strings.TrimSpace(getCol(hm.ColTipoOperacion))
				tipoGiroLibro := strings.TrimSpace(getCol(hm.ColTipoGiro))
				if tipoGiroLibro == "" {
					tipoGiroLibro = tipoOpLibro
				}

				movimientosLibro = append(movimientosLibro, &libroauxiliar.MovimientoSIAF{
					Fuente:             "formato_a",
					TipoMovimiento:     "G",
					AnoEje:             anoLibro,
					Mes:                mesLibro,
					FechaDocB:          fechaDocB,
					Expediente:         libroauxiliar.LimpiarCodigoSIAF(expediente),
					Fase:               "G",
					Secuencia:          libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColSecuencia)),
					Correlativo:        libroauxiliar.LimpiarCodigoSIAF(getCol(hm.ColCorrelativo)),
					TipoOperacion:      tipoOpLibro,
					TipoGiro:           tipoGiroLibro,
					Rubro:              rbLibro,
					TipoRecurso:        trLibro,
					Clasificador:       clasifLibro,
					Generica:           genLibro,
					AnoCta:             anoCta,
					Bnc:                bnc,
					Cta:                cta,
					CuentaSIAF:         cuentaSIAF,
					CodDocB:            codDocB,
					NumDocB:            numDocB,
					RUCProveedor:       rucProv,
					NombreBeneficiario: nomBenef,
					Detalle:            libroauxiliar.ConstruirDetalleMovimiento(codDocB, numDocB, rucProv, nomBenef),
					Monto:              montoLibro,
					EstRegistro:        estRegClean,
					EstadoEnvio:        strings.ToUpper(strings.TrimSpace(estadoEnvio)),
					EsSaldoBalance:     false,
					EsSinClasificador:  esSinClasif,
				})
			}
		}

		// Regla 2 (Optimizada): Descartar filas con D (Descartado), R (Rechazado), I (Anulado),
		// P (Pendiente) o B (Pendiente depósito en banco) en 'Estado Envío' o 'Est Registro'.
		// Se conservan A, X, V y F para análisis prospectivo y su desglose exacto A/X.
		if esEstadoRechazadoPresupuestal(estRegUpper, estEnvUpper) {
			filasDescartadasDR++
			continue
		}

		// Regla 4: Excluir operaciones sin clasificador o sin relevancia presupuestal de gasto:
		// Clasificación "0.0.0.0.0.0" con Tipo Op. TC, YG o S
		tipoOperacion := strings.TrimSpace(getCol(hm.ColTipoOperacion))
		clasif := getCol(hm.ColClasif)
		clasifNorm := strings.ReplaceAll(strings.TrimSpace(clasif), " ", "")
		tipoOpUpper := strings.ToUpper(tipoOperacion)
		if (tipoOpUpper == "TC" || tipoOpUpper == "YG" || tipoOpUpper == "S") &&
			(clasifNorm == "0.0.0.0.0.0" || strings.HasPrefix(clasifNorm, "0.0.0") || ExtraerGenerica(clasif) == "0.0") {
			continue
		}

		// Regla 3 (Ampliada): Si alguna fila tiene 'V' o 'F' en 'Estado Envío' o en 'Est Registro', registrar para marcar el Expediente SIAF
		marcaV := strings.HasPrefix(estEnvUpper, "V") || strings.HasPrefix(estRegUpper, "V")
		marcaF := strings.HasPrefix(estEnvUpper, "F") || strings.HasPrefix(estRegUpper, "F")
		esVF := marcaV || marcaF
		if esVF {
			if expedientesEstadosVF[expediente] == nil {
				expedientesEstadosVF[expediente] = make(map[string]bool)
			}
			if marcaV {
				expedientesEstadosVF[expediente]["V"] = true
			}
			if marcaF {
				expedientesEstadosVF[expediente]["F"] = true
			}
		}

		anoEje := getCol(hm.ColAnoEje)
		fase := strings.ToUpper(getCol(hm.ColFase))
		rubro := getCol(hm.ColRubro)
		tipoRecurso := getCol(hm.ColTipoRecurso)
		secFunc := NormalizarSecFunc(getCol(hm.ColSecFunc))
		montoStr := getCol(hm.ColMonto)
		monto := LimpiarMonto(montoStr)

		generica := ExtraerGenerica(clasif)
		if rubro != "" {
			rubrosSet[rubro] = true
		}
		if tipoRecurso != "" {
			trSet[tipoRecurso] = true
		}
		if generica != "" {
			genericasSet[generica] = true
		}

		// 1. Acumulador consolidado por Genérica
		key := fmt.Sprintf("%s|%s|%s|%s|%s", anoEje, expediente, rubro, tipoRecurso, generica)
		item, existe := acumulador[key]
		if !existe {
			item = &OperacionSIAF{
				AnoEje:      anoEje,
				Expediente:  expediente,
				Rubro:       rubro,
				TipoRecurso: tipoRecurso,
				Generica:    generica,
			}
			acumulador[key] = item
		}

		switch {
		case strings.HasPrefix(fase, "C"):
			item.Compromiso += monto
			if !esVF {
				item.CompromisoAX += monto
			}
		case strings.HasPrefix(fase, "D"):
			item.Devengado += monto
			if !esVF {
				item.DevengadoAX += monto
			}
		case strings.HasPrefix(fase, "G"):
			item.Girado += monto
			if !esVF {
				item.GiradoAX += monto
			}
		case strings.HasPrefix(fase, "P"):
			item.Pagado += monto
			if !esVF {
				item.PagadoAX += monto
			}
		}

		// 2. Acumulador de detalle por Clasificador, Meta (Sec. Func.), Certificado y Secuencia Certificado (CA)
		certStr := getCol(hm.ColCertificado)
		cleanCert := strings.TrimLeft(certStr, "0")
		certNum := 0
		if cleanCert != "" {
			certNum, _ = strconv.Atoi(cleanCert)
		}

		certSecStr := getCol(hm.ColCertificadoSecuencia)
		cleanCertSec := strings.TrimLeft(certSecStr, "0")
		certSecNum := 0
		if cleanCertSec != "" {
			certSecNum, _ = strconv.Atoi(cleanCertSec)
		}

		rucProveedor := strings.TrimSpace(getCol(hm.ColProveedor))
		nombreProveedor := strings.TrimSpace(getCol(hm.ColNombreProveedor))
		prodPry := strings.TrimSpace(getCol(hm.ColProdPry))
		fechaAprobacion := NormalizarFecha(getCol(hm.ColFechaAprobacion))
		if fechaAprobacion == "" {
			a, _ := strconv.Atoi(strings.TrimSpace(getCol(hm.ColAnoProceso)))
			m, _ := strconv.Atoi(strings.TrimSpace(getCol(hm.ColMesProceso)))
			d, _ := strconv.Atoi(strings.TrimSpace(getCol(hm.ColDiaProceso)))
			if a >= 1900 && a <= 2100 && m >= 1 && m <= 12 && d >= 1 && d <= 31 {
				fechaAprobacion = fmt.Sprintf("%04d-%02d-%02d", a, m, d)
			}
		}

		keyDetalle := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%d|%d", anoEje, expediente, rubro, tipoRecurso, clasif, secFunc, certNum, certSecNum)
		detItem, existeDet := acumuladorDetalle[keyDetalle]
		if !existeDet {
			detItem = &DetalleOperacionSIAF{
				AnoEje:          anoEje,
				Expediente:      expediente,
				Rubro:           rubro,
				TipoRecurso:     tipoRecurso,
				Generica:        generica,
				Clasificador:    clasif,
				SecFunc:         secFunc,
				Certificado:     certNum,
				SecuenciaCert:   certSecNum,
				TipoOperacion:   tipoOperacion,
				RUCProveedor:    rucProveedor,
				NombreProveedor: nombreProveedor,
				ProdPry:         prodPry,
				FechaAprobacion: fechaAprobacion,
			}
			acumuladorDetalle[keyDetalle] = detItem
		} else {
			if detItem.TipoOperacion == "" && tipoOperacion != "" {
				detItem.TipoOperacion = tipoOperacion
			}
			if detItem.RUCProveedor == "" && rucProveedor != "" {
				detItem.RUCProveedor = rucProveedor
			}
			if detItem.NombreProveedor == "" && nombreProveedor != "" {
				detItem.NombreProveedor = nombreProveedor
			}
			if detItem.ProdPry == "" && prodPry != "" {
				detItem.ProdPry = prodPry
			}
			if detItem.FechaAprobacion == "" && fechaAprobacion != "" {
				detItem.FechaAprobacion = fechaAprobacion
			}
		}

		if esVF {
			detItem.TieneEstadoVF = true
		}

		switch {
		case strings.HasPrefix(fase, "C"):
			detItem.Compromiso += monto
			if !esVF {
				detItem.CompromisoAX += monto
			}
			codDoc := getCol(hm.ColCodDoc)
			numDoc := getCol(hm.ColNumDoc)
			if detItem.CodDocC == "" && codDoc != "" {
				detItem.CodDocC = codDoc
			}
			if detItem.NumDocC == "" && numDoc != "" {
				detItem.NumDocC = numDoc
			}
			if fechaAprobacion != "" && (detItem.FechaC == "" || fechaAprobacion > detItem.FechaC) {
				detItem.FechaC = fechaAprobacion
			}
		case strings.HasPrefix(fase, "D"):
			detItem.Devengado += monto
			if !esVF {
				detItem.DevengadoAX += monto
			}
			codDoc := getCol(hm.ColCodDoc)
			numDoc := getCol(hm.ColNumDoc)
			if detItem.CodDocD == "" && codDoc != "" {
				detItem.CodDocD = codDoc
			}
			if detItem.NumDocD == "" && numDoc != "" {
				detItem.NumDocD = numDoc
			}
			if fechaAprobacion != "" && (detItem.FechaD == "" || fechaAprobacion > detItem.FechaD) {
				detItem.FechaD = fechaAprobacion
			}
		case strings.HasPrefix(fase, "G"):
			detItem.Girado += monto
			if !esVF {
				detItem.GiradoAX += monto
			}
			if fechaAprobacion != "" && (detItem.FechaG == "" || fechaAprobacion > detItem.FechaG) {
				detItem.FechaG = fechaAprobacion
			}
		}

		// Actualizar fecha más reciente entre todas las fases registradas
		maxFecha := detItem.FechaAprobacion
		if detItem.FechaC > maxFecha {
			maxFecha = detItem.FechaC
		}
		if detItem.FechaD > maxFecha {
			maxFecha = detItem.FechaD
		}
		if detItem.FechaG > maxFecha {
			maxFecha = detItem.FechaG
		}
		detItem.FechaMasReciente = maxFecha

		// 3. Acumulador de gastos mensuales para el flujo de caja
		mesProcStr := getCol(hm.ColMesProceso)
		mesNum, _ := strconv.Atoi(strings.TrimSpace(mesProcStr))
		if mesNum >= 1 && mesNum <= 12 {
			faseLetra := ""
			switch {
			case strings.HasPrefix(fase, "C"):
				faseLetra = "C"
			case strings.HasPrefix(fase, "D"):
				faseLetra = "D"
			case strings.HasPrefix(fase, "G"):
				faseLetra = "G"
			case strings.HasPrefix(fase, "P"):
				faseLetra = "P"
			}
			if faseLetra != "" {
				cat := DeterminarCategoriaGasto(generica)
				grupoEst := "AX"
				if esVF {
					grupoEst = "VF"
				}
				gmKey := fmt.Sprintf("%s|%d|%s|%s|%s|%s|%s|%s", anoEje, mesNum, rubro, tipoRecurso, generica, cat, faseLetra, grupoEst)
				if gm, ok := gastosMensualesAcum[gmKey]; ok {
					gm.Monto += monto
				} else {
					gastosMensualesAcum[gmKey] = &GastoMensualItem{
						AnoEje:      anoEje,
						Mes:         mesNum,
						Rubro:       rubro,
						TipoRecurso: tipoRecurso,
						Generica:    generica,
						Categoria:   cat,
						Fase:        faseLetra,
						Monto:       monto,
						GrupoEstado: grupoEst,
					}
				}
			}
		}
		// 4. Acumulador mensual detallado por RB, TR, SecFunc y Clasificador (Fases C, D y G)
		mesDetalle := 0
		if len(fechaAprobacion) >= 7 {
			mesDetalle, _ = strconv.Atoi(fechaAprobacion[5:7])
		}
		if mesDetalle < 1 || mesDetalle > 12 {
			mesDetalle = mesNum
		}
		if mesDetalle >= 1 && mesDetalle <= 12 {
			faseDet := ""
			switch {
			case strings.HasPrefix(fase, "C"):
				faseDet = "C"
			case strings.HasPrefix(fase, "D"):
				faseDet = "D"
			case strings.HasPrefix(fase, "G"):
				faseDet = "G"
			}
			if faseDet != "" {
				rbNorm := strings.TrimSpace(rubro)
				if len(rbNorm) == 1 && rbNorm[0] >= '0' && rbNorm[0] <= '9' {
					rbNorm = "0" + rbNorm
				}
				trNorm := strings.ToUpper(strings.TrimSpace(tipoRecurso))
				actObra := strings.TrimSpace(getCol(hm.ColActObra))
				grupoEstDet := "AX"
				if esVF {
					grupoEstDet = "VF"
				}
				emdKey := fmt.Sprintf("%s|%d|%s|%s|%s|%s|%s|%s", anoEje, mesDetalle, rbNorm, trNorm, secFunc, clasifNorm, faseDet, grupoEstDet)
				if emd, ok := ejecMensualDetAcum[emdKey]; ok {
					emd.Monto += monto
					if emd.ProdPry == "" && prodPry != "" {
						emd.ProdPry = prodPry
					}
					if emd.ActObra == "" && actObra != "" {
						emd.ActObra = actObra
					}
				} else {
					ejecMensualDetAcum[emdKey] = &EjecucionMensualDetalleItem{
						AnoEje:       anoEje,
						Mes:          mesDetalle,
						Rubro:        rbNorm,
						TipoRecurso:  trNorm,
						SecFunc:      secFunc,
						Clasificador: clasifNorm,
						Generica:     generica,
						ProdPry:      prodPry,
						ActObra:      actObra,
						Fase:         faseDet,
						Monto:        monto,
						GrupoEstado:  grupoEstDet,
					}
				}
			}
		}
	}

	if hm == nil {
		return nil, fmt.Errorf("no se encontró la fila de encabezados del Formato A (buscando 'Expediente SIAF' y 'Fase')")
	}

	resumen := &ResumenSIAF{
		NombreArchivo:           nombreArchivo,
		TotalFilasLeidas:        filasLeidas,
		FilasDescartadasDR:      filasDescartadasDR,
		ConEstadoV:              len(expedientesEstadosVF),
		Items:                   make([]*OperacionSIAF, 0, len(acumulador)),
		Detalles:                make([]*DetalleOperacionSIAF, 0, len(acumuladorDetalle)),
		GastosMensuales:         make([]*GastoMensualItem, 0, len(gastosMensualesAcum)),
		EjecucionMensualDetalle: make([]*EjecucionMensualDetalleItem, 0, len(ejecMensualDetAcum)),
		MovimientosLibro:        movimientosLibro,
	}

	for _, gm := range gastosMensualesAcum {
		gm.Monto = redondear(gm.Monto)
		resumen.GastosMensuales = append(resumen.GastosMensuales, gm)
	}

	for _, emd := range ejecMensualDetAcum {
		emd.Monto = redondear(emd.Monto)
		if math.Abs(emd.Monto) > 0.0001 {
			resumen.EjecucionMensualDetalle = append(resumen.EjecucionMensualDetalle, emd)
		}
	}

	for _, item := range acumulador {
		item.Compromiso = redondear(item.Compromiso)
		item.Devengado = redondear(item.Devengado)
		item.Girado = redondear(item.Girado)
		item.Pagado = redondear(item.Pagado)

		item.SaldoCompDev = redondear(item.Compromiso - item.Devengado)
		item.SaldoDevGir = redondear(item.Devengado - item.Girado)

		if item.SaldoCompDev > 0.009 {
			item.TieneDiferenciaCompDev = true
			resumen.ConDiferenciaCompDev++
		}
		if item.SaldoDevGir > 0.009 {
			item.TieneDiferenciaDevGir = true
			resumen.ConDiferenciaDevGir++
		}

		item.CompromisoAX = redondear(item.CompromisoAX)
		item.DevengadoAX = redondear(item.DevengadoAX)
		item.GiradoAX = redondear(item.GiradoAX)
		item.PagadoAX = redondear(item.PagadoAX)
		item.SaldoCompDevAX = redondear(item.CompromisoAX - item.DevengadoAX)
		item.SaldoDevGirAX = redondear(item.DevengadoAX - item.GiradoAX)
		if item.SaldoCompDevAX > 0.009 {
			item.TieneDiferenciaCompDevAX = true
		}
		if item.SaldoDevGirAX > 0.009 {
			item.TieneDiferenciaDevGirAX = true
		}

		// Marcar si el expediente SIAF tiene alguna fila con 'V' o 'F' en Estado Envío o Est Registro
		if estados, ok := expedientesEstadosVF[item.Expediente]; ok {
			item.TieneEstadoV = true
			hasV := estados["V"]
			hasF := estados["F"]
			if hasV && hasF {
				item.EstadoVF = "V/F"
			} else if hasF {
				item.EstadoVF = "F"
			} else {
				item.EstadoVF = "V"
			}
		}

		resumen.TotalCompromiso += item.Compromiso
		resumen.TotalDevengado += item.Devengado
		resumen.TotalGirado += item.Girado
		resumen.TotalSaldoCompDev += item.SaldoCompDev
		resumen.TotalSaldoDevGir += item.SaldoDevGir

		resumen.Items = append(resumen.Items, item)
	}

	for _, det := range acumuladorDetalle {
		det.Compromiso = redondear(det.Compromiso)
		det.Devengado = redondear(det.Devengado)
		det.Girado = redondear(det.Girado)
		det.Monto = det.Compromiso // Total comprometido por clasificador/meta
		det.SaldoCompDev = redondear(det.Compromiso - det.Devengado)
		det.SaldoDevGir = redondear(det.Devengado - det.Girado)

		if det.SaldoCompDev > 0.009 {
			det.TieneDiferenciaCompDev = true
		}
		if det.SaldoDevGir > 0.009 {
			det.TieneDiferenciaDevGir = true
		}

		det.CompromisoAX = redondear(det.CompromisoAX)
		det.DevengadoAX = redondear(det.DevengadoAX)
		det.GiradoAX = redondear(det.GiradoAX)
		det.SaldoCompDevAX = redondear(det.CompromisoAX - det.DevengadoAX)
		det.SaldoDevGirAX = redondear(det.DevengadoAX - det.GiradoAX)
		if det.SaldoCompDevAX > 0.009 {
			det.TieneDiferenciaCompDevAX = true
		}
		if det.SaldoDevGirAX > 0.009 {
			det.TieneDiferenciaDevGirAX = true
		}

		resumen.Detalles = append(resumen.Detalles, det)
	}

	// Ordenar detalles por Expediente, Clasificador y SecFunc
	sort.Slice(resumen.Detalles, func(i, j int) bool {
		expI, errI := strconv.Atoi(resumen.Detalles[i].Expediente)
		expJ, errJ := strconv.Atoi(resumen.Detalles[j].Expediente)
		if errI == nil && errJ == nil && expI != expJ {
			return expI < expJ
		}
		if resumen.Detalles[i].Expediente != resumen.Detalles[j].Expediente {
			return resumen.Detalles[i].Expediente < resumen.Detalles[j].Expediente
		}
		if resumen.Detalles[i].Clasificador != resumen.Detalles[j].Clasificador {
			return resumen.Detalles[i].Clasificador < resumen.Detalles[j].Clasificador
		}
		return resumen.Detalles[i].SecFunc < resumen.Detalles[j].SecFunc
	})

	resumen.TotalCompromiso = redondear(resumen.TotalCompromiso)
	resumen.TotalDevengado = redondear(resumen.TotalDevengado)
	resumen.TotalGirado = redondear(resumen.TotalGirado)
	resumen.TotalSaldoCompDev = redondear(resumen.TotalSaldoCompDev)
	resumen.TotalSaldoDevGir = redondear(resumen.TotalSaldoDevGir)
	resumen.TotalExpedientes = len(resumen.Items)

	// Ordenar ítems por Expediente y Genérica
	sort.Slice(resumen.Items, func(i, j int) bool {
		expI, errI := strconv.Atoi(resumen.Items[i].Expediente)
		expJ, errJ := strconv.Atoi(resumen.Items[j].Expediente)
		if errI == nil && errJ == nil && expI != expJ {
			return expI < expJ
		}
		if resumen.Items[i].Expediente != resumen.Items[j].Expediente {
			return resumen.Items[i].Expediente < resumen.Items[j].Expediente
		}
		return resumen.Items[i].Generica < resumen.Items[j].Generica
	})

	// Extraer listas ordenadas de Rubros, TRs y Genéricas
	for r := range rubrosSet {
		resumen.RubrosDisponibles = append(resumen.RubrosDisponibles, r)
	}
	sort.Strings(resumen.RubrosDisponibles)

	for tr := range trSet {
		resumen.TiposRecursoDisponibles = append(resumen.TiposRecursoDisponibles, tr)
	}
	sort.Strings(resumen.TiposRecursoDisponibles)

	for g := range genericasSet {
		resumen.GenericasDisponibles = append(resumen.GenericasDisponibles, g)
	}
	sort.Strings(resumen.GenericasDisponibles)

	return resumen, nil
}

// FiltrarItems filtra la lista de operaciones según los criterios seleccionados
func FiltrarItems(items []*OperacionSIAF, f FiltroConsulta) []*OperacionSIAF {
	var filtrados []*OperacionSIAF
	busq := strings.ToUpper(strings.TrimSpace(f.Busqueda))
	soloAX := f.EstadoEnvio == "solo_ax"

	// Si se solicita "Solo Aprobados (A y X)", proyectar las columnas *_ax y excluir expedientes 100% en V/F
	fuente := items
	if soloAX {
		fuente = make([]*OperacionSIAF, 0, len(items))
		for _, orig := range items {
			if orig.TieneEstadoV && math.Abs(orig.CompromisoAX) < 0.0001 && math.Abs(orig.DevengadoAX) < 0.0001 &&
				math.Abs(orig.GiradoAX) < 0.0001 && math.Abs(orig.PagadoAX) < 0.0001 {
				continue
			}
			clon := *orig
			clon.Compromiso = orig.CompromisoAX
			clon.Devengado = orig.DevengadoAX
			clon.Girado = orig.GiradoAX
			clon.Pagado = orig.PagadoAX
			clon.SaldoCompDev = orig.SaldoCompDevAX
			clon.SaldoDevGir = orig.SaldoDevGirAX
			clon.TieneDiferenciaCompDev = orig.TieneDiferenciaCompDevAX
			clon.TieneDiferenciaDevGir = orig.TieneDiferenciaDevGirAX
			fuente = append(fuente, &clon)
		}
	}

	// 1. Identificar qué expedientes cumplen con las condiciones de saldo a nivel de expediente (Opción 2)
	expedientesConSaldo := make(map[string]bool)
	if f.TipoSaldo != "" && f.TipoSaldo != "todos" {
		for _, item := range fuente {
			cumple := false
			switch f.TipoSaldo {
			case "c_gt_d":
				cumple = item.TieneDiferenciaCompDev
			case "d_gt_g":
				cumple = item.TieneDiferenciaDevGir
			case "ambos":
				cumple = item.TieneDiferenciaCompDev && item.TieneDiferenciaDevGir
			case "con_diferencia":
				cumple = item.TieneDiferenciaCompDev || item.TieneDiferenciaDevGir
			}
			if cumple {
				expedientesConSaldo[item.Expediente] = true
			}
		}
	}

	for _, item := range fuente {
		if f.Rubro != "" && f.Rubro != "todos" && item.Rubro != f.Rubro {
			continue
		}
		if f.TipoRecurso != "" && f.TipoRecurso != "todos" && item.TipoRecurso != f.TipoRecurso {
			continue
		}
		if f.Generica != "" && f.Generica != "todos" && item.Generica != f.Generica {
			continue
		}
		if (f.EstadoEnvio == "con_v" || f.EstadoEnvio == "con_vf") && !item.TieneEstadoV {
			continue
		}
		if (f.EstadoEnvio == "sin_v" || f.EstadoEnvio == "sin_vf") && item.TieneEstadoV {
			continue
		}

		// Filtro de saldo a nivel de expediente (Opción 2) y búsqueda integral (Opción 1)
		if f.TipoSaldo != "" && f.TipoSaldo != "todos" {
			coincideBusqExp := busq != "" && strings.Contains(strings.ToUpper(item.Expediente), busq)
			if !expedientesConSaldo[item.Expediente] && !coincideBusqExp {
				continue
			}
		}

		if busq != "" {
			coincideExp := strings.Contains(strings.ToUpper(item.Expediente), busq)
			coincideGen := strings.Contains(strings.ToUpper(item.Generica), busq)
			if !coincideExp && !coincideGen {
				continue
			}
		}

		filtrados = append(filtrados, item)
	}
	return filtrados
}

// ExportarResultadosExcel genera un archivo Excel con formato profesional
func ExportarResultadosExcel(items []*OperacionSIAF, w io.Writer) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Diferencias SIAF"
	f.SetSheetName(f.GetSheetName(0), sheet)

	// Estilo encabezado
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#1A365D"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return err
	}

	// Estilos de alerta y moneda
	monedaStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 4, // "#,##0.00"
	})
	alertaStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 4,
		Font:   &excelize.Font{Color: "#9C0006", Bold: true},
		Fill:   excelize.Fill{Type: "pattern", Color: []string{"#FFC7CE"}, Pattern: 1},
	})

	headers := []string{
		"Año Ejec", "Expediente SIAF", "Rubro (RB)", "Tipo Recurso (TR)",
		"Genérica", "Compromiso (S/.)", "Devengado (S/.)", "Girado (S/.)",
		"Saldo Comp - Dev (S/.)", "Saldo Dev - Gir (S/.)", "Estado V / F",
	}

	centerStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	for colIdx, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	for rIdx, item := range items {
		row := rIdx + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), item.AnoEje)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.Expediente)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), item.Rubro)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), item.TipoRecurso)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), item.Generica)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), item.Compromiso)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), item.Devengado)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), item.Girado)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), item.SaldoCompDev)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), item.SaldoDevGir)

		estadoVStr := "NO"
		if item.EstadoVF != "" {
			estadoVStr = item.EstadoVF
		} else if item.TieneEstadoV {
			estadoVStr = "SÍ"
		}
		f.SetCellValue(sheet, fmt.Sprintf("K%d", row), estadoVStr)
		f.SetCellStyle(sheet, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), centerStyle)

		// Formato numérico
		for _, col := range []string{"F", "G", "H"} {
			f.SetCellStyle(sheet, fmt.Sprintf("%s%d", col, row), fmt.Sprintf("%s%d", col, row), monedaStyle)
		}

		// Destacar saldos > 0 en rojo/alerta
		if item.TieneDiferenciaCompDev {
			f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), alertaStyle)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), monedaStyle)
		}

		if item.TieneDiferenciaDevGir {
			f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), alertaStyle)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), monedaStyle)
		}
	}

	// Ajustar ancho de columnas
	f.SetColWidth(sheet, "A", "A", 10)
	f.SetColWidth(sheet, "B", "B", 16)
	f.SetColWidth(sheet, "C", "D", 16)
	f.SetColWidth(sheet, "E", "E", 12)
	f.SetColWidth(sheet, "F", "J", 18)
	f.SetColWidth(sheet, "K", "K", 16)

	return f.Write(w)
}

// ExportarResumenEjecutivoExcel genera un archivo Excel (.xlsx) estructurado con la vista agregada ejecutiva
func ExportarResumenEjecutivoExcel(resumen *ResumenEjecutivoResponse, w io.Writer) error {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Estilos
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#0F172A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	totalStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#0F172A", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E2E8F0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	totalNumStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#0F172A", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E2E8F0"}, Pattern: 1},
		NumFmt:    4, // "#,##0.00"
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	totalCenterStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#0F172A", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E2E8F0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	monedaStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt:    4,
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	alertaStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt:    4,
		Font:      &excelize.Font{Color: "#9C0006", Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#FFC7CE"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "right", Vertical: "center"},
	})
	centerStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	headers := []string{
		"Año", "Rubro (RB)", "Tipo Recurso (TR)", "Genérica",
		"Compromiso (S/.)", "Devengado (S/.)", "Girado (S/.)",
		"Saldo Comp - Dev (S/.)", "Saldo Dev - Gir (S/.)", "N° Expedientes",
	}

	for colIdx, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	for rIdx, item := range resumen.Items {
		row := rIdx + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), item.AnoEje)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.Rubro)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), item.TipoRecurso)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), item.Generica)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), item.Compromiso)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), item.Devengado)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), item.Girado)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), item.SaldoCompDev)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), item.SaldoDevGir)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), item.TotalExpedientes)

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("D%d", row), centerStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), centerStyle)

		// Formato numérico en Compromiso, Devengado, Girado
		for _, col := range []string{"E", "F", "G"} {
			f.SetCellStyle(sheet, fmt.Sprintf("%s%d", col, row), fmt.Sprintf("%s%d", col, row), monedaStyle)
		}

		// Destacar saldos > 0
		if item.SaldoCompDev > 0.009 {
			f.SetCellStyle(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), alertaStyle)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), monedaStyle)
		}

		if item.SaldoDevGir > 0.009 {
			f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), alertaStyle)
		} else {
			f.SetCellStyle(sheet, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), monedaStyle)
		}
	}

	// Fila final de Totales
	totalRow := len(resumen.Items) + 2
	f.MergeCell(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("D%d", totalRow))
	f.SetCellValue(sheet, fmt.Sprintf("A%d", totalRow), "TOTAL GENERAL")
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("D%d", totalRow), totalStyle)

	f.SetCellValue(sheet, fmt.Sprintf("E%d", totalRow), resumen.TotalCompromiso)
	f.SetCellStyle(sheet, fmt.Sprintf("E%d", totalRow), fmt.Sprintf("E%d", totalRow), totalNumStyle)

	f.SetCellValue(sheet, fmt.Sprintf("F%d", totalRow), resumen.TotalDevengado)
	f.SetCellStyle(sheet, fmt.Sprintf("F%d", totalRow), fmt.Sprintf("F%d", totalRow), totalNumStyle)

	f.SetCellValue(sheet, fmt.Sprintf("G%d", totalRow), resumen.TotalGirado)
	f.SetCellStyle(sheet, fmt.Sprintf("G%d", totalRow), fmt.Sprintf("G%d", totalRow), totalNumStyle)

	f.SetCellValue(sheet, fmt.Sprintf("H%d", totalRow), resumen.TotalSaldoCompDev)
	f.SetCellStyle(sheet, fmt.Sprintf("H%d", totalRow), fmt.Sprintf("H%d", totalRow), totalNumStyle)

	f.SetCellValue(sheet, fmt.Sprintf("I%d", totalRow), resumen.TotalSaldoDevGir)
	f.SetCellStyle(sheet, fmt.Sprintf("I%d", totalRow), fmt.Sprintf("I%d", totalRow), totalNumStyle)

	f.SetCellValue(sheet, fmt.Sprintf("J%d", totalRow), resumen.TotalExpedientes)
	f.SetCellStyle(sheet, fmt.Sprintf("J%d", totalRow), fmt.Sprintf("J%d", totalRow), totalCenterStyle)

	// Ancho de columnas
	f.SetColWidth(sheet, "A", "A", 10)
	f.SetColWidth(sheet, "B", "C", 16)
	f.SetColWidth(sheet, "D", "D", 12)
	f.SetColWidth(sheet, "E", "I", 20)
	f.SetColWidth(sheet, "J", "J", 16)

	return f.Write(w)
}
