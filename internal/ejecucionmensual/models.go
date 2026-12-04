package ejecucionmensual

import (
	"math"
	"strings"
)

// Redondear2 redondea un flotante a 2 decimales evitando residuos de punto flotante
func Redondear2(val float64) float64 {
	return math.Round(val*100) / 100
}

// NormalizarFase valida y normaliza la fase presupuestal solicitada ("C", "D" o "G"). Por defecto retorna "D" (Devengado).
func NormalizarFase(fase string) string {
	switch strings.ToUpper(strings.TrimSpace(fase)) {
	case "C", "COMPROMISO":
		return "C"
	case "G", "GIRADO":
		return "G"
	default:
		return "D"
	}
}

// NombreFaseLegible devuelve el nombre descriptivo de la fase ("Compromiso", "Devengado" o "Girado")
func NombreFaseLegible(fase string) string {
	switch NormalizarFase(fase) {
	case "C":
		return "Compromiso"
	case "G":
		return "Girado"
	default:
		return "Devengado"
	}
}

// FiltroEjecucionMensual define los criterios de selección para el reporte de ejecución mensual por TR
type FiltroEjecucionMensual struct {
	AnoEje        string // Ejercicio fiscal (ej. "2026")
	Fase          string // "C" (Compromiso), "D" (Devengado), "G" (Girado)
	AlcanceEstado string // "todos" (Prospectivo A,X,V,F) o "solo_ax" (Solo Aprobados A y X)
	SecFunc       string // Meta / Secuencia Funcional (ej. "0018" o lista separada por comas)
	ProdPry       string // Código de Producto o Proyecto (ej. "2435698")
	ActObra       string // Código de Actividad, Obra o Acción de Inversión
	Finalidad     string // Código de Finalidad presupuestal
	Rubro         string // Opcional: código de Rubro (ej. "07")
	TipoRecurso   string // Opcional: código de Tipo de Recurso (ej. "A", "C", "7")
	Clasificador  string // Opcional: código parcial o completo del clasificador
}

// FilaEjecucionMensual representa una fila dentro del cuadro de un Producto/Proyecto
type FilaEjecucionMensual struct {
	Rubro           string
	TipoRecurso     string
	SecFunc         string
	Clasificador    string
	Certificado     float64
	CompromisoAnual float64
	MostrarCECA     bool // true únicamente en la primera fila de cada grupo (RB, Sec. Func., Clasificador)
	Meses           [12]float64
	TotalFase       float64
}

// TotalesEjecucionMensual acumula los montos de Certificado, Compromiso Anual, los 12 meses y el total de la fase
type TotalesEjecucionMensual struct {
	Certificado     float64
	CompromisoAnual float64
	Meses           [12]float64
	TotalFase       float64
}

// GrupoEjecucionMensual agrupa las filas correspondientes a un mismo Producto o Proyecto
type GrupoEjecucionMensual struct {
	EtiquetaTipo string // "PROYECTO", "PRODUCTO" o "PRODUCTO / PROYECTO"
	CodProdProy  string
	DescProdProy string
	Titulo       string // Ej. "PROYECTO: 2435698 MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA"
	Filas        []*FilaEjecucionMensual
	Totales      TotalesEjecucionMensual
}

// ReporteEjecucionMensualData contiene todos los cuadros agrupados y totales generales para exportar a Excel o PDF
type ReporteEjecucionMensualData struct {
	AnoEje           string
	Fase             string
	NombreFase       string // "Compromiso", "Devengado" o "Girado"
	TituloTotalFase  string // "Total Compromiso", "Total Devengado" o "Total Girado"
	AlcanceEstado    string
	FiltroDesc       string
	Grupos           []*GrupoEjecucionMensual
	TotalesGenerales TotalesEjecucionMensual
}
