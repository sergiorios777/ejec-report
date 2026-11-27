package flujo

// FiltroFlujo define los parámetros de consulta para la matriz de flujo de caja
type FiltroFlujo struct {
	AnoEje        string `json:"anoEje"`
	MesLimite     int    `json:"mesLimite"`     // 1 a 12 (0 o >12 significa todo el año)
	Rubro         string `json:"rubro"`
	TipoRecurso   string `json:"tipoRecurso"`
	Categoria     string `json:"categoria"`     // "todos", "corriente", "capital", "deuda"
	FaseGasto     string `json:"faseGasto"`     // "G" (Girado, default) o "D" (Devengado)
	FuenteIngreso string `json:"fuenteIngreso"` // "propia" (default) o "formato_b"
	AlcanceEstado string `json:"alcanceEstado"` // "todos" (Prospectivo A,X,V,F) o "solo_ax" (Solo Aprobados A y X)
}

// FilaFlujo representa una línea de la tabla matricial
type FilaFlujo struct {
	Categoria      string      `json:"categoria"`      // "corriente", "capital", "deuda"
	Rubro          string      `json:"rubro"`
	TipoRecurso    string      `json:"tipoRecurso"`
	NombreRubro    string      `json:"nombreRubro"`
	Meses          [12]float64 `json:"meses"`
	Total          float64     `json:"total"`
	EsProyectado   [12]bool    `json:"esProyectado"`
	EsSubtotal     bool        `json:"esSubtotal"`
	EsTotalGeneral bool        `json:"esTotalGeneral"`
	TituloFila     string      `json:"tituloFila"`
}

// BloqueFlujo agrupa las filas y totales de cada sección (Ingresos, Gastos, Saldos, Flujo Acumulado)
type BloqueFlujo struct {
	ID           string       `json:"id"`
	Titulo       string       `json:"titulo"`
	Subtitulo    string       `json:"subtitulo"`
	Filas        []*FilaFlujo `json:"filas"`
	Totales      [12]float64  `json:"totales"`
	TotalGeneral float64      `json:"totalGeneral"`
}

// AlertaFlujo representa una condición donde el gasto acumulado supera al ingreso acumulado
type AlertaFlujo struct {
	Mes              int     `json:"mes"`
	NombreMes        string  `json:"nombreMes"`
	Rubro            string  `json:"rubro"`
	TipoRecurso      string  `json:"tipoRecurso"`
	Categoria        string  `json:"categoria"`
	IngresoAcumulado float64 `json:"ingresoAcumulado"`
	GastoAcumulado   float64 `json:"gastoAcumulado"`
	Deficit          float64 `json:"deficit"` // GastoAcumulado - IngresoAcumulado (> 0)
}

// MatrizFlujoResponse contiene la información completa para renderizar las 4 secciones
type MatrizFlujoResponse struct {
	AnoEje             string         `json:"anoEje"`
	MesLimite          int            `json:"mesLimite"`
	FaseGasto          string         `json:"faseGasto"` // "G" o "D"
	FaseDescripcion    string         `json:"faseDescripcion"`
	FuenteIngreso      string         `json:"fuenteIngreso"` // "propia" o "formato_b"
	FuenteDescripcion  string         `json:"fuenteDescripcion"`
	AlcanceEstado      string         `json:"alcanceEstado"` // "todos" o "solo_ax"
	AlcanceDescripcion string         `json:"alcanceDescripcion"`
	LiquidezInicial    float64        `json:"liquidezInicial"` // Saldo de balance 'S' al inicio de año
	Ingresos          *BloqueFlujo   `json:"ingresos"`
	Gastos            *BloqueFlujo   `json:"gastos"`
	Saldos            *BloqueFlujo   `json:"saldos"`
	FlujoAcumulado    *BloqueFlujo   `json:"flujoAcumulado"`
	Alertas           []*AlertaFlujo `json:"alertas"`
}
