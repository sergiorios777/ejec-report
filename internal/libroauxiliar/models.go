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
	FuenteSaldoInicial string  `json:"fuenteSaldoInicial"` // "", "OFICIAL_CUT", "MANUAL", "FORMATO_B"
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
	AlcanceEstado string `json:"alcanceEstado"` // "" (Incluir inminentes A,X,V,F,B), "AX" (Solo Aprobados A y X), "VFB" (Solo inminentes V,F,B)
	ModoVista     string `json:"modoVista"`     // "detallado" (default) o "consolidado"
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
	FuenteSaldoInicialDesc    string               `json:"fuenteSaldoInicialDesc"` // Resumen de fuentes aplicadas en apertura (ej. "Saldo Oficial CUT", "Saldo Manual", "Formato B")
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
	AlcanceSIAF     string `json:"alcanceSiaf"`     // "AX" (default: Solo Aprobados A y X) o "TODOS" (Incluir V, F, B)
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
	AlcanceSIAF     string `json:"alcanceSiaf"`     // "AX" (default: Solo Aprobados A y X) o "TODOS" (Incluir V, F, B)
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

// =========================================================================
// MODELOS DE AUDITORÍA Y VERIFICACIÓN FASE 3 (ESTADOS BANCARIOS ELECTRÓNICOS BN + PUENTE YG)
// =========================================================================

// Constantes adicionales de estado para auditoría EEE BN y Puente YG
const (
	EstadoAuditoriaFaltanteEnEEE = "FALTANTE_EN_EEE"
)

// MapaCuentaEEEBN vincula un número de cuenta corriente del Banco de la Nación (SIAFMIB)
// con su Rubro, TR, Cuenta SIAF de recaudo BN y Subcuenta SIAF CUT asociada.
type MapaCuentaEEEBN struct {
	ID             int64  `json:"id"`
	NumeroCuentaBN string `json:"numeroCuentaBN"` // Ej. "00521042133"
	NombreCuentaBN string `json:"nombreCuentaBN"` // Ej. "MUNI.DIST.PUNCHANA (Impuestos Municipales)"
	Rubro          string `json:"rubro"`          // Ej. "08" o "09"
	TipoRecursoBN  string `json:"tipoRecursoBN"`  // Ej. "0"
	CuentaSIAFBN   string `json:"cuentaSiafBN"`   // Ej. "2010-001-043" o "2014-001-051"
	CuentaSIAFCUT  string `json:"cuentaSiafCUT"`  // Ej. "2021-001-066" o "2022-001-067"
	TipoRecursoCUT string `json:"tipoRecursoCUT"` // Ej. "7"
}

// MovimientoEEEBN representa una fila del archivo Excel "Estados Bancarios Electrónicos" (SIAFMIB)
type MovimientoEEEBN struct {
	ID              int64   `json:"id"`
	AnoEje          string  `json:"anoEje"`
	Mes             int     `json:"mes"`
	Dia             int     `json:"dia"`
	Fecha           string  `json:"fecha"` // YYYY-MM-DD
	NumeroCuentaBN  string  `json:"numeroCuentaBN"`
	NombreCuentaBN  string  `json:"nombreCuentaBN"`
	CodigoEntidad   string  `json:"codigoEntidad"`
	Entidad         string  `json:"entidad"`
	Rubro           string  `json:"rubro"`
	TipoRecurso     string  `json:"tipoRecurso"`
	CuentaSIAF      string  `json:"cuentaSiaf"`
	Transaccion     string  `json:"transaccion"`     // CHEQUES PAGADORES, ENTREGA EFECTIVO, NOTAS DE ABONO, NOTAS DE CARGO, etc.
	Codificacion    string  `json:"codificacion"`    // 80763793, EE 0529, VA 3116, NOT 0521, INT/ABO., etc.
	ChequeNorm      string  `json:"chequeNorm"`      // Primeros 8 dígitos numéricos del cheque (para cruce con Doc.B 065 en SIAF)
	Cargo           float64 `json:"cargo"`           // Columna M (salida de la cuenta BN)
	Abono           float64 `json:"abono"`           // Columna O (ingreso a la cuenta BN)
	Saldo           float64 `json:"saldo"`           // Columna Q (saldo bancario en la fila)
	EsSaldoInicial  bool    `json:"esSaldoInicial"`  // true para fila "SALDO INICIAL"
	OrdenArchivo    int     `json:"ordenArchivo"`    // Secuencia en el archivo original
	PeriodoDesde    string  `json:"periodoDesde"`    // YYYY-MM-DD (extraído de G10)
	PeriodoHasta    string  `json:"periodoHasta"`    // YYYY-MM-DD (extraído de G10)
	NombreArchivo   string  `json:"nombreArchivo"`
}

