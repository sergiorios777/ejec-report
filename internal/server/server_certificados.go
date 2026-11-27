package server

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/certificados"
)

func redondear2(val float64) float64 {
	return math.Round(val*100) / 100
}

// NombresGenericasGasto contiene la denominación estándar del MEF para las genéricas de gasto
var NombresGenericasGasto = map[string]string{
	"2.1": "Personal y Obligaciones Sociales",
	"2.2": "Pensiones y Otras Prestaciones Sociales",
	"2.3": "Bienes y Servicios",
	"2.4": "Donaciones y Transferencias",
	"2.5": "Otros Gastos",
	"2.6": "Adquisición de Activos No Financieros",
	"2.7": "Adquisición de Activos Financieros",
	"2.8": "Servicio de la Deuda Pública",
}

// DataVistaCertificados agrupa la información requerida por la vista principal de Certificados
type DataVistaCertificados struct {
	ModuloActivo         string
	TieneDatos           bool
	AnoEje               string
	Matriz               []*certificados.FilaMatrizRubroGenerica
	RubrosDisponibles    []string
	SecFuncsDisponibles  []string
	GenericasDisponibles []string
	NombresRubros        map[string]string
	NombresGenericas     map[string]string
	Tabla                *certificados.ResultadoConsultaCertificados
	Filtro               certificados.FiltroCertificados
}

