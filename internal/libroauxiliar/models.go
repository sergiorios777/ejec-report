package libroauxiliar

import (
	"fmt"
	"strconv"
	"strings"
)

// MovimientoSIAF representa un movimiento financiero individual extraído del Formato B (Fase R) o Formato A (Fase G)
type MovimientoSIAF struct {
	ID                 int64   `json:"id"`
	Fuente             string  `json:"fuente"`         // "formato_b" (Ingreso) o "formato_a" (Gasto)
	TipoMovimiento     string  `json:"tipoMovimiento"` // "I" (Ingreso) o "G" (Gasto/Salida)
	AnoEje             string  `json:"anoEje"`
	Mes                int     `json:"mes"`
	FechaDocB          string  `json:"fechaDocB"` // Formato ISO YYYY-MM-DD
	Expediente         string  `json:"expediente"`
	Fase               string  `json:"fase"` // "R" o "G"
	Secuencia          string  `json:"secuencia"`
	Correlativo        string  `json:"correlativo"`
	TipoOperacion      string  `json:"tipoOperacion"`
	TipoGiro           string  `json:"tipoGiro"`
	Rubro              string  `json:"rubro"`
	TipoRecurso        string  `json:"tipoRecurso"`
	Clasificador       string  `json:"clasificador"`
	Generica           string  `json:"generica"`
	AnoCta             string  `json:"anoCta"`
	Bnc                string  `json:"bnc"`
	Cta                string  `json:"cta"`
	CuentaSIAF         string  `json:"cuentaSiaf"` // Combinación Año-Bnc-Cta
	CodDocB            string  `json:"codDocB"`
	NumDocB            string  `json:"numDocB"`
	RUCProveedor       string  `json:"rucProveedor"`
	NombreBeneficiario string  `json:"nombreBeneficiario"`
	Detalle            string  `json:"detalle"`
	Monto              float64 `json:"monto"`
	EstRegistro        string  `json:"estRegistro"` // "A", "V", "R", "F", etc. (nunca "D")
	EstadoEnvio        string  `json:"estadoEnvio"`
	EsSaldoBalance     bool    `json:"esSaldoBalance"`    // true si Genérica de ingreso es "1.9"
	EsSinClasificador  bool    `json:"esSinClasificador"` // true si Clasificador es "0.0.0.0.0.0" / Genérica "0.0"
}

// EsEstadoDistintoA indica si el registro tiene un Est Registro diferente de "A"
func (m *MovimientoSIAF) EsEstadoDistintoA() bool {
	est := strings.ToUpper(strings.TrimSpace(m.EstRegistro))
	return est != "" && est != "A"
}

// FilaLibroAuxiliar representa una línea procesada y lista para exportar en el Libro Auxiliar SIAF
type FilaLibroAuxiliar struct {
	NumeroOrden        int     `json:"numeroOrden"`
	Fecha              string  `json:"fecha"`             // DD/MM/YYYY para visualización (01/01/<Año> en Saldo de Balance)
	FechaISO           string  `json:"fechaISO"`          // YYYY-MM-DD para ordenamiento
	FechaSIAFOriginal  string  `json:"fechaSiafOriginal"` // DD/MM/YYYY real registrada en el SIAF (para Saldos de Balance 1.9)
	Expediente         string  `json:"expediente"`
	CuentaSIAF         string  `json:"cuentaSiaf"`
	Rubro              string  `json:"rubro"`
	TipoRecurso        string  `json:"tipoRecurso"`
	RubroTR            string  `json:"rubroTR"`
	Clasificador       string  `json:"clasificador"`
	TipoGiro           string  `json:"tipoGiro"`
	Detalle            string  `json:"detalle"`
	CodDocB            string  `json:"codDocB"`
	NumDocB            string  `json:"numDocB"`
	RUCProveedor       string  `json:"rucProveedor"`
	NombreBeneficiario string  `json:"nombreBeneficiario"`
	TipoMovimiento     string  `json:"tipoMovimiento"` // "I", "G" o "SI" (Saldo Inicial)
	Ingreso            float64 `json:"ingreso"`
	Salida             float64 `json:"salida"`
	Saldo              float64 `json:"saldo"`
	EstRegistro        string  `json:"estRegistro"`
	EsSaldoInicial     bool    `json:"esSaldoInicial"` // true para la 1ra línea de meses > 1 ("Saldo Final Acumulado del mes anterior")
	EsEstadoDistintoA  bool    `json:"esEstadoDistintoA"`
	EsSaldoBalance     bool    `json:"esSaldoBalance"`
	EsSinClasificador  bool    `json:"esSinClasificador"`
}