// ResultadoParseoEEEBN agrupa la cabecera y movimientos extraídos de un archivo EEE (.xls / .xlsx)
type ResultadoParseoEEEBN struct {
	NombreArchivo       string             `json:"nombreArchivo"`
	CodigoEntidad       string             `json:"codigoEntidad"` // Ej. "301429"
	Entidad             string             `json:"entidad"`       // Ej. "MUNICIPALIDAD DISTRITAL DE PUNCHANA"
	NumeroCuentaBN      string             `json:"numeroCuentaBN"`
	NombreCuentaBN      string             `json:"nombreCuentaBN"`
	Rubro               string             `json:"rubro"`
	TipoRecurso         string             `json:"tipoRecurso"`
	CuentaSIAF          string             `json:"cuentaSiaf"`
	AnoEje              string             `json:"anoEje"`
	PeriodoTexto        string             `json:"periodoTexto"` // Ej. "Del 01/01/2026 Al 23/11/2026"
	PeriodoDesde        string             `json:"periodoDesde"` // YYYY-MM-DD
	PeriodoHasta        string             `json:"periodoHasta"` // YYYY-MM-DD
	TieneSaldoInicial   bool               `json:"tieneSaldoInicial"`
	SaldoInicial        float64            `json:"saldoInicial"`
	TotalCargosArchivo  float64            `json:"totalCargosArchivo"`
	TotalAbonosArchivo  float64            `json:"totalAbonosArchivo"`
	SaldoFinalArchivo   float64            `json:"saldoFinalArchivo"`
	TotalCargosCalc     float64            `json:"totalCargosCalc"`
	TotalAbonosCalc     float64            `json:"totalAbonosCalc"`
	SaldoFinalCalc      float64            `json:"saldoFinalCalc"`
	CuadraControl       bool               `json:"cuadraControl"`
	TotalMovimientos    int                `json:"totalMovimientos"`
	Items               []*MovimientoEEEBN `json:"items"`
}

// ResumenCuentaEEECargada muestra el resumen por cuenta BN cargada en el tablero superior de Fase 3
type ResumenCuentaEEECargada struct {
	AnoEje          string  `json:"anoEje"`
	NumeroCuentaBN  string  `json:"numeroCuentaBN"`
	NombreCuentaBN  string  `json:"nombreCuentaBN"`
	Rubro           string  `json:"rubro"`
	TipoRecurso     string  `json:"tipoRecurso"`
	CuentaSIAF      string  `json:"cuentaSiaf"`
	CuentaSIAFCUT   string  `json:"cuentaSiafCUT"`
	PeriodoDesde    string  `json:"periodoDesde"` // DD/MM/YYYY
	PeriodoHasta    string  `json:"periodoHasta"` // DD/MM/YYYY
	SaldoInicial    float64 `json:"saldoInicial"`
	TotalAbonos     float64 `json:"totalAbonos"`
	TotalCargos     float64 `json:"totalCargos"`
	SaldoFinal      float64 `json:"saldoFinal"`
	TotalMovs       int     `json:"totalMovs"`
	NombreArchivo   string  `json:"nombreArchivo"`
}

// FiltroAuditoriaEEEBN define los filtros para la auditoría de Estados Bancarios Electrónicos BN vs SIAF y Puente YG
type FiltroAuditoriaEEEBN struct {
	AnoEje          string `json:"anoEje"`
	Mes             int    `json:"mes"`            // 0 = Todo el rango cargado, 1..12 = Mes específico
	Rubro           string `json:"rubro"`          // "", "08", "09"
	NumeroCuentaBN  string `json:"numeroCuentaBN"` // "", "00521042133", "00521049537"
	TipoMovimiento  string `json:"tipoMovimiento"` // "", "ABONO", "CARGO"
	EstadoAuditoria string `json:"estadoAuditoria"` // "", "DISCREPANCIAS", "COINCIDENTE", "DESAJUSTES", "FALTANTE_EN_SIAF", "FALTANTE_EN_EEE"
	AlcanceSIAF     string `json:"alcanceSiaf"`     // "AX" (default: Solo Aprobados A y X) o "TODOS" (Incluir V, F, B)
	Busqueda        string `json:"busqueda"`       // Expediente SIAF, N° de cheque o codificación
	Pagina          int    `json:"pagina"`
	PorPagina       int    `json:"porPagina"`
}

