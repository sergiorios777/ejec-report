package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/ingresos"
	"ejec-report/internal/libroauxiliar"
	"ejec-report/internal/parser"
)

type opcionMes struct {
	Numero int
	Nombre string
}

func obtenerOpcionesMeses() []opcionMes {
	return []opcionMes{
		{1, "Enero"},
		{2, "Febrero"},
		{3, "Marzo"},
		{4, "Abril"},
		{5, "Mayo"},
		{6, "Junio"},
		{7, "Julio"},
		{8, "Agosto"},
		{9, "Setiembre"},
		{10, "Octubre"},
		{11, "Noviembre"},
		{12, "Diciembre"},
	}
}

func parseFiltroLibroAuxiliar(q url.Values) libroauxiliar.FiltroLibroAuxiliar {
	ano := strings.TrimSpace(q.Get("ano"))
	if ano == "" {
		ano = strings.TrimSpace(q.Get("anoEje"))
	}
	if ano == "" && !q.Has("ano") && !q.Has("anoEje") {
		ano = time.Now().Format("2006")
	}

	var mes int
	if q.Has("mes") {
		mesStr := strings.TrimSpace(q.Get("mes"))
		if mesStr == "" || mesStr == "0" || strings.EqualFold(mesStr, "todos") {
			mes = 0
		} else {
			mes, _ = strconv.Atoi(mesStr)
		}
	} else {
		mes = int(time.Now().Month())
	}

	modo := strings.ToLower(strings.TrimSpace(q.Get("modo")))
	if modo == "" {
		modo = strings.ToLower(strings.TrimSpace(q.Get("modoVista")))
	}
	if modo != "consolidado" {
		modo = "detallado"
	}

	pagina, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
	if pagina < 1 {
		pagina, _ = strconv.Atoi(strings.TrimSpace(q.Get("pagina")))
	}
	if pagina < 1 {
		pagina = 1
	}

	return libroauxiliar.FiltroLibroAuxiliar{
		AnoEje:        ano,
		Mes:           mes,
		Rubro:         strings.TrimSpace(q.Get("rubro")),
		TipoRecurso:   strings.TrimSpace(q.Get("tipoRecurso")),
		ClasifIngreso: strings.TrimSpace(q.Get("clasifIngreso")),
		ClasifGasto:   strings.TrimSpace(q.Get("clasifGasto")),
		Expediente:    strings.TrimSpace(q.Get("expediente")),
		CuentaSIAF:    strings.TrimSpace(q.Get("cuentaSiaf")),
		Detalle:       strings.TrimSpace(q.Get("detalle")),
		ModoVista:     modo,
		Pagina:        pagina,
		PorPagina:     100,
	}
}

// sincronizarMovimientosExistentes puebla libro_auxiliar_movimientos desde apuntes/FORMATO_A.xlsx y apuntes/FORMATO_B.xlsx
// si la base de datos ya tenía datos cargados antes de la migración de esta tabla.
func (s *Server) sincronizarMovimientosExistentes(ctx context.Context) {
	if s.repo == nil {
		return
	}

	if tieneFA, err := s.repo.TieneMovimientosLibroAuxiliar(ctx, "formato_a"); err == nil && !tieneFA {
		if tieneOp, errOp := s.repo.TieneDatos(ctx); errOp == nil && tieneOp {
			if f, errFile := os.Open("apuntes/FORMATO_A.xlsx"); errFile == nil {
				defer f.Close()
				if res, errParse := parser.ProcesarFormatoA(f, "FORMATO_A.xlsx"); errParse == nil && len(res.MovimientosLibro) > 0 {
					_, _ = s.repo.GuardarMovimientosLibroFormatoA(ctx, res.MovimientosLibro)
					log.Printf("[LIBRO AUXILIAR] Sincronizados %d movimientos de Formato A (Fase G)", len(res.MovimientosLibro))
				}
			}
		}
	}

	if tieneFB, err := s.repo.TieneMovimientosLibroAuxiliar(ctx, "formato_b"); err == nil && !tieneFB {
		if f, errFile := os.Open("apuntes/FORMATO_B.xlsx"); errFile == nil {
			defer f.Close()
			if movs, errParse := ingresos.ExtraerMovimientosFormatoB(f); errParse == nil && len(movs) > 0 {
				_, _ = s.repo.GuardarMovimientosLibroFormatoB(ctx, movs, "reemplazar")
				log.Printf("[LIBRO AUXILIAR] Sincronizados %d movimientos de Formato B (Fase R)", len(movs))
			}
		}
	}
}