// DebeResaltarNegrita indica si la fila debe mostrarse en negrita (Saldo Inicial, Saldo de Balance 1.9 o Est Registro != 'A')
func (f *FilaLibroAuxiliar) DebeResaltarNegrita() bool {
	return f.EsSaldoInicial || f.EsSaldoBalance || f.EsEstadoDistintoA
}

// DetalleFormateado retorna el texto multilínea del detalle con sus etiquetas para las vistas HTML, Excel y PDF
func (f *FilaLibroAuxiliar) DetalleFormateado() string {
	return FormatearDetalleConEtiquetas(f)
}

// FiltroLibroAuxiliar define los criterios de configuración y filtrado del reporte y módulo
type FiltroLibroAuxiliar struct {
	AnoEje        string `json:"anoEje"`
	Mes           int    `json:"mes"` // 1..12, 0 para todos los meses
	Rubro         string `json:"rubro"`
	TipoRecurso   string `json:"tipoRecurso"`
	ClasifIngreso string `json:"clasifIngreso"`
	ClasifGasto   string `json:"clasifGasto"`
	Expediente    string `json:"expediente"`
	CuentaSIAF    string `json:"cuentaSiaf"`
	Detalle       string `json:"detalle"`
	ModoVista     string `json:"modoVista"` // "detallado" (default) o "consolidado"
	Pagina        int    `json:"pagina"`    // Página actual (1-indexed, default 1)
	PorPagina     int    `json:"porPagina"` // Registros por página (default 100)
}

// PaginacionLibroAuxiliar contiene los metadatos de paginación para la vista del módulo Libro Auxiliar
type PaginacionLibroAuxiliar struct {
	PaginaActual   int  `json:"paginaActual"`
	PorPagina      int  `json:"porPagina"`
	TotalRegistros int  `json:"totalRegistros"`
	TotalPaginas   int  `json:"totalPaginas"`
	Desde          int  `json:"desde"`
	Hasta          int  `json:"hasta"`
	TienePrev      bool `json:"tienePrev"`
	TieneNext      bool `json:"tieneNext"`
	PrevPagina     int  `json:"prevPagina"`
	NextPagina     int  `json:"nextPagina"`
}

// ResultadoPaginadoLibroAuxiliar agrupa los registros de la página solicitada y el reporte con totales globales
type ResultadoPaginadoLibroAuxiliar struct {
	Reporte    *ReporteLibroAuxiliarData `json:"reporte"`
	Items      []*FilaLibroAuxiliar      `json:"items"`
	Paginacion PaginacionLibroAuxiliar   `json:"paginacion"`
	Filtro     FiltroLibroAuxiliar       `json:"filtro"`
}

// ReporteLibroAuxiliarData contiene las filas procesadas y los totales analíticos para exportación Excel y PDF
type ReporteLibroAuxiliarData struct {
	AnoEje                    string               `json:"anoEje"`
	Mes                       int                  `json:"mes"`
	NombreMes                 string               `json:"nombreMes"`
	ModoVista                 string               `json:"modoVista"`
	FiltroDesc                string               `json:"filtroDesc"`
	Items                     []*FilaLibroAuxiliar `json:"items"`
	TieneSaldoInicial         bool                 `json:"tieneSaldoInicial"`
	SaldoInicialMesAnterior   float64              `json:"saldoInicialMesAnterior"`
	TotalIngresos             float64              `json:"totalIngresos"`
	TotalIngresosOperativos   float64              `json:"totalIngresosOperativos"`   // Sin Saldo de Balance 1.9
	TotalIngresosSaldoBalance float64              `json:"totalIngresosSaldoBalance"` // Solo Genérica 1.9
	TotalSalidas              float64              `json:"totalSalidas"`
	SaldoFinal                float64              `json:"saldoFinal"`
	SaldoOperativo            float64              `json:"saldoOperativo"` // SaldoFinal excluyendo Saldo de Balance 1.9
	CountSaldoBalance         int                  `json:"countSaldoBalance"`
	CountEstadoDistintoA      int                  `json:"countEstadoDistintoA"`
	CountSinClasificador      int                  `json:"countSinClasificador"`
}

