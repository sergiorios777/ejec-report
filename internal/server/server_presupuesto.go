package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ejec-report/internal/presupuesto"
)

// DataVistaPresupuesto contiene todos los datos para renderizar presupuesto.html
type DataVistaPresupuesto struct {
	ModuloActivo   string
	TieneDatos     bool
	AnoEje         string
	Matriz         []*presupuesto.FilaMatrizPresupuesto
	TotalesGlobal  presupuesto.TotalesPresupuesto
	Opciones       *presupuesto.OpcionesFiltrosPresupuesto
	Tabla          *presupuesto.ResultadoConsultaPresupuesto
	Filtro         presupuesto.FiltroPresupuesto
	NombresRubros  map[string]string
}

func parseFiltroPresupuesto(q url.Values) presupuesto.FiltroPresupuesto {
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	if pagina <= 0 {
		pagina = 1
	}
	porPagina, _ := strconv.Atoi(q.Get("porPagina"))
	if porPagina <= 0 {
		porPagina = 100
	}

	ano := strings.TrimSpace(q.Get("ano"))
	if ano == "" {
		ano = strings.TrimSpace(q.Get("anoEje"))
	}

	agrupacion := strings.ToLower(strings.TrimSpace(q.Get("agrupacion")))
	if agrupacion != "meta" && agrupacion != "programa" {
		agrupacion = "detalle"
	}

	return presupuesto.FiltroPresupuesto{
		AnoEje:         ano,
		FuenteFinanc:   strings.TrimSpace(q.Get("fuenteFinanc")),
		Rubro:          strings.TrimSpace(q.Get("rubro")),
		CategoriaGasto: strings.TrimSpace(q.Get("categoriaGasto")),
		Generica:       strings.TrimSpace(q.Get("generica")),
		Subgenerica:    strings.TrimSpace(q.Get("subgenerica")),
		SubgenericaDet: strings.TrimSpace(q.Get("subgenericaDet")),
		Especifica:     strings.TrimSpace(q.Get("especifica")),
		EspecificaDet:  strings.TrimSpace(q.Get("especificaDet")),
		Clasificador:   strings.TrimSpace(q.Get("clasificador")),
		Programa:       strings.TrimSpace(q.Get("programa")),
		TipoProdProy:   strings.TrimSpace(q.Get("tipoProdProy")),
		ProdProy:       strings.TrimSpace(q.Get("prodProy")),
		TipoActObra:    strings.TrimSpace(q.Get("tipoActObra")),
		ActObra:        strings.TrimSpace(q.Get("actObra")),
		Funcion:        strings.TrimSpace(q.Get("funcion")),
		DivisionFn:     strings.TrimSpace(q.Get("divisionFn")),
		GrupoFn:        strings.TrimSpace(q.Get("grupoFn")),
		Finalidad:      strings.TrimSpace(q.Get("finalidad")),
		SecFunc:        strings.TrimSpace(q.Get("secFunc")),
		EstadoSaldo:    strings.TrimSpace(q.Get("estadoSaldo")),
		Agrupacion:     agrupacion,
		Pagina:         pagina,
		PorPagina:      porPagina,
	}
}

