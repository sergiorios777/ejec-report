package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ejec-report/internal/ejecucionmensual"
	"ejec-report/internal/presupuesto"
)

func parseFiltroEjecucionMensual(query url.Values) ejecucionmensual.FiltroEjecucionMensual {
	ano := strings.TrimSpace(query.Get("ano"))
	if ano == "" {
		ano = strings.TrimSpace(query.Get("anoEje"))
	}
	return ejecucionmensual.FiltroEjecucionMensual{
		AnoEje:        ano,
		Fase:          ejecucionmensual.NormalizarFase(query.Get("fase")),
		AlcanceEstado: strings.TrimSpace(query.Get("alcanceEstado")),
		SecFunc:       strings.TrimSpace(query.Get("secFunc")),
		ProdPry:       strings.TrimSpace(query.Get("prodPry")),
		ActObra:       strings.TrimSpace(query.Get("actObra")),
		Finalidad:     strings.TrimSpace(query.Get("finalidad")),
		Rubro:         strings.TrimSpace(query.Get("rubro")),
		TipoRecurso:   strings.TrimSpace(query.Get("tipoRecurso")),
		Clasificador:  strings.TrimSpace(query.Get("clasificador")),
	}
}

func (s *Server) handleReportesEjecucionMensualIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	anoActual := time.Now().Format("2006")

	var anos []string
	if s.repo != nil {
		var err error
		anos, err = s.repo.ObtenerAnosEjecucionMensual(ctx)
		if err != nil {
			log.Printf("[DB ERROR] Error obteniendo años para reporte de ejecución mensual: %v", err)
		}
	}

	tieneAnoActual := false
	for _, a := range anos {
		if a == anoActual {
			tieneAnoActual = true
			break
		}
	}
	if !tieneAnoActual {
		anos = append([]string{anoActual}, anos...)
	}

	var anoSeleccionado string
	if r.URL.Query().Has("ano") {
		anoSeleccionado = strings.TrimSpace(r.URL.Query().Get("ano"))
	} else if r.URL.Query().Has("anoEje") {
		anoSeleccionado = strings.TrimSpace(r.URL.Query().Get("anoEje"))
	} else {
		anoSeleccionado = anoActual
	}

	var rubros, tiposRecurso, secFuncsRaw []string
	var prodProys, actObras, finalidades, secFuncsCat []presupuesto.OpcionCatalogo
	tienePresupuesto := false
	relacionesJSON := "[]"

	if s.repo != nil {
		var errAux error
		rubros, tiposRecurso, secFuncsRaw, errAux = s.repo.ObtenerCatalogosAuxiliaresEjecucionMensual(ctx, anoSeleccionado)
		if errAux != nil {
			log.Printf("[DB ERROR] Error obteniendo catálogos auxiliares para ejecución mensual: %v", errAux)
		}

		if opcionesPpto, errP := s.repo.ObtenerOpcionesFiltrosPresupuesto(ctx, anoSeleccionado); errP == nil && opcionesPpto != nil {
			prodProys = opcionesPpto.ProductosProyectos
			actObras = opcionesPpto.ActividadesObras
			finalidades = opcionesPpto.Finalidades
			secFuncsCat = opcionesPpto.SecFuncs
			tienePresupuesto = len(prodProys) > 0 || len(actObras) > 0 || len(finalidades) > 0
		}

		if tienePresupuesto {
			if rels, errR := s.repo.ObtenerRelacionesCadenaPresupuesto(ctx, anoSeleccionado); errR == nil && len(rels) > 0 {
				if b, errJ := json.Marshal(rels); errJ == nil {
					relacionesJSON = string(b)
				}
			}
		} else {
			// Respaldo con códigos provenientes del Formato A si no se cargó ReporteGasto para el año
			resProd, resAct, resRels := s.repo.ObtenerOpcionesRespaldoFormatoA(ctx, anoSeleccionado)
			prodProys = resProd
			actObras = resAct
			if len(resRels) > 0 {
				if b, errJ := json.Marshal(resRels); errJ == nil {
					relacionesJSON = string(b)
				}
			}
		}
	}

	// Consolidar lista de metas (con descripción cuando proviene de Presupuesto, más metas adicionales de Formato A/Certificados)
	descPorMeta := make(map[string]string, len(secFuncsCat))
	for _, m := range secFuncsCat {
		descPorMeta[m.Codigo] = m.Descripcion
	}
	var metasOpciones []presupuesto.OpcionCatalogo
	seenMeta := make(map[string]bool)
	for _, sf := range secFuncsRaw {
		if !seenMeta[sf] {
			seenMeta[sf] = true
			metasOpciones = append(metasOpciones, presupuesto.OpcionCatalogo{
				Codigo:      sf,
				Descripcion: descPorMeta[sf],
			})
		}
	}
	for _, m := range secFuncsCat {
		if !seenMeta[m.Codigo] {
			seenMeta[m.Codigo] = true
			metasOpciones = append(metasOpciones, m)
		}
	}

	data := map[string]interface{}{
		"ModuloActivo":       "reportes",
		"Anos":               anos,
		"AnoActual":          anoActual,
		"AnoSeleccionado":    anoSeleccionado,
		"Rubros":             rubros,
		"TiposRecurso":       tiposRecurso,
		"Metas":              metasOpciones,
		"ProductosProyectos": prodProys,
		"ActividadesObras":   actObras,
		"Finalidades":        finalidades,
		"TienePresupuesto":   tienePresupuesto,
		"RelacionesCadena":   template.JS(relacionesJSON),
	}

	if err := s.tmpl.ExecuteTemplate(w, "reportes_ejecucion_mensual.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando reportes_ejecucion_mensual.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesEjecucionMensualExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	filtro := parseFiltroEjecucionMensual(r.URL.Query())
	if filtro.AnoEje == "" && !r.URL.Query().Has("ano") && !r.URL.Query().Has("anoEje") {
		filtro.AnoEje = time.Now().Format("2006")
	}

	data, err := s.repo.ObtenerReporteEjecucionMensual(r.Context(), filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para ejecución mensual Excel: %v", err)
		http.Error(w, "Error al generar datos del reporte: "+err.Error(), http.StatusInternalServerError)
		return
	}

	faseSlug := strings.ToLower(data.NombreFase)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("reporte_ejecucion_mensual_%s_%s.xlsx", faseSlug, time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := ejecucionmensual.ExportarEjecucionMensualExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel de ejecución mensual: %v", err)
		http.Error(w, "Error al escribir archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesEjecucionMensualPDF(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	filtro := parseFiltroEjecucionMensual(r.URL.Query())
	if filtro.AnoEje == "" && !r.URL.Query().Has("ano") && !r.URL.Query().Has("anoEje") {
		filtro.AnoEje = time.Now().Format("2006")
	}

	data, err := s.repo.ObtenerReporteEjecucionMensual(r.Context(), filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para ejecución mensual PDF: %v", err)
		http.Error(w, "Error al generar datos del reporte: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := ejecucionmensual.GenerarEjecucionMensualPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF de ejecución mensual: %v", err)
		http.Error(w, "Error al generar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	faseSlug := strings.ToLower(data.NombreFase)
	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("reporte_ejecucion_mensual_%s_%s.pdf", faseSlug, time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	_, _ = w.Write(pdfBytes)
}