func (s *Server) handleReportesLibroAuxiliarIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	anoActual := time.Now().Format("2006")
	mesActual := int(time.Now().Month())

	s.sincronizarMovimientosExistentes(ctx)

	var anoSeleccionado string
	if r.URL.Query().Has("ano") {
		anoSeleccionado = strings.TrimSpace(r.URL.Query().Get("ano"))
	} else if r.URL.Query().Has("anoEje") {
		anoSeleccionado = strings.TrimSpace(r.URL.Query().Get("anoEje"))
	} else {
		anoSeleccionado = anoActual
	}

	mesSeleccionado := mesActual
	if r.URL.Query().Has("mes") {
		mStr := strings.TrimSpace(r.URL.Query().Get("mes"))
		if mStr == "" || mStr == "0" || strings.EqualFold(mStr, "todos") {
			mesSeleccionado = 0
		} else if mVal, err := strconv.Atoi(mStr); err == nil && mVal >= 1 && mVal <= 12 {
			mesSeleccionado = mVal
		}
	}

	var anos, rubros, tiposRecurso, cuentas []string
	if s.repo != nil {
		var err error
		anos, rubros, tiposRecurso, cuentas, err = s.repo.ObtenerFiltrosDisponiblesLibroAuxiliar(ctx, anoSeleccionado)
		if err != nil {
			log.Printf("[DB ERROR] Error obteniendo filtros para Libro Auxiliar SIAF: %v", err)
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

	data := map[string]interface{}{
		"ModuloActivo":    "reportes",
		"Anos":            anos,
		"AnoActual":       anoActual,
		"AnoSeleccionado": anoSeleccionado,
		"MesActual":       mesActual,
		"MesSeleccionado": mesSeleccionado,
		"Meses":           obtenerOpcionesMeses(),
		"Rubros":          rubros,
		"TiposRecurso":    tiposRecurso,
		"CuentasSIAF":     cuentas,
	}

	if err := s.tmpl.ExecuteTemplate(w, "reportes_libro_auxiliar.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando reportes_libro_auxiliar.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	anoActual := time.Now().Format("2006")
	mesActual := int(time.Now().Month())

	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroLibroAuxiliar(r.URL.Query())
	anoSeleccionado := filtro.AnoEje
	if anoSeleccionado == "" {
		anoSeleccionado = anoActual
	}
	mesSeleccionado := filtro.Mes

	var anos, rubros, tiposRecurso, cuentas []string
	var resultado *libroauxiliar.ResultadoPaginadoLibroAuxiliar

	if s.repo != nil {
		var err error
		anos, rubros, tiposRecurso, cuentas, err = s.repo.ObtenerFiltrosDisponiblesLibroAuxiliar(ctx, anoSeleccionado)
		if err != nil {
			log.Printf("[DB ERROR] Error obteniendo filtros para módulo Libro Auxiliar: %v", err)
		}
		resultado, err = s.repo.ConsultarLibroAuxiliarPaginado(ctx, filtro)
		if err != nil {
			log.Printf("[DB ERROR] Error consultando tabla inicial de Libro Auxiliar: %v", err)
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

	data := map[string]interface{}{
		"ModuloActivo":    "libro_auxiliar",
		"Anos":            anos,
		"AnoActual":       anoActual,
		"AnoSeleccionado": anoSeleccionado,
		"MesActual":       mesActual,
		"MesSeleccionado": mesSeleccionado,
		"Meses":           obtenerOpcionesMeses(),
		"Rubros":          rubros,
		"TiposRecurso":    tiposRecurso,
		"CuentasSIAF":     cuentas,
		"Filtro":          filtro,
		"Resultado":       resultado,
	}

	if err := s.tmpl.ExecuteTemplate(w, "libro_auxiliar.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando libro_auxiliar.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarTabla(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroLibroAuxiliar(r.URL.Query())
	resultado, err := s.repo.ConsultarLibroAuxiliarPaginado(ctx, filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error consultando tabla paginada de Libro Auxiliar: %v", err)
		http.Error(w, "Error consultando Libro Auxiliar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "libro_auxiliar_tabla.html", resultado); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando libro_auxiliar_tabla.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesLibroAuxiliarExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroLibroAuxiliar(r.URL.Query())
	data, err := s.repo.ObtenerReporteLibroAuxiliar(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Libro Auxiliar Excel: %v", err)
		http.Error(w, "Error al generar datos del reporte: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("libro_auxiliar_siaf_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := libroauxiliar.ExportarLibroAuxiliarExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel de Libro Auxiliar: %v", err)
		http.Error(w, "Error al escribir archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesLibroAuxiliarPDF(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroLibroAuxiliar(r.URL.Query())
	data, err := s.repo.ObtenerReporteLibroAuxiliar(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Libro Auxiliar PDF: %v", err)
		http.Error(w, "Error al generar datos del reporte: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := libroauxiliar.GenerarLibroAuxiliarPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF de Libro Auxiliar: %v", err)
		http.Error(w, "Error al generar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("libro_auxiliar_siaf_%s.pdf", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}