// ItemAuditoriaEEEBN representa una fila de conciliación lado a lado entre el EEE del BN y el Libro Auxiliar SIAF
type ItemAuditoriaEEEBN struct {
	NumeroOrden     int     `json:"numeroOrden"`
	Estado          string  `json:"estado"`
	EtiquetaEstado  string  `json:"etiquetaEstado"`
	EsCoincidente   bool    `json:"esCoincidente"`
	EsDiscrepancia  bool    `json:"esDiscrepancia"`
	Sentido         string  `json:"sentido"` // "ABONO" (Ingreso BN vs Formato B) o "CARGO" (Salida BN vs Formato A)
	AnoEje          string  `json:"anoEje"`
	Mes             int     `json:"mes"`
	NombreMes       string  `json:"nombreMes"`
	Rubro           string  `json:"rubro"`
	TipoRecurso     string  `json:"tipoRecurso"`
	NumeroCuentaBN  string  `json:"numeroCuentaBN"`
	CuentaSIAF      string  `json:"cuentaSiaf"`
	TieneEEE        bool    `json:"tieneEEE"`
	FechaEEE        string  `json:"fechaEEE"`    // DD/MM/YYYY
	FechaISOEEE     string  `json:"fechaISOEEE"` // YYYY-MM-DD
	TransaccionEEE  string  `json:"transaccionEEE"`
	CodificacionEEE string  `json:"codificacionEEE"`
	MontoEEE        float64 `json:"montoEEE"`
	TieneSIAF       bool    `json:"tieneSIAF"`
	FechaSIAF       string  `json:"fechaSIAF"`    // DD/MM/YYYY
	FechaISOSIAF    string  `json:"fechaISOSIAF"` // YYYY-MM-DD
	ExpedienteSIAF  string  `json:"expedienteSIAF"`
	TipoOpSIAF      string  `json:"tipoOpSIAF"`
	DocumentoBSIAF  string  `json:"documentoBSIAF"`
	Clasificador    string  `json:"clasificador"`
	EstRegistroSIAF string  `json:"estRegistroSIAF"`
	MontoSIAF       float64 `json:"montoSIAF"`
	Diferencia      float64 `json:"diferencia"` // MontoEEE - MontoSIAF
	Observacion     string  `json:"observacion"`
}

// ItemAuditoriaPuenteYG audita una operación de traslado 'YG' de principio a fin:
// Cheque EEE BN <-> Salida Formato A (BN) <-> Ingreso Formato B (CUT 2013-999-999) <-> Techo CUT (ASIGNACION)
type ItemAuditoriaPuenteYG struct {
	NumeroOrden      int     `json:"numeroOrden"`
	Estado           string  `json:"estado"`
	EtiquetaEstado   string  `json:"etiquetaEstado"`
	EsCoincidente    bool    `json:"esCoincidente"`
	EsDiscrepancia   bool    `json:"esDiscrepancia"`
	AnoEje           string  `json:"anoEje"`
	Mes              int     `json:"mes"`
	FechaISO         string  `json:"fechaISO"`
	FechaVisual      string  `json:"fechaVisual"`
	Expediente       string  `json:"expediente"`
	RubroGasto       string  `json:"rubroGasto"`
	CuentaGasto      string  `json:"cuentaGasto"`
	ChequeSIAF       string  `json:"chequeSIAF"`
	MontoGastoBN     float64 `json:"montoGastoBN"`
	RubroIngreso     string  `json:"rubroIngreso"`
	CuentaIngreso    string  `json:"cuentaIngreso"`
	DocBIngreso      string  `json:"docBIngreso"`
	MontoIngresoCUT  float64 `json:"montoIngresoCUT"`
	DiferenciaSIAF   float64 `json:"diferenciaSIAF"` // MontoIngresoCUT - MontoGastoBN
	TieneChequeEEE   bool    `json:"tieneChequeEEE"`
	FechaChequeEEE   string  `json:"fechaChequeEEE"`
	MontoChequeEEE   float64 `json:"montoChequeEEE"`
	TieneTechoCUT    bool    `json:"tieneTechoCUT"`
	FechaTechoCUT    string  `json:"fechaTechoCUT"`
	MontoTechoCUT    float64 `json:"montoTechoCUT"`
	Observacion      string  `json:"observacion"`
}

