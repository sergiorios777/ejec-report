package server

import (
	"fmt"
	"html"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/libroauxiliar"
)

func parseFiltroAuditoriaSaldosCUT(q url.Values) libroauxiliar.FiltroAuditoriaSaldosCUT {
	ano := strings.TrimSpace(q.Get("anoSaldos"))
	if ano == "" {
		ano = strings.TrimSpace(q.Get("ano"))
	}
	if ano == "" {
		ano = strings.TrimSpace(q.Get("anoEje"))
	}
	if ano == "" {
		ano = time.Now().Format("2006")
	}

	rubro := strings.TrimSpace(q.Get("rubroSaldos"))
	if rubro == "" {
		rubro = strings.TrimSpace(q.Get("rubro"))
	}

	tr := strings.TrimSpace(q.Get("tipoRecursoSaldos"))
	if tr == "" {
		tr = strings.TrimSpace(q.Get("tipoRecurso"))
	}

	cuenta := strings.TrimSpace(q.Get("cuentaSiafSaldos"))
	if cuenta == "" {
		cuenta = strings.TrimSpace(q.Get("cuentaSiaf"))
	}

	alcance := strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiafSaldos")))
	if alcance == "" {
		alcance = strings.ToUpper(strings.TrimSpace(q.Get("alcanceSiaf")))
	}
	if alcance != "TODOS" {
		alcance = "AX"
	}

	estado := strings.TrimSpace(q.Get("estadoAuditoriaSaldos"))

	return libroauxiliar.FiltroAuditoriaSaldosCUT{
		AnoEje:          ano,
		Rubro:           rubro,
		TipoRecurso:     tr,
		CuentaSIAF:      cuenta,
		EstadoAuditoria: estado,
		AlcanceSIAF:     alcance,
	}
}

// handleLibroAuxiliarSaldosCUTUpload procesa la subida de uno o múltiples archivos .xls / .xlsx del "REPORTE DE SALDOS" CUT
func (s *Server) handleLibroAuxiliarSaldosCUTUpload(w http.ResponseWriter, r *http.Request) {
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
		w.Write([]byte(`<div class="alert-error" style="padding: 0.75rem 1rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.85rem;">Por favor selecciona al menos un archivo .xls o .xlsx del Reporte de Saldos de la CUT.</div>`))
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	rubroManual := strings.TrimSpace(r.FormValue("rubroManualSaldos"))
	if rubroManual == "" {
		rubroManual = strings.TrimSpace(r.FormValue("rubroManual"))
	}
	trManual := strings.TrimSpace(r.FormValue("trManualSaldos"))
	if trManual == "" {
		trManual = strings.TrimSpace(r.FormValue("trManual"))
	}

	var procesados int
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

		resParse, errParse := libroauxiliar.ProcesarArchivoSaldoCUT(f, fh.Filename)
		f.Close()
		if errParse != nil {
			_ = s.repo.RegistrarCarga(ctx, "cut_saldos_iniciales", fh.Filename, 0, "ERROR", errParse.Error())
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> %s</li>", html.EscapeString(fh.Filename), html.EscapeString(errParse.Error())))
			continue
		}

		saved, errSave := s.repo.GuardarSaldoOficialCUT(ctx, resParse, rubroManual, trManual)
		if errSave != nil {
			_ = s.repo.RegistrarCarga(ctx, "cut_saldos_iniciales", fh.Filename, 0, "ERROR", errSave.Error())
			erroresHTML = append(erroresHTML, fmt.Sprintf("<li><strong>%s:</strong> %s</li>", html.EscapeString(fh.Filename), html.EscapeString(errSave.Error())))
			continue
		}

		_ = s.repo.RegistrarCarga(ctx, "cut_saldos_iniciales", fh.Filename, 1, "OK", "")
		procesados++

		ctaDesc := saved.CuentaSIAF
		if ctaDesc == "" {
			ctaDesc = "Sin cuenta asociada en Formato A/B"
		}
		detallesHTML = append(detallesHTML, fmt.Sprintf(
			`<li><strong>%s</strong> — Cierre: <strong>Dic %s</strong> → Apertura: <strong>Año %s</strong> | Identificado: <strong>RB %s (%s) / TR %s (%s)</strong> | Cuenta SIAF: <strong>%s</strong> | Saldo Oficial CUT: <strong>S/. %s</strong> (Generado: %s %s)</li>`,
			html.EscapeString(fh.Filename),
			html.EscapeString(saved.AnoProceso),
			html.EscapeString(saved.AnoEje),
			html.EscapeString(saved.Rubro),
			html.EscapeString(saved.NombreRubro),
			html.EscapeString(saved.TipoRecurso),
			html.EscapeString(saved.NombreTipoRecurso),
			html.EscapeString(ctaDesc),
			FormatoMoneda(saved.SaldoOficial),
			html.EscapeString(saved.FechaGeneracion),
			html.EscapeString(saved.HoraGeneracion),
		))
	}

	if procesados > 0 {
		w.Header().Set("HX-Trigger", "recargarAuditoriaSaldos")
	}

	var out strings.Builder
	if procesados > 0 {
		out.WriteString(`<div style="padding: 0.85rem 1.1rem; background: #f0fdf4; border: 1px solid #86efac; color: #14532d; border-radius: 6px; font-size: 0.83rem; margin-bottom: 0.5rem;">`)
		fmt.Fprintf(&out, `<div style="font-weight: 700; margin-bottom: 0.35rem;">✅ Se procesaron %d archivo(s) de Saldos Oficiales CUT:</div>`, procesados)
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

// handleLibroAuxiliarSaldosCUTManualGuardar guarda o actualiza el monto manual para un (Año, Rubro, TR)
func (s *Server) handleLibroAuxiliarSaldosCUTManualGuardar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ano := strings.TrimSpace(r.FormValue("anoManual"))
	rubro := strings.TrimSpace(r.FormValue("rubroManual"))
	tr := strings.TrimSpace(r.FormValue("trManual"))
	montoRaw := strings.TrimSpace(r.FormValue("montoManual"))
	obs := strings.TrimSpace(r.FormValue("observacionManual"))

	if ano == "" || rubro == "" || tr == "" || montoRaw == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`<div style="padding: 0.65rem 0.9rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.82rem;">Completa Año Fiscal, Rubro, Tipo de Recurso y Monto Manual (se admite 0.00).</div>`))
		return
	}

	montoLimpio := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(montoRaw, "S/.", ""), "S/", ""), ",", "")
	montoLimpio = strings.TrimSpace(montoLimpio)
	monto, errParse := strconv.ParseFloat(montoLimpio, 64)
	if errParse != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `<div style="padding: 0.65rem 0.9rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.82rem;">Monto manual inválido (%s). Ingresa un valor numérico como 0.00 o 125000.50.</div>`, html.EscapeString(montoRaw))
		return
	}

	saved, err := s.repo.GuardarSaldoManualCUT(r.Context(), ano, rubro, tr, monto, obs)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `<div style="padding: 0.65rem 0.9rem; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; border-radius: 6px; font-size: 0.82rem;">Error guardando saldo manual: %s</div>`, html.EscapeString(err.Error()))
		return
	}

	w.Header().Set("HX-Trigger", "recargarAuditoriaSaldos")
	notaPrecedencia := "Este monto manual se aplicará en el Libro Auxiliar al no existir saldo oficial CUT importado."
	if saved.TieneSaldoOficial {
		notaPrecedencia = fmt.Sprintf("Nota: Ya existe un Saldo Oficial CUT importado (S/. %s), el cual mantiene prioridad sobre el monto manual.", FormatoMoneda(saved.SaldoOficial))
	}
	fmt.Fprintf(w,
		`<div style="padding: 0.65rem 0.9rem; background: #f0fdf4; border: 1px solid #86efac; color: #14532d; border-radius: 6px; font-size: 0.82rem;">✅ Saldo manual guardado para <strong>Año %s — RB %s / TR %s</strong>: <strong>S/. %s</strong>. %s</div>`,
		html.EscapeString(saved.AnoEje),
		html.EscapeString(saved.Rubro),
		html.EscapeString(saved.TipoRecurso),
		FormatoMoneda(saved.SaldoManual),
		html.EscapeString(notaPrecedencia),
	)
}

