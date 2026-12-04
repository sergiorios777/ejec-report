package presupuesto

import "math"

// Redondear2 redondea un flotante a 2 decimales evitando residuos de coma flotante
func Redondear2(val float64) float64 {
	return math.Round(val*100) / 100
}

// CalcularPorcentaje calcula (parte / total) * 100 con redondeo a 2 decimales
func CalcularPorcentaje(parte, total float64) float64 {
	if total <= 0.009 {
		return 0
	}
	return Redondear2((parte / total) * 100)
}

// RegistroPresupuesto representa una fila consolidada del Reporte de Gastos MEF ("Operaciones en Línea")
type RegistroPresupuesto struct {
	ID int64

	// Identificación Institucional
	AnoEje       string
	Departamento string
	Provincia    string
	Pliego       string
	SecEjec      string

	// Cadena Programática (F:J)
	CodPrograma  string
	DescPrograma string
	CodTipoProd  string
	DescTipoProd string
	CodProdProy  string
	DescProdProy string
	CodTipoAct   string
	DescTipoAct  string
	CodActObra   string
	DescActObra  string

	// Cadena Funcional (K:M)
	CodFuncion     string
	DescFuncion    string
	CodDivisionFn  string
	DescDivisionFn string
	CodGrupoFn     string
	DescGrupoFn    string

	// Meta y Finalidad (N:U)
	Meta            string
	CodFinalidad    string
	DescFinalidad   string
	CodUnidadMedida string
	DescUnidadMedida string
	CantMetaAnual   float64
	CantMetaSem     float64
	AvanFisicoAnual float64
	AvanFisicoSem   float64
	SecFunc         string // Normalizado a 4 dígitos ("0001")

	// Ubicación geográfica de la meta (V:X)
	DepartamentoMeta string
	ProvinciaMeta    string
	DistritoMeta     string

	// Financiamiento (Y:Z)
	CodFuenteFinanc  string
	DescFuenteFinanc string
	Rubro            string
	NombreRubro      string

	// Clasificador de Gasto (AA:AG)
	CodCategoria      string
	DescCategoria     string
	CodTipoTrans      string
	DescTipoTrans     string
	CodGenerica       string
	Generica          string // Formato "2.3"
	NombreGenerica    string
	CodSubgenerica    string
	DescSubgenerica   string
	CodSubgenericaDet string
	DescSubgenericaDet string
	CodEspecifica     string
	DescEspecifica    string
	CodEspecificaDet  string
	DescEspecificaDet string
	Clasificador      string // Construido: "2.3.2.7.11.6"

	// Montos Presupuestales y de Ejecución Consolidados
	PIA             float64
	Modificaciones  float64
	PIM             float64
	Certificado     float64
	CompromisoAnual float64
	Compromiso      float64
	Devengado       float64
	Girado          float64
	Pagado          float64

	// Saldos Calculados
	SaldoPIM_CE float64 // Presupuesto de Libre Disponibilidad (PIM - CE)
	SaldoCE_CA  float64 // CE - CA
	SaldoCA_C   float64 // CA - C
	SaldoC_D    float64 // C - D
	SaldoD_G    float64 // D - G
	SaldoPIM_D  float64 // PIM - D

	// Indicador calculado
	AvancePIM float64 // (Devengado / PIM) * 100
}

// ResumenImportacionPresupuesto resume el resultado de importar un archivo Excel de Presupuesto MEF
type ResumenImportacionPresupuesto struct {
	AnoEje               string
	NombreArchivo        string
	TotalFilas           int
	TotalMetas           int
	TotalPIA             float64
	TotalModificaciones  float64
	TotalPIM             float64
	TotalCertificado     float64
	TotalCompromisoAnual float64
	TotalCompromiso      float64
	TotalDevengado       float64
	TotalGirado          float64
	TotalPagado          float64
	TotalSaldoPIM_CE     float64
}

// FilaMatrizPresupuesto representa una fila en la matriz resumen por Rubro y Genérica
type FilaMatrizPresupuesto struct {
	Rubro           string
	NombreRubro     string
	CodCategoria    string
	DescCategoria   string
	Generica        string
	NombreGenerica  string
	PIA             float64
	Modificaciones  float64
	PIM             float64
	Certificado     float64
	CompromisoAnual float64
	Compromiso      float64
	Devengado       float64
	Girado          float64
	Pagado          float64
	SaldoPIM_CE     float64
	SaldoCE_CA      float64
	SaldoCA_C       float64
	SaldoC_D        float64
	SaldoD_G        float64
	SaldoPIM_D      float64
	AvancePIM       float64
}

// TotalesPresupuesto almacena la suma global o filtrada de todas las columnas presupuestales
type TotalesPresupuesto struct {
	TotalRegistros      int
	TotalMetas          int
	PIA                 float64
	Modificaciones      float64
	PIM                 float64
	Certificado         float64
	CompromisoAnual     float64
	Compromiso          float64
	Devengado           float64
	Girado              float64
	Pagado              float64
	SaldoPIM_CE         float64
	SaldoCE_CA          float64
	SaldoCA_C           float64
	SaldoC_D            float64
	SaldoD_G            float64
	SaldoPIM_D          float64
	AvancePIM           float64
	PorcentajeLibreDisp float64
}

