package certificados

import "ejec-report/internal/parser"

// RegistroCertificadoMEF representa una fila individual del archivo CSV descargado de HOGI MEF
type RegistroCertificadoMEF struct {
	AnoEje             string  `json:"anoEje"`
	SectorDpto         string  `json:"sectorDpto"`
	PliegoProvincia    string  `json:"pliegoProvincia"`
	Ejecutora          string  `json:"ejecutora"`
	DescEjecutora      string  `json:"descEjecutora"`
	SecEjec            string  `json:"secEjec"`
	Certificado        int     `json:"certificado"`
	Secuencia          int     `json:"secuencia"`
	Correlativo        int     `json:"correlativo"`
	Rubro              string  `json:"rubro"`
	NombreRubro        string  `json:"nombreRubro"`
	CodDoc             string  `json:"codDoc"`
	NumDoc             string  `json:"numDoc"`
	FechaDoc           string  `json:"fechaDoc"`
	Proveedor          string  `json:"proveedor"`
	Clasificador       string  `json:"clasificador"`
	NombreClasificador string  `json:"nombreClasificador"`
	Generica           string  `json:"generica"`
	SecFunc            string  `json:"secFunc"`
	Moneda             string  `json:"moneda"`
	TipoCambio         float64 `json:"tipoCambio"`
	FechaProceso       string  `json:"fechaProceso"`
	Monto              float64 `json:"monto"`
	TipoCertificado    string  `json:"tipoCertificado"` // "Certificación" o "Compromiso Anual"
	TipoRegistro       string  `json:"tipoRegistro"`    // "OP.INICIAL", "REBAJA", "ANULACION", etc.
	Glosa              string  `json:"glosa"`
}

// CertificadoResumen representa un ítem consolidado por Certificado, Rubro y Genérica para la tabla principal
type CertificadoResumen struct {
	AnoEje           string  `json:"anoEje"`
	Certificado      int     `json:"certificado"`
	Rubro            string  `json:"rubro"`
	NombreRubro      string  `json:"nombreRubro"`
	Generica         string  `json:"generica"`
	MontoCertificado float64 `json:"montoCertificado"` // CE
	CompromisoAnual  float64 `json:"compromisoAnual"`  // CA
	Compromiso       float64 `json:"compromiso"`       // C (Formato A)
	Devengado        float64 `json:"devengado"`        // D (Formato A)
	Girado           float64 `json:"girado"`           // G (Formato A)
	SaldoCE_CA       float64 `json:"saldoCeCa"`        // CE - CA
	SaldoCA_C        float64 `json:"saldoCaC"`         // CA - C
	SaldoC_D         float64 `json:"saldoCD"`          // C - D
	SaldoD_G         float64 `json:"saldoDG"`          // D - G
	TotalSaldo       float64 `json:"totalSaldo"`       // Suma de saldos
}

// FilaMatrizRubroGenerica representa una fila de la matriz resumen anual Rubro x Genérica con las 10 columnas
type FilaMatrizRubroGenerica struct {
	AnoEje           string  `json:"anoEje"`
	Rubro            string  `json:"rubro"`
	NombreRubro      string  `json:"nombreRubro"`
	Generica         string  `json:"generica"`
	MontoCertificado float64 `json:"montoCertificado"` // CE
	CompromisoAnual  float64 `json:"compromisoAnual"`  // CA
	Compromiso       float64 `json:"compromiso"`       // C
	Devengado        float64 `json:"devengado"`        // D
	Girado           float64 `json:"girado"`           // G
	SaldoCE_CA       float64 `json:"saldoCeCa"`
	SaldoCA_C        float64 `json:"saldoCaC"`
	SaldoC_D         float64 `json:"saldoCD"`
	SaldoD_G         float64 `json:"saldoDG"`
	TotalSaldo       float64 `json:"totalSaldo"`
}

// CertificadoDetalleItem representa el desglose por Clasificador y Meta para el modal
type CertificadoDetalleItem struct {
	Rubro              string  `json:"rubro"`
	SecFunc            string  `json:"secFunc"`
	Clasificador       string  `json:"clasificador"`
	NombreClasificador string  `json:"nombreClasificador"`
	MontoCertificado   float64 `json:"montoCertificado"` // CE
	CompromisoAnual    float64 `json:"compromisoAnual"`  // CA
	Compromiso         float64 `json:"compromiso"`       // C
	Devengado          float64 `json:"devengado"`        // D
	Girado             float64 `json:"girado"`           // G
	SaldoCE_CA         float64 `json:"saldoCeCa"`
	SaldoCA_C          float64 `json:"saldoCaC"`
	SaldoC_D           float64 `json:"saldoCD"`
	SaldoD_G           float64 `json:"saldoDG"`
	TotalSaldo         float64 `json:"totalSaldo"`
}