func (s *Server) handleCertificadosIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	data := DataVistaCertificados{
		ModuloActivo: "certificados",
		Filtro: certificados.FiltroCertificados{
			Pagina:    1,
			PorPagina: 100,
		},
		NombresGenericas: NombresGenericasGasto,
	}

	if s.repo != nil {
		data.NombresRubros = s.repo.ObtenerNombresRubros(ctx)

		tiene, ano, err := s.repo.TieneDatosCertificados(ctx)
		if err == nil && tiene {
			data.TieneDatos = true
			data.AnoEje = ano
			data.Filtro.AnoEje = ano

			matriz, err := s.repo.ObtenerResumenAnualRubroGenerica(ctx, ano)
			if err == nil {
				data.Matriz = matriz
			}

			rubros, secFuncs, genericas, err := s.repo.ObtenerFiltrosDisponiblesCertificados(ctx, ano)
			if err == nil {
				data.RubrosDisponibles = rubros
				data.SecFuncsDisponibles = secFuncs
				data.GenericasDisponibles = genericas
			} else {
				log.Printf("[CERTIFICADOS] Error al obtener filtros disponibles: %v", err)
			}

			tabla, err := s.repo.ObtenerCertificadosPaginados(ctx, data.Filtro)
			if err == nil {
				data.Tabla = tabla
			}
		}
	}

	if err := s.tmpl.ExecuteTemplate(w, "certificados.html", data); err != nil {
		log.Printf("[SERVER ERROR] Error al renderizar certificados.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleCertificadosUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(50 << 20); err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al recibir archivo:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	file, header, err := r.FormFile("archivo")
	if err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			Por favor selecciona un archivo CSV de certificaciones de HOGI MEF.
		</div>`)
		return
	}
	defer file.Close()

	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	registros, resumen, err := certificados.ProcesarCertificadosCSV(file, header.Filename)
	if err != nil {
		log.Printf("[UPLOAD ERROR] Error procesando CSV de certificados: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al procesar archivo CSV:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	err = s.repo.GuardarCertificadosMEF(ctx, resumen.AnoEje, registros)
	if err != nil {
		log.Printf("[DB ERROR] Error al guardar certificados en SQLite: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al persistir en base de datos:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}
	_ = s.repo.RegistrarCarga(ctx, "certificados_mef", header.Filename, len(registros), "OK", "")

	w.Header().Set("HX-Trigger", "certificadosActualizados")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `<div style="background:#ecfdf5;border:1px solid #6ee7b7;color:#065f46;padding:1rem;border-radius:8px;display:flex;justify-content:space-between;align-items:center;">
		<div>
			<strong style="font-size:1rem;">✓ Archivo '%s' procesado con éxito (Año fiscal %s)</strong>
			<p style="margin:0.25rem 0 0 0;font-size:0.875rem;">Se importaron <strong>%d</strong> filas con <strong>%d</strong> certificados únicos. Total Certificado: <strong>S/. %s</strong> | Total CA: <strong>S/. %s</strong></p>
		</div>
		<button type="button" onclick="this.parentElement.remove()" style="background:none;border:none;color:#065f46;font-size:1.2rem;cursor:pointer;padding:0;">✕</button>
	</div>`,
		template.HTMLEscapeString(header.Filename),
		resumen.AnoEje,
		resumen.TotalFilasLeidas,
		resumen.TotalCertificados,
		FormatoMoneda(resumen.TotalMontoCertificado),
		FormatoMoneda(resumen.TotalCompromisoAnual),
	)
}

func (s *Server) handleCertificadosMatriz(w http.ResponseWriter, r *http.Request) {
	anoEje := r.URL.Query().Get("ano")
	alcance := strings.TrimSpace(r.URL.Query().Get("alcanceEstado"))
	ctx := r.Context()
	if anoEje == "" && s.repo != nil {
		_, a, _ := s.repo.TieneDatosCertificados(ctx)
		anoEje = a
	}

	var matriz []*certificados.FilaMatrizRubroGenerica
	if s.repo != nil {
		var err error
		matriz, err = s.repo.ObtenerResumenAnualRubroGenerica(ctx, anoEje, alcance)
		if err != nil {
			log.Printf("[SERVER ERROR] Error obteniendo matriz anual: %v", err)
		}
	}

	data := struct {
		Matriz []*certificados.FilaMatrizRubroGenerica
		AnoEje string
	}{
		Matriz: matriz,
		AnoEje: anoEje,
	}

	if err := s.tmpl.ExecuteTemplate(w, "certificados_matriz.html", data); err != nil {
		log.Printf("[SERVER ERROR] Error al renderizar certificados_matriz.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleCertificadosGraficoDatos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	anoEje := r.URL.Query().Get("ano")
	rubro := r.URL.Query().Get("rubro")
	generica := r.URL.Query().Get("generica")
	alcance := strings.TrimSpace(r.URL.Query().Get("alcanceEstado"))

	if rubro == "" {
		rubro = "07" // Rubro 07 Foncomun por defecto
	}
	if generica == "" {
		generica = "2.3" // Genérica 2.3 por defecto
	}

	ctx := r.Context()
	var ce, ca, c, d, g float64
	if s.repo != nil {
		var err error
		ce, ca, c, d, g, err = s.repo.ObtenerDatosGraficoCertificados(ctx, anoEje, rubro, generica, alcance)
		if err != nil {
			log.Printf("[SERVER ERROR] Error al consultar datos de gráfico: %v", err)
		}
	}

	resp := map[string]interface{}{
		"rubro":      rubro,
		"generica":   generica,
		"ce":         ce,
		"ca":         ca,
		"c":          c,
		"d":          d,
		"g":          g,
		"saldoCeCa":  redondear2(ce - ca),
		"saldoCaC":   redondear2(ca - c),
		"saldoCD":    redondear2(c - d),
		"saldoDG":    redondear2(d - g),
		"totalSaldo": redondear2((ce - ca) + (ca - c) + (c - d) + (d - g)),
	}

	_ = json.NewEncoder(w).Encode(resp)
}

func parseFiltroCertificados(query url.Values) certificados.FiltroCertificados {
	pagina, _ := strconv.Atoi(query.Get("pagina"))
	if pagina <= 0 {
		pagina = 1
	}
	porPagina, _ := strconv.Atoi(query.Get("porPagina"))
	if porPagina <= 0 {
		porPagina = 100
	}

	ano := strings.TrimSpace(query.Get("ano"))
	if ano == "" {
		ano = strings.TrimSpace(query.Get("anoEje"))
	}

	return certificados.FiltroCertificados{
		AnoEje:        ano,
		Rubro:         strings.TrimSpace(query.Get("rubro")),
		SecFunc:       strings.TrimSpace(query.Get("secFunc")),
		Generica:      strings.TrimSpace(query.Get("generica")),
		Busqueda:      strings.TrimSpace(query.Get("busqueda")),
		Saldo:         strings.TrimSpace(query.Get("saldo")),
		Proveedor:     strings.TrimSpace(query.Get("proveedor")),
		Clasificador:  strings.TrimSpace(query.Get("clasificador")),
		TipoOperacion: strings.TrimSpace(query.Get("tipoOperacion")),
		Programa:      strings.TrimSpace(query.Get("programa")),
		ProdPry:       strings.TrimSpace(query.Get("prodPry")),
		ActObra:       strings.TrimSpace(query.Get("actObra")),
		FechaDesde:    strings.TrimSpace(query.Get("fechaDesde")),
		FechaHasta:    strings.TrimSpace(query.Get("fechaHasta")),
		Expedientes:   strings.TrimSpace(query.Get("expedientes")),
		Glosa:         strings.TrimSpace(query.Get("glosa")),
		AlcanceEstado: strings.TrimSpace(query.Get("alcanceEstado")),
		Pagina:        pagina,
		PorPagina:     porPagina,
	}
}

func (s *Server) handleCertificadosTabla(w http.ResponseWriter, r *http.Request) {
	filtro := parseFiltroCertificados(r.URL.Query())

	ctx := r.Context()
	var res *certificados.ResultadoConsultaCertificados
	if s.repo != nil {
		var err error
		res, err = s.repo.ObtenerCertificadosPaginados(ctx, filtro)
		if err != nil {
			log.Printf("[SERVER ERROR] Error al consultar tabla de certificados: %v", err)
		}
	}

	data := struct {
		Resultado *certificados.ResultadoConsultaCertificados
		Filtro    certificados.FiltroCertificados
	}{
		Resultado: res,
		Filtro:    filtro,
	}

	if err := s.tmpl.ExecuteTemplate(w, "certificados_tabla.html", data); err != nil {
		log.Printf("[SERVER ERROR] Error al renderizar certificados_tabla.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleCertificadosDetalle(w http.ResponseWriter, r *http.Request) {
	anoEje := r.URL.Query().Get("ano")
	alcance := strings.TrimSpace(r.URL.Query().Get("alcanceEstado"))
	certNum, _ := strconv.Atoi(r.URL.Query().Get("certificado"))
	if certNum <= 0 {
		http.Error(w, "Número de certificado inválido", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	var res *certificados.CertificadoDetalleModalResponse
	if s.repo != nil {
		var err error
		res, err = s.repo.ObtenerDetalleCertificado(ctx, anoEje, certNum, alcance)
		if err != nil {
			log.Printf("[SERVER ERROR] Error obteniendo detalle de certificado: %v", err)
		}
	}

	if err := s.tmpl.ExecuteTemplate(w, "certificados_modal.html", res); err != nil {
		log.Printf("[SERVER ERROR] Error al renderizar certificados_modal.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleCertificadosCompromisosAnuales(w http.ResponseWriter, r *http.Request) {
	anoEje := r.URL.Query().Get("ano")
	alcance := strings.TrimSpace(r.URL.Query().Get("alcanceEstado"))
	certNum, _ := strconv.Atoi(r.URL.Query().Get("certificado"))

	ctx := r.Context()
	var res *certificados.CompromisosAnualesResponse
	if s.repo != nil && certNum > 0 {
		var err error
		res, err = s.repo.ObtenerCompromisosAnualesPorCertificado(ctx, anoEje, certNum, alcance)
		if err != nil {
			log.Printf("[SERVER ERROR] Error obteniendo compromisos anuales por certificado: %v", err)
		}
	}

	if res == nil {
		res = &certificados.CompromisosAnualesResponse{
			Certificado: certNum,
			AnoEje:      anoEje,
			Items:       make([]*certificados.CompromisoAnualItem, 0),
		}
	}

	if err := s.tmpl.ExecuteTemplate(w, "certificados_compromisos.html", res); err != nil {
		log.Printf("[SERVER ERROR] Error al renderizar certificados_compromisos.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleCertificadosExpedientes(w http.ResponseWriter, r *http.Request) {
	anoEje := r.URL.Query().Get("ano")
	alcance := strings.TrimSpace(r.URL.Query().Get("alcanceEstado"))
	certNum, _ := strconv.Atoi(r.URL.Query().Get("certificado"))
	caSec, _ := strconv.Atoi(r.URL.Query().Get("ca"))

	ctx := r.Context()
	var res *certificados.CertificadoExpedientesResponse
	if s.repo != nil && certNum > 0 {
		var err error
		res, err = s.repo.ObtenerExpedientesPorCertificado(ctx, anoEje, certNum, caSec, alcance)
		if err != nil {
			log.Printf("[SERVER ERROR] Error obteniendo expedientes por certificado: %v", err)
		}
	}

	if res == nil {
		res = &certificados.CertificadoExpedientesResponse{
			Certificado: certNum,
			AnoEje:      anoEje,
			SecuenciaCA: caSec,
			Items:       make([]*certificados.ExpedienteRelacionadoItem, 0),
		}
	}

	if err := s.tmpl.ExecuteTemplate(w, "certificados_expedientes.html", res); err != nil {
		log.Printf("[SERVER ERROR] Error al renderizar certificados_expedientes.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleCertificadosExportarPDF(w http.ResponseWriter, r *http.Request) {
	filtro := parseFiltroCertificados(r.URL.Query())
	anoEje := filtro.AnoEje

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	var items []*certificados.CertificadoResumen
	var totales certificados.TotalesCertificados
	if s.repo != nil {
		var err error
		items, totales, err = s.repo.ObtenerTodosCertificados(ctx, filtro)
		if err != nil {
			log.Printf("[SERVER ERROR] Error consultando certificados para PDF: %v", err)
			http.Error(w, "Error al consultar datos de certificados", http.StatusInternalServerError)
			return
		}
	}

	// Construir descripción legible de los filtros aplicados
	var partesFiltro []string
	if anoEje != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Ejercicio: %s", anoEje))
	} else {
		partesFiltro = append(partesFiltro, "Ejercicio: Todos")
	}
	if filtro.Rubro != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Rubro: %s", filtro.Rubro))
	}
	if filtro.SecFunc != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Meta: %s", filtro.SecFunc))
	}
	if filtro.Generica != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Genérica: %s", filtro.Generica))
	}
	if filtro.Saldo != "" {
		switch strings.ToLower(filtro.Saldo) {
		case "ce_ca":
			partesFiltro = append(partesFiltro, "Filtro Saldo: Saldo CE - CA")
		case "ca_c":
			partesFiltro = append(partesFiltro, "Filtro Saldo: Saldo CA - C")
		case "c_d":
			partesFiltro = append(partesFiltro, "Filtro Saldo: Saldo C - D")
		case "d_g":
			partesFiltro = append(partesFiltro, "Filtro Saldo: Saldo D - G")
		case "con_saldo":
			partesFiltro = append(partesFiltro, "Filtro Saldo: Con Saldo Pendiente")
		}
	}
	if filtro.Busqueda != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("N° Cert: '%s'", filtro.Busqueda))
	}
	if filtro.Proveedor != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Proveedor: '%s'", filtro.Proveedor))
	}
	if filtro.Clasificador != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Clasif: %s", filtro.Clasificador))
	}
	if filtro.TipoOperacion != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Tipo Op: %s", filtro.TipoOperacion))
	}
	if filtro.Programa != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Programa: %s", filtro.Programa))
	}
	if filtro.ProdPry != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Prod/Proy: %s", filtro.ProdPry))
	}
	if filtro.ActObra != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Act/Obra: %s", filtro.ActObra))
	}
	if filtro.FechaDesde != "" || filtro.FechaHasta != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Fechas: %s a %s", filtro.FechaDesde, filtro.FechaHasta))
	}
	if filtro.Expedientes != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Expedientes: %s", filtro.Expedientes))
	}
	if strings.EqualFold(filtro.AlcanceEstado, "solo_ax") {
		partesFiltro = append(partesFiltro, "Estado SIAF: Solo Aprobados (A y X)")
	} else {
		partesFiltro = append(partesFiltro, "Estado SIAF: Prospectivo (A, X, V, F)")
	}
	if filtro.Glosa != "" {
		partesFiltro = append(partesFiltro, fmt.Sprintf("Glosa: '%s'", filtro.Glosa))
	}

	filtroDesc := strings.Join(partesFiltro, "  |  ")
	if len(partesFiltro) == 1 && anoEje != "" {
		filtroDesc += "  |  Filtro: Todos los Certificados"
	}

	pdfBytes, err := certificados.GenerarReportePDF(anoEje, filtroDesc, items, totales)
	if err != nil {
		log.Printf("[SERVER ERROR] Error generando PDF de certificados: %v", err)
		http.Error(w, "Error al generar archivo PDF", http.StatusInternalServerError)
		return
	}

	nombreArchivo := "Reporte_Certificados.pdf"
	if anoEje != "" {
		nombreArchivo = fmt.Sprintf("Reporte_Certificados_%s.pdf", anoEje)
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", nombreArchivo))
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}