// ReporteAuditoriaEEEData contiene todos los resultados de Fase 3: Conciliación EEE BN vs SIAF y Puente YG (BN <-> CUT)
type ReporteAuditoriaEEEData struct {
	AnoEje                    string                     `json:"anoEje"`
	Mes                       int                        `json:"mes"`
	NombreMes                 string                     `json:"nombreMes"`
	Filtro                    FiltroAuditoriaEEEBN       `json:"filtro"`
	FiltroDesc                string                     `json:"filtroDesc"`
	TieneDatosEEE             bool                       `json:"tieneDatosEEE"`
	CuentasCargadas           []*ResumenCuentaEEECargada `json:"cuentasCargadas"`
	CuentasMapa               []*MapaCuentaEEEBN         `json:"cuentasMapa"`
	// KPIs Globales EEE vs SIAF del periodo
	TotalAbonosEEEGlobal      float64                    `json:"totalAbonosEEEGlobal"`
	TotalIngresosSIAFGlobal   float64                    `json:"totalIngresosSIAFGlobal"`
	DifAbonosGlobal           float64                    `json:"difAbonosGlobal"`
	TotalCargosEEEGlobal      float64                    `json:"totalCargosEEEGlobal"`
	TotalSalidasSIAFGlobal    float64                    `json:"totalSalidasSIAFGlobal"`
	DifCargosGlobal           float64                    `json:"difCargosGlobal"`
	CountCoincidentes         int                        `json:"countCoincidentes"`
	CountDesajustes           int                        `json:"countDesajustes"`
	CountFaltantesSIAF        int                        `json:"countFaltantesSIAF"`
	CountFaltantesEEE         int                        `json:"countFaltantesEEE"`
	// Totales del filtro activo en la tabla principal
	TotalMontoEEEFiltro       float64                    `json:"totalMontoEEEFiltro"`
	TotalMontoSIAFFiltro      float64                    `json:"totalMontoSIAFFiltro"`
	DiferenciaNetaFiltro      float64                    `json:"diferenciaNetaFiltro"`
	Items                     []*ItemAuditoriaEEEBN      `json:"items"`
	Paginacion                PaginacionLibroAuxiliar    `json:"paginacion"`
	// Bloque de auditoría integral de traslados YG (BN <-> CUT)
	TotalYGGastoBN            float64                    `json:"totalYGGastoBN"`
	TotalYGIngresoCUT         float64                    `json:"totalYGIngresoCUT"`
	DiferenciaYGGlobal        float64                    `json:"diferenciaYGGlobal"`
	CountYGCoincidentes       int                        `json:"countYGCoincidentes"`
	CountYGDiscrepancias      int                        `json:"countYGDiscrepancias"`
	ItemsYG                   []*ItemAuditoriaPuenteYG   `json:"itemsYG"`
	// Resumen mensual rápido de Ingresos en Cuenta BN (Abonos EEE vs Formato B Op. Y/YC)
	ResumenMensualBN          []*ResumenMensualCuentaBN  `json:"resumenMensualBN"`
}

// FilaResumenMensualIngresoBN compara el total mensual de Abonos en el EEE BN frente al total registrado en Formato B (Cuenta BN)
type FilaResumenMensualIngresoBN struct {
	Mes                 int     `json:"mes"`
	NombreMes           string  `json:"nombreMes"`
	AbrevMes            string  `json:"abrevMes"`
	CountAbonosEEE      int     `json:"countAbonosEEE"`
	MontoAbonosEEE      float64 `json:"montoAbonosEEE"`
	CountIngresosSIAF   int     `json:"countIngresosSIAF"`
	MontoIngresosSIAF   float64 `json:"montoIngresosSIAF"`
	DiferenciaMes       float64 `json:"diferenciaMes"`       // MontoAbonosEEE - MontoIngresosSIAF
	DiferenciaAcumulada float64 `json:"diferenciaAcumulada"` // Acumulado ene..mes de (MontoAbonosEEE - MontoIngresosSIAF)
	CuadraExacto        bool    `json:"cuadraExacto"`
	TieneMovimiento     bool    `json:"tieneMovimiento"`
}

// ResumenMensualCuentaBN agrupa el comparativo de 12 meses de ingresos de una cuenta corriente BN (RB 08 o RB 09)
type ResumenMensualCuentaBN struct {
	AnoEje              string                         `json:"anoEje"`
	Rubro               string                         `json:"rubro"`
	NombreRubro         string                         `json:"nombreRubro"`
	NumeroCuentaBN      string                         `json:"numeroCuentaBN"`
	CuentaSIAFBN        string                         `json:"cuentaSiafBN"`
	TieneDatosEEE       bool                           `json:"tieneDatosEEE"`
	SaldoInicialEEE     float64                        `json:"saldoInicialEEE"`
	SaldoBalanceSIAFBN  float64                        `json:"saldoBalanceSIAFBN"`
	DifSaldoApertura    float64                        `json:"difSaldoApertura"`
	TotalAbonosEEE      float64                        `json:"totalAbonosEEE"`
	TotalCountEEE       int                            `json:"totalCountEEE"`
	TotalIngresosSIAF   float64                        `json:"totalIngresosSIAF"`
	TotalCountSIAF      int                            `json:"totalCountSIAF"`
	DiferenciaTotal     float64                        `json:"diferenciaTotal"`
	Meses               []*FilaResumenMensualIngresoBN `json:"meses"`
}