// CertificadoDetalleModalResponse contiene los datos para el modal de detalle
type CertificadoDetalleModalResponse struct {
	Certificado int                       `json:"certificado"`
	AnoEje      string                    `json:"anoEje"`
	Rubro       string                    `json:"rubro"`
	NombreRubro string                    `json:"nombreRubro"`
	Generica    string                    `json:"generica"`
	Documento   string                    `json:"documento"`
	Glosa       string                    `json:"glosa"`
	Items       []*CertificadoDetalleItem `json:"items"`
	Totales     CertificadoDetalleItem    `json:"totales"`
}

// ExpedienteRelacionadoItem representa un expediente SIAF asociado a un certificado
type ExpedienteRelacionadoItem struct {
	Expediente    string  `json:"expediente"`
	SecuenciaCert int     `json:"secuenciaCert"` // Secuencia CA (ej. 4)
	CANum         string  `json:"caNum"`         // Formato Certificado-Secuencia (ej. "289-004")
	TipoOperacion string  `json:"tipoOperacion"`
	RUCProveedor  string  `json:"rucProveedor"`
	NombreProv    string  `json:"nombreProveedor"`
	Rubro         string  `json:"rubro"`
	TipoRecurso   string  `json:"tipoRecurso"` // TR afectado
	Clasificador  string  `json:"clasificador"`
	SecFunc       string  `json:"secFunc"`
	Compromiso    float64 `json:"compromiso"`
	Devengado     float64 `json:"devengado"`
	Girado        float64 `json:"girado"`
	SaldoC_D      float64 `json:"saldoCD"`
	SaldoD_G      float64 `json:"saldoDG"`
	TotalSaldo    float64 `json:"totalSaldo"`
}

// CertificadoExpedientesResponse contiene la información para la pestaña de expedientes
type CertificadoExpedientesResponse struct {
	Certificado      int                          `json:"certificado"`
	AnoEje           string                       `json:"anoEje"`
	Rubro            string                       `json:"rubro"`
	NombreRubro      string                       `json:"nombreRubro"`
	SecuenciaCA      int                          `json:"secuenciaCA,omitempty"` // Secuencia CA si se filtra por CA específico
	CANum            string                       `json:"caNum,omitempty"`       // ej. "289-004"
	MontoCertificado float64                      `json:"montoCertificado"`
	CompromisoAnual  float64                      `json:"compromisoAnual"`
	Compromiso       float64                      `json:"compromiso"`
	Devengado        float64                      `json:"devengado"`
	Girado           float64                      `json:"girado"`
	SaldoCE_CA       float64                      `json:"saldoCeCa"`
	SaldoCA_C        float64                      `json:"saldoCaC"`
	SaldoC_D         float64                      `json:"saldoCD"`
	SaldoD_G         float64                      `json:"saldoDG"`
	TotalSaldo       float64                      `json:"totalSaldo"`
	Glosa            string                       `json:"glosa"`
	Documento        string                       `json:"documento"`
	Items            []*ExpedienteRelacionadoItem `json:"items"`
	TotalExpedientes int                          `json:"totalExpedientes"`
}

// FiltroCertificados define los criterios de filtrado para la lista de certificados
type FiltroCertificados struct {
	AnoEje        string `json:"anoEje"`
	Rubro         string `json:"rubro"`
	SecFunc       string `json:"secFunc"`
	Generica      string `json:"generica"`
	Busqueda      string `json:"busqueda"` // número de certificado
	Saldo         string `json:"saldo"`    // "ce_ca", "ca_c", "c_d", "d_g", "con_saldo"
	Proveedor     string `json:"proveedor"` // RUC o nombre
	Clasificador  string `json:"clasificador"`
	TipoOperacion string `json:"tipoOperacion"`
	ProdPry       string `json:"prodPry"`
	FechaDesde    string `json:"fechaDesde"`
	FechaHasta    string `json:"fechaHasta"`
	Expedientes   string `json:"expedientes"` // números separados por comas
	Glosa         string `json:"glosa"`
	Pagina        int    `json:"pagina"`
	PorPagina     int    `json:"porPagina"`
}

