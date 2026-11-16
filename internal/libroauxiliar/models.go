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