// LimpiarCodigoSIAF elimina sufijos decimales ".0" o notación científica provenientes de celdas numéricas de Excel
func LimpiarCodigoSIAF(val string) string {
	val = strings.TrimSpace(val)
	if val == "" {
		return ""
	}
	if strings.HasSuffix(val, ".0") {
		val = strings.TrimSuffix(val, ".0")
	}
	if strings.ContainsAny(val, "eE") {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return fmt.Sprintf("%.0f", f)
		}
	}
	return val
}

// NormalizarCuentaSIAF estandariza Año, Bnc y Cta. y devuelve además el código compuesto "Año-Bnc-Cta"
func NormalizarCuentaSIAF(ano, bnc, cta string) (string, string, string, string) {
	a := LimpiarCodigoSIAF(ano)
	b := LimpiarCodigoSIAF(bnc)
	c := LimpiarCodigoSIAF(cta)

	if b != "" {
		if num, err := strconv.Atoi(b); err == nil && num >= 0 && len(b) < 3 {
			b = fmt.Sprintf("%03d", num)
		}
	}
	if c != "" {
		if num, err := strconv.Atoi(c); err == nil && num >= 0 && len(c) < 3 {
			c = fmt.Sprintf("%03d", num)
		}
	}

	if a == "" && b == "" && c == "" {
		return "", "", "", ""
	}
	return a, b, c, fmt.Sprintf("%s-%s-%s", a, b, c)
}

// NormalizarClasificadorSIAF limpia espacios internos en clasificadores como "2.3. 1 5. 1 2" -> "2.3.1.5.1.2"
func NormalizarClasificadorSIAF(clasif string) string {
	limpio := strings.TrimSpace(strings.ReplaceAll(clasif, " ", ""))
	return limpio
}

// ConstruirDetalleMovimiento arma la glosa/detalle multilínea combinando Cod. Doc. B, Num. Doc. B, Proveedor y Nombre Proveedor/Beneficiario
func ConstruirDetalleMovimiento(codDocB, numDocB, proveedor, nombreBeneficiario string) string {
	codDocB = LimpiarCodigoSIAF(codDocB)
	numDocB = LimpiarCodigoSIAF(numDocB)
	proveedor = LimpiarCodigoSIAF(proveedor)
	nombreBeneficiario = strings.TrimSpace(nombreBeneficiario)

	var lineas []string

	// Línea 1: Documento B (Cod. Doc. B y Num. Doc. B)
	if codDocB != "" && numDocB != "" {
		lineas = append(lineas, fmt.Sprintf("Doc.B: %s-%s", codDocB, numDocB))
	} else if codDocB != "" {
		lineas = append(lineas, fmt.Sprintf("Doc.B: %s", codDocB))
	} else if numDocB != "" {
		lineas = append(lineas, fmt.Sprintf("Doc.B: %s", numDocB))
	}

	// Línea 2: Proveedor y Nombre Proveedor/Beneficiario
	if proveedor != "" && nombreBeneficiario != "" {
		lineas = append(lineas, fmt.Sprintf("Benef: %s - %s", proveedor, nombreBeneficiario))
	} else if nombreBeneficiario != "" {
		lineas = append(lineas, fmt.Sprintf("Benef: %s", nombreBeneficiario))
	} else if proveedor != "" {
		lineas = append(lineas, fmt.Sprintf("Prov: %s", proveedor))
	}

	return strings.Join(lineas, "\n")
}