// =========================================================================
// MODELOS DE FLUJO INTEGRADO DE INGRESOS Y TRASLADOS YG (CUENTA BN <-> SUBCUENTA CUT)
// =========================================================================

// FiltroFlujoIntegradoBNCUT define los parámetros de consulta para la subpestaña 4
type FiltroFlujoIntegradoBNCUT struct {
	AnoEje      string `json:"anoEje"`
	Rubro       string `json:"rubro"`       // "", "08", "09"
	AlcanceSIAF string `json:"alcanceSiaf"` // "AX" (default: Solo Aprobados A y X) o "TODOS" (Incluir V, F, B)
}

// FilaMesFlujoIntegradoBNCUT representa un mes (1..12) del flujo unificado Cuenta BN <-> Puente YG <-> Subcuenta CUT
type FilaMesFlujoIntegradoBNCUT struct {
	Mes                    int     `json:"mes"`
	NombreMes              string  `json:"nombreMes"`
	TieneActividad         bool    `json:"tieneActividad"`
	// Bloque 1: Cuenta Recaudadora BN (TR = 0 / 1)
	RefAbonosEEEBN         float64 `json:"refAbonosEEEBN"`         // Referencia bancaria EEE
	IngresosBN             float64 `json:"ingresosBN"`             // (+) Formato B en Cuenta BN (Op. Y / YC, sin Saldo Balance)
	SalidaTrasladoYGBN     float64 `json:"salidaTrasladoYGBN"`     // (-) Formato A Op. YG (disminuye saldo en BN)
	OtrosGastosDirectosBN  float64 `json:"otrosGastosDirectosBN"`  // (-) Formato A Op. != YG en Cuenta BN (ej. OG)
	VariacionNetaBN        float64 `json:"variacionNetaBN"`        // IngresosBN - SalidaTrasladoYGBN - OtrosGastosDirectosBN
	SaldoAcumuladoBN       float64 `json:"saldoAcumuladoBN"`       // Incluye SaldoBalanceBN desde Enero
	// Bloque 2: Control Puente YG (Efecto Neutro Consolidado = 0.00)
	DiferenciaPuenteYG     float64 `json:"diferenciaPuenteYG"`     // (+EntradaTrasladoYGCUT) - SalidaTrasladoYGBN
	CuadraPuenteYG         bool    `json:"cuadraPuenteYG"`
	// Bloque 3: Subcuenta CUT (TR = 7: 2013-999-999 + Subcuenta CUT)
	EntradaTrasladoYGCUT   float64 `json:"entradaTrasladoYGCUT"`   // (+) Formato B Op. YG en 2013-999-999 (aumenta saldo en CUT)
	DepositosDirectosCUT   float64 `json:"depositosDirectosCUT"`   // (+) Formato B Op. Y en 2013-999-999 (sin pasar por BN)
	InteresesAjustesCUT    float64 `json:"interesesAjustesCUT"`    // (+) Formato B Op. Y (1.5) / YT en Subcuenta CUT
	TotalIngresosCUTSIAF   float64 `json:"totalIngresosCUTSIAF"`   // EntradaTrasladoYGCUT + DepositosDirectosCUT + InteresesAjustesCUT
	RefTechosCUT           float64 `json:"refTechosCUT"`           // Techos Financieros CUT (ASIGNACION + INTERESES)
	DiferenciaTechosCUT    float64 `json:"diferenciaTechosCUT"`    // RefTechosCUT - TotalIngresosCUTSIAF
	GastosGiradosCUT       float64 `json:"gastosGiradosCUT"`       // (-) Formato A en Subcuenta CUT (TR = 7)
	SaldoAcumuladoCUT      float64 `json:"saldoAcumuladoCUT"`      // Incluye SaldoBalanceCUT desde Enero
	// Bloque 4: Síntesis Consolidada del Rubro (Sin Duplicar YG)
	RecaudacionNetaMes     float64 `json:"recaudacionNetaMes"`     // IngresosBN + DepositosDirectosCUT + InteresesAjustesCUT
	SaldoTotalConsolidado  float64 `json:"saldoTotalConsolidado"`  // SaldoAcumuladoBN + SaldoAcumuladoCUT
}

