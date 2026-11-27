package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"ejec-report/internal/ingresos"
)

func (s *Server) handleIngresosIndex(w http.ResponseWriter, r *http.Request) {
	fuenteActiva := "propia"
	if s.repo != nil {
		fuenteActiva = s.repo.ObtenerFuentePredeterminadaIngresos(r.Context())
	}
	data := map[string]interface{}{
		"ModuloActivo": "ingresos",
		"FuenteActiva": fuenteActiva,
	}
	if err := s.tmpl.ExecuteTemplate(w, "ingresos.html", data); err != nil {
		log.Printf("[SERVER ERROR] Error al renderizar ingresos.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleIngresosUpload(w http.ResponseWriter, r *http.Request) {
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

	modo := r.FormValue("modo")
	if modo == "" {
		modo = "reemplazar"
	}

	file, header, err := r.FormFile("archivo")
	if err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			Por favor selecciona un archivo .xlsx o .ods de ingresos.
		</div>`)
		return
	}
	defer file.Close()

	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	_, catMapa, err := s.repo.ObtenerCatalogoRecursos(ctx)
	if err != nil {
		log.Printf("[DB ERROR] Error obteniendo catálogo MEF: %v", err)
	}

	_, reglasMapa, err := s.repo.ObtenerReglasDistribucion(ctx)
	if err != nil {
		log.Printf("[DB ERROR] Error obteniendo reglas de distribución: %v", err)
	}

	rawBytes, err := io.ReadAll(file)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al leer archivo:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	items, err := ingresos.ProcesarArchivoIngresos(bytes.NewReader(rawBytes), header.Filename, catMapa, reglasMapa)
	if err != nil {
		log.Printf("[UPLOAD ERROR] Error procesando archivo de ingresos: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al procesar archivo:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	guardados, err := s.repo.GuardarOReemplazarIngresos(ctx, items, modo)
	if err != nil {
		log.Printf("[DB ERROR] Error al guardar ingresos en SQLite: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al persistir en base de datos:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	moduloLog := "ingresos_modelo"
	etiquetaFuente := "Propia"
	if len(items) > 0 && items[0].Fuente == "formato_b" {
		moduloLog = "ingresos_formato_b"
		etiquetaFuente = "Formato B (SIAF)"
		if movsLibro, errMovs := ingresos.ExtraerMovimientosFormatoB(bytes.NewReader(rawBytes)); errMovs == nil && len(movsLibro) > 0 {
			_, _ = s.repo.GuardarMovimientosLibroFormatoB(ctx, movsLibro, modo)
		}
	}
	_ = s.repo.RegistrarCarga(ctx, moduloLog, header.Filename, guardados, "OK", "")

	totalAcred := 0.0
	for _, it := range items {
		totalAcred += it.MontoAcreditado
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `<div style="background:#ecfdf5;border:1px solid #6ee7b7;color:#065f46;padding:1rem;border-radius:8px;display:flex;justify-content:space-between;align-items:center;">
		<div>
			<strong style="font-size:1rem;">✓ Archivo '%s' procesado con éxito (Fuente: %s)</strong>
			<p style="margin:0.25rem 0 0 0;font-size:0.875rem;">Se procesaron <strong>%d</strong> registros (%d guardados/actualizados bajo modo <em>%s</em>). Monto total: <strong>S/. %s</strong></p>
		</div>
		<button type="button" onclick="this.parentElement.remove()" style="background:none;border:none;color:#065f46;font-size:1.2rem;cursor:pointer;padding:0;">✕</button>
	</div>`, template.HTMLEscapeString(header.Filename), etiquetaFuente, len(items), guardados, modo, FormatoMoneda(totalAcred))
}

func (s *Server) handleIngresosUploadFormatoB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(100 << 20); err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al recibir archivo Formato B:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	modo := r.FormValue("modo")
	if modo == "" {
		modo = "reemplazar"
	}

	file, header, err := r.FormFile("archivo")
	if err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			Por favor selecciona un archivo .xlsx del Formato B del SIAF.
		</div>`)
		return
	}
	defer file.Close()

	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	_, reglasMapa, err := s.repo.ObtenerReglasDistribucion(ctx)
	if err != nil {
		log.Printf("[DB ERROR] Error obteniendo reglas de distribución para Formato B: %v", err)
	}

	rawBytes, err := io.ReadAll(file)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al leer archivo Formato B:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	items, err := ingresos.ProcesarArchivoFormatoB(bytes.NewReader(rawBytes), reglasMapa)
	if err != nil {
		log.Printf("[UPLOAD ERROR] Error procesando Formato B SIAF: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al procesar Formato B del SIAF:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	guardados, err := s.repo.GuardarOReemplazarIngresos(ctx, items, modo)
	if err != nil {
		log.Printf("[DB ERROR] Error al guardar ingresos Formato B en SQLite: %v", err)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `<div style="background:#fee2e2;border:1px solid #f87171;color:#b91c1c;padding:1rem;border-radius:8px;">
			<strong>Error al persistir Formato B en base de datos:</strong> %s
		</div>`, template.HTMLEscapeString(err.Error()))
		return
	}

	if movsLibro, errMovs := ingresos.ExtraerMovimientosFormatoB(bytes.NewReader(rawBytes)); errMovs == nil && len(movsLibro) > 0 {
		if _, errSave := s.repo.GuardarMovimientosLibroFormatoB(ctx, movsLibro, modo); errSave != nil {
			log.Printf("[DB ERROR] Error guardando movimientos Formato B en Libro Auxiliar: %v", errSave)
		}
	}

	_ = s.repo.RegistrarCarga(ctx, "ingresos_formato_b", header.Filename, guardados, "OK", "")

	totalRecaudado := 0.0
	cuentasUnicas := make(map[string]struct{})
	for _, it := range items {
		totalRecaudado += it.MontoAcreditado
		if cta := it.CodigoCuentaSIAF(); cta != "" {
			cuentasUnicas[cta] = struct{}{}
		}
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `<div style="background:#ecfdf5;border:1px solid #6ee7b7;color:#065f46;padding:1rem;border-radius:8px;display:flex;justify-content:space-between;align-items:center;">
		<div>
			<strong style="font-size:1rem;">✓ Formato B SIAF '%s' procesado con éxito</strong>
			<p style="margin:0.25rem 0 0 0;font-size:0.875rem;">Se consolidaron <strong>%d</strong> registros mensuales (%d guardados/actualizados en fuente <em>Formato B</em>, %d cuentas SIAF identificadas). Total Recaudado (Fase R): <strong>S/. %s</strong></p>
		</div>
		<button type="button" onclick="this.parentElement.remove()" style="background:none;border:none;color:#065f46;font-size:1.2rem;cursor:pointer;padding:0;">✕</button>
	</div>`, template.HTMLEscapeString(header.Filename), len(items), guardados, len(cuentasUnicas), FormatoMoneda(totalRecaudado))
}

func (s *Server) resolverFuenteIngresos(r *http.Request) string {
	fuente := strings.TrimSpace(r.URL.Query().Get("fuente"))
	if fuente == "" && s.repo != nil {
		return s.repo.ObtenerFuentePredeterminadaIngresos(r.Context())
	}
	return ingresos.NormalizarFuente(fuente)
}

func (s *Server) handleIngresosMatriz(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ano := r.URL.Query().Get("ano")
	if ano == "" {
		ano = r.URL.Query().Get("anoEje")
	}
	rubro := r.URL.Query().Get("rubro")
	fuente := s.resolverFuenteIngresos(r)
	alcance := strings.TrimSpace(r.URL.Query().Get("alcanceEstado"))

	matriz, err := s.repo.ConsultarMatrizIngresos(r.Context(), ano, rubro, fuente, alcance)
	if err != nil {
		log.Printf("[SERVER ERROR] Error consultando matriz de ingresos: %v", err)
		http.Error(w, "Error consultando matriz: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "ingresos_matriz.html", matriz); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando ingresos_matriz.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleIngresosGraficoDatos(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ano := r.URL.Query().Get("ano")
	if ano == "" {
		ano = r.URL.Query().Get("anoEje")
	}
	rubro := r.URL.Query().Get("rubro")
	tr := r.URL.Query().Get("tr")
	fuente := s.resolverFuenteIngresos(r)
	alcance := strings.TrimSpace(r.URL.Query().Get("alcanceEstado"))

	datos, err := s.repo.ConsultarDatosGrafico(r.Context(), ano, rubro, tr, fuente, alcance)
	if err != nil {
		log.Printf("[SERVER ERROR] Error consultando datos para gráfico: %v", err)
		http.Error(w, "Error consultando gráfico: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(datos); err != nil {
		log.Printf("[JSON ERROR] Error serializando gráfico: %v", err)
	}
}

func (s *Server) handleIngresosTabla(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	q := r.URL.Query()
	pagina, _ := strconv.Atoi(q.Get("page"))
	if pagina < 1 {
		pagina = 1
	}

	mes, _ := strconv.Atoi(q.Get("mes"))
	fuente := s.resolverFuenteIngresos(r)

	filtro := ingresos.FiltroIngresos{
		AnoEje:        q.Get("anoEje"),
		Mes:           mes,
		Rubro:         q.Get("rubro"),
		TipoRecurso:   q.Get("tipoRecurso"),
		TipoIngreso:   q.Get("tipoIngreso"),
		Origen:        q.Get("origen"),
		Fuente:        fuente,
		AlcanceEstado: q.Get("alcanceEstado"),
		EstaEmbargado: q.Get("estaEmbargado"),
		EsProyectado:  q.Get("esProyectado"),
		Busqueda:      q.Get("busqueda"),
		Pagina:        pagina,
		PorPagina:     100,
	}

	res, err := s.repo.ConsultarIngresosPaginados(r.Context(), filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error consultando tabla de ingresos: %v", err)
		http.Error(w, "Error consultando tabla: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "ingresos_tabla.html", res); err != nil {
		log.Printf("[RENDER ERROR] Error renderizando ingresos_tabla.html: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleIngresosNuevo(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	anoEje := strings.TrimSpace(q.Get("anoEje"))
	if anoEje == "" || anoEje == "todos" {
		anoEje = "2026"
	}

	mes, _ := strconv.Atoi(q.Get("mes"))
	if mes < 1 || mes > 12 {
		mes = 1
	}

	rubro := strings.TrimSpace(q.Get("rubro"))
	if rubro == "" || rubro == "todos" {
		rubro = "07"
	} else {
		rubro = ingresos.NormalizarRubro(rubro)
	}

	tr := strings.ToUpper(strings.TrimSpace(q.Get("tipoRecurso")))
	if tr == "" || tr == "TODOS" {
		tr = "A"
	}

	tipoIng := strings.ToUpper(strings.TrimSpace(q.Get("tipoIngreso")))
	if tipoIng != "A" && tipoIng != "I" && tipoIng != "S" {
		tipoIng = "A"
	}

	origen := strings.ToUpper(strings.TrimSpace(q.Get("origen")))
	if origen != "CUT" && origen != "BN" && origen != "BP" {
		origen = "CUT"
	}

	fuente := ingresos.NormalizarFuente(q.Get("fuente"))

	pctCte := 95.0
	pctCap := 5.0
	pctDeuda := 0.0
	if s.repo != nil {
		if _, reglasMapa, err := s.repo.ObtenerReglasDistribucion(r.Context()); err == nil {
			if reg, ok := reglasMapa[fmt.Sprintf("%s_%s", rubro, tr)]; ok && reg != nil {
				pctCte = reg.PorcentajeCorriente
				pctCap = reg.PorcentajeCapital
				pctDeuda = reg.PorcentajeDeuda
			}
		}
	}

	defaultItem := &ingresos.IngresoItem{
		ID:                  0,
		AnoEje:              anoEje,
		Mes:                 mes,
		TipoIngreso:         tipoIng,
		Rubro:               rubro,
		TipoRecurso:         tr,
		Origen:              origen,
		Fuente:              fuente,
		PorcentajeCorriente: pctCte,
		PorcentajeCapital:   pctCap,
		PorcentajeDeuda:     pctDeuda,
	}

	data := map[string]interface{}{
		"Item": defaultItem,
	}
	if err := s.tmpl.ExecuteTemplate(w, "ingresos_modal.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleIngresosEditar(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	it, err := s.repo.ObtenerIngresoPorID(r.Context(), id)
	if err != nil {
		http.Error(w, "Registro no encontrado: "+err.Error(), http.StatusNotFound)
		return
	}

	data := map[string]interface{}{
		"Item": it,
	}
	if err := s.tmpl.ExecuteTemplate(w, "ingresos_modal.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleIngresosGuardar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario inválido", http.StatusBadRequest)
		return
	}

	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	mes, _ := strconv.Atoi(r.FormValue("mes"))
	if mes < 1 || mes > 12 {
		mes = 1
	}

	pctCte, _ := strconv.ParseFloat(r.FormValue("porcentajeCorriente"), 64)
	pctCap, _ := strconv.ParseFloat(r.FormValue("porcentajeCapital"), 64)
	pctDeuda, _ := strconv.ParseFloat(r.FormValue("porcentajeDeuda"), 64)
	mAut, _ := strconv.ParseFloat(r.FormValue("montoAutorizado"), 64)
	mAcred, _ := strconv.ParseFloat(r.FormValue("montoAcreditado"), 64)
	mCte, _ := strconv.ParseFloat(r.FormValue("montoCorriente"), 64)
	mCap, _ := strconv.ParseFloat(r.FormValue("montoCapital"), 64)
	mDeuda, _ := strconv.ParseFloat(r.FormValue("montoDeuda"), 64)

	rawEmbargado := r.FormValue("estaEmbargado")
	estaEmbargado := rawEmbargado == "1" || rawEmbargado == "true" || rawEmbargado == "on"

	rawProyectado := r.FormValue("esProyectado")
	esProyectado := rawProyectado == "1" || rawProyectado == "true" || rawProyectado == "on"

	fuente := ingresos.NormalizarFuente(r.FormValue("fuente"))

	it := &ingresos.IngresoItem{
		ID:                  id,
		AnoEje:              strings.TrimSpace(r.FormValue("anoEje")),
		Mes:                 mes,
		TipoIngreso:         ingresos.NormalizarTipoIngreso(r.FormValue("tipoIngreso")),
		Rubro:               ingresos.NormalizarRubro(r.FormValue("rubro")),
		TipoRecurso:         strings.ToUpper(strings.TrimSpace(r.FormValue("tipoRecurso"))),
		RecursoMEF:          strings.TrimSpace(r.FormValue("recursoMEF")),
		Origen:              ingresos.NormalizarOrigen(r.FormValue("origen")),
		Fuente:              fuente,
		AnoCta:              strings.TrimSpace(r.FormValue("anoCta")),
		Bnc:                 strings.TrimSpace(r.FormValue("bnc")),
		Cta:                 strings.TrimSpace(r.FormValue("cta")),
		MontoAutorizado:     mAut,
		MontoAcreditado:     mAcred,
		PorcentajeCorriente: pctCte,
		PorcentajeCapital:   pctCap,
		PorcentajeDeuda:     pctDeuda,
		MontoCorriente:      mCte,
		MontoCapital:        mCap,
		MontoDeuda:          mDeuda,
		EsAjusteManual:      r.FormValue("esAjusteManual") == "1",
		NombreCuenta:        strings.TrimSpace(r.FormValue("nombreCuenta")),
		EstaEmbargado:       estaEmbargado,
		EsProyectado:        esProyectado,
	}

	if err := s.repo.GuardarIngresoManual(r.Context(), it); err != nil {
		log.Printf("[DB ERROR] Error guardando ingreso manual: %v", err)
		http.Error(w, "Error guardando ingreso: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Devolver la tabla actualizada
	res, _ := s.repo.ConsultarIngresosPaginados(r.Context(), ingresos.FiltroIngresos{
		AnoEje:    it.AnoEje,
		Fuente:    it.Fuente,
		Pagina:    1,
		PorPagina: 100,
	})
	_ = s.tmpl.ExecuteTemplate(w, "ingresos_tabla.html", res)
}

func (s *Server) handleIngresosEliminar(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	fuente := "propia"
	if prev, err := s.repo.ObtenerIngresoPorID(r.Context(), id); err == nil && prev != nil {
		fuente = prev.Fuente
	}

	if err := s.repo.EliminarIngreso(r.Context(), id); err != nil {
		log.Printf("[DB ERROR] Error eliminando ingreso %d: %v", id, err)
		http.Error(w, "Error eliminando ingreso: "+err.Error(), http.StatusInternalServerError)
		return
	}

	res, _ := s.repo.ConsultarIngresosPaginados(r.Context(), ingresos.FiltroIngresos{
		Fuente:    fuente,
		Pagina:    1,
		PorPagina: 100,
	})
	_ = s.tmpl.ExecuteTemplate(w, "ingresos_tabla.html", res)
}

func (s *Server) handleIngresosReglas(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err == nil {
			pctCte, _ := strconv.ParseFloat(r.FormValue("porcentajeCorriente"), 64)
			pctCap, _ := strconv.ParseFloat(r.FormValue("porcentajeCapital"), 64)
			pctDeuda, _ := strconv.ParseFloat(r.FormValue("porcentajeDeuda"), 64)
			regla := &ingresos.ReglaDistribucion{
				Rubro:               ingresos.NormalizarRubro(r.FormValue("rubro")),
				TipoRecurso:         strings.ToUpper(strings.TrimSpace(r.FormValue("tipoRecurso"))),
				PorcentajeCorriente: pctCte,
				PorcentajeCapital:   pctCap,
				PorcentajeDeuda:     pctDeuda,
				Descripcion:         strings.TrimSpace(r.FormValue("descripcion")),
			}
			if err := s.repo.GuardarReglaDistribucion(r.Context(), regla); err != nil {
				log.Printf("[DB ERROR] Error guardando regla de distribución: %v", err)
			}
		}
	}

	reglas, _, err := s.repo.ObtenerReglasDistribucion(r.Context())
	if err != nil {
		http.Error(w, "Error obteniendo reglas: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Reglas": reglas,
	}
	if err := s.tmpl.ExecuteTemplate(w, "ingresos_reglas_modal.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleIngresosRecalcular(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario inválido", http.StatusBadRequest)
		return
	}

	rawRubro := strings.TrimSpace(r.FormValue("rubro"))
	rawTR := strings.TrimSpace(r.FormValue("tipoRecurso"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if rawRubro == "" || rawTR == "" {
		fmt.Fprintf(w, `<div style="background: #fffbeb; border: 1px solid #fde68a; color: #92400e; padding: 0.75rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; font-size: 0.88rem;">
			<span>⚠️ Debe ingresar tanto el <strong>Rubro</strong> como el <strong>Tipo de Recurso (TR)</strong> en el bloque de filtros para recalcular.</span>
			<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#92400e; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
		</div>`)
		return
	}

	rubro := ingresos.NormalizarRubro(rawRubro)
	tr := strings.ToUpper(rawTR)

	_, reglasMapa, err := s.repo.ObtenerReglasDistribucion(r.Context())
	if err != nil {
		log.Printf("[DB ERROR] Error obteniendo reglas de distribución para recálculo: %v", err)
		fmt.Fprintf(w, `<div style="background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; padding: 0.75rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; font-size: 0.88rem;">
			<span>❌ Error consultando las reglas de distribución: %s</span>
			<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#991b1b; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
		</div>`, err.Error())
		return
	}

	clave := fmt.Sprintf("%s_%s", rubro, tr)
	regla := reglasMapa[clave]
	if regla == nil {
		// Intentar búsqueda directa sin normalizar por si existiera con otro formato
		regla = reglasMapa[fmt.Sprintf("%s_%s", strings.ToUpper(rawRubro), tr)]
	}

	if regla == nil {
		fmt.Fprintf(w, `<div style="background: #fffbeb; border: 1px solid #f59e0b; color: #92400e; padding: 0.75rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; font-size: 0.88rem;">
			<span>⚠️ No hay porcentajes de distribución definidos para el Rubro <strong>%s</strong> y Tipo de Recurso <strong>%s</strong>. Por favor, especifíquelos primero en el botón <strong>"⚙️ Porcentajes Distribución"</strong>.</span>
			<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#92400e; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
		</div>`, rubro, tr)
		return
	}

	mes, _ := strconv.Atoi(r.FormValue("mes"))
	fuente := strings.ToLower(strings.TrimSpace(r.FormValue("fuente")))
	if fuente == "" {
		fuente = s.resolverFuenteIngresos(r)
	}

	filtro := ingresos.FiltroIngresos{
		AnoEje:        strings.TrimSpace(r.FormValue("anoEje")),
		Mes:           mes,
		Rubro:         rubro,
		TipoRecurso:   tr,
		TipoIngreso:   strings.TrimSpace(r.FormValue("tipoIngreso")),
		Origen:        strings.TrimSpace(r.FormValue("origen")),
		Fuente:        fuente,
		EstaEmbargado: strings.TrimSpace(r.FormValue("estaEmbargado")),
		Busqueda:      strings.TrimSpace(r.FormValue("busqueda")),
	}

	actualizados, err := s.repo.RecalcularDistribucionIngresos(r.Context(), filtro, regla)
	if err != nil {
		log.Printf("[DB ERROR] Error recalculando distribución de ingresos: %v", err)
		fmt.Fprintf(w, `<div style="background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; padding: 0.75rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; font-size: 0.88rem;">
			<span>❌ Error al recalcular los montos de ingresos: %s</span>
			<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#991b1b; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
		</div>`, err.Error())
		return
	}

	if actualizados == 0 {
		fmt.Fprintf(w, `<div style="background: #f0f9ff; border: 1px solid #bae6fd; color: #0369a1; padding: 0.75rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; font-size: 0.88rem;">
			<span>ℹ️ No se encontraron registros de tipo <strong>A - Asignación</strong> o <strong>I - Interés</strong> para el Rubro <strong>%s</strong> y TR <strong>%s</strong> con los filtros actuales (el tipo <em>S - Saldo de balance</em> no se afecta).</span>
			<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#0369a1; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
		</div>`, rubro, tr)
		return
	}

	w.Header().Set("HX-Trigger", "reloadTabla")
	fmt.Fprintf(w, `<div style="background: #f0fdf4; border: 1px solid #86efac; color: #166534; padding: 0.75rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; font-size: 0.88rem;">
		<span>✅ Se recalcularon <strong>%d</strong> registro(s) del Rubro <strong>%s</strong> - TR <strong>%s</strong> (solo tipos <strong>A - Asignación</strong> e <strong>I - Interés</strong>; <em>S - Saldo de balance</em> intacto) aplicando: <strong>%.2f%% Corriente / %.2f%% Capital / %.2f%% Deuda</strong>.</span>
		<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#166534; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
	</div>`, actualizados, rubro, tr, regla.PorcentajeCorriente, regla.PorcentajeCapital, regla.PorcentajeDeuda)
}

func (s *Server) handleIngresosExportar(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	q := r.URL.Query()
	mes, _ := strconv.Atoi(q.Get("mes"))
	fuente := s.resolverFuenteIngresos(r)

	anoEje := strings.TrimSpace(q.Get("anoEje"))
	if anoEje == "" || anoEje == "todos" {
		anoEje = "2026"
	}

	filtro := ingresos.FiltroIngresos{
		AnoEje:        q.Get("anoEje"),
		Mes:           mes,
		Rubro:         q.Get("rubro"),
		TipoRecurso:   q.Get("tipoRecurso"),
		TipoIngreso:   q.Get("tipoIngreso"),
		Origen:        q.Get("origen"),
		Fuente:        fuente,
		AlcanceEstado: q.Get("alcanceEstado"),
		EstaEmbargado: q.Get("estaEmbargado"),
		EsProyectado:  q.Get("esProyectado"),
		Busqueda:      q.Get("busqueda"),
	}

	items, err := s.repo.ConsultarIngresosParaExportar(r.Context(), filtro)
	if err != nil {
		log.Printf("[SERVER ERROR] Error consultando ingresos para exportar: %v", err)
		http.Error(w, "Error consultando ingresos: "+err.Error(), http.StatusInternalServerError)
		return
	}

	nombreArchivo := fmt.Sprintf("Ingresos_Municipales_%s.xlsx", anoEje)
	if fuente == "formato_b" {
		nombreArchivo = fmt.Sprintf("Ingresos_Municipales_FormatoB_%s.xlsx", anoEje)
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", nombreArchivo))

	if err := ingresos.ExportarIngresosExcel(items, anoEje, w); err != nil {
		log.Printf("[SERVER ERROR] Error exportando archivo Excel de ingresos: %v", err)
	}
}

func (s *Server) handleIngresosMigrarBNCUT(w http.ResponseWriter, r *http.Request) {
	if s.repo == nil {
		http.Error(w, "Repositorio no inicializado", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()

	if r.Method == http.MethodGet {
		q := r.URL.Query()
		anoEje := strings.TrimSpace(q.Get("anoEje"))
		if anoEje == "" {
			anoEje = strings.TrimSpace(q.Get("ano"))
		}
		modo := ingresos.NormalizarModoMigracionBNCUT(strings.TrimSpace(q.Get("modoMigracion")))
		rawCeros := strings.ToLower(strings.TrimSpace(q.Get("incluirCeros")))
		// Por defecto se generan las 4 filas (BN-A, BN-I, CUT-A, CUT-I) cuando tienen monto != 0,
		// salvo que el usuario marque explícitamente incluir también las filas en S/. 0.00.
		incluirCeros := rawCeros == "1" || rawCeros == "true" || rawCeros == "on"

		preview, err := s.repo.PrevisualizarMigracionIngresosBNCUT(ctx, anoEje, modo, incluirCeros)
		if err != nil {
			log.Printf("[SERVER ERROR] Error previsualizando migración BN/CUT: %v", err)
			http.Error(w, "Error generando vista previa de migración: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := s.tmpl.ExecuteTemplate(w, "ingresos_migrar_bncut_modal.html", preview); err != nil {
			log.Printf("[RENDER ERROR] Error renderizando ingresos_migrar_bncut_modal.html: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Formulario inválido", http.StatusBadRequest)
			return
		}
		anoEje := strings.TrimSpace(r.FormValue("anoEje"))
		modo := ingresos.NormalizarModoMigracionBNCUT(strings.TrimSpace(r.FormValue("modoMigracion")))
		rawCeros := strings.ToLower(strings.TrimSpace(r.FormValue("incluirCeros")))
		incluirCeros := rawCeros == "1" || rawCeros == "true" || rawCeros == "on"

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		res, err := s.repo.EjecutarMigracionIngresosBNCUT(ctx, anoEje, modo, incluirCeros)
		if err != nil {
			log.Printf("[DB ERROR] Error ejecutando migración BN/CUT: %v", err)
			fmt.Fprintf(w, `<div style="background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; padding: 0.75rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; font-size: 0.88rem;">
				<span>❌ <strong>No se pudo completar la migración:</strong> %s</span>
				<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#991b1b; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
			</div>`, template.HTMLEscapeString(err.Error()))
			return
		}

		_ = s.repo.RegistrarCarga(ctx, "ingresos_migracion_bncut", fmt.Sprintf("EEE_BN_y_Techos_CUT_%s", res.Preview.AnoEje), res.RegistrosInsertados, "OK", "")

		w.Header().Set("HX-Trigger", "migracionBNCUTCompletada")
		fmt.Fprintf(w, `<div style="background: #f0fdf4; border: 1px solid #86efac; color: #166534; padding: 0.85rem 1rem; border-radius: 8px; margin-bottom: 1rem; display: flex; justify-content: space-between; align-items: center; gap: 0.75rem; font-size: 0.86rem;">
			<div>
				<strong>✅ Migración consolidada BN / CUT completada (Año %s · Fuente: Propia · TR 7)</strong>
				<div style="margin-top: 0.2rem; color: #14532d;">
					Se insertaron <strong>%d</strong> registro(s) mensuales para RB <strong>08</strong> (%d meses) y RB <strong>09</strong> (%d meses), reemplazando <strong>%d</strong> registro(s) previos (tipos A/I).
					Total acreditado migrado: <strong>S/. %s</strong> (BN Otros: S/. %s · BN Int.: S/. %s · CUT Otros: S/. %s · CUT Int.: S/. %s).
					Saldos de balance (S) preservados: <strong>%d</strong>.
				</div>
			</div>
			<button type="button" onclick="this.parentElement.remove()" style="background:transparent; border:none; color:#166534; font-weight:700; cursor:pointer; padding:0 0.25rem;">✕</button>
		</div>`,
			template.HTMLEscapeString(res.Preview.AnoEje),
			res.RegistrosInsertados,
			res.Preview.MesesConDatos08,
			res.Preview.MesesConDatos09,
			res.RegistrosEliminados,
			FormatoMoneda(res.Preview.TotalGeneralTR7),
			FormatoMoneda(res.Preview.TotalBNAsignacion),
			FormatoMoneda(res.Preview.TotalBNInteres),
			FormatoMoneda(res.Preview.TotalCUTAsignacion),
			FormatoMoneda(res.Preview.TotalCUTInteres),
			res.Preview.SaldosBalancePreservados,
		)
		return
	}

	http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
}
