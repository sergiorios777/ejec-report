package server

import (
	"context"
	"fmt"
	"html"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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
		AlcanceEstado: strings.TrimSpace(q.Get("alcanceEstado")),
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

	if tieneCUT, err := s.repo.TieneTechosFinancierosCUT(ctx); err == nil && !tieneCUT {
		if tieneFB, errFB := s.repo.TieneMovimientosLibroAuxiliar(ctx, "formato_b"); errFB == nil && tieneFB {
			if f, errFile := os.Open("apuntes/reporte_techos_financieros_cut.xls"); errFile == nil {
				defer f.Close()
				if resCUT, errParse := libroauxiliar.ProcesarArchivoTechosFinancierosCUT(f, "reporte_techos_financieros_cut.xls"); errParse == nil && len(resCUT.Items) > 0 {
					if n, errSave := s.repo.GuardarTechosFinancierosCUT(ctx, resCUT, "", ""); errSave == nil {
						_ = s.repo.RegistrarCarga(ctx, "cut_techos_financieros", "reporte_techos_financieros_cut.xls", n, "OK", "")
						log.Printf("[LIBRO AUXILIAR] Sincronizados %d registros de Techos Financieros CUT (RB %s - TR %s - Cta %s)", n, resCUT.Rubro, resCUT.TipoRecurso, resCUT.CuentaSIAF)
					}
				}
			}
		}
	}

	if tieneGir, err := s.repo.TieneTotalGiradosCUT(ctx); err == nil && !tieneGir {
		if tieneFA, errFA := s.repo.TieneMovimientosLibroAuxiliar(ctx, "formato_a"); errFA == nil && tieneFA {
			archivosGirados := []string{
				"apuntes/reporte_total_girados_cut.xls",
				"apuntes/cur_girados_07A_02_2026.xls",
			}
			for _, rutaGir := range archivosGirados {
				if f, errFile := os.Open(rutaGir); errFile == nil {
					nomArch := filepath.Base(rutaGir)
					resGir, errParse := libroauxiliar.ProcesarArchivoTotalGiradosCUT(f, nomArch)
					f.Close()
					if errParse == nil && len(resGir.Items) > 0 {
						if n, errSave := s.repo.GuardarTotalGiradosCUT(ctx, resGir, "", ""); errSave == nil {
							_ = s.repo.RegistrarCarga(ctx, "cut_total_girados", nomArch, n, "OK", "")
							log.Printf("[LIBRO AUXILIAR] Sincronizados %d registros de Total Girados CUT (%s: RB %s - TR %s - Cta %s)", n, nomArch, resGir.Rubro, resGir.TipoRecurso, resGir.CuentaSIAF)
						}
					}
				}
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

	tabActiva := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("tab")))
	if tabActiva != "auditoria" {
		tabActiva = "movimientos"
	}

	subTabAuditoria := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("subtab")))
	if subTabAuditoria != "girados" && subTabAuditoria != "eee" && subTabAuditoria != "flujo" && subTabAuditoria != "saldos" {
		subTabAuditoria = "techos"
	}

	filtroAuditoria := parseFiltroAuditoriaLibroAuxiliar(r.URL.Query())
	if filtroAuditoria.AnoEje == "" {
		filtroAuditoria.AnoEje = anoSeleccionado
	}

	filtroAuditoriaGirados := parseFiltroAuditoriaGiradosCUT(r.URL.Query())
	if filtroAuditoriaGirados.AnoEje == "" {
		filtroAuditoriaGirados.AnoEje = anoSeleccionado
	}

	filtroAuditoriaEEE := parseFiltroAuditoriaEEEBN(r.URL.Query())
	if filtroAuditoriaEEE.AnoEje == "" {
		filtroAuditoriaEEE.AnoEje = anoSeleccionado
	}

	filtroFlujoIntegrado := parseFiltroFlujoIntegradoBNCUT(r.URL.Query())
	if filtroFlujoIntegrado.AnoEje == "" {
		filtroFlujoIntegrado.AnoEje = anoSeleccionado
	}

	filtroAuditoriaSaldos := parseFiltroAuditoriaSaldosCUT(r.URL.Query())
	if filtroAuditoriaSaldos.AnoEje == "" {
		filtroAuditoriaSaldos.AnoEje = anoSeleccionado
	}

	var anos, rubros, tiposRecurso, cuentas []string
	var resultado *libroauxiliar.ResultadoPaginadoLibroAuxiliar
	var auditoriaTechos *libroauxiliar.ReporteAuditoriaTechosData
	var auditoriaGirados *libroauxiliar.ReporteAuditoriaGiradosData
	var auditoriaEEE *libroauxiliar.ReporteAuditoriaEEEData
	var flujoIntegrado *libroauxiliar.ReporteFlujoIntegradoBNCUTData
	var auditoriaSaldos *libroauxiliar.ReporteAuditoriaSaldosCUTData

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
		auditoriaTechos, err = s.repo.AuditarTechosFinancierosCUT(ctx, filtroAuditoria)
		if err != nil {
			log.Printf("[DB ERROR] Error ejecutando auditoría inicial de Techos Financieros CUT: %v", err)
		}
		auditoriaGirados, err = s.repo.AuditarTotalGiradosCUTPaginado(ctx, filtroAuditoriaGirados)
		if err != nil {
			log.Printf("[DB ERROR] Error ejecutando auditoría inicial de Total Girados CUT: %v", err)
		}
		auditoriaEEE, err = s.repo.AuditarEEEBNPaginado(ctx, filtroAuditoriaEEE)
		if err != nil {
			log.Printf("[DB ERROR] Error ejecutando auditoría inicial de Estados Bancarios Electrónicos BN: %v", err)
		}
		flujoIntegrado, err = s.repo.ObtenerFlujoIntegradoBNCUT(ctx, filtroFlujoIntegrado)
		if err != nil {
			log.Printf("[DB ERROR] Error obteniendo flujo integrado BN-YG-CUT: %v", err)
		}
		auditoriaSaldos, err = s.repo.AuditarSaldosInicialesCUT(ctx, filtroAuditoriaSaldos)
		if err != nil {
			log.Printf("[DB ERROR] Error ejecutando auditoría inicial de Saldos Iniciales CUT: %v", err)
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
		"ModuloActivo":           "libro_auxiliar",
		"TabActiva":              tabActiva,
		"SubTabAuditoria":        subTabAuditoria,
		"Anos":                   anos,
		"AnoActual":              anoActual,
		"AnoSeleccionado":        anoSeleccionado,
		"MesActual":              mesActual,
		"MesSeleccionado":        mesSeleccionado,
		"Meses":                  obtenerOpcionesMeses(),
		"Rubros":                 rubros,
		"TiposRecurso":           tiposRecurso,
		"CuentasSIAF":            cuentas,
		"Filtro":                 filtro,
		"Resultado":              resultado,
		"FiltroAuditoria":        filtroAuditoria,
		"AuditoriaTechos":        auditoriaTechos,
		"FiltroAuditoriaGirados": filtroAuditoriaGirados,
		"AuditoriaGirados":       auditoriaGirados,
		"FiltroAuditoriaEEE":     filtroAuditoriaEEE,
		"AuditoriaEEE":           auditoriaEEE,
		"FiltroFlujoIntegrado":   filtroFlujoIntegrado,
		"FlujoIntegradoBNCUT":    flujoIntegrado,
		"FiltroAuditoriaSaldos":  filtroAuditoriaSaldos,
		"AuditoriaSaldos":        auditoriaSaldos,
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

func parseFiltroAuditoriaLibroAuxiliar(q url.Values) libroauxiliar.FiltroAuditoriaLibroAuxiliar {
	ano := strings.TrimSpace(q.Get("anoAuditoria"))
	if ano == "" {
		ano = strings.TrimSpace(q.Get("ano"))
	}
	if ano == "" {
		ano = strings.TrimSpace(q.Get("anoEje"))
	}
	if ano == "" {
		ano = time.Now().Format("2006")
	}

	var mes int
	mesKey := "mesAuditoria"
	if !q.Has(mesKey) {
		mesKey = "mes"
	}
	if q.Has(mesKey) {
		mesStr := strings.TrimSpace(q.Get(mesKey))
		if mesStr == "" || mesStr == "0" || strings.EqualFold(mesStr, "todos") {
			mes = 0
		} else {
			mes, _ = strconv.Atoi(mesStr)
		}
	} else {
		// Por defecto 0 ("Todos los meses con datos CUT cargados") para mostrar inmediatamente los meses auditados
		mes = 0
	}

	rubro := strings.TrimSpace(q.Get("rubroAuditoria"))
	if rubro == "" {
		rubro = strings.TrimSpace(q.Get("rubro"))
	}

	tr := strings.TrimSpace(q.Get("tipoRecursoAuditoria"))
	if tr == "" {
		tr = strings.TrimSpace(q.Get("tipoRecurso"))
	}

	cuenta := strings.TrimSpace(q.Get("cuentaSiafAuditoria"))
	if cuenta == "" {
		cuenta = strings.TrimSpace(q.Get("cuentaSiaf"))
	}

	alcance := strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiafAuditoria")))
	if alcance == "" {
		alcance = strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiaf")))
	}
	if alcance != "TODOS" {
		alcance = "AX"
	}

	return libroauxiliar.FiltroAuditoriaLibroAuxiliar{
		AnoEje:          ano,
		Mes:             mes,
		Rubro:           rubro,
		TipoRecurso:     tr,
		CuentaSIAF:      cuenta,
		Concepto:        strings.TrimSpace(q.Get("concepto")),
		EstadoAuditoria: strings.TrimSpace(q.Get("estadoAuditoria")),
		AlcanceSIAF:     alcance,
	}
}

// handleLibroAuxiliarTechosCUTUpload procesa la subida de uno o múltiples archivos .xls / .xlsx de Techos Financieros CUT
func (s *Server) handleLibroAuxiliarTechosCUTUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	if err := r.ParseMultipartForm(64 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `<div class="alert-error" style="padding: 0.75rem 1rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.85rem;">Error al leer formulario multipart: %s</div>`, html.EscapeString(err.Error()))
		return
	}

	var headers []*multipart.FileHeader
	if r.MultipartForm != nil && r.MultipartForm.File != nil {
		headers = append(headers, r.MultipartForm.File["archivo"]...)
		headers = append(headers, r.MultipartForm.File["archivos"]...)
	}

	if len(headers) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`<div class="alert-error" style="padding: 0.75rem 1rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.85rem;">Por favor selecciona al menos un archivo .xls o .xlsx del Reporte de Techos Financieros de la CUT.</div>`))
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	rubroManual := strings.TrimSpace(r.FormValue("rubroManual"))
	trManual := strings.TrimSpace(r.FormValue("trManual"))

	var procesados int
	var totalFilas int
	var detallesHTML []string
	var erroresHTML []string

	for _, fh := range headers {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		if ext != ".xls" && ext != ".xlsx" {
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> Extensión no soportada (%s). Solo se admiten .xls y .xlsx.</li>", html.EscapeString(fh.Filename), html.EscapeString(ext)))
			continue
		}

		f, err := fh.Open()
		if err != nil {
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> Error abriendo archivo: %s</li>", html.EscapeString(fh.Filename), html.EscapeString(err.Error())))
			continue
		}

		resParse, errParse := libroauxiliar.ProcesarArchivoTechosFinancierosCUT(f, fh.Filename)
		f.Close()
		if errParse != nil {
			_ = s.repo.RegistrarCarga(ctx, "cut_techos_financieros", fh.Filename, 0, "ERROR", errParse.Error())
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> %s</li>", html.EscapeString(fh.Filename), html.EscapeString(errParse.Error())))
			continue
		}

		n, errSave := s.repo.GuardarTechosFinancierosCUT(ctx, resParse, rubroManual, trManual)
		if errSave != nil {
			_ = s.repo.RegistrarCarga(ctx, "cut_techos_financieros", fh.Filename, 0, "ERROR", errSave.Error())
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> %s</li>", html.EscapeString(fh.Filename), html.EscapeString(errSave.Error())))
			continue
		}

		_ = s.repo.RegistrarCarga(ctx, "cut_techos_financieros", fh.Filename, n, "OK", "")
		procesados++
		totalFilas += n

		var mesesStr []string
		for _, m := range resParse.MesesDetectados {
			mesesStr = append(mesesStr, libroauxiliar.NombreMesEspanol(m))
		}
		ctaDesc := resParse.CuentaSIAF
		if ctaDesc == "" {
			ctaDesc = "Sin cuenta asociada en Formato A/B"
		}
		cuadreBadge := "✔ Total archivo verificado"
		if !resParse.CuadraTotalArchivo {
			cuadreBadge = fmt.Sprintf("⚠ Diferencia con fila TOTAL del archivo (S/. %.2f)", resParse.TotalControlArchivo)
		}

		detallesHTML = append(detallesHTML, fmt.Sprintf(
			`<li><strong>%s</strong> — Año: <strong>%s</strong> | Mes(es): <strong>%s</strong> | Identificado: <strong>RB %s (%s) / TR %s (%s)</strong> | Cuenta SIAF Asociada: <strong>%s</strong> | Registros: <strong>%d</strong> (Total: <strong>S/. %s</strong> — %s)</li>`,
			html.EscapeString(fh.Filename),
			html.EscapeString(resParse.AnoEje),
			html.EscapeString(strings.Join(mesesStr, ", ")),
			html.EscapeString(resParse.Rubro),
			html.EscapeString(resParse.NombreRubro),
			html.EscapeString(resParse.TipoRecurso),
			html.EscapeString(resParse.NombreTipoRecurso),
			html.EscapeString(ctaDesc),
			n,
			FormatoMoneda(resParse.TotalCalculado),
			html.EscapeString(cuadreBadge),
		))
	}

	if procesados > 0 {
		w.Header().Set("HX-Trigger", "recargarAuditoriaTechos")
	}

	var out strings.Builder
	if procesados > 0 {
		out.WriteString(`<div style="padding: 0.85rem 1.1rem; background: #f0fdf4; border: 1px solid #86efac; color: #14532d; border-radius: 6px; font-size: 0.83rem; margin-bottom: 0.5rem;">`)
		fmt.Fprintf(&out, `<div style="font-weight: 700; margin-bottom: 0.35rem;">✅ Se procesaron %d archivo(s) de Techos Financieros CUT (%d registros guardados):</div>`, procesados, totalFilas)
		out.WriteString(`<ul style="margin: 0; padding-left: 1.25rem; line-height: 1.45;">`)
		for _, li := range detallesHTML {
			out.WriteString(li)
		}
		out.WriteString(`</ul></div>`)
	}
	if len(erroresHTML) > 0 {
		if procesados == 0 {
			w.WriteHeader(http.StatusBadRequest)
		}
		out.WriteString(`<div style="padding: 0.85rem 1.1rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.83rem;">`)
		out.WriteString(`<div style="font-weight: 700; margin-bottom: 0.35rem;">⚠️ Observaciones durante la carga:</div>`)
		out.WriteString(`<ul style="margin: 0; padding-left: 1.25rem; line-height: 1.45;">`)
		for _, li := range erroresHTML {
			out.WriteString(li)
		}
		out.WriteString(`</ul></div>`)
	}

	w.Write([]byte(out.String()))
}

