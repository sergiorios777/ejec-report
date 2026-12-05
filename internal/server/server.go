package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/certificados"
	"ejec-report/internal/db"
	"ejec-report/internal/parser"
	"ejec-report/web"
)

// Server maneja las rutas web y el estado de la aplicación persistido en SQLite
type Server struct {
	repo         *db.Repository
	tmpl         *template.Template
	shutdownChan chan struct{}
}

// DataVista representa la estructura enviada a las plantillas HTML
type DataVista struct {
	ModuloActivo string
	TieneDatos   bool
	Resumen      *parser.ResumenSIAF
	Items        []*parser.OperacionSIAF
	Totales      parser.TotalesFiltro
	Paginacion   parser.Paginacion
	Filtro       parser.FiltroConsulta
}

// FormatoMoneda formatea números con separador de miles y 2 decimales
func FormatoMoneda(val float64) string {
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	val = math.Round(val*100) / 100
	parts := strings.Split(fmt.Sprintf("%.2f", val), ".")
	intPart := parts[0]
	decPart := parts[1]

	var result []byte
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(c))
	}
	return sign + string(result) + "." + decPart
}

// NewServer inicializa el servidor y parsea las plantillas embebidas
func NewServer(repo *db.Repository, shutdownChan chan struct{}) (*Server, error) {
	funcMap := template.FuncMap{
		"formatoMoneda": FormatoMoneda,
		"gtZero": func(v float64) bool {
			return v > 0.009
		},
		"ltZero": func(v float64) bool {
			return v < -0.009
		},
		"dict": func(values ...interface{}) (map[string]interface{}, error) {
			if len(values)%2 != 0 {
				return nil, fmt.Errorf("dict requiere un número par de argumentos (clave valor)")
			}
			d := make(map[string]interface{}, len(values)/2)
			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					return nil, fmt.Errorf("las claves del dict deben ser strings")
				}
				d[key] = values[i+1]
			}
			return d, nil
		},
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFS(web.Files, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("error al cargar plantillas embebidas: %w", err)
	}

	return &Server{
		repo:         repo,
		tmpl:         tmpl,
		shutdownChan: shutdownChan,
	}, nil
}