// FormatearFechaVisual convierte "2026-01-15" a "15/01/2026"
func FormatearFechaVisual(fechaISO string) string {
	fechaISO = strings.TrimSpace(fechaISO)
	if len(fechaISO) == 10 && fechaISO[4] == '-' && fechaISO[7] == '-' {
		return fmt.Sprintf("%s/%s/%s", fechaISO[8:10], fechaISO[5:7], fechaISO[0:4])
	}
	return fechaISO
}

// NombreMesEspanol retorna el nombre completo del mes (1..12) o "Todos los meses" para 0
func NombreMesEspanol(mes int) string {
	meses := []string{
		"Todos los meses",
		"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
		"Julio", "Agosto", "Setiembre", "Octubre", "Noviembre", "Diciembre",
	}
	if mes >= 1 && mes <= 12 {
		return meses[mes]
	}
	return "Todos los meses"
}

// =========================================================================
// MODELOS DE AUDITORÍA Y VERIFICACIÓN (CUT TECHOS FINANCIEROS)
// =========================================================================

// Constantes de estados de conciliación en la auditoría de Techos Financieros CUT
const (
	EstadoAuditoriaCoincidente       = "COINCIDENTE"
	EstadoAuditoriaDesajusteFecha    = "DESAJUSTE_FECHA"
	EstadoAuditoriaDesajusteConcepto = "DESAJUSTE_CONCEPTO"
	EstadoAuditoriaDesajusteMonto    = "DESAJUSTE_MONTO"
	EstadoAuditoriaObservadoEstado   = "OBSERVADO_ESTADO"
	EstadoAuditoriaFaltanteEnSIAF    = "FALTANTE_EN_SIAF"
	EstadoAuditoriaFaltanteEnCUT     = "FALTANTE_EN_CUT"
)

// RegistroTechoCUT representa una fila individual del Reporte de Techos Financieros de la CUT MEF
type RegistroTechoCUT struct {
	ID                int64   `json:"id"`
	AnoEje            string  `json:"anoEje"`
	Mes               int     `json:"mes"`
	NombreMes         string  `json:"nombreMes"`
	Dia               int     `json:"dia"`
	Fecha             string  `json:"fecha"` // Formato ISO YYYY-MM-DD
	Rubro             string  `json:"rubro"`
	NombreRubro       string  `json:"nombreRubro"`
	TipoRecurso       string  `json:"tipoRecurso"`
	NombreTipoRecurso string  `json:"nombreTipoRecurso"`
	CuentaSIAF        string  `json:"cuentaSiaf"`
	Concepto          string  `json:"concepto"` // "ASIGNACION" o "INTERESES"
	Monto             float64 `json:"monto"`
	Entidad           string  `json:"entidad"`
	NombreArchivo     string  `json:"nombreArchivo"`
	FechaCarga        string  `json:"fechaCarga"`
}

// ResultadoParseoTechoCUT agrupa la cabecera de identificación y las filas tabuladas de un archivo .xls/.xlsx de Techos Financieros CUT
type ResultadoParseoTechoCUT struct {
	NombreArchivo       string              `json:"nombreArchivo"`
	Entidad             string              `json:"entidad"`             // Celda E8
	NombreRubro         string              `json:"nombreRubro"`         // Celda E9
	NombreTipoRecurso   string              `json:"nombreTipoRecurso"`   // Celda E10
	Rubro               string              `json:"rubro"`               // Código SIAF identificado (ej. "07")
	TipoRecurso         string              `json:"tipoRecurso"`         // Código TR SIAF identificado (ej. "A")
	CuentaSIAF          string              `json:"cuentaSiaf"`          // Cuenta SIAF asociada de Formatos A/B (ej. "2010-001-045")
	AnoEje              string              `json:"anoEje"`              // Año principal detectado
	MesesDetectados     []int               `json:"mesesDetectados"`     // Lista de meses presentes en el archivo
	TieneTotalArchivo   bool                `json:"tieneTotalArchivo"`   // true si se encontró la fila "TOTAL" en col L
	TotalControlArchivo float64             `json:"totalControlArchivo"` // Monto en col R de la fila "TOTAL"
	TotalCalculado      float64             `json:"totalCalculado"`      // Suma real de las filas leídas
	CuadraTotalArchivo  bool                `json:"cuadraTotalArchivo"`  // true si TotalControlArchivo == TotalCalculado
	Items               []*RegistroTechoCUT `json:"items"`
}

