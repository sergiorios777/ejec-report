package ingresos

import (
	"bytes"
	"testing"
)

func TestExportarEImportarIngresosRoundTrip(t *testing.T) {
	itemsOriginales := []*IngresoItem{
		{
			AnoEje:              "2026",
			Mes:                 1,
			TipoIngreso:         "A",
			Rubro:               "07",
			TipoRecurso:         "A",
			RecursoMEF:          "458",
			Origen:              "CUT",
			MontoAutorizado:     10000.0,
			MontoAcreditado:     10000.0,
			PorcentajeCorriente: 95.0,
			PorcentajeCapital:   5.0,
			PorcentajeDeuda:     0.0,
			MontoCorriente:      9500.0,
			MontoCapital:        500.0,
			MontoDeuda:          0.0,
			EsAjusteManual:      false,
			NombreCuenta:        "Cta Foncomun BN 00-111",
			EstaEmbargado:       true,
			EsProyectado:        false,
		},
		{
			AnoEje:              "2026",
			Mes:                 2,
			TipoIngreso:         "A",
			Rubro:               "18",
			TipoRecurso:         "H",
			RecursoMEF:          "",
			Origen:              "CUT",
			MontoAutorizado:     50000.0,
			MontoAcreditado:     50000.0,
			PorcentajeCorriente: 0.0,
			PorcentajeCapital:   100.0,
			PorcentajeDeuda:     0.0,
			MontoCorriente:      0.0,
			MontoCapital:        50000.0,
			MontoDeuda:          0.0,
			EsAjusteManual:      false,
			NombreCuenta:        "Cta Canon Minero",
			EstaEmbargado:       false,
			EsProyectado:        true,
		},
		{
			AnoEje:              "2026",
			Mes:                 3,
			TipoIngreso:         "A",
			Rubro:               "09",
			TipoRecurso:         "7",
			RecursoMEF:          "",
			Origen:              "BN",
			MontoAutorizado:     1000.0,
			MontoAcreditado:     1000.0,
			PorcentajeCorriente: 80.0,
			PorcentajeCapital:   10.0,
			PorcentajeDeuda:     10.0,
			MontoCorriente:      800.0,
			MontoCapital:        100.0,
			MontoDeuda:          100.0,
			EsAjusteManual:      true,
			NombreCuenta:        "Cta RDR Con Distribución Personalizada",
			EstaEmbargado:       false,
			EsProyectado:        false,
		},
	}

	var buf bytes.Buffer
	if err := ExportarIngresosExcel(itemsOriginales, "2026", &buf); err != nil {
		t.Fatalf("ExportarIngresosExcel falló: %v", err)
	}

	if buf.Len() == 0 {
		t.Fatalf("ExportarIngresosExcel generó un buffer vacío")
	}

	catMapa := map[string]string{
		"07_458": "A",
	}
	reglasMapa := map[string]*ReglaDistribucion{
		"07_A": {Rubro: "07", TipoRecurso: "A", PorcentajeCorriente: 95.0, PorcentajeCapital: 5.0, PorcentajeDeuda: 0.0},
		"18_H": {Rubro: "18", TipoRecurso: "H", PorcentajeCorriente: 0.0, PorcentajeCapital: 100.0, PorcentajeDeuda: 0.0},
		// Regla por defecto para 09_7 sería 100% Cte, pero el ítem 3 tiene 80/10/10 manual
		"09_7": {Rubro: "09", TipoRecurso: "7", PorcentajeCorriente: 100.0, PorcentajeCapital: 0.0, PorcentajeDeuda: 0.0},
	}

	itemsReimportados, err := ProcesarArchivoIngresos(&buf, "export_test.xlsx", catMapa, reglasMapa)
	if err != nil {
		t.Fatalf("ProcesarArchivoIngresos sobre archivo exportado falló: %v", err)
	}

	if len(itemsReimportados) != 3 {
		t.Fatalf("se esperaban 3 items reimportados, se obtuvieron %d", len(itemsReimportados))
	}

	// 1. Validar Item 1 (Embargado, Recurso MEF, Cuenta)
	it1 := itemsReimportados[0]
	if it1.RecursoMEF != "458" || it1.TipoRecurso != "A" {
		t.Errorf("it1 RecursoMEF/TR incorrecto: Rec=%q, TR=%q", it1.RecursoMEF, it1.TipoRecurso)
	}
	if it1.NombreCuenta != "Cta Foncomun BN 00-111" || !it1.EstaEmbargado || it1.EsProyectado {
		t.Errorf("it1 metadatos/banderas incorrectos: Cuenta=%q, Embargado=%v, Proyectado=%v", it1.NombreCuenta, it1.EstaEmbargado, it1.EsProyectado)
	}
	if it1.PorcentajeCorriente != 95.0 || it1.MontoCorriente != 9500.0 {
		t.Errorf("it1 distribución incorrecta: PctCte=%f, MontoCte=%f", it1.PorcentajeCorriente, it1.MontoCorriente)
	}

	// 2. Validar Item 2 (Proyectado, Sin Recurso MEF, Directo TR)
	it2 := itemsReimportados[1]
	if it2.RecursoMEF != "" || it2.TipoRecurso != "H" {
		t.Errorf("it2 RecursoMEF/TR incorrecto: Rec=%q, TR=%q", it2.RecursoMEF, it2.TipoRecurso)
	}
	if it2.NombreCuenta != "Cta Canon Minero" || it2.EstaEmbargado || !it2.EsProyectado {
		t.Errorf("it2 metadatos/banderas incorrectos: Cuenta=%q, Embargado=%v, Proyectado=%v", it2.NombreCuenta, it2.EstaEmbargado, it2.EsProyectado)
	}

	// 3. Validar Item 3 (Preservación de Ajuste Manual y Distribución Personalizada 80/10/10)
	it3 := itemsReimportados[2]
	if it3.NombreCuenta != "Cta RDR Con Distribución Personalizada" {
		t.Errorf("it3 NombreCuenta incorrecto: %q", it3.NombreCuenta)
	}
	if !it3.EsAjusteManual {
		t.Errorf("it3 se esperaba EsAjusteManual=true, obtuvo false")
	}
	if it3.PorcentajeCorriente != 80.0 || it3.PorcentajeCapital != 10.0 || it3.PorcentajeDeuda != 10.0 {
		t.Errorf("it3 porcentajes personalizados no se preservaron: Cte=%f, Cap=%f, Deuda=%f", it3.PorcentajeCorriente, it3.PorcentajeCapital, it3.PorcentajeDeuda)
	}
	if it3.MontoCorriente != 800.0 || it3.MontoCapital != 100.0 || it3.MontoDeuda != 100.0 {
		t.Errorf("it3 montos distribuidos no coinciden: Cte=%f, Cap=%f, Deuda=%f", it3.MontoCorriente, it3.MontoCapital, it3.MontoDeuda)
	}
}