// RegistrarRutas asocia los endpoints al multiplexor HTTP
func (s *Server) RegistrarRutas(mux *http.ServeMux) error {
	// Sub-sistema de archivos para recursos estáticos (CSS, JS)
	staticFS, err := fs.Sub(web.Files, "static")
	if err != nil {
		return fmt.Errorf("error al montar static FS: %w", err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Endpoints principales
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/upload", s.handleUpload)
	mux.HandleFunc("/filter", s.handleFilter)
	mux.HandleFunc("/expediente/detalle", s.handleDetalleExpediente)
	mux.HandleFunc("/resumen/ejecutivo", s.handleResumenEjecutivo)
	mux.HandleFunc("/resumen/exportar/excel", s.handleExportResumenExcel)
	mux.HandleFunc("/export", s.handleExport)
	mux.HandleFunc("/clear", s.handleClear)
	mux.HandleFunc("/shutdown", s.handleShutdown)

	// Endpoints del Módulo de Ingresos
	mux.HandleFunc("/ingresos", s.handleIngresosIndex)
	mux.HandleFunc("/ingresos/upload", s.handleIngresosUpload)
	mux.HandleFunc("/ingresos/upload-formato-b", s.handleIngresosUploadFormatoB)
	mux.HandleFunc("/ingresos/matriz", s.handleIngresosMatriz)
	mux.HandleFunc("/ingresos/grafico/datos", s.handleIngresosGraficoDatos)
	mux.HandleFunc("/ingresos/tabla", s.handleIngresosTabla)
	mux.HandleFunc("/ingresos/nuevo", s.handleIngresosNuevo)
	mux.HandleFunc("/ingresos/editar", s.handleIngresosEditar)
	mux.HandleFunc("/ingresos/guardar", s.handleIngresosGuardar)
	mux.HandleFunc("/ingresos/eliminar", s.handleIngresosEliminar)
	mux.HandleFunc("/ingresos/reglas", s.handleIngresosReglas)
	mux.HandleFunc("/ingresos/recalcular", s.handleIngresosRecalcular)
	mux.HandleFunc("/ingresos/migrar-bn-cut", s.handleIngresosMigrarBNCUT)
	mux.HandleFunc("/ingresos/exportar", s.handleIngresosExportar)

	// Endpoints del Módulo de Certificados
	mux.HandleFunc("/certificados", s.handleCertificadosIndex)
	mux.HandleFunc("/certificados/upload", s.handleCertificadosUpload)
	mux.HandleFunc("/certificados/matriz", s.handleCertificadosMatriz)
	mux.HandleFunc("/certificados/grafico/datos", s.handleCertificadosGraficoDatos)
	mux.HandleFunc("/certificados/tabla", s.handleCertificadosTabla)
	mux.HandleFunc("/certificados/detalle", s.handleCertificadosDetalle)
	mux.HandleFunc("/certificados/compromisos", s.handleCertificadosCompromisosAnuales)
	mux.HandleFunc("/certificados/expedientes", s.handleCertificadosExpedientes)
	mux.HandleFunc("/certificados/exportar/pdf", s.handleCertificadosExportarPDF)

	// Endpoints del Módulo de Flujo de Caja
	mux.HandleFunc("/flujo", s.handleFlujoIndex)
	mux.HandleFunc("/flujo/tabla", s.handleFlujoTabla)
	mux.HandleFunc("/flujo/exportar", s.handleFlujoExportar)
	mux.HandleFunc("/flujo/exportar/pdf", s.handleFlujoExportarPDF)

	// Endpoints del Módulo de Libro Auxiliar
	mux.HandleFunc("/libro-auxiliar", s.handleLibroAuxiliarIndex)
	mux.HandleFunc("/libro-auxiliar/tabla", s.handleLibroAuxiliarTabla)
	mux.HandleFunc("/libro-auxiliar/exportar/excel", s.handleReportesLibroAuxiliarExcel)
	mux.HandleFunc("/libro-auxiliar/exportar/pdf", s.handleReportesLibroAuxiliarPDF)
	mux.HandleFunc("/libro-auxiliar/auditoria/techos-cut/upload", s.handleLibroAuxiliarTechosCUTUpload)
	mux.HandleFunc("/libro-auxiliar/auditoria/techos-cut/eliminar", s.handleLibroAuxiliarTechosCUTEliminar)
	mux.HandleFunc("/libro-auxiliar/auditoria/techos-cut/tabla", s.handleLibroAuxiliarAuditoriaTechosTabla)
	mux.HandleFunc("/libro-auxiliar/auditoria/techos-cut/exportar/excel", s.handleLibroAuxiliarAuditoriaTechosExcel)
	mux.HandleFunc("/libro-auxiliar/auditoria/techos-cut/exportar/pdf", s.handleLibroAuxiliarAuditoriaTechosPDF)
	mux.HandleFunc("/libro-auxiliar/auditoria/girados-cut/upload", s.handleLibroAuxiliarGiradosCUTUpload)
	mux.HandleFunc("/libro-auxiliar/auditoria/girados-cut/eliminar", s.handleLibroAuxiliarGiradosCUTEliminar)
	mux.HandleFunc("/libro-auxiliar/auditoria/girados-cut/tabla", s.handleLibroAuxiliarAuditoriaGiradosTabla)
	mux.HandleFunc("/libro-auxiliar/auditoria/girados-cut/exportar/excel", s.handleLibroAuxiliarAuditoriaGiradosExcel)
	mux.HandleFunc("/libro-auxiliar/auditoria/girados-cut/exportar/pdf", s.handleLibroAuxiliarAuditoriaGiradosPDF)
	mux.HandleFunc("/libro-auxiliar/auditoria/eee-bn/upload", s.handleLibroAuxiliarEEEBNUpload)
	mux.HandleFunc("/libro-auxiliar/auditoria/eee-bn/eliminar", s.handleLibroAuxiliarEEEBNEliminar)
	mux.HandleFunc("/libro-auxiliar/auditoria/eee-bn/tabla", s.handleLibroAuxiliarAuditoriaEEETabla)
	mux.HandleFunc("/libro-auxiliar/auditoria/eee-bn/exportar/excel", s.handleLibroAuxiliarAuditoriaEEEExcel)
	mux.HandleFunc("/libro-auxiliar/auditoria/eee-bn/exportar/pdf", s.handleLibroAuxiliarAuditoriaEEEPDF)
	mux.HandleFunc("/libro-auxiliar/auditoria/flujo-bn-cut/tabla", s.handleLibroAuxiliarFlujoIntegradoTabla)
	mux.HandleFunc("/libro-auxiliar/auditoria/flujo-bn-cut/exportar/excel", s.handleLibroAuxiliarFlujoIntegradoExcel)
	mux.HandleFunc("/libro-auxiliar/auditoria/flujo-bn-cut/exportar/pdf", s.handleLibroAuxiliarFlujoIntegradoPDF)
	mux.HandleFunc("/libro-auxiliar/auditoria/saldos-cut/upload", s.handleLibroAuxiliarSaldosCUTUpload)
	mux.HandleFunc("/libro-auxiliar/auditoria/saldos-cut/manual", s.handleLibroAuxiliarSaldosCUTManualGuardar)
	mux.HandleFunc("/libro-auxiliar/auditoria/saldos-cut/eliminar", s.handleLibroAuxiliarSaldosCUTEliminar)
	mux.HandleFunc("/libro-auxiliar/auditoria/saldos-cut/tabla", s.handleLibroAuxiliarAuditoriaSaldosTabla)
	mux.HandleFunc("/libro-auxiliar/auditoria/saldos-cut/exportar/excel", s.handleLibroAuxiliarAuditoriaSaldosExcel)
	mux.HandleFunc("/libro-auxiliar/auditoria/saldos-cut/exportar/pdf", s.handleLibroAuxiliarAuditoriaSaldosPDF)

	// Endpoints del Módulo de Presupuesto MEF
	mux.HandleFunc("/presupuesto", s.handlePresupuestoIndex)
	mux.HandleFunc("/presupuesto/upload", s.handlePresupuestoUpload)
	mux.HandleFunc("/presupuesto/matriz", s.handlePresupuestoMatriz)
	mux.HandleFunc("/presupuesto/grafico/datos", s.handlePresupuestoGraficoDatos)
	mux.HandleFunc("/presupuesto/tabla", s.handlePresupuestoTabla)
	mux.HandleFunc("/presupuesto/detalle", s.handlePresupuestoDetalle)
	mux.HandleFunc("/presupuesto/exportar/excel", s.handlePresupuestoExportarExcel)
	mux.HandleFunc("/presupuesto/exportar/pdf", s.handlePresupuestoExportarPDF)

	// Endpoints de Carga Centralizada de Archivos
	mux.HandleFunc("/carga", s.handleCargaIndex)

	// Endpoints de Reportes
	mux.HandleFunc("/reportes", s.handleReportesIndex)
	mux.HandleFunc("/reportes/cascada", s.handleReportesCascadaIndex)
	mux.HandleFunc("/reportes/cascada/excel", s.handleReportesCascadaExcel)
	mux.HandleFunc("/reportes/cascada/pdf", s.handleReportesCascadaPDF)
	mux.HandleFunc("/reportes/libro-auxiliar", s.handleReportesLibroAuxiliarIndex)
	mux.HandleFunc("/reportes/libro-auxiliar/excel", s.handleReportesLibroAuxiliarExcel)
	mux.HandleFunc("/reportes/libro-auxiliar/pdf", s.handleReportesLibroAuxiliarPDF)
	mux.HandleFunc("/reportes/ejecucion-mensual", s.handleReportesEjecucionMensualIndex)
	mux.HandleFunc("/reportes/ejecucion-mensual/excel", s.handleReportesEjecucionMensualExcel)
	mux.HandleFunc("/reportes/ejecucion-mensual/pdf", s.handleReportesEjecucionMensualPDF)

	return nil
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tiene := false
	if s.repo != nil {
		var err error
		tiene, err = s.repo.TieneDatos(r.Context())
		if err != nil {
			log.Printf("[DB ERROR] Error comprobando si hay datos en SQLite: %v", err)
		}
	}

	data := DataVista{
		ModuloActivo: "gastos",
		TieneDatos:   tiene,
	}

	if tiene {
		resumen, err := s.repo.ObtenerResumen(r.Context())
		if err != nil {
			log.Printf("[DB ERROR] Error obteniendo resumen: %v", err)
		} else {
			data.Resumen = resumen
			filtro := parser.FiltroConsulta{
				TipoSaldo: "con_diferencia",
				Pagina:    1,
				PorPagina: 100,
			}
			res, err := s.repo.ConsultarOperacionesPaginadas(r.Context(), filtro)
			if err != nil {
				log.Printf("[DB ERROR] Error consultando operaciones iniciales: %v", err)
			} else {
				data.Items = res.Items
				data.Totales = res.Totales
				data.Paginacion = res.Paginacion
				data.Filtro = filtro
			}
		}
	}

	if err := s.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Límite de 150 MB para el archivo Excel
	if err := r.ParseMultipartForm(150 << 20); err != nil {
		log.Printf("[UPLOAD ERROR] Error al parsear formulario: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1.5rem;border-radius:8px;">
			<h4 style="margin-top:0;">Error al recibir el archivo</h4>
			<p>%s</p>
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	file, header, err := r.FormFile("archivo")
	if err != nil {
		log.Printf("[UPLOAD ERROR] No se seleccionó archivo: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1.5rem;border-radius:8px;">
			<h4 style="margin-top:0;">No se seleccionó ningún archivo</h4>
			<p>Por favor selecciona un archivo .xlsx del Formato A del SIAF.</p>
		</div>`)
		return
	}
	defer file.Close()

	log.Printf("[UPLOAD] Recibido archivo: %s (%d bytes). Iniciando análisis...", header.Filename, header.Size)

	resumen, err := parser.ProcesarFormatoA(file, header.Filename)
	if err != nil {
		log.Printf("[UPLOAD ERROR] Error procesando archivo SIAF: %v\n", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1.5rem;border-radius:8px;">
			<h4 style="margin-top:0;">Error al procesar el Formato A</h4>
			<p><strong>Detalle del error:</strong> %s</p>
			<hr style="border-color:#fca5a5;margin:1rem 0;">
			<p style="font-size:0.9rem;margin-bottom:0;">Asegúrate de que sea el Formato A exportado del SIAF con los encabezados en la fila 8 ('Expediente SIAF', 'Fase', etc.).</p>
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	log.Printf("[UPLOAD OK] Éxito: %d filas leídas, %d operaciones agrupadas (C>D: %d, D>G: %d)",
		resumen.TotalFilasLeidas, resumen.TotalExpedientes, resumen.ConDiferenciaCompDev, resumen.ConDiferenciaDevGir)

	// Persistir en SQLite
	if s.repo != nil {
		if err := s.repo.GuardarResumen(r.Context(), resumen); err != nil {
			log.Printf("[DB ERROR] Error guardando en base de datos: %v\n", err)
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1.5rem;border-radius:8px;">
				<h4 style="margin-top:0;">Error al guardar en SQLite</h4>
				<p>%s</p>
			</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		_ = s.repo.RegistrarCarga(r.Context(), "gastos_siaf", header.Filename, resumen.TotalExpedientes, "OK", "")
	}

	// Por defecto al cargar, mostrar solo los registros que presentan diferencias en página 1
	filtroInicial := parser.FiltroConsulta{
		TipoSaldo: "con_diferencia",
		Pagina:    1,
		PorPagina: 100,
	}

	var res *parser.ResultadoConsulta
	if s.repo != nil {
		res, err = s.repo.ConsultarOperacionesPaginadas(r.Context(), filtroInicial)
	}
	if res == nil {
		iniciales := parser.FiltrarItems(resumen.Items, filtroInicial)
		res = &parser.ResultadoConsulta{
			Items: iniciales,
			Paginacion: parser.Paginacion{
				PaginaActual:   1,
				PorPagina:      100,
				TotalRegistros: len(iniciales),
				TotalPaginas:   1,
				Desde:          1,
				Hasta:          len(iniciales),
			},
		}
	}

	data := DataVista{
		ModuloActivo: "gastos",
		TieneDatos:   true,
		Resumen:      resumen,
		Items:        res.Items,
		Totales:      res.Totales,
		Paginacion:   res.Paginacion,
		Filtro:       filtroInicial,
	}

	if err := s.tmpl.ExecuteTemplate(w, "dashboard.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error al renderizar dashboard: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseFiltroConsulta(query url.Values) parser.FiltroConsulta {
	pagina, _ := strconv.Atoi(query.Get("page"))
	if pagina < 1 {
		pagina = 1
	}

	return parser.FiltroConsulta{
		Rubro:            query.Get("rubro"),
		TipoRecurso:      query.Get("tipoRecurso"),
		Generica:         query.Get("generica"),
		TipoSaldo:        query.Get("tipoSaldo"),
		EstadoEnvio:      query.Get("estadoEnvio"),
		Busqueda:         query.Get("busqueda"),
		Proveedor:        query.Get("proveedor"),
		Clasificador:     query.Get("clasificador"),
		TipoOperacion:    query.Get("tipoOperacion"),
		ProdPry:          query.Get("prodPry"),
		SecFunc:          query.Get("secFunc"),
		FechaDesde:       query.Get("fechaDesde"),
		FechaHasta:       query.Get("fechaHasta"),
		ExpedientesLista: query.Get("expedientes"),
		Pagina:           pagina,
		PorPagina:        100,
	}
}

func (s *Server) handleFilter(w http.ResponseWriter, r *http.Request) {
	if s.repo != nil {
		tiene, err := s.repo.TieneDatos(r.Context())
		if err != nil || !tiene {
			http.Error(w, "No hay datos cargados", http.StatusBadRequest)
			return
		}
	}

	filtro := parseFiltroConsulta(r.URL.Query())

	var res *parser.ResultadoConsulta
	var err error
	if s.repo != nil {
		res, err = s.repo.ConsultarOperacionesPaginadas(r.Context(), filtro)
		if err != nil {
			http.Error(w, "Error al filtrar operaciones: "+err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		res = &parser.ResultadoConsulta{
			Paginacion: parser.Paginacion{PaginaActual: 1, TotalPaginas: 1},
		}
	}

	data := DataVista{
		TieneDatos: true,
		Items:      res.Items,
		Totales:    res.Totales,
		Paginacion: res.Paginacion,
		Filtro:     filtro,
	}

	if err := s.tmpl.ExecuteTemplate(w, "tabla.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleDetalleExpediente(w http.ResponseWriter, r *http.Request) {
	exp := strings.TrimSpace(r.URL.Query().Get("exp"))
	if exp == "" {
		http.Error(w, "El parámetro 'exp' es obligatorio", http.StatusBadRequest)
		return
	}
	rubro := strings.TrimSpace(r.URL.Query().Get("rubro"))
	tr := strings.TrimSpace(r.URL.Query().Get("tr"))
	estadoEnvio := strings.TrimSpace(r.URL.Query().Get("estadoEnvio"))

	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	detalle, err := s.repo.ConsultarDetalleExpediente(r.Context(), exp, rubro, tr, estadoEnvio)
	if err != nil {
		log.Printf("[SERVER ERROR] Error al consultar detalle de expediente %s (RB:%s, TR:%s): %v", exp, rubro, tr, err)
		http.Error(w, "Error al consultar detalle del expediente: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "detalle_modal.html", detalle); err != nil {
		log.Printf("[RENDER ERROR] Error al renderizar detalle modal: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleResumenEjecutivo(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	tiene, err := s.repo.TieneDatos(r.Context())
	if err != nil || !tiene {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<div style="text-align: center; padding: 2.5rem; color: #94a3b8;"><p>No hay datos cargados para generar el resumen ejecutivo.</p></div>`))
		return
	}

	estadoEnvio := strings.TrimSpace(r.URL.Query().Get("estadoEnvio"))
	resumen, err := s.repo.ConsultarResumenEjecutivo(r.Context(), estadoEnvio)
	if err != nil {
		log.Printf("[DB ERROR] Error consultando resumen ejecutivo: %v", err)
		http.Error(w, "Error consultando resumen ejecutivo: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "resumen_ejecutivo.html", resumen); err != nil {
		log.Printf("[RENDER ERROR] Error al renderizar resumen ejecutivo: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleExportResumenExcel(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	tiene, err := s.repo.TieneDatos(r.Context())
	if err != nil || !tiene {
		http.Error(w, "No hay datos cargados para exportar", http.StatusBadRequest)
		return
	}

	estadoEnvio := strings.TrimSpace(r.URL.Query().Get("estadoEnvio"))
	resumen, err := s.repo.ConsultarResumenEjecutivo(r.Context(), estadoEnvio)
	if err != nil {
		http.Error(w, "Error consultando datos para exportar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="resumen_ejecutivo_siaf.xlsx"`)

	if err := parser.ExportarResumenEjecutivoExcel(resumen, w); err != nil {
		http.Error(w, "Error al generar archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	if s.repo != nil {
		tiene, err := s.repo.TieneDatos(r.Context())
		if err != nil || !tiene {
			http.Error(w, "No hay datos cargados para exportar", http.StatusBadRequest)
			return
		}
	}

	filtro := parseFiltroConsulta(r.URL.Query())

	var filtrados []*parser.OperacionSIAF
	var err error
	if s.repo != nil {
		filtrados, err = s.repo.ConsultarOperaciones(r.Context(), filtro)
		if err != nil {
			http.Error(w, "Error consultando datos para exportar: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="reporte_diferencias_siaf.xlsx"`)

	if err := parser.ExportarResultadosExcel(filtrados, w); err != nil {
		http.Error(w, "Error al generar archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	if s.repo != nil {
		if err := s.repo.LimpiarBD(r.Context()); err != nil {
			log.Printf("[DB ERROR] Error al vaciar base de datos: %v", err)
			http.Error(w, "Error al vaciar base de datos: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, `<div style="text-align: center; color: #94a3b8; padding: 3rem 1rem;">
		<p style="font-size: 1.05rem; color: #10b981; font-weight: 600; margin-bottom: 0.5rem;">✓ Base de datos vaciada con éxito.</p>
		<p>Carga un archivo de Formato A para comenzar un nuevo análisis.</p>
	</div>`)
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, "OK")

	go func() {
		if s.shutdownChan != nil {
			s.shutdownChan <- struct{}{}
		}
	}()
}

func (s *Server) handleCargaIndex(w http.ResponseWriter, r *http.Request) {
	cargas, err := s.repo.ObtenerUltimasCargas(r.Context())
	if err != nil {
		log.Printf("[DB ERROR] Error obteniendo ultimas cargas: %v", err)
	}
	data := map[string]interface{}{
		"ModuloActivo": "carga",
		"Cargas":       cargas,
	}
	if err := s.tmpl.ExecuteTemplate(w, "carga.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando carga.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesIndex(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"ModuloActivo": "reportes",
	}
	if err := s.tmpl.ExecuteTemplate(w, "reportes.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando reportes.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesCascadaIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	anoActual := time.Now().Format("2006")

	anos, err := s.repo.ObtenerAnosCertificados(ctx)
	if err != nil {
		log.Printf("[DB ERROR] Error obteniendo años para reporte en cascada: %v", err)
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

	rubros, secFuncs, genericas, err := s.repo.ObtenerFiltrosDisponiblesCertificados(ctx, anoSeleccionado)
	if err != nil {
		log.Printf("[DB ERROR] Error obteniendo filtros para reporte en cascada: %v", err)
	}

	var programas, prodProys, actObras interface{}
	tienePresupuesto := false
	relacionesJSON := "[]"
	if opcionesPpto, errP := s.repo.ObtenerOpcionesFiltrosPresupuesto(ctx, anoSeleccionado); errP == nil && opcionesPpto != nil {
		programas = opcionesPpto.Programas
		prodProys = opcionesPpto.ProductosProyectos
		actObras = opcionesPpto.ActividadesObras
		tienePresupuesto = len(opcionesPpto.Programas) > 0 || len(opcionesPpto.ProductosProyectos) > 0 || len(opcionesPpto.ActividadesObras) > 0
	} else if errP != nil {
		log.Printf("[DB ERROR] Error obteniendo opciones presupuestales para cascada: %v", errP)
	}
	if rels, errR := s.repo.ObtenerRelacionesCadenaPresupuesto(ctx, anoSeleccionado); errR == nil && len(rels) > 0 {
		if b, errJ := json.Marshal(rels); errJ == nil {
			relacionesJSON = string(b)
		}
	}

	data := map[string]interface{}{
		"ModuloActivo":       "reportes",
		"Anos":               anos,
		"AnoActual":          anoActual,
		"AnoSeleccionado":    anoSeleccionado,
		"Rubros":             rubros,
		"SecFuncs":           secFuncs,
		"Genericas":          genericas,
		"Programas":          programas,
		"ProductosProyectos": prodProys,
		"ActividadesObras":   actObras,
		"TienePresupuesto":   tienePresupuesto,
		"RelacionesCadena":   template.JS(relacionesJSON),
	}
	if err := s.tmpl.ExecuteTemplate(w, "reportes_cascada.html", data); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando reportes_cascada.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesCascadaExcel(w http.ResponseWriter, r *http.Request) {
	filtro := parseFiltroCertificados(r.URL.Query())
	if filtro.AnoEje == "" && !r.URL.Query().Has("ano") && !r.URL.Query().Has("anoEje") {
		filtro.AnoEje = time.Now().Format("2006")
	}
	data, err := s.repo.ObtenerReporteCascada(r.Context(), filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para cascada Excel: %v", err)
		http.Error(w, "Error al generar datos del reporte: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("reporte_cascada_certificados_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := certificados.ExportarReporteCascadaExcel(data, w); err != nil {
		log.Printf("[REPORTE ERROR] Error escribiendo Excel en cascada: %v", err)
		http.Error(w, "Error al escribir archivo Excel: "+err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleReportesCascadaPDF(w http.ResponseWriter, r *http.Request) {
	filtro := parseFiltroCertificados(r.URL.Query())
	if filtro.AnoEje == "" && !r.URL.Query().Has("ano") && !r.URL.Query().Has("anoEje") {
		filtro.AnoEje = time.Now().Format("2006")
	}
	data, err := s.repo.ObtenerReporteCascada(r.Context(), filtro)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error obteniendo datos para cascada PDF: %v", err)
		http.Error(w, "Error al generar datos del reporte: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := certificados.GenerarReporteCascadaPDF(data)
	if err != nil {
		log.Printf("[REPORTE ERROR] Error generando PDF en cascada: %v", err)
		http.Error(w, "Error al generar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("reporte_cascada_certificados_%s.pdf", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}