// RubroFlujoIntegradoBNCUT contiene la matriz anual completa (apertura Saldo de Balance + 12 meses + totales) de un Rubro (08 o 09)
type RubroFlujoIntegradoBNCUT struct {
	AnoEje                      string                        `json:"anoEje"`
	Rubro                       string                        `json:"rubro"`
	NombreRubro                 string                        `json:"nombreRubro"`
	NumeroCuentaBN              string                        `json:"numeroCuentaBN"`
	CuentaSIAFBN                string                        `json:"cuentaSiafBN"`
	CuentaSIAFCUT               string                        `json:"cuentaSiafCUT"`
	TieneEEE                    bool                          `json:"tieneEEE"`
	TieneTechosCUT              bool                          `json:"tieneTechosCUT"`
	// Saldos de Balance al Inicio del Ejercicio (01/01/<Año>)
	SaldoInicialEEEBN           float64                       `json:"saldoInicialEEEBN"`
	SaldoBalanceBN              float64                       `json:"saldoBalanceBN"`       // Clasif 1.9 TR 0 (ej. 24,071.04 en RB 08; 23,241.49 en RB 09)
	SaldoBalanceCUT             float64                       `json:"saldoBalanceCUT"`      // Saldo efectivo aplicado en apertura CUT (Oficial CUT > Manual > Formato B)
	SaldoBalanceCUTFmtB         float64                       `json:"saldoBalanceCUTFmtB"`  // Clasif 1.9 TR 7 original del Formato B
	DifSaldoAperturaCUT         float64                       `json:"difSaldoAperturaCUT"`  // SaldoBalanceCUT - SaldoBalanceCUTFmtB
	FuenteSaldoCUT              string                        `json:"fuenteSaldoCUT"`       // "OFICIAL_CUT", "MANUAL", "FORMATO_B"
	EtiquetaFuenteSaldoCUT      string                        `json:"etiquetaFuenteSaldoCUT"`
	SaldoBalanceTotal           float64                       `json:"saldoBalanceTotal"`
	// Totales Anuales Acumulados
	TotalRefAbonosEEEBN         float64                       `json:"totalRefAbonosEEEBN"`
	TotalIngresosBN             float64                       `json:"totalIngresosBN"`
	TotalSalidaTrasladoYGBN     float64                       `json:"totalSalidaTrasladoYGBN"`
	TotalOtrosGastosDirectosBN  float64                       `json:"totalOtrosGastosDirectosBN"`
	SaldoFinalBN                float64                       `json:"saldoFinalBN"`
	TotalDiferenciaPuenteYG     float64                       `json:"totalDiferenciaPuenteYG"`
	TotalEntradaTrasladoYGCUT   float64                       `json:"totalEntradaTrasladoYGCUT"`
	TotalDepositosDirectosCUT   float64                       `json:"totalDepositosDirectosCUT"`
	TotalInteresesAjustesCUT    float64                       `json:"totalInteresesAjustesCUT"`
	TotalIngresosCUTSIAF        float64                       `json:"totalIngresosCUTSIAF"`
	TotalRefTechosCUT           float64                       `json:"totalRefTechosCUT"`
	TotalDiferenciaTechosCUT    float64                       `json:"totalDiferenciaTechosCUT"`
	TotalGastosGiradosCUT       float64                       `json:"totalGastosGiradosCUT"`
	SaldoFinalCUT               float64                       `json:"saldoFinalCUT"`
	TotalRecaudacionNeta        float64                       `json:"totalRecaudacionNeta"`        // Sin Saldo de Balance y sin duplicar YG
	TotalRecursosConSaldoBal    float64                       `json:"totalRecursosConSaldoBal"`    // SaldoBalanceTotal + TotalRecaudacionNeta
	SaldoFinalConsolidado       float64                       `json:"saldoFinalConsolidado"`       // SaldoFinalBN + SaldoFinalCUT
	Meses                       []*FilaMesFlujoIntegradoBNCUT `json:"meses"`
}

// ReporteFlujoIntegradoBNCUTData agrupa el reporte completo para uno o ambos rubros (08 y 09)
type ReporteFlujoIntegradoBNCUTData struct {
	AnoEje string                       `json:"anoEje"`
	Filtro FiltroFlujoIntegradoBNCUT    `json:"filtro"`
	Rubros []*RubroFlujoIntegradoBNCUT  `json:"rubros"`
}

// =========================================================================
// MODELOS DE SALDOS INICIALES CUT (REPORTE DE SALDOS vs. SALDO DE BALANCE 1.9)
// =========================================================================

// Constantes de fuente de saldo inicial (precedencia en cascada excluyente)
const (
	FuenteSaldoInicialOficialCUT = "OFICIAL_CUT"
	FuenteSaldoInicialManual     = "MANUAL"
	FuenteSaldoInicialFormatoB   = "FORMATO_B"
)