// EstadoMesCUT indica el estado de carga de un mes específico (1..12) para una combinación Rubro + TR + Cuenta SIAF
type EstadoMesCUT struct {
	Mes            int     `json:"mes"`
	AbrevMes       string  `json:"abrevMes"`
	Cargado        bool    `json:"cargado"`
	TotalRegistros int     `json:"totalRegistros"`
	MontoTotal     float64 `json:"montoTotal"`
	NombreArchivo  string  `json:"nombreArchivo"`
}

// FilaMatrizCoberturaCUT representa una fila en el tablero de control de los 12 meses por Rubro / TR / Cuenta SIAF
type FilaMatrizCoberturaCUT struct {
	AnoEje            string         `json:"anoEje"`
	Rubro             string         `json:"rubro"`
	NombreRubro       string         `json:"nombreRubro"`
	TipoRecurso       string         `json:"tipoRecurso"`
	NombreTipoRecurso string         `json:"nombreTipoRecurso"`
	CuentaSIAF        string         `json:"cuentaSiaf"`
	Meses             []EstadoMesCUT `json:"meses"` // 12 elementos (Enero..Diciembre)
	MesesCargados     int            `json:"mesesCargados"`
	TotalRegistros    int            `json:"totalRegistros"`
	MontoAnual        float64        `json:"montoAnual"`
}

// FiltroAuditoriaLibroAuxiliar define los filtros para la comparación CUT vs. Libro Auxiliar SIAF
type FiltroAuditoriaLibroAuxiliar struct {
	AnoEje          string `json:"anoEje"`
	Mes             int    `json:"mes"` // 0 = Todos los meses con datos cargados, 1..12 = Mes específico
	Rubro           string `json:"rubro"`
	TipoRecurso     string `json:"tipoRecurso"`
	CuentaSIAF      string `json:"cuentaSiaf"`
	Concepto        string `json:"concepto"`        // "", "ASIGNACION", "INTERESES"
	EstadoAuditoria string `json:"estadoAuditoria"` // "", "COINCIDENTE", "DESAJUSTES", "FALTANTE_EN_SIAF", "FALTANTE_EN_CUT"
}

// ItemAuditoriaTechoCUT representa una línea del resultado de conciliación lado a lado (CUT vs. Libro Auxiliar Formato B)
type ItemAuditoriaTechoCUT struct {
	NumeroOrden      int     `json:"numeroOrden"`
	Estado           string  `json:"estado"`
	EtiquetaEstado   string  `json:"etiquetaEstado"`
	EsCoincidente    bool    `json:"esCoincidente"`
	EsDiscrepancia   bool    `json:"esDiscrepancia"`
	AnoEje           string  `json:"anoEje"`
	Mes              int     `json:"mes"`
	NombreMes        string  `json:"nombreMes"`
	Rubro            string  `json:"rubro"`
	TipoRecurso      string  `json:"tipoRecurso"`
	RubroTR          string  `json:"rubroTR"`
	CuentaSIAF       string  `json:"cuentaSiaf"`
	TieneCUT         bool    `json:"tieneCUT"`
	FechaCUT         string  `json:"fechaCUT"`    // DD/MM/YYYY
	FechaISOCUT      string  `json:"fechaISOCUT"` // YYYY-MM-DD
	ConceptoCUT      string  `json:"conceptoCUT"` // ASIGNACION / INTERESES
	MontoCUT         float64 `json:"montoCUT"`
	ArchivoCUT       string  `json:"archivoCUT"`
	TieneSIAF        bool    `json:"tieneSIAF"`
	FechaSIAF        string  `json:"fechaSIAF"`    // DD/MM/YYYY (Fecha Doc. B)
	FechaISOSIAF     string  `json:"fechaISOSIAF"` // YYYY-MM-DD
	ExpedienteSIAF   string  `json:"expedienteSIAF"`
	ClasificadorSIAF string  `json:"clasificadorSIAF"`
	ConceptoSIAF     string  `json:"conceptoSIAF"` // Inferido desde clasificador (1.5.1.* -> INTERESES, 1.4.* -> ASIGNACION)
	EstRegistroSIAF  string  `json:"estRegistroSIAF"`
	MontoSIAF        float64 `json:"montoSIAF"`
	Diferencia       float64 `json:"diferencia"` // MontoCUT - MontoSIAF
	Observacion      string  `json:"observacion"`
}

