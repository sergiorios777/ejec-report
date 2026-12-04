package parser

import (
	"strings"

	"ejec-report/internal/libroauxiliar"
)

// OperacionSIAF representa el registro consolidado por Expediente, Rubro, TR y Genérica
type OperacionSIAF struct {
	AnoEje                   string  `json:"anoEje"`
	Expediente               string  `json:"expediente"`
	Rubro                    string  `json:"rubro"`
	TipoRecurso              string  `json:"tipoRecurso"`
	Generica                 string  `json:"generica"`
	Compromiso               float64 `json:"compromiso"`
	Devengado                float64 `json:"devengado"`
	Girado                   float64 `json:"girado"`
	Pagado                   float64 `json:"pagado"`
	SaldoCompDev             float64 `json:"saldoCompDev"` // Compromiso - Devengado
	SaldoDevGir              float64 `json:"saldoDevGir"`  // Devengado - Girado
	TieneDiferenciaCompDev   bool    `json:"tieneDiferenciaCompDev"`
	TieneDiferenciaDevGir    bool    `json:"tieneDiferenciaDevGir"`
	CompromisoAX             float64 `json:"compromisoAX"`
	DevengadoAX              float64 `json:"devengadoAX"`
	GiradoAX                 float64 `json:"giradoAX"`
	PagadoAX                 float64 `json:"pagadoAX"`
	SaldoCompDevAX           float64 `json:"saldoCompDevAX"`
	SaldoDevGirAX            float64 `json:"saldoDevGirAX"`
	TieneDiferenciaCompDevAX bool    `json:"tieneDiferenciaCompDevAX"`
	TieneDiferenciaDevGirAX  bool    `json:"tieneDiferenciaDevGirAX"`
	TieneEstadoV             bool    `json:"tieneEstadoV"`
	EstadoVF                 string  `json:"estadoVF"` // "V", "F", o "V/F"
}

// FiltroConsulta define los criterios para filtrar los resultados en memoria y base de datos
type FiltroConsulta struct {
	Rubro            string `json:"rubro"`
	TipoRecurso      string `json:"tipoRecurso"`
	Generica         string `json:"generica"`
	TipoSaldo        string `json:"tipoSaldo"`   // "todos", "c_gt_d", "d_gt_g", "ambos", "con_diferencia"
	EstadoEnvio      string `json:"estadoEnvio"` // "todos" (A,X,V,F), "solo_ax" (Solo Aprobados A y X), "con_v", "sin_v"
	Busqueda         string `json:"busqueda"`    // texto para buscar expediente o genérica
	Proveedor        string `json:"proveedor"`   // RUC o Nombre del proveedor
	Clasificador     string `json:"clasificador"` // Clasificador de gasto (ej. 2.3.2.9.1.1)
	TipoOperacion    string `json:"tipoOperacion"` // Tipo de operación (A, AV, N, etc.)
	ProdPry          string `json:"prodPry"`     // Código de producto o proyecto
	SecFunc          string `json:"secFunc"`     // Meta / Secuencia funcional
	FechaDesde       string `json:"fechaDesde"`  // Fecha inicial (YYYY-MM-DD)
	FechaHasta       string `json:"fechaHasta"`  // Fecha final (YYYY-MM-DD)
	ExpedientesLista string `json:"expedientesLista"` // Hasta 10 expedientes separados por comas
	Pagina           int    `json:"pagina"`      // Página actual (1-indexed, default 1)
	PorPagina        int    `json:"porPagina"`   // Registros por página (default 100)
}

// ParsearListaExpedientes procesa una cadena de números de expediente separados por comas (hasta un máximo de 10)
func ParsearListaExpedientes(raw string) []string {
	partes := strings.Split(raw, ",")
	var resultado []string
	vistos := make(map[string]bool)
	for _, p := range partes {
		limpio := strings.TrimSpace(p)
		if limpio == "" {
			continue
		}
		if !vistos[limpio] {
			vistos[limpio] = true
			resultado = append(resultado, limpio)
			if len(resultado) >= 10 {
				break
			}
		}
	}
	return resultado
}

// TotalesFiltro contiene las sumas acumuladas de la consulta filtrada
type TotalesFiltro struct {
	Compromiso   float64 `json:"compromiso"`
	Devengado    float64 `json:"devengado"`
	Girado       float64 `json:"girado"`
	SaldoCompDev float64 `json:"saldoCompDev"`
	SaldoDevGir  float64 `json:"saldoDevGir"`
}