func (s *Server) handlePresupuestoIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	filtro := parseFiltroPresupuesto(r.URL.Query())

	data := DataVistaPresupuesto{
		ModuloActivo: "presupuesto",
		Filtro:       filtro,
		Opciones:     &presupuesto.OpcionesFiltrosPresupuesto{},
	}

	if s.repo != nil {
		data.NombresRubros = s.repo.ObtenerNombresRubros(ctx)

		tiene, maxAno, err := s.repo.TieneDatosPresupuesto(ctx)
		if err == nil && tiene {
			data.TieneDatos = true
			if data.Filtro.AnoEje == "" {
				data.Filtro.AnoEje = maxAno
			}
			data.AnoEje = data.Filtro.AnoEje

			matriz, totGlobal, err := s.repo.ObtenerMatrizPresupuestoRubroGenerica(ctx, data.AnoEje)
			if err == nil {
				data.Matriz = matriz
				data.TotalesGlobal = totGlobal
			}

			opciones, err := s.repo.ObtenerOpcionesFiltrosPresupuesto(ctx, data.AnoEje)
			if err == nil && opciones != nil {
				data.Opciones = opciones
			}

			tabla, err := s.repo.ConsultarPresupuesto(ctx, data.Filtro, false)
			if err == nil {
				data.Tabla = tabla
			}
		}
	}

	if err := s.tmpl.ExecuteTemplate(w, "presupuesto.html", data); err != nil {
		log.Printf("[SERVER ERROR] Error renderizando presupuesto.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handlePresupuestoUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(100 << 20); err != nil {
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
			Por favor selecciona un archivo Excel (.xls, .xlsx o .xlsm) del Reporte de Gastos MEF ("Operaciones en Línea").
		</div>`)
		return
	}
	defer file.Close()

	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	registros, resumen, err := presupuesto.ProcesarReporteGastoExcel(file, header.Filename)
	if err != nil {
		log.Printf("[UPLOAD ERROR] Error procesando Reporte de Gastos MEF: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al procesar el archivo de Presupuesto MEF:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	if err := s.repo.GuardarPresupuestoMEF(ctx, resumen.AnoEje, registros); err != nil {
		log.Printf("[DB ERROR] Error guardando presupuesto en SQLite: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al guardar en base de datos:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	_ = s.repo.RegistrarCarga(ctx, "presupuesto_mef", header.Filename, len(registros), "OK", "")

	w.Header().Set("HX-Trigger", "presupuestoActualizado")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `<div style="background:#ecfdf5;border:1px solid #6ee7b7;color:#065f46;padding:1rem;border-radius:8px;display:flex;justify-content:space-between;align-items:center;">
		<div>
			<strong style="font-size:1rem;">✓ Reporte de Gastos '%s' procesado con éxito (Año %s)</strong>
			<p style="margin:0.25rem 0 0 0;font-size:0.875rem;">
				Se reemplazaron e importaron <strong>%d</strong> líneas presupuestales en <strong>%d</strong> metas (Sec. Func.).<br>
				PIM Total: <strong>S/. %s</strong> | Certificado (CE): <strong>S/. %s</strong> | <strong>🟢 Libre Disponibilidad (Saldo PIM - CE): S/. %s</strong>
			</p>
		</div>
		<button type="button" onclick="this.parentElement.remove()" style="background:none;border:none;color:#065f46;font-size:1.2rem;cursor:pointer;padding:0;">✕</button>
	</div>`,
		template.HTMLEscapeString(header.Filename),
		resumen.AnoEje,
		resumen.TotalFilas,
		resumen.TotalMetas,
		FormatoMoneda(resumen.TotalPIM),
		FormatoMoneda(resumen.TotalCertificado),
		FormatoMoneda(resumen.TotalSaldoPIM_CE),
	)
}

func (s *Server) handlePresupuestoMatriz(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	anoEje := strings.TrimSpace(r.URL.Query().Get("ano"))
	if anoEje == "" && s.repo != nil {
		_, a, _ := s.repo.TieneDatosPresupuesto(ctx)
		anoEje = a
	}

	var matriz []*presupuesto.FilaMatrizPresupuesto
	var tot presupuesto.TotalesPresupuesto
	if s.repo != nil {
		var err error
		matriz, tot, err = s.repo.ObtenerMatrizPresupuestoRubroGenerica(ctx, anoEje)
		if err != nil {
			log.Printf("[SERVER ERROR] Error obteniendo matriz de presupuesto: %v", err)
		}
	}

	data := struct {
		AnoEje        string
		Matriz        []*presupuesto.FilaMatrizPresupuesto
		TotalesGlobal presupuesto.TotalesPresupuesto
	}{
		AnoEje:        anoEje,
		Matriz:        matriz,
		TotalesGlobal: tot,
	}

	if err := s.tmpl.ExecuteTemplate(w, "presupuesto_matriz.html", data); err != nil {
		log.Printf("[SERVER ERROR] Error renderizando presupuesto_matriz.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handlePresupuestoGraficoDatos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	anoEje := strings.TrimSpace(r.URL.Query().Get("ano"))
	rubro := strings.TrimSpace(r.URL.Query().Get("rubro"))
	generica := strings.TrimSpace(r.URL.Query().Get("generica"))

	if rubro == "" {
		rubro = "07"
	}
	if generica == "" {
		generica = "2.3"
	}

	var tot presupuesto.TotalesPresupuesto
	if s.repo != nil {
		var err error
		tot, err = s.repo.ObtenerDatosGraficoPresupuesto(r.Context(), anoEje, rubro, generica)
		if err != nil {
			log.Printf("[SERVER ERROR] Error consultando gráfico presupuesto: %v", err)
		}
	}

	resp := map[string]interface{}{
		"rubro":       rubro,
		"generica":    generica,
		"pia":         tot.PIA,
		"pim":         tot.PIM,
		"ce":          tot.Certificado,
		"ca":          tot.CompromisoAnual,
		"c":           tot.Compromiso,
		"d":           tot.Devengado,
		"g":           tot.Girado,
		"pagado":      tot.Pagado,
		"saldoPimCe":  tot.SaldoPIM_CE,
		"saldoCeCa":   tot.SaldoCE_CA,
		"saldoCaC":    tot.SaldoCA_C,
		"saldoCD":     tot.SaldoC_D,
		"saldoDG":     tot.SaldoD_G,
		"avancePim":   tot.AvancePIM,
		"pctLibre":    tot.PorcentajeLibreDisp,
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handlePresupuestoTabla(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	filtro := parseFiltroPresupuesto(r.URL.Query())
	if filtro.AnoEje == "" && s.repo != nil {
		_, a, _ := s.repo.TieneDatosPresupuesto(ctx)
		filtro.AnoEje = a
	}

	var tabla *presupuesto.ResultadoConsultaPresupuesto
	if s.repo != nil {
		var err error
		tabla, err = s.repo.ConsultarPresupuesto(ctx, filtro, false)
		if err != nil {
			log.Printf("[SERVER ERROR] Error consultando tabla de presupuesto: %v", err)
		}
	}

	data := struct {
		Tabla  *presupuesto.ResultadoConsultaPresupuesto
		Filtro presupuesto.FiltroPresupuesto
	}{
		Tabla:  tabla,
		Filtro: filtro,
	}

	if err := s.tmpl.ExecuteTemplate(w, "presupuesto_tabla.html", data); err != nil {
		log.Printf("[SERVER ERROR] Error renderizando presupuesto_tabla.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handlePresupuestoDetalle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 || s.repo == nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	reg, err := s.repo.ObtenerRegistroPresupuestoPorID(r.Context(), id)
	if err != nil {
		log.Printf("[SERVER ERROR] Error obteniendo detalle de presupuesto ID=%d: %v", id, err)
		http.Error(w, "No se encontró el registro presupuestal", http.StatusNotFound)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "presupuesto_modal.html", reg); err != nil {
		log.Printf("[SERVER ERROR] Error renderizando presupuesto_modal.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handlePresupuestoExportarExcel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	filtro := parseFiltroPresupuesto(r.URL.Query())
	if filtro.AnoEje == "" && s.repo != nil {
		_, a, _ := s.repo.TieneDatosPresupuesto(ctx)
		filtro.AnoEje = a
	}

	res, err := s.repo.ConsultarPresupuesto(ctx, filtro, true)
	if err != nil {
		http.Error(w, "Error consultando datos para exportar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	filename := fmt.Sprintf("presupuesto_mef_%s_%s.xlsx", filtro.Agrupacion, time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := presupuesto.ExportarPresupuestoExcel(res, filtro, w); err != nil {
		log.Printf("[EXPORT ERROR] Error generando Excel de presupuesto: %v", err)
	}
}

func (s *Server) handlePresupuestoExportarPDF(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	filtro := parseFiltroPresupuesto(r.URL.Query())
	if filtro.AnoEje == "" && s.repo != nil {
		_, a, _ := s.repo.TieneDatosPresupuesto(ctx)
		filtro.AnoEje = a
	}

	res, err := s.repo.ConsultarPresupuesto(ctx, filtro, true)
	if err != nil {
		http.Error(w, "Error consultando datos para exportar PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	pdfBytes, err := presupuesto.GenerarPresupuestoPDF(res, filtro)
	if err != nil {
		log.Printf("[EXPORT ERROR] Error generando PDF de presupuesto: %v", err)
		http.Error(w, "Error generando PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	filename := fmt.Sprintf("presupuesto_mef_%s_%s.pdf", filtro.Agrupacion, time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Write(pdfBytes)
}
