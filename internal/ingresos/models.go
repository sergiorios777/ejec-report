package ingresos

import "fmt"

// IngresoItem representa un registro de ingreso municipal individual
type IngresoItem struct {
	ID                  int64   `json:"id"`
	AnoEje              string  `json:"anoEje"`
	Mes                 int     `json:"mes"`
	TipoIngreso         string  `json:"tipoIngreso"` // A: Asignación, I: Interés, S: Saldo de balance
	Rubro               string  `json:"rubro"`
	TipoRecurso         string  `json:"tipoRecurso"`
	RecursoMEF          string  `json:"recursoMEF"`
	Origen              string  `json:"origen"` // CUT, BN, BP
	MontoAutorizado     float64 `json:"montoAutorizado"`
	MontoAcreditado     float64 `json:"montoAcreditado"`
	PorcentajeCorriente float64 `json:"porcentajeCorriente"`
	PorcentajeCapital   float64 `json:"porcentajeCapital"`
	PorcentajeDeuda     float64 `json:"porcentajeDeuda"`
	MontoCorriente      float64 `json:"montoCorriente"`
	MontoCapital        float64 `json:"montoCapital"`
	MontoDeuda          float64 `json:"montoDeuda"`
	EsAjusteManual      bool    `json:"esAjusteManual"`
	NombreCuenta        string  `json:"nombreCuenta"`
	EstaEmbargado       bool    `json:"estaEmbargado"`
	EsProyectado        bool    `json:"esProyectado"`
	Fuente              string  `json:"fuente"` // "propia" (default), "formato_b"
	AnoCta              string  `json:"anoCta"` // Columna R del Formato B (Año cuenta SIAF)
	Bnc                 string  `json:"bnc"`    // Columna S del Formato B (Banco SIAF)
	Cta                 string  `json:"cta"`    // Columna T del Formato B (Cuenta SIAF)
	FechaRegistro       string  `json:"fechaRegistro"`
}

// CodigoCuentaSIAF retorna la combinación Año-Bnc-Cta del SIAF si está disponible
func (it *IngresoItem) CodigoCuentaSIAF() string {
	if it.AnoCta != "" || it.Bnc != "" || it.Cta != "" {
		return fmt.Sprintf("%s-%s-%s", it.AnoCta, it.Bnc, it.Cta)
	}
	return ""
}

// DescripcionFuente retorna el nombre legible de la fuente de datos
func (it *IngresoItem) DescripcionFuente() string {
	switch it.Fuente {
	case "formato_b":
		return "Formato B (SIAF)"
	default:
		return "Propia"
	}
}

// NombreMes retorna el nombre corto del mes en español
func (it *IngresoItem) NombreMes() string {
	meses := []string{"", "Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Set", "Oct", "Nov", "Dic"}
	if it.Mes >= 1 && it.Mes <= 12 {
		return meses[it.Mes]
	}
	return fmt.Sprintf("M%d", it.Mes)
}

// DescripcionTipoIngreso retorna la descripción legible del tipo
func (it *IngresoItem) DescripcionTipoIngreso() string {
	switch it.TipoIngreso {
	case "A":
		return "Asignación"
	case "I":
		return "Interés"
	case "S":
		return "Saldo de balance"
	default:
		return it.TipoIngreso
	}
}

// DescripcionOrigen retorna la descripción legible del origen
func (it *IngresoItem) DescripcionOrigen() string {
	switch it.Origen {
	case "CUT":
		return "Cuenta Única del Tesoro (CUT)"
	case "BN":
		return "Banco de la Nación (BN)"
	case "BP":
		return "Bancos Privados (BP)"
	default:
		return it.Origen
	}
}

// FilaMatriz representa una fila del resumen matricial anual (Rubro + TR vs 12 Meses)
type FilaMatriz struct {
	Rubro       string      `json:"rubro"`
	TipoRecurso string      `json:"tipoRecurso"`
	NombreRubro string      `json:"nombreRubro"`
	Meses       [12]float64 `json:"meses"`
	Total       float64     `json:"total"`
}