// Paginacion contiene los metadatos para la navegación de páginas
type Paginacion struct {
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

// ResultadoConsulta agrupa los ítems paginados, totales monetarios y paginación
type ResultadoConsulta struct {
	Items      []*OperacionSIAF `json:"items"`
	Totales    TotalesFiltro    `json:"totales"`
	Paginacion Paginacion       `json:"paginacion"`
}

// ResumenSIAF almacena el estado completo procesado y métricas agregadas
type ResumenSIAF struct {
	NombreArchivo           string           `json:"nombreArchivo"`
	TotalFilasLeidas        int              `json:"totalFilasLeidas"`
	FilasDescartadasDR      int              `json:"filasDescartadasDR"` // Filas con Estado Envío 'D' o 'R'
	TotalExpedientes        int              `json:"totalExpedientes"`
	TotalCompromiso         float64          `json:"totalCompromiso"`
	TotalDevengado          float64          `json:"totalDevengado"`
	TotalGirado             float64          `json:"totalGirado"`
	TotalSaldoCompDev       float64          `json:"totalSaldoCompDev"`
	TotalSaldoDevGir        float64          `json:"totalSaldoDevGir"`
	ConDiferenciaCompDev    int              `json:"conDiferenciaCompDev"`
	ConDiferenciaDevGir     int              `json:"conDiferenciaDevGir"`
	ConEstadoV              int              `json:"conEstadoV"` // Expedientes con alguna fila con Estado 'V' o 'F'
	RubrosDisponibles       []string         `json:"rubrosDisponibles"`
	TiposRecursoDisponibles []string         `json:"tiposRecursoDisponibles"`
	GenericasDisponibles    []string                 `json:"genericasDisponibles"`
	Items                   []*OperacionSIAF                `json:"items"`
	Detalles                []*DetalleOperacionSIAF         `json:"detalles"`
	GastosMensuales         []*GastoMensualItem             `json:"gastosMensuales"`
	EjecucionMensualDetalle []*EjecucionMensualDetalleItem  `json:"ejecucionMensualDetalle"`
	MovimientosLibro        []*libroauxiliar.MovimientoSIAF `json:"movimientosLibro"`
}

// EjecucionMensualDetalleItem almacena la ejecución mensualizada por Rubro, TR, Meta (Sec. Func.) y Clasificador
type EjecucionMensualDetalleItem struct {
	AnoEje       string  `json:"anoEje"`
	Mes          int     `json:"mes"`
	Rubro        string  `json:"rubro"`
	TipoRecurso  string  `json:"tipoRecurso"`
	SecFunc      string  `json:"secFunc"`
	Clasificador string  `json:"clasificador"`
	Generica     string  `json:"generica"`
	ProdPry      string  `json:"prodPry"`
	ActObra      string  `json:"actObra"`
	Fase         string  `json:"fase"`        // "C", "D", "G"
	Monto        float64 `json:"monto"`
	GrupoEstado  string  `json:"grupoEstado"` // "AX" (Aprobado A/X) o "VF" (En trámite V/F)
}

// GastoMensualItem almacena la ejecución mensualizada agrupada para el flujo de caja
type GastoMensualItem struct {
	AnoEje      string  `json:"anoEje"`
	Mes         int     `json:"mes"`
	Rubro       string  `json:"rubro"`
	TipoRecurso string  `json:"tipoRecurso"`
	Generica    string  `json:"generica"`
	Categoria   string  `json:"categoria"`   // "corriente", "capital", "deuda"
	Fase        string  `json:"fase"`        // "C", "D", "G", "P"
	Monto       float64 `json:"monto"`
	GrupoEstado string  `json:"grupoEstado"` // "AX" (Aprobado A/X) o "VF" (En trámite V/F)
}

// DetalleOperacionSIAF representa el registro desglosado por Expediente, Clasificador y Meta (Sec. Func.)
type DetalleOperacionSIAF struct {
	AnoEje                   string  `json:"anoEje"`
	Expediente               string  `json:"expediente"`
	Rubro                    string  `json:"rubro"`
	TipoRecurso              string  `json:"tipoRecurso"`
	Generica                 string  `json:"generica"`
	Clasificador             string  `json:"clasificador"`
	SecFunc                  string  `json:"secFunc"`
	Certificado              int     `json:"certificado"`
	SecuenciaCert            int     `json:"secuenciaCert"` // Secuencia del Compromiso Anual (Columna 49 Formato A)
	TipoOperacion            string  `json:"tipoOperacion"` // Tipo de Operación (Columna 6 Formato A, ej. "N")
	RUCProveedor             string  `json:"rucProveedor"`  // RUC / Identificación del Proveedor (Columna 30)
	NombreProveedor          string  `json:"nombreProveedor"` // Razón Social / Nombre del Proveedor (Columna 31)
	ProdPry                  string  `json:"prodPry"`         // Producto / Proyecto (Columna 53 Formato A)
	FechaAprobacion          string  `json:"fechaAprobacion"` // Fecha Aprobación en formato YYYY-MM-DD (Columna 44)
	CodDocC                  string  `json:"codDocC"`
	NumDocC                  string  `json:"numDocC"`
	CodDocD                  string  `json:"codDocD"`
	NumDocD                  string  `json:"numDocD"`
	FechaC                   string  `json:"fechaC"`
	FechaD                   string  `json:"fechaD"`
	FechaG                   string  `json:"fechaG"`
	FechaMasReciente         string  `json:"fechaMasReciente"`
	Monto                    float64 `json:"monto"` // Total comprometido por clasificador/meta
	Compromiso               float64 `json:"compromiso"`
	Devengado                float64 `json:"devengado"`
	Girado                   float64 `json:"girado"`
	SaldoCompDev             float64 `json:"saldoCompDev"`
	SaldoDevGir              float64 `json:"saldoDevGir"`
	TieneDiferenciaCompDev   bool    `json:"tieneDiferenciaCompDev"`
	TieneDiferenciaDevGir    bool    `json:"tieneDiferenciaDevGir"`
	CompromisoAX             float64 `json:"compromisoAX"`
	DevengadoAX              float64 `json:"devengadoAX"`
	GiradoAX                 float64 `json:"giradoAX"`
	SaldoCompDevAX           float64 `json:"saldoCompDevAX"`
	SaldoDevGirAX            float64 `json:"saldoDevGirAX"`
	TieneDiferenciaCompDevAX bool    `json:"tieneDiferenciaCompDevAX"`
	TieneDiferenciaDevGirAX  bool    `json:"tieneDiferenciaDevGirAX"`
	TieneEstadoVF            bool    `json:"tieneEstadoVF"`
}

// DetalleExpedienteResponse contiene los ítems y totales de la vista modal para un expediente
type DetalleExpedienteResponse struct {
	Expediente  string                  `json:"expediente"`
	AnoEje      string                  `json:"anoEje"`
	Rubro       string                  `json:"rubro"`
	TipoRecurso string                  `json:"tipoRecurso"`
	Items       []*DetalleOperacionSIAF `json:"items"`
	Totales     DetalleOperacionSIAF    `json:"totales"`
}

// ItemResumenEjecutivo representa una línea agregada por Año, Rubro, TR y Genérica
type ItemResumenEjecutivo struct {
	AnoEje           string  `json:"anoEje"`
	Rubro            string  `json:"rubro"`
	TipoRecurso      string  `json:"tipoRecurso"`
	Generica         string  `json:"generica"`
	Compromiso       float64 `json:"compromiso"`
	Devengado        float64 `json:"devengado"`
	Girado           float64 `json:"girado"`
	SaldoCompDev     float64 `json:"saldoCompDev"`
	SaldoDevGir      float64 `json:"saldoDevGir"`
	TotalExpedientes int     `json:"totalExpedientes"`
}

// ResumenEjecutivoResponse contiene los registros agrupados y los totales globales del reporte ejecutivo
type ResumenEjecutivoResponse struct {
	NombreArchivo     string                  `json:"nombreArchivo"`
	EstadoEnvio       string                  `json:"estadoEnvio"`
	TotalCompromiso   float64                 `json:"totalCompromiso"`
	TotalDevengado    float64                 `json:"totalDevengado"`
	TotalGirado       float64                 `json:"totalGirado"`
	TotalSaldoCompDev float64                 `json:"totalSaldoCompDev"`
	TotalSaldoDevGir  float64                 `json:"totalSaldoDevGir"`
	TotalExpedientes  int                     `json:"totalExpedientes"`
	TotalLineas       int                     `json:"totalLineas"`
	Items             []*ItemResumenEjecutivo `json:"items"`
}