// ReporteAuditoriaTechosData contiene todos los resultados, KPIs y matriz de cobertura de los 12 meses
type ReporteAuditoriaTechosData struct {
	AnoEje             string                        `json:"anoEje"`
	Mes                int                           `json:"mes"`
	NombreMes          string                        `json:"nombreMes"`
	Filtro             FiltroAuditoriaLibroAuxiliar  `json:"filtro"`
	FiltroDesc         string                        `json:"filtroDesc"`
	TieneDatosCUT      bool                          `json:"tieneDatosCUT"`
	TotalRegistrosCUT  int                           `json:"totalRegistrosCUT"`
	TotalMontoCUT      float64                       `json:"totalMontoCUT"`
	TotalRegistrosSIAF int                           `json:"totalRegistrosSIAF"`
	TotalMontoSIAF     float64                       `json:"totalMontoSIAF"`
	DiferenciaNeta     float64                       `json:"diferenciaNeta"`
	CountCoincidentes  int                           `json:"countCoincidentes"`
	CountDesajustes    int                           `json:"countDesajustes"`
	CountFaltantesSIAF int                           `json:"countFaltantesSIAF"`
	CountFaltantesCUT  int                           `json:"countFaltantesCUT"`
	Items              []*ItemAuditoriaTechoCUT      `json:"items"`
	MatrizCobertura    []*FilaMatrizCoberturaCUT     `json:"matrizCobertura"`
}

// =========================================================================
// MODELOS DE AUDITORÍA Y VERIFICACIÓN FASE 2 (CUT REPORTE TOTAL GIRADOS)
// =========================================================================

// RegistroGiradoCUT representa una fila individual del Reporte Total Girados de la CUT MEF
type RegistroGiradoCUT struct {
	ID                int64   `json:"id"`
	AnoEje            string  `json:"anoEje"`            // Celda G21..n
	Mes               int     `json:"mes"`               // Celda K21..n (convertido a 1..12)
	NombreMes         string  `json:"nombreMes"`         // Ej. "Enero"
	Dia               int     `json:"dia"`               // Celda R21..n
	Fecha             string  `json:"fecha"`             // Formato ISO YYYY-MM-DD
	Rubro             string  `json:"rubro"`             // Celda M16 (ej. "07")
	NombreRubro       string  `json:"nombreRubro"`       // Celda P16
	TipoRecurso       string  `json:"tipoRecurso"`       // Celda M17 (ej. "A")
	NombreTipoRecurso string  `json:"nombreTipoRecurso"` // Celda P17
	CuentaSIAF        string  `json:"cuentaSiaf"`        // Cuenta SIAF asociada de Formato A/B
	Expediente        string  `json:"expediente"`        // Normalizado a 10 dígitos SIAF (ej. "0000000375")
	ExpedienteNum     int     `json:"expedienteNum"`     // Entero en celda V21..n (ej. 375)
	CodigoGirado      string  `json:"codigoGirado"`      // Celda AA21..n (encabezado "GIRADO" en Z19)
	Monto             float64 `json:"monto"`             // Celda AE21..n (encabezado "MONTO" en AG19; positivo o negativo)
	Estado            string  `json:"estado"`            // Celda AL21..n (encabezado "ESTADO" en AL19; usualmente "AUTORIZADO")
	Entidad           string  `json:"entidad"`           // Celda M15 + P15
	NombreArchivo     string  `json:"nombreArchivo"`
	FechaCarga        string  `json:"fechaCarga"`
}