// Constantes de estado de conciliación para Saldos Iniciales CUT
const (
	EstadoSaldoCUTCoincidente    = "COINCIDENTE"
	EstadoSaldoCUTDiferencia     = "DIFERENCIA"
	EstadoSaldoCUTSoloOficial    = "SOLO_OFICIAL"
	EstadoSaldoCUTSoloManual     = "SOLO_MANUAL"
	EstadoSaldoCUTSoloFormatoB   = "SOLO_FORMATO_B"
)

// EtiquetaFuenteSaldoInicial retorna la descripción legible de la fuente de saldo inicial
func EtiquetaFuenteSaldoInicial(fuente string) string {
	switch fuente {
	case FuenteSaldoInicialOficialCUT:
		return "Saldo Oficial CUT"
	case FuenteSaldoInicialManual:
		return "Saldo Manual"
	default:
		return "Saldo de Balance (Formato B)"
	}
}

// ResultadoParseoSaldoCUT agrupa la información extraída de un archivo Excel "REPORTE DE SALDOS" de la CUT MEF
type ResultadoParseoSaldoCUT struct {
	NombreArchivo     string  `json:"nombreArchivo"`
	TituloReporte     string  `json:"tituloReporte"`     // Celda G1: "REPORTE DE SALDOS"
	FechaGeneracion   string  `json:"fechaGeneracion"`   // Celda R2: dd/mm/aaaa
	HoraGeneracion    string  `json:"horaGeneracion"`    // Celda R4: HH:MM:SS
	Entidad           string  `json:"entidad"`           // Celda E5
	NombreRubro       string  `json:"nombreRubro"`       // Celda E7
	NombreTipoRecurso string  `json:"nombreTipoRecurso"` // Celda E9 (ej. "SUB CUENTA - FONCOMUN")
	SaldoOficial      float64 `json:"saldoOficial"`      // Celda Q10 (ej. 3,804,373.02)
	AnoProceso        string  `json:"anoProceso"`        // Celda D13 (ej. "2025")
	MesProceso        int     `json:"mesProceso"`        // Celda F13 (siempre 12 = Diciembre)
	AnoEjeAnalisis    string  `json:"anoEjeAnalisis"`    // AnoProceso + 1 (ej. "2026")
	Rubro             string  `json:"rubro"`             // Código SIAF resuelto (ej. "07")
	TipoRecurso       string  `json:"tipoRecurso"`       // Código TR SIAF resuelto (ej. "A")
	CuentaSIAF        string  `json:"cuentaSiaf"`        // Cuenta SIAF asociada de Formatos A/B
}

// SaldoInicialCUT representa un registro persistido en cut_saldos_iniciales por (ano_eje, rubro, tipo_recurso)
type SaldoInicialCUT struct {
	ID                       int64   `json:"id"`
	AnoEje                   string  `json:"anoEje"`
	Rubro                    string  `json:"rubro"`
	NombreRubro              string  `json:"nombreRubro"`
	TipoRecurso              string  `json:"tipoRecurso"`
	NombreTipoRecurso        string  `json:"nombreTipoRecurso"`
	CuentaSIAF               string  `json:"cuentaSiaf"`
	TieneSaldoOficial        bool    `json:"tieneSaldoOficial"`
	SaldoOficial             float64 `json:"saldoOficial"`
	AnoProceso               string  `json:"anoProceso"`
	MesProceso               int     `json:"mesProceso"`
	Entidad                  string  `json:"entidad"`
	FechaGeneracion          string  `json:"fechaGeneracion"`
	HoraGeneracion           string  `json:"horaGeneracion"`
	NombreArchivo            string  `json:"nombreArchivo"`
	FechaCarga               string  `json:"fechaCarga"`
	TieneSaldoManual         bool    `json:"tieneSaldoManual"`
	SaldoManual              float64 `json:"saldoManual"`
	ObservacionManual        string  `json:"observacionManual"`
	FechaActualizacionManual string  `json:"fechaActualizacionManual"`
}

// FuenteActiva retorna la fuente aplicable según la cascada excluyente: OFICIAL_CUT > MANUAL > FORMATO_B
func (s *SaldoInicialCUT) FuenteActiva() string {
	if s == nil {
		return FuenteSaldoInicialFormatoB
	}
	if s.TieneSaldoOficial {
		return FuenteSaldoInicialOficialCUT
	}
	if s.TieneSaldoManual {
		return FuenteSaldoInicialManual
	}
	return FuenteSaldoInicialFormatoB
}

// SaldoEfectivoSiDefinido retorna (monto, fuente, true) si existe saldo oficial o manual definido (incluso 0.00)
func (s *SaldoInicialCUT) SaldoEfectivoSiDefinido() (float64, string, bool) {
	if s == nil {
		return 0, FuenteSaldoInicialFormatoB, false
	}
	if s.TieneSaldoOficial {
		return s.SaldoOficial, FuenteSaldoInicialOficialCUT, true
	}
	if s.TieneSaldoManual {
		return s.SaldoManual, FuenteSaldoInicialManual, true
	}
	return 0, FuenteSaldoInicialFormatoB, false
}