// TotalesMatriz representa la fila de totales de la matriz
type TotalesMatriz struct {
	Meses [12]float64 `json:"meses"`
	Total float64     `json:"total"`
}

// MatrizIngresosResponse contiene las filas consolidadas y totales de la matriz
type MatrizIngresosResponse struct {
	AnoEje  string        `json:"anoEje"`
	Fuente  string        `json:"fuente"`
	Filas   []*FilaMatriz `json:"filas"`
	Totales TotalesMatriz `json:"totales"`
}

// ReglaDistribucion representa la configuración porcentual por Rubro y TR
type ReglaDistribucion struct {
	ID                  int64   `json:"id"`
	Rubro               string  `json:"rubro"`
	TipoRecurso         string  `json:"tipoRecurso"`
	PorcentajeCorriente float64 `json:"porcentajeCorriente"`
	PorcentajeCapital   float64 `json:"porcentajeCapital"`
	PorcentajeDeuda     float64 `json:"porcentajeDeuda"`
	Descripcion         string  `json:"descripcion"`
}

// RecursoMEF representa la homologación del catálogo MEF vs SIAF TR
type RecursoMEF struct {
	ID               int64  `json:"id"`
	Rubro            string `json:"rubro"`
	NombreRubro      string `json:"nombreRubro"`
	RecursoMEF       string `json:"recursoMEF"`
	NombreRecursoMEF string `json:"nombreRecursoMEF"`
	TipoRecurso      string `json:"tipoRecurso"`
}

// FiltroIngresos define los criterios para filtrar registros paginados
type FiltroIngresos struct {
	AnoEje        string `json:"anoEje"`
	Mes           int    `json:"mes"` // 0 para todos
	Rubro         string `json:"rubro"`
	TipoRecurso   string `json:"tipoRecurso"`
	TipoIngreso   string `json:"tipoIngreso"`
	Origen        string `json:"origen"`
	Fuente        string `json:"fuente"`        // "propia", "formato_b", "todos"
	EstaEmbargado string `json:"estaEmbargado"` // "todos", "si", "no"
	EsProyectado  string `json:"esProyectado"`  // "todos", "si", "no"
	Busqueda      string `json:"busqueda"`
	Pagina        int    `json:"pagina"`
	PorPagina     int    `json:"porPagina"`
}

// PaginacionIngresos metadatos para paginación
type PaginacionIngresos struct {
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

// ResultadoPaginadoIngresos agrupa los registros paginados y sus sumas
type ResultadoPaginadoIngresos struct {
	Items           []*IngresoItem     `json:"items"`
	TotalAcreditado float64            `json:"totalAcreditado"`
	TotalCorriente  float64            `json:"totalCorriente"`
	TotalCapital    float64            `json:"totalCapital"`
	TotalDeuda      float64            `json:"totalDeuda"`
	Paginacion      PaginacionIngresos `json:"paginacion"`
}

// DatosGraficoResponse almacena la serie mensual para Chart.js
type DatosGraficoResponse struct {
	AnoEje      string    `json:"anoEje"`
	Fuente      string    `json:"fuente"`
	Rubro       string    `json:"rubro"`
	TipoRecurso string    `json:"tipoRecurso"`
	Etiquetas   []string  `json:"etiquetas"`
	Valores     []float64 `json:"valores"`
	Total       float64   `json:"total"`
}


// CuentaBancariaSIAF representa una combinación (Año, Bnc, Cta.) registrada desde el Formato B
type CuentaBancariaSIAF struct {
	ID            int64  `json:"id"`
	AnoCta        string `json:"anoCta"`
	Bnc           string `json:"bnc"`
	Cta           string `json:"cta"`
	Origen        string `json:"origen"`
	NombreBanco   string `json:"nombreBanco"`
	NumeroCuenta  string `json:"numeroCuenta"`
	NombreCuenta  string `json:"nombreCuenta"`
	EstaEmbargado bool   `json:"estaEmbargado"`
}