// ResultadoParseoGiradoCUT agrupa la cabecera y los paquetes tabulados de un archivo .xls/.xlsx del Reporte Total Girados CUT
type ResultadoParseoGiradoCUT struct {
	NombreArchivo       string               `json:"nombreArchivo"`
	CodigoEntidad       string               `json:"codigoEntidad"`       // Celda M15 (ej. "301429")
	Entidad             string               `json:"entidad"`             // Celda P15
	Rubro               string               `json:"rubro"`               // Celda M16 (ej. "07")
	NombreRubro         string               `json:"nombreRubro"`         // Celda P16
	TipoRecurso         string               `json:"tipoRecurso"`         // Celda M17 (ej. "A")
	NombreTipoRecurso   string               `json:"nombreTipoRecurso"`   // Celda P17
	CuentaSIAF          string               `json:"cuentaSiaf"`          // Cuenta SIAF asociada (ej. "2010-001-045")
	AnoEje              string               `json:"anoEje"`              // Año principal detectado
	MesesDetectados     []int                `json:"mesesDetectados"`     // Lista de meses presentes en el archivo
	TotalPaquetes       int                  `json:"totalPaquetes"`       // Número de paquetes/páginas procesados
	TieneTotalArchivo   bool                 `json:"tieneTotalArchivo"`   // true si se encontró la fila "TOTAL" en col X
	TotalControlArchivo float64              `json:"totalControlArchivo"` // Monto en col AC de la fila "TOTAL"
	TotalCalculado      float64              `json:"totalCalculado"`      // Suma algebraica real de las filas leídas
	CuadraTotalArchivo  bool                 `json:"cuadraTotalArchivo"`  // true si TotalControlArchivo == TotalCalculado
	CountAnulaciones    int                  `json:"countAnulaciones"`    // Cantidad de filas con monto negativo
	Items               []*RegistroGiradoCUT `json:"items"`
}

// FiltroAuditoriaGiradosCUT define los filtros para la comparación de Total Girados CUT vs. Libro Auxiliar SIAF (Formato A)
type FiltroAuditoriaGiradosCUT struct {
	AnoEje          string `json:"anoEje"`
	Mes             int    `json:"mes"` // 0 = Todos los meses con datos cargados, 1..12 = Mes específico
	Rubro           string `json:"rubro"`
	TipoRecurso     string `json:"tipoRecurso"`
	CuentaSIAF      string `json:"cuentaSiaf"`
	Expediente      string `json:"expediente"`      // Filtro por expediente SIAF (ej. "375" o "234, 375")
	EstadoCUT       string `json:"estadoCut"`       // "", "AUTORIZADO", "NO_AUTORIZADO", "ANULACION"
	EstadoAuditoria string `json:"estadoAuditoria"` // "", "COINCIDENTE", "DISCREPANCIAS", "DESAJUSTES", "FALTANTE_EN_SIAF", "FALTANTE_EN_CUT"
	Pagina          int    `json:"pagina"`          // Página actual (1-indexed, default 1)
	PorPagina       int    `json:"porPagina"`       // Registros por página (default 100)
}