// OpcionCatalogo representa un par código-descripción para los selectores de filtros
type OpcionCatalogo struct {
	Codigo      string `json:"codigo"`
	Descripcion string `json:"descripcion"`
}

// RelacionCadenaProgramatica representa una tupla única de cadena programática vinculada a una Secuencia Funcional
type RelacionCadenaProgramatica struct {
	CodPrograma  string `json:"programa"`
	CodProdProy  string `json:"prodProy"`
	CodActObra   string `json:"actObra"`
	CodFinalidad string `json:"finalidad"`
	SecFunc      string `json:"secFunc"`
}

// OpcionesFiltrosPresupuesto contiene las listas disponibles para los filtros en cascada
type OpcionesFiltrosPresupuesto struct {
	Anos               []string
	FuentesFinanc      []OpcionCatalogo
	Rubros             []OpcionCatalogo
	CategoriasGasto    []OpcionCatalogo
	Genericas          []OpcionCatalogo
	Subgenericas       []OpcionCatalogo
	SubgenericasDet    []OpcionCatalogo
	Especificas        []OpcionCatalogo
	EspecificasDet     []OpcionCatalogo
	Programas          []OpcionCatalogo
	TiposProdProy      []OpcionCatalogo
	ProductosProyectos []OpcionCatalogo
	TiposActObra       []OpcionCatalogo
	ActividadesObras   []OpcionCatalogo
	Funciones          []OpcionCatalogo
	DivisionesFn       []OpcionCatalogo
	GruposFn           []OpcionCatalogo
	Finalidades        []OpcionCatalogo
	SecFuncs           []OpcionCatalogo
}

// FiltroPresupuesto encapsula todos los criterios de filtrado y agrupación del módulo
type FiltroPresupuesto struct {
	AnoEje         string
	FuenteFinanc   string
	Rubro          string
	CategoriaGasto string
	Generica       string
	Subgenerica    string
	SubgenericaDet string
	Especifica     string
	EspecificaDet  string
	Clasificador   string // Búsqueda por código (ej. "2.3.2.7") o texto en específica

	// Cadena Programática
	Programa     string
	TipoProdProy string
	ProdProy     string
	TipoActObra  string
	ActObra      string
	Finalidad    string
	SecFunc      string

	// Cadena Funcional
	Funcion    string
	DivisionFn string
	GrupoFn    string

	// Estado de saldo y modo de agrupación
	EstadoSaldo string // "", "libre_disp", "sin_libre_disp", "sobrecertificado", "ce_ca", "ca_c", "c_d", "d_g"
	Agrupacion  string // "detalle", "meta", "programa"

	Pagina    int
	PorPagina int
}

// FilaAgrupadaMeta representa el consolidado por Meta Presupuestal (Sec. Func.)
type FilaAgrupadaMeta struct {
	AnoEje              string
	SecFunc             string
	Meta                string
	CodPrograma         string
	DescPrograma        string
	CodProdProy         string
	DescProdProy        string
	CodActObra          string
	DescActObra         string
	CodFuncion          string
	DescFuncion         string
	CodFinalidad        string
	DescFinalidad       string
	DescUnidadMedida    string
	CantMetaAnual       float64
	AvanFisicoAnual     float64
	TotalClasificadores int
	RubrosTexto         string

	PIA             float64
	Modificaciones  float64
	PIM             float64
	Certificado     float64
	CompromisoAnual float64
	Compromiso      float64
	Devengado       float64
	Girado          float64
	Pagado          float64
	SaldoPIM_CE     float64
	SaldoCE_CA      float64
	SaldoCA_C       float64
	SaldoC_D        float64
	SaldoD_G        float64
	SaldoPIM_D      float64
	AvancePIM       float64
}

// FilaAgrupadaPrograma representa el consolidado por Programa Presupuestal y Producto/Proyecto
type FilaAgrupadaPrograma struct {
	AnoEje              string
	CodPrograma         string
	DescPrograma        string
	CodTipoProd         string
	DescTipoProd        string
	CodProdProy         string
	DescProdProy        string
	CodTipoAct          string
	DescTipoAct         string
	CodActObra          string
	DescActObra         string
	TotalMetas          int
	TotalClasificadores int

	PIA             float64
	Modificaciones  float64
	PIM             float64
	Certificado     float64
	CompromisoAnual float64
	Compromiso      float64
	Devengado       float64
	Girado          float64
	Pagado          float64
	SaldoPIM_CE     float64
	SaldoCE_CA      float64
	SaldoCA_C       float64
	SaldoC_D        float64
	SaldoD_G        float64
	SaldoPIM_D      float64
	AvancePIM       float64
}

// ResultadoConsultaPresupuesto contiene la respuesta paginada para cualquiera de las 3 vistas de agrupación
type ResultadoConsultaPresupuesto struct {
	ModoAgrupacion string // "detalle", "meta", "programa"
	ItemsDetalle   []*RegistroPresupuesto
	ItemsMeta      []*FilaAgrupadaMeta
	ItemsPrograma  []*FilaAgrupadaPrograma
	Totales        TotalesPresupuesto
	PaginaActual   int
	PorPagina      int
	TotalRegistros int
	TotalPaginas   int
	Desde          int
	Hasta          int
	TienePrev      bool
	PrevPagina     int
	TieneNext      bool
	NextPagina     int
}