// TotalesCertificados consolida las sumatorias de la tabla filtrada
type TotalesCertificados struct {
	MontoCertificado float64 `json:"montoCertificado"`
	CompromisoAnual  float64 `json:"compromisoAnual"`
	Compromiso       float64 `json:"compromiso"`
	Devengado        float64 `json:"devengado"`
	Girado           float64 `json:"girado"`
	SaldoCE_CA       float64 `json:"saldoCeCa"`
	SaldoCA_C        float64 `json:"saldoCaC"`
	SaldoC_D         float64 `json:"saldoCD"`
	SaldoD_G         float64 `json:"saldoDG"`
	TotalSaldo       float64 `json:"totalSaldo"`
}

// ResultadoConsultaCertificados encapsula los ítems paginados, totales y metadatos de paginación
type ResultadoConsultaCertificados struct {
	Items      []*CertificadoResumen `json:"items"`
	Totales    TotalesCertificados   `json:"totales"`
	Paginacion parser.Paginacion     `json:"paginacion"`
}

// ResumenImportacionCSV contiene los metadatos tras la importación del CSV
type ResumenImportacionCSV struct {
	NombreArchivo         string  `json:"nombreArchivo"`
	TotalFilasLeidas      int     `json:"totalFilasLeidas"`
	TotalCertificados     int     `json:"totalCertificados"`
	TotalMontoCertificado float64 `json:"totalMontoCertificado"`
	TotalCompromisoAnual  float64 `json:"totalCompromisoAnual"`
	AnoEje                string  `json:"anoEje"`
}

// CompromisoAnualItem representa un Compromiso Anual (CA) agrupado por secuencia con sus montos acumulados
type CompromisoAnualItem struct {
	Certificado      int     `json:"certificado"`
	Secuencia        int     `json:"secuencia"`
	CANum            string  `json:"caNum"`            // ej. "289-004"
	Rubro            string  `json:"rubro"`
	NombreRubro      string  `json:"nombreRubro"`
	TipoOperacion    string  `json:"tipoOperacion"`    // ej. "N", "O", etc.
	RUCProveedor     string  `json:"rucProveedor"`     // RUC o DNI
	NombreProveedor  string  `json:"nombreProveedor"`  // Razón Social
	Documento        string  `json:"documento"`        // Tipo doc y num doc MEF
	FechaDoc         string  `json:"fechaDoc"`
	Glosa            string  `json:"glosa"`
	MontoCA          float64 `json:"montoCa"`          // Monto del CA (MEF)
	Compromiso       float64 `json:"compromiso"`       // C (Formato A)
	Devengado        float64 `json:"devengado"`        // D (Formato A)
	Girado           float64 `json:"girado"`           // G (Formato A)
	SaldoCA_C        float64 `json:"saldoCaC"`         // CA - C
	SaldoC_D         float64 `json:"saldoCD"`          // C - D
	SaldoD_G         float64 `json:"saldoDG"`          // D - G
	TotalSaldo       float64 `json:"totalSaldo"`       // SaldoCA_C + SaldoC_D + SaldoD_G
	TotalExpedientes int     `json:"totalExpedientes"` // Cantidad de expedientes SIAF vinculados
}

// CompromisoAnualTotales consolida los totales de la lista de CAs
type CompromisoAnualTotales struct {
	MontoCA    float64 `json:"montoCa"`
	Compromiso float64 `json:"compromiso"`
	Devengado  float64 `json:"devengado"`
	Girado     float64 `json:"girado"`
	SaldoCA_C  float64 `json:"saldoCaC"`
	SaldoC_D   float64 `json:"saldoCD"`
	SaldoD_G   float64 `json:"saldoDG"`
	TotalSaldo float64 `json:"totalSaldo"`
}

// CompromisosAnualesResponse contiene la lista de CAs y totales para la Pestaña 2
type CompromisosAnualesResponse struct {
	Certificado      int                    `json:"certificado"`
	AnoEje           string                 `json:"anoEje"`
	Rubro            string                 `json:"rubro"`
	NombreRubro      string                 `json:"nombreRubro"`
	MontoCertificado float64                `json:"montoCertificado"`
	CompromisoAnual  float64                `json:"compromisoAnual"`
	Compromiso       float64                `json:"compromiso"`
	Devengado        float64                `json:"devengado"`
	Girado           float64                `json:"girado"`
	SaldoCE_CA       float64                `json:"saldoCeCa"`
	SaldoCA_C        float64                `json:"saldoCaC"`
	SaldoC_D         float64                `json:"saldoCD"`
	SaldoD_G         float64                `json:"saldoDG"`
	TotalSaldo       float64                `json:"totalSaldo"`
	Glosa            string                 `json:"glosa"`
	Documento        string                 `json:"documento"`
	Items            []*CompromisoAnualItem `json:"items"`
	Totales          CompromisoAnualTotales `json:"totales"`
	TotalCAs         int                    `json:"totalCas"`
}