// ItemAuditoriaGiradoCUT representa una línea del resultado de conciliación lado a lado (Total Girados CUT vs. Libro Auxiliar Formato A)
type ItemAuditoriaGiradoCUT struct {
	NumeroOrden        int     `json:"numeroOrden"`
	Estado             string  `json:"estado"`
	EtiquetaEstado     string  `json:"etiquetaEstado"`
	EsCoincidente      bool    `json:"esCoincidente"`
	EsDiscrepancia     bool    `json:"esDiscrepancia"`
	AnoEje             string  `json:"anoEje"`
	Mes                int     `json:"mes"`
	NombreMes          string  `json:"nombreMes"`
	Rubro              string  `json:"rubro"`
	TipoRecurso        string  `json:"tipoRecurso"`
	RubroTR            string  `json:"rubroTR"`
	CuentaSIAF         string  `json:"cuentaSiaf"`
	TieneCUT           bool    `json:"tieneCUT"`
	FechaCUT           string  `json:"fechaCUT"`         // DD/MM/YYYY
	FechaISOCUT        string  `json:"fechaISOCUT"`      // YYYY-MM-DD
	ExpedienteCUT      string  `json:"expedienteCUT"`    // Ej. "0000000375"
	ExpedienteNumCUT   int     `json:"expedienteNumCUT"` // Ej. 375
	CodigoGiradoCUT    string  `json:"codigoGiradoCUT"`  // Celda AA (ej. "5", "20")
	EstadoCUT          string  `json:"estadoCUT"`        // Celda AL (ej. "AUTORIZADO")
	MontoCUT           float64 `json:"montoCUT"`
	ArchivoCUT         string  `json:"archivoCUT"`
	TieneSIAF          bool    `json:"tieneSIAF"`
	FechaSIAF          string  `json:"fechaSIAF"`    // DD/MM/YYYY (Fecha Doc. B)
	FechaISOSIAF       string  `json:"fechaISOSIAF"` // YYYY-MM-DD
	ExpedienteSIAF     string  `json:"expedienteSIAF"`
	SecuenciaSIAF      string  `json:"secuenciaSIAF"`      // Sub Reg. de Fase G (ej. "0005", "0020")
	DocumentoBSIAF     string  `json:"documentoBSIAF"`     // CodDocB-NumDocB
	BeneficiarioSIAF   string  `json:"beneficiarioSIAF"`   // Nombre Proveedor/Beneficiario
	ClasificadoresSIAF string  `json:"clasificadoresSIAF"` // Clasificador(es) asociados al giro
	EstRegistroSIAF    string  `json:"estRegistroSIAF"`
	MontoSIAF          float64 `json:"montoSIAF"`
	Diferencia         float64 `json:"diferencia"` // MontoCUT - MontoSIAF
	Observacion        string  `json:"observacion"`
}

// ReporteAuditoriaGiradosData contiene todos los resultados, KPIs y matriz de cobertura de los 12 meses para Total Girados CUT
type ReporteAuditoriaGiradosData struct {
	AnoEje                  string                    `json:"anoEje"`
	Mes                     int                       `json:"mes"`
	NombreMes               string                    `json:"nombreMes"`
	Filtro                  FiltroAuditoriaGiradosCUT `json:"filtro"`
	FiltroDesc              string                    `json:"filtroDesc"`
	TieneDatosCUT           bool                      `json:"tieneDatosCUT"`
	TotalRegistrosCUTGlobal int                       `json:"totalRegistrosCUTGlobal"`
	TotalMontoCUTGlobal     float64                   `json:"totalMontoCUTGlobal"`
	TotalRegistrosSIAFGlobal int                      `json:"totalRegistrosSIAFGlobal"`
	TotalMontoSIAFGlobal    float64                   `json:"totalMontoSIAFGlobal"`
	DiferenciaNetaGlobal    float64                   `json:"diferenciaNetaGlobal"`
	TotalRegistrosCUT       int                       `json:"totalRegistrosCUT"`
	TotalMontoCUT           float64                   `json:"totalMontoCUT"`
	TotalRegistrosSIAF      int                       `json:"totalRegistrosSIAF"`
	TotalMontoSIAF          float64                   `json:"totalMontoSIAF"`
	DiferenciaNeta          float64                   `json:"diferenciaNeta"`
	CountCoincidentes       int                       `json:"countCoincidentes"`
	CountDesajustes         int                       `json:"countDesajustes"`
	CountFaltantesSIAF      int                       `json:"countFaltantesSIAF"`
	CountFaltantesCUT       int                       `json:"countFaltantesCUT"`
	Items                   []*ItemAuditoriaGiradoCUT `json:"items"`
	Paginacion              PaginacionLibroAuxiliar   `json:"paginacion"`
	MatrizCobertura         []*FilaMatrizCoberturaCUT `json:"matrizCobertura"`
}


