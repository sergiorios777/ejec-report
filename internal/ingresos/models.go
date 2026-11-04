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
	FechaRegistro       string  `json:"fechaRegistro"`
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
	Rubro       string    `json:"rubro"`
	TipoRecurso string    `json:"tipoRecurso"`
	Etiquetas   []string  `json:"etiquetas"`
	Valores     []float64 `json:"valores"`
	Total       float64   `json:"total"`
}