// handleLibroAuxiliarSaldosCUTEliminar elimina el saldo oficial, el saldo manual o ambos para un (Año, Rubro, TR)
func (s *Server) handleLibroAuxiliarSaldosCUTEliminar(w http.ResponseWriter, r *http.Request) {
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
	tipo := strings.TrimSpace(r.FormValue("tipo")) // "oficial", "manual", "todo"

	if ano == "" || rubro == "" || tr == "" {
		http.Error(w, "Parámetros incompletos para eliminar saldo CUT", http.StatusBadRequest)
		return
	}

	if err := s.repo.EliminarSaldoInicialCUT(r.Context(), ano, rubro, tr, tipo); err != nil {
		http.Error(w, "Error eliminando saldo inicial CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Trigger", "recargarAuditoriaSaldos")
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleLibroAuxiliarAuditoriaSaldosTabla(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaSaldosCUT(r.URL.Query())
	data, err := s.repo.AuditarSaldosInicialesCUT(ctx, filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error ejecutando auditoría Saldos Iniciales CUT: %v", err)
		http.Error(w, "Error ejecutando auditoría Saldos Iniciales CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "libro_auxiliar_auditoria_saldos_contenido.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando libro_auxiliar_auditoria_saldos_contenido.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaSaldosExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaSaldosCUT(r.URL.Query())
	data, err := s.repo.AuditarSaldosInicialesCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría Saldos CUT Excel: %v", err)
		http.Error(w, "Error al generar reporte de Saldos CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("auditoria_saldos_iniciales_cut_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := libroauxiliar.ExportarAuditoriaSaldosCUTExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel de Auditoría Saldos CUT: %v", err)
		http.Error(w, "Error al escribir archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleLibroAuxiliarAuditoriaSaldosPDF(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	s.sincronizarMovimientosExistentes(ctx)

	filtro := parseFiltroAuditoriaSaldosCUT(r.URL.Query())
	data, err := s.repo.AuditarSaldosInicialesCUT(ctx, filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para Auditoría Saldos CUT PDF: %v", err)
		http.Error(w, "Error al generar reporte de Saldos CUT: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := libroauxiliar.GenerarAuditoriaSaldosCUTPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF de Auditoría Saldos CUT: %v", err)
		http.Error(w, "Error al generar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("auditoria_saldos_iniciales_cut_%s.pdf", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}