func (s *Server) handleLibroAuxiliarTechosCUTEliminar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ano := strings.TrimSpace(r.FormValue("ano"))
	rubro := strings.TrimSpace(r.FormValue("rubro"))
	tr := strings.TrimSpace(r.FormValue("tipoRecurso"))
	mes, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("mes")))

	if ano == "" || rubro == "" || tr == "" {
		http.Error(w, "Parámetros incompletos para eliminar carga CUT", http.StatusBadRequest)
		return
	}

	if err := s.repo.EliminarTechosFinancierosCUT(r.Context(), ano, rubro, tr, mes); err != nil {
		http.Error(w, "Error eliminando registros CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Trigger", "recargarAuditoriaTechos")
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleLibroAuxiliarAuditoriaTechosTabla(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaLibroAuxiliar(r.URL.Query())
	data, err := s.repo.AuditarTechosFinancierosCUT(ctx, filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error ejecutando auditoría Techos CUT: %v", err)
		http.Error(w, "Error ejecutando auditoría Techos CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "libro_auxiliar_auditoria_contenido.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando libro_auxiliar_auditoria_contenido.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaTechosExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaLibroAuxiliar(r.URL.Query())
	data, err := s.repo.AuditarTechosFinancierosCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría Techos CUT Excel: %v", err)
		http.Error(w, "Error al generar reporte de auditoría: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("auditoria_techos_cut_siaf_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := libroauxiliar.ExportarAuditoriaTechosExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel de Auditoría Techos CUT: %v", err)
		http.Error(w, "Error al escribir archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaTechosPDF(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaLibroAuxiliar(r.URL.Query())
	data, err := s.repo.AuditarTechosFinancierosCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría Techos CUT PDF: %v", err)
		http.Error(w, "Error al generar reporte de auditoría: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := libroauxiliar.GenerarAuditoriaTechosPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF de Auditoría Techos CUT: %v", err)
		http.Error(w, "Error al generar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("auditoria_techos_cut_siaf_%s.pdf", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}

func parseFiltroAuditoriaGiradosCUT(q url.Values) libroauxiliar.FiltroAuditoriaGiradosCUT {
	ano := strings.TrimSpace(q.Get("anoGirados"))
	if ano == "" {
		ano = strings.TrimSpace(q.Get("ano"))
	}
	if ano == "" {
		ano = strings.TrimSpace(q.Get("anoEje"))
	}
	if ano == "" {
		ano = time.Now().Format("2006")
	}

	var mes int
	mesKey := "mesGirados"
	if !q.Has(mesKey) {
		mesKey = "mes"
	}
	if q.Has(mesKey) {
		mesStr := strings.TrimSpace(q.Get(mesKey))
		if mesStr == "" || mesStr == "0" || strings.EqualFold(mesStr, "todos") {
			mes = 0
		} else {
			mes, _ = strconv.Atoi(mesStr)
		}
	} else {
		mes = 0
	}

	rubro := strings.TrimSpace(q.Get("rubroGirados"))
	if rubro == "" {
		rubro = strings.TrimSpace(q.Get("rubro"))
	}

	tr := strings.TrimSpace(q.Get("tipoRecursoGirados"))
	if tr == "" {
		tr = strings.TrimSpace(q.Get("tipoRecurso"))
	}

	cuenta := strings.TrimSpace(q.Get("cuentaSiafGirados"))
	if cuenta == "" {
		cuenta = strings.TrimSpace(q.Get("cuentaSiaf"))
	}

	expediente := strings.TrimSpace(q.Get("expedienteGirados"))
	if expediente == "" {
		expediente = strings.TrimSpace(q.Get("expediente"))
	}

	var estadoAuditoria string
	if q.Has("estadoAuditoriaGirados") {
		estadoAuditoria = strings.TrimSpace(q.Get("estadoAuditoriaGirados"))
	} else if q.Has("estadoAuditoria") {
		estadoAuditoria = strings.TrimSpace(q.Get("estadoAuditoria"))
	} else {
		// Por defecto iniciar filtrado en Todas las discrepancias para agilizar el análisis
		estadoAuditoria = "DISCREPANCIAS"
	}

	pagina, _ := strconv.Atoi(strings.TrimSpace(q.Get("pageGirados")))
	if pagina < 1 {
		pagina, _ = strconv.Atoi(strings.TrimSpace(q.Get("page")))
	}
	if pagina < 1 {
		pagina, _ = strconv.Atoi(strings.TrimSpace(q.Get("pagina")))
	}
	if pagina < 1 {
		pagina = 1
	}

	alcance := strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiafGirados")))
	if alcance == "" {
		alcance = strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiaf")))
	}
	if alcance != "TODOS" {
		alcance = "AX"
	}

	return libroauxiliar.FiltroAuditoriaGiradosCUT{
		AnoEje:          ano,
		Mes:             mes,
		Rubro:           rubro,
		TipoRecurso:     tr,
		CuentaSIAF:      cuenta,
		Expediente:      expediente,
		EstadoCUT:       strings.TrimSpace(q.Get("estadoCut")),
		EstadoAuditoria: estadoAuditoria,
		AlcanceSIAF:     alcance,
		Pagina:          pagina,
		PorPagina:       100,
	}
}

// handleLibroAuxiliarGiradosCUTUpload procesa la subida de uno o múltiples archivos .xls / .xlsx del Reporte Total Girados CUT
func (s *Server) handleLibroAuxiliarGiradosCUTUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	if err := r.ParseMultipartForm(64 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `<div class="alert-error" style="padding: 0.75rem 1rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.85rem;">Error al leer formulario multipart: %s</div>`, html.EscapeString(err.Error()))
		return
	}

	var headers []*multipart.FileHeader
	if r.MultipartForm != nil && r.MultipartForm.File != nil {
		headers = append(headers, r.MultipartForm.File["archivo"]...)
		headers = append(headers, r.MultipartForm.File["archivos"]...)
	}

	if len(headers) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`<div class="alert-error" style="padding: 0.75rem 1rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.85rem;">Por favor selecciona al menos un archivo .xls o .xlsx del Reporte Total Girados de la CUT.</div>`))
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	rubroManual := strings.TrimSpace(r.FormValue("rubroManual"))
	trManual := strings.TrimSpace(r.FormValue("trManual"))

	var procesados int
	var totalFilas int
	var detallesHTML []string
	var erroresHTML []string

	for _, fh := range headers {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		if ext != ".xls" && ext != ".xlsx" {
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> Extensión no soportada (%s). Solo se admiten .xls y .xlsx.</li>", html.EscapeString(fh.Filename), html.EscapeString(ext)))
			continue
		}

		f, err := fh.Open()
		if err != nil {
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> Error abriendo archivo: %s</li>", html.EscapeString(fh.Filename), html.EscapeString(err.Error())))
			continue
		}

		resParse, errParse := libroauxiliar.ProcesarArchivoTotalGiradosCUT(f, fh.Filename)
		f.Close()
		if errParse != nil {
			_ = s.repo.RegistrarCarga(ctx, "cut_total_girados", fh.Filename, 0, "ERROR", errParse.Error())
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> %s</li>", html.EscapeString(fh.Filename), html.EscapeString(errParse.Error())))
			continue
		}

		n, errSave := s.repo.GuardarTotalGiradosCUT(ctx, resParse, rubroManual, trManual)
		if errSave != nil {
			_ = s.repo.RegistrarCarga(ctx, "cut_total_girados", fh.Filename, 0, "ERROR", errSave.Error())
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> %s</li>", html.EscapeString(fh.Filename), html.EscapeString(errSave.Error())))
			continue
		}

		_ = s.repo.RegistrarCarga(ctx, "cut_total_girados", fh.Filename, n, "OK", "")
		procesados++
		totalFilas += n

		var mesesStr []string
		for _, m := range resParse.MesesDetectados {
			mesesStr = append(mesesStr, libroauxiliar.NombreMesEspanol(m))
		}
		ctaDesc := resParse.CuentaSIAF
		if ctaDesc == "" {
			ctaDesc = "Sin cuenta asociada en Formato A/B"
		}

		detallesHTML = append(detallesHTML, fmt.Sprintf(
			`<li><strong>%s</strong> — Año: <strong>%s</strong> | Mes(es): <strong>%s</strong> | Identificado: <strong>RB %s (%s) / TR %s (%s)</strong> | Cuenta SIAF Asociada: <strong>%s</strong> | Paquetes leídos: <strong>%d</strong> | Registros: <strong>%d</strong> (%d anulaciones negativas) | Total Girado: <strong>S/. %s</strong></li>`,
			html.EscapeString(fh.Filename),
			html.EscapeString(resParse.AnoEje),
			html.EscapeString(strings.Join(mesesStr, ", ")),
			html.EscapeString(resParse.Rubro),
			html.EscapeString(resParse.NombreRubro),
			html.EscapeString(resParse.TipoRecurso),
			html.EscapeString(resParse.NombreTipoRecurso),
			html.EscapeString(ctaDesc),
			resParse.TotalPaquetes,
			n,
			resParse.CountAnulaciones,
			FormatoMoneda(resParse.TotalCalculado),
		))
	}

	if procesados > 0 {
		w.Header().Set("HX-Trigger", "recargarAuditoriaGirados")
	}

	var out strings.Builder
	if procesados > 0 {
		out.WriteString(`<div style="padding: 0.85rem 1.1rem; background: #f0fdf4; border: 1px solid #86efac; color: #14532d; border-radius: 6px; font-size: 0.83rem; margin-bottom: 0.5rem;">`)
		fmt.Fprintf(&out, `<div style="font-weight: 700; margin-bottom: 0.35rem;">✅ Se procesaron %d archivo(s) del Reporte Total Girados CUT (%d registros guardados):</div>`, procesados, totalFilas)
		out.WriteString(`<ul style="margin: 0; padding-left: 1.25rem; line-height: 1.45;">`)
		for _, li := range detallesHTML {
			out.WriteString(li)
		}
		out.WriteString(`</ul></div>`)
	}
	if len(erroresHTML) > 0 {
		if procesados == 0 {
			w.WriteHeader(http.StatusBadRequest)
		}
		out.WriteString(`<div style="padding: 0.85rem 1.1rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.83rem;">`)
		out.WriteString(`<div style="font-weight: 700; margin-bottom: 0.35rem;">⚠️ Observaciones durante la carga:</div>`)
		out.WriteString(`<ul style="margin: 0; padding-left: 1.25rem; line-height: 1.45;">`)
		for _, li := range erroresHTML {
			out.WriteString(li)
		}
		out.WriteString(`</ul></div>`)
	}

	w.Write([]byte(out.String()))
}

func (s *Server) handleLibroAuxiliarGiradosCUTEliminar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ano := strings.TrimSpace(r.FormValue("ano"))
	rubro := strings.TrimSpace(r.FormValue("rubro"))
	tr := strings.TrimSpace(r.FormValue("tipoRecurso"))
	mes, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("mes")))

	if ano == "" || rubro == "" || tr == "" {
		http.Error(w, "Parámetros incompletos para eliminar carga de Total Girados CUT", http.StatusBadRequest)
		return
	}

	if err := s.repo.EliminarTotalGiradosCUT(r.Context(), ano, rubro, tr, mes); err != nil {
		http.Error(w, "Error eliminando registros Total Girados CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Trigger", "recargarAuditoriaGirados")
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleLibroAuxiliarAuditoriaGiradosTabla(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaGiradosCUT(r.URL.Query())
	data, err := s.repo.AuditarTotalGiradosCUTPaginado(ctx, filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error ejecutando auditoría Total Girados CUT: %v", err)
		http.Error(w, "Error ejecutando auditoría Total Girados CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "libro_auxiliar_auditoria_girados_contenido.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando libro_auxiliar_auditoria_girados_contenido.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaGiradosExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaGiradosCUT(r.URL.Query())
	data, err := s.repo.AuditarTotalGiradosCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría Total Girados CUT Excel: %v", err)
		http.Error(w, "Error al generar reporte de auditoría: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("auditoria_girados_cut_siaf_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := libroauxiliar.ExportarAuditoriaGiradosExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel de Auditoría Total Girados CUT: %v", err)
		http.Error(w, "Error al escribir archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaGiradosPDF(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaGiradosCUT(r.URL.Query())
	data, err := s.repo.AuditarTotalGiradosCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría Total Girados CUT PDF: %v", err)
		http.Error(w, "Error al generar reporte de auditoría: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := libroauxiliar.GenerarAuditoriaGiradosPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF de Auditoría Total Girados CUT: %v", err)
		http.Error(w, "Error al generar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("auditoria_girados_cut_siaf_%s.pdf", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}

// =========================================================================
// ENDPOINTS DE AUDITORÍA FASE 3: ESTADOS BANCARIOS ELECTRÓNICOS (BN - SIAFMIB) + PUENTE YG
// =========================================================================

func parseFiltroAuditoriaEEEBN(q url.Values) libroauxiliar.FiltroAuditoriaEEEBN {
	ano := strings.TrimSpace(q.Get("anoEEE"))
	if ano == "" {
		ano = strings.TrimSpace(q.Get("ano"))
	}
	if ano == "" {
		ano = time.Now().Format("2006")
	}

	mes, _ := strconv.Atoi(strings.TrimSpace(q.Get("mesEEE")))
	if mes < 0 || mes > 12 {
		mes = 0
	}

	rubro := strings.TrimSpace(q.Get("rubroEEE"))
	if len(rubro) == 1 {
		rubro = "0" + rubro
	}

	cuentaBN := libroauxiliar.NormalizarNumeroCuentaBN(q.Get("cuentaBNEEE"))
	tipoMov := strings.ToUpper(strings.TrimSpace(q.Get("tipoMovEEE")))
	busqueda := strings.TrimSpace(q.Get("busquedaEEE"))

	var estadoAud string
	if q.Has("estadoAuditoriaEEE") {
		estadoAud = strings.TrimSpace(q.Get("estadoAuditoriaEEE"))
	} else {
		estadoAud = "DISCREPANCIAS"
	}

	pagina, _ := strconv.Atoi(strings.TrimSpace(q.Get("pageEEE")))
	if pagina < 1 {
		pagina = 1
	}

	alcance := strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiafEEE")))
	if alcance == "" {
		alcance = strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiaf")))
	}
	if alcance != "TODOS" {
		alcance = "AX"
	}

	return libroauxiliar.FiltroAuditoriaEEEBN{
		AnoEje:          ano,
		Mes:             mes,
		Rubro:           rubro,
		NumeroCuentaBN:  cuentaBN,
		TipoMovimiento:  tipoMov,
		EstadoAuditoria: estadoAud,
		AlcanceSIAF:     alcance,
		Busqueda:        busqueda,
		Pagina:          pagina,
		PorPagina:       100,
	}
}

func (s *Server) handleLibroAuxiliarEEEBNUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	if err := r.ParseMultipartForm(64 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `<div class="alert-error">Error leyendo los archivos subidos: %s</div>`, html.EscapeString(err.Error()))
		return
	}

	var headers []*multipart.FileHeader
	if r.MultipartForm != nil {
		headers = append(headers, r.MultipartForm.File["archivo"]...)
		headers = append(headers, r.MultipartForm.File["archivos"]...)
	}
	if len(headers) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `<div class="alert-error">Debe seleccionar al menos un archivo Excel (.xls o .xlsx) de Estados Bancarios Electrónicos (SIAFMIB).</div>`)
		return
	}

	rubroManual := strings.TrimSpace(r.FormValue("rubroManualEEE"))
	cuentaSIAFManual := strings.TrimSpace(r.FormValue("cuentaSiafManualEEE"))

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	var exitos []string
	var errores []string
	totalMovs := 0

	for _, fh := range headers {
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		if ext != ".xls" && ext != ".xlsx" {
			errores = append(errores, fmt.Sprintf("<strong>%s</strong>: formato no soportado (%s). Use .xls o .xlsx.", html.EscapeString(fh.Filename), html.EscapeString(ext)))
			continue
		}

		file, err := fh.Open()
		if err != nil {
			errores = append(errores, fmt.Sprintf("<strong>%s</strong>: no se pudo abrir (%s)", html.EscapeString(fh.Filename), html.EscapeString(err.Error())))
			continue
		}

		resParse, err := libroauxiliar.ProcesarArchivoEEEBN(file, fh.Filename)
		file.Close()
		if err != nil {
			errores = append(errores, fmt.Sprintf("<strong>%s</strong>: %s", html.EscapeString(fh.Filename), html.EscapeString(err.Error())))
			continue
		}

		n, err := s.repo.GuardarMovimientosEEEBN(ctx, resParse, rubroManual, cuentaSIAFManual)
		if err != nil {
			errores = append(errores, fmt.Sprintf("<strong>%s</strong>: %s", html.EscapeString(fh.Filename), html.EscapeString(err.Error())))
			continue
		}

		totalMovs += n
		ctaInfo := resParse.CuentaSIAF
		if ctaInfo == "" {
			ctaInfo = "sin cuenta SIAF mapeada"
		}
		cuadreTxt := "✔ cuadre exacto"
		if !resParse.CuadraControl {
			cuadreTxt = fmt.Sprintf("⚠ dif. vs total archivo (Cargos: %.2f vs %.2f)", resParse.TotalCargosCalc, resParse.TotalCargosArchivo)
		}
		exitos = append(exitos, fmt.Sprintf(
			"<li><strong>%s</strong> → Cta BN <code>%s</code> | <strong>RB %s</strong> | Cta SIAF <code>%s</code> | Rango: %s al %s | %d movs | Abonos: S/. %.2f | Cargos: S/. %.2f | Saldo Final: S/. %.2f (%s)</li>",
			html.EscapeString(fh.Filename),
			html.EscapeString(resParse.NumeroCuentaBN),
			html.EscapeString(resParse.Rubro),
			html.EscapeString(ctaInfo),
			html.EscapeString(libroauxiliar.FormatearFechaVisual(resParse.PeriodoDesde)),
			html.EscapeString(libroauxiliar.FormatearFechaVisual(resParse.PeriodoHasta)),
			n,
			resParse.TotalAbonosCalc,
			resParse.TotalCargosCalc,
			resParse.SaldoFinalCalc,
			cuadreTxt,
		))
	}

	if len(exitos) > 0 {
		w.Header().Set("HX-Trigger", "recargarAuditoriaEEE")
	}

	var sb strings.Builder
	if len(exitos) > 0 {
		sb.WriteString(fmt.Sprintf(
			`<div style="background: #f0fdf4; border: 1px solid #86efac; color: #166534; padding: 0.75rem 1rem; border-radius: 8px; font-size: 0.82rem; margin-bottom: 0.5rem;"><strong>✔ Carga de Estados Bancarios Electrónicos completada:</strong> %d archivo(s), %d movimientos guardados.<ul style="margin: 0.4rem 0 0 1.2rem; padding: 0;">%s</ul></div>`,
			len(exitos), totalMovs, strings.Join(exitos, ""),
		))
	}
	if len(errores) > 0 {
		sb.WriteString(fmt.Sprintf(
			`<div style="background: #fef2f2; border: 1px solid #fca5a5; color: #991b1b; padding: 0.75rem 1rem; border-radius: 8px; font-size: 0.82rem;"><strong>⚠ Observaciones en la carga:</strong><ul style="margin: 0.4rem 0 0 1.2rem; padding: 0;"><li>%s</li></ul></div>`,
			strings.Join(errores, "</li><li>"),
		))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, sb.String())
}

func (s *Server) handleLibroAuxiliarEEEBNEliminar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ano := strings.TrimSpace(r.FormValue("ano"))
	ctaBN := strings.TrimSpace(r.FormValue("numeroCuentaBN"))
	if ano == "" || ctaBN == "" {
		http.Error(w, "Parámetros incompletos para eliminar carga EEE BN", http.StatusBadRequest)
		return
	}

	if err := s.repo.EliminarMovimientosEEEBN(r.Context(), ano, ctaBN); err != nil {
		http.Error(w, "Error eliminando registros EEE BN: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Trigger", "recargarAuditoriaEEE")
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleLibroAuxiliarAuditoriaEEETabla(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaEEEBN(r.URL.Query())
	data, err := s.repo.AuditarEEEBNPaginado(ctx, filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error ejecutando auditoría EEE BN: %v", err)
		http.Error(w, "Error ejecutando auditoría EEE BN: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "libro_auxiliar_auditoria_eee_contenido.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando libro_auxiliar_auditoria_eee_contenido.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaEEEExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaEEEBN(r.URL.Query())
	data, err := s.repo.AuditarEEEBN(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría EEE BN Excel: %v", err)
		http.Error(w, "Error al generar reporte de auditoría EEE BN: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("auditoria_eee_bn_puente_yg_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := libroauxiliar.ExportarAuditoriaEEEExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel de Auditoría EEE BN: %v", err)
		http.Error(w, "Error al escribir archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaEEEPDF(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaEEEBN(r.URL.Query())
	data, err := s.repo.AuditarEEEBN(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría EEE BN PDF: %v", err)
		http.Error(w, "Error al generar reporte de auditoría EEE BN: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := libroauxiliar.GenerarAuditoriaEEEPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF de Auditoría EEE BN: %v", err)
		http.Error(w, "Error al generar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("auditoria_eee_bn_puente_yg_%s.pdf", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}

// =========================================================================
// ENDPOINTS DE SUBPESTAÑA 4: FLUJO INTEGRADO CUENTA BN <-> PUENTE YG <-> SUBCUENTA CUT
// =========================================================================

func parseFiltroFlujoIntegradoBNCUT(q url.Values) libroauxiliar.FiltroFlujoIntegradoBNCUT {
	ano := strings.TrimSpace(q.Get("anoFlujo"))
	if ano == "" {
		ano = strings.TrimSpace(q.Get("ano"))
	}
	if ano == "" {
		ano = time.Now().Format("2006")
	}
	rb := strings.TrimSpace(q.Get("rubroFlujo"))
	if len(rb) == 1 {
		rb = "0" + rb
	}
	alcance := strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiafFlujo")))
	if alcance == "" {
		alcance = strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiaf")))
	}
	if alcance != "TODOS" {
		alcance = "AX"
	}
	return libroauxiliar.FiltroFlujoIntegradoBNCUT{
		AnoEje:      ano,
		Rubro:       rb,
		AlcanceSIAF: alcance,
	}
}

func (s *Server) handleLibroAuxiliarFlujoIntegradoTabla(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}
	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroFlujoIntegradoBNCUT(r.URL.Query())
	data, err := s.repo.ObtenerFlujoIntegradoBNCUT(ctx, filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error obteniendo flujo integrado BN-YG-CUT: %v", err)
		http.Error(w, "Error obteniendo flujo integrado: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := s.tmpl.ExecuteTemplate(w, "libro_auxiliar_flujo_integrado_contenido.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando libro_auxiliar_flujo_integrado_contenido.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarFlujoIntegradoExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}
	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroFlujoIntegradoBNCUT(r.URL.Query())
	data, err := s.repo.ObtenerFlujoIntegradoBNCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando datos de Flujo Integrado Excel: %v", err)
		http.Error(w, "Error generando reporte Excel: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("flujo_integrado_bn_yg_cut_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := libroauxiliar.ExportarFlujoIntegradoBNCUTExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel de Flujo Integrado: %v", err)
		http.Error(w, "Error escribiendo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarFlujoIntegradoPDF(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}
	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroFlujoIntegradoBNCUT(r.URL.Query())
	data, err := s.repo.ObtenerFlujoIntegradoBNCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando datos de Flujo Integrado PDF: %v", err)
		http.Error(w, "Error generando reporte PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := libroauxiliar.GenerarFlujoIntegradoBNCUTPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF de Flujo Integrado: %v", err)
		http.Error(w, "Error generando PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("flujo_integrado_bn_yg_cut_%s.pdf", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}


