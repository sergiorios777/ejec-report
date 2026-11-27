package server

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"ejec-report/internal/flujo"
)

// DataVistaFlujo estructura enviada a la plantilla flujo.html
type DataVistaFlujo struct {
	ModuloActivo            string
	AnosDisponibles         []string
	RubrosDisponibles       []string
	TiposRecursoDisponibles []string
	Filtro                  flujo.FiltroFlujo
	Matriz                  *flujo.MatrizFlujoResponse
}

func parseFiltroFlujo(r *http.Request) flujo.FiltroFlujo {
	ano := strings.TrimSpace(r.URL.Query().Get("ano"))
	if ano == "" {
		ano = "2026"
	}

	mesLim := 12
	if mStr := r.URL.Query().Get("mesLimite"); mStr != "" {
		if m, err := strconv.Atoi(mStr); err == nil && m >= 1 && m <= 12 {
			mesLim = m
		}
	}

	rb := strings.TrimSpace(r.URL.Query().Get("rubro"))
	tr := strings.TrimSpace(r.URL.Query().Get("tipoRecurso"))
	cat := strings.TrimSpace(r.URL.Query().Get("categoria"))
	if cat == "" {
		cat = "todos"
	}

	fase := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("fase")))
	if fase != "D" && fase != "G" {
		fase = "G" // Default: Girado
	}

	fuente := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("fuente")))
	if fuente != "formato_b" && fuente != "propia" {
		fuente = "" // Se resolverá según disponibilidad o 'propia'
	}

	alcance := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("alcanceEstado")))
	if alcance != "solo_ax" {
		alcance = "todos"
	}

	return flujo.FiltroFlujo{
		AnoEje:        ano,
		MesLimite:     mesLim,
		Rubro:         rb,
		TipoRecurso:   tr,
		Categoria:     cat,
		FaseGasto:     fase,
		FuenteIngreso: fuente,
		AlcanceEstado: alcance,
	}
}

func (s *Server) obtenerMatrizFlujo(r *http.Request, f *flujo.FiltroFlujo) (*flujo.MatrizFlujoResponse, error) {
	ctx := r.Context()

	if f.FuenteIngreso == "" {
		f.FuenteIngreso = s.repo.ObtenerFuentePredeterminadaIngresos(ctx)
	}

	ingresos, err := s.repo.ConsultarIngresosParaFlujo(ctx, f.AnoEje, f.Rubro, f.TipoRecurso, f.Categoria, f.FuenteIngreso, f.AlcanceEstado)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo ingresos para flujo: %w", err)
	}

	gastos, err := s.repo.ConsultarGastosParaFlujo(ctx, f.AnoEje, f.Rubro, f.TipoRecurso, f.Categoria, f.FaseGasto, f.AlcanceEstado)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo gastos para flujo: %w", err)
	}

	matriz := flujo.ConstruirMatrizFlujo(ingresos, gastos, *f)
	matriz.AlcanceEstado = f.AlcanceEstado
	if f.AlcanceEstado == "solo_ax" {
		matriz.AlcanceDescripcion = "Solo Aprobados (A y X)"
	} else {
		matriz.AlcanceDescripcion = "Prospectivo (A, X, V, F)"
	}
	return matriz, nil
}

// handleFlujoIndex renderiza la vista principal del módulo de Flujo de Caja
func (s *Server) handleFlujoIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	anos, err := s.repo.ObtenerAnosFlujo(ctx)
	if err != nil {
		log.Printf("[FLUJO] Error obteniendo años: %v", err)
	}

	f := parseFiltroFlujo(r)
	if len(anos) > 0 && r.URL.Query().Get("ano") == "" {
		f.AnoEje = anos[0]
	}

	rubros, trs, err := s.repo.ObtenerRubrosYTiposRecursoFlujo(ctx, f.AnoEje)
	if err != nil {
		log.Printf("[FLUJO] Error obteniendo rubros/TRs: %v", err)
	}

	matriz, err := s.obtenerMatrizFlujo(r, &f)
	if err != nil {
		log.Printf("[FLUJO] Error construyendo matriz: %v", err)
	}

	data := DataVistaFlujo{
		ModuloActivo:            "flujo",
		AnosDisponibles:         anos,
		RubrosDisponibles:       rubros,
		TiposRecursoDisponibles: trs,
		Filtro:                  f,
		Matriz:                  matriz,
	}

	if err := s.tmpl.ExecuteTemplate(w, "flujo.html", data); err != nil {
		log.Printf("[SERVER] Error renderizando flujo.html: %v", err)
		http.Error(w, "Error interno al renderizar flujo de caja", http.StatusInternalServerError)
	}
}

// handleFlujoTabla responde con el fragmento HTML de la tabla matricial y alertas (HTMX)
func (s *Server) handleFlujoTabla(w http.ResponseWriter, r *http.Request) {
	f := parseFiltroFlujo(r)
	matriz, err := s.obtenerMatrizFlujo(r, &f)
	if err != nil {
		log.Printf("[FLUJO] Error actualizando tabla: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "flujo_tabla.html", matriz); err != nil {
		log.Printf("[SERVER] Error renderizando flujo_tabla.html: %v", err)
		http.Error(w, "Error al generar tabla de flujo", http.StatusInternalServerError)
	}
}

// handleFlujoExportar descarga el reporte en formato Excel .xlsx
func (s *Server) handleFlujoExportar(w http.ResponseWriter, r *http.Request) {
	f := parseFiltroFlujo(r)
	matriz, err := s.obtenerMatrizFlujo(r, &f)
	if err != nil {
		http.Error(w, "Error al generar datos para exportación", http.StatusInternalServerError)
		return
	}

	nombreArchivo := fmt.Sprintf("Flujo_Caja_%s_%s_Fase_%s.xlsx", f.AnoEje, f.FuenteIngreso, f.FaseGasto)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", nombreArchivo))

	if err := flujo.ExportarMatrizFlujoExcel(matriz, w); err != nil {
		log.Printf("[FLUJO] Error exportando Excel: %v", err)
	}
}

// handleFlujoExportarPDF descarga el reporte de flujo de caja en formato PDF (A4 Horizontal)
func (s *Server) handleFlujoExportarPDF(w http.ResponseWriter, r *http.Request) {
	f := parseFiltroFlujo(r)
	matriz, err := s.obtenerMatrizFlujo(r, &f)
	if err != nil {
		http.Error(w, "Error al generar datos para exportación PDF", http.StatusInternalServerError)
		return
	}

	pdfBytes, err := flujo.GenerarMatrizFlujoPDF(matriz, f)
	if err != nil {
		log.Printf("[FLUJO] Error exportando PDF: %v", err)
		http.Error(w, "Error al generar archivo PDF", http.StatusInternalServerError)
		return
	}

	nombreArchivo := fmt.Sprintf("Flujo_Caja_%s_%s_Fase_%s.pdf", f.AnoEje, f.FuenteIngreso, f.FaseGasto)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", nombreArchivo))
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}