// FiltroAuditoriaSaldosCUT define los filtros de la sub-pestaña Saldos Iniciales CUT vs. Saldo de Balance Formato B
type FiltroAuditoriaSaldosCUT struct {
	AnoEje          string `json:"anoEje"`
	Rubro           string `json:"rubro"`
	TipoRecurso     string `json:"tipoRecurso"`
	CuentaSIAF      string `json:"cuentaSiaf"`
	EstadoAuditoria string `json:"estadoAuditoria"` // "", "COINCIDENTE", "DISCREPANCIAS", "SIN_OFICIAL"
	AlcanceSIAF     string `json:"alcanceSiaf"`     // "AX" (default) o "TODOS"
}

// ItemAuditoriaSaldoCUT representa una fila comparativa por (AnoEje, Rubro, TipoRecurso) entre CUT Oficial/Manual y Formato B (1.9)
type ItemAuditoriaSaldoCUT struct {
	NumeroOrden       int     `json:"numeroOrden"`
	AnoEje            string  `json:"anoEje"`
	Rubro             string  `json:"rubro"`
	NombreRubro       string  `json:"nombreRubro"`
	TipoRecurso       string  `json:"tipoRecurso"`
	NombreTipoRecurso string  `json:"nombreTipoRecurso"`
	RubroTR           string  `json:"rubroTR"`
	CuentaSIAF        string  `json:"cuentaSiaf"`
	// Datos Oficial CUT
	TieneSaldoOficial bool    `json:"tieneSaldoOficial"`
	SaldoOficial      float64 `json:"saldoOficial"`
	AnoProceso        string  `json:"anoProceso"`
	MesProceso        int     `json:"mesProceso"`
	FechaGeneracion   string  `json:"fechaGeneracion"`
	HoraGeneracion    string  `json:"horaGeneracion"`
	NombreArchivo     string  `json:"nombreArchivo"`
	Entidad           string  `json:"entidad"`
	// Datos Manual
	TieneSaldoManual  bool    `json:"tieneSaldoManual"`
	SaldoManual       float64 `json:"saldoManual"`
	ObservacionManual string  `json:"observacionManual"`
	// Datos Formato B (1.9)
	TieneFormatoB     bool    `json:"tieneFormatoB"`
	SaldoFormatoB     float64 `json:"saldoFormatoB"`
	CountRegFormatoB  int     `json:"countRegFormatoB"`
	// Precedencia aplicada y conciliación
	FuenteActiva      string  `json:"fuenteActiva"` // OFICIAL_CUT, MANUAL, FORMATO_B
	EtiquetaFuente    string  `json:"etiquetaFuente"`
	SaldoAplicado     float64 `json:"saldoAplicado"`
	Diferencia        float64 `json:"diferencia"` // SaldoAplicado - SaldoFormatoB
	Estado            string  `json:"estado"`
	EtiquetaEstado    string  `json:"etiquetaEstado"`
	EsCoincidente     bool    `json:"esCoincidente"`
	EsDiscrepancia    bool    `json:"esDiscrepancia"`
	Observacion       string  `json:"observacion"`
}

// ReporteAuditoriaSaldosCUTData contiene los resultados, KPIs y tabla comparativa de Saldos Iniciales CUT
type ReporteAuditoriaSaldosCUTData struct {
	AnoEje              string                   `json:"anoEje"`
	Filtro              FiltroAuditoriaSaldosCUT `json:"filtro"`
	FiltroDesc          string                   `json:"filtroDesc"`
	TotalRegistros      int                      `json:"totalRegistros"`
	CountOficialCUT     int                      `json:"countOficialCUT"`
	CountManual         int                      `json:"countManual"`
	CountSoloFormatoB   int                      `json:"countSoloFormatoB"`
	CountCoincidentes   int                      `json:"countCoincidentes"`
	CountDiscrepancias  int                      `json:"countDiscrepancias"`
	TotalSaldoOficial   float64                  `json:"totalSaldoOficial"`
	TotalSaldoManual    float64                  `json:"totalSaldoManual"`
	TotalSaldoFormatoB  float64                  `json:"totalSaldoFormatoB"`
	TotalSaldoAplicado  float64                  `json:"totalSaldoAplicado"`
	DiferenciaNeta      float64                  `json:"diferenciaNeta"` // TotalSaldoAplicado - TotalSaldoFormatoB
	Items               []*ItemAuditoriaSaldoCUT `json:"items"`
}




