package db

import (
	"context"
	"path/filepath"
	"testing"

	"ejec-report/internal/certificados"
	"ejec-report/internal/ejecucionmensual"
	"ejec-report/internal/parser"
	"ejec-report/internal/presupuesto"
)

func TestObtenerReporteEjecucionMensual_MultiTRYFiltros(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test_em.db")
	conn, err := Conectar(dbPath)
	if err != nil {
		t.Fatalf("Conectar falló: %v", err)
	}
	defer conn.Close()

	repo := NewRepository(conn)

	// 1. Cargar Presupuesto con 2 proyectos y sus cadenas programáticas / finalidades
	err = repo.GuardarPresupuestoMEF(ctx, "2026", []*presupuesto.RegistroPresupuesto{
		{
			AnoEje:          "2026",
			CodPrograma:     "0148",
			DescPrograma:    "REDUCCION DE TIEMPO E INSEGURIDAD",
			CodTipoProd:     "2",
			CodProdProy:     "2435698",
			DescProdProy:    "MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA",
			CodActObra:      "4000084",
			DescActObra:     "MEJORAMIENTO DE VIA LOCAL",
			CodFinalidad:    "0215410",
			DescFinalidad:   "PAVIMENTACION DE CALLES",
			SecFunc:         "0018",
			Rubro:           "07",
			Generica:        "2.6",
			Clasificador:    "2.6.2.3.2.3",
			Certificado:     3355126.48,
			CompromisoAnual: 3355126.48,
		},
		{
			AnoEje:          "2026",
			CodPrograma:     "0148",
			DescPrograma:    "REDUCCION DE TIEMPO E INSEGURIDAD",
			CodTipoProd:     "2",
			CodProdProy:     "2435698",
			DescProdProy:    "MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA",
			CodActObra:      "6000002",
			DescActObra:     "SUPERVISION DE OBRA",
			CodFinalidad:    "0000099",
			DescFinalidad:   "SUPERVISION Y LIQUIDACION",
			SecFunc:         "0068",
			Rubro:           "07",
			Generica:        "2.6",
			Clasificador:    "2.6.8.1.4.3",
			Certificado:     197000.00,
			CompromisoAnual: 165600.00,
		},
		{
			AnoEje:          "2026",
			CodPrograma:     "0036",
			DescPrograma:    "GESTION INTEGRAL DE RESIDUOS",
			CodTipoProd:     "2",
			CodProdProy:     "2702354",
			DescProdProy:    "RENOVACION DE CENTRO DE GESTION",
			CodActObra:      "4000199",
			DescActObra:     "ADQUISICION DE EQUIPAMIENTO",
			CodFinalidad:    "0330101",
			DescFinalidad:   "EQUIPAMIENTO MUNICIPAL",
			SecFunc:         "0063",
			Rubro:           "07",
			Generica:        "2.6",
			Clasificador:    "2.6.2.3.6.5",
			Certificado:     115100.00,
			CompromisoAnual: 115100.00,
		},
	})
	if err != nil {
		t.Fatalf("GuardarPresupuestoMEF falló: %v", err)
	}

	// 2. Cargar Certificados MEF
	err = repo.GuardarCertificadosMEF(ctx, "2026", []*certificados.RegistroCertificadoMEF{
		{AnoEje: "2026", Certificado: 101, Secuencia: 1, Rubro: "07", SecFunc: "0018", Clasificador: "2.6.2.3.2.3", Generica: "2.6", Monto: 3355126.48, TipoCertificado: "Certificación"},
		{AnoEje: "2026", Certificado: 101, Secuencia: 2, Rubro: "07", SecFunc: "0018", Clasificador: "2.6.2.3.2.3", Generica: "2.6", Monto: 3355126.48, TipoCertificado: "Compromiso Anual"},
		{AnoEje: "2026", Certificado: 102, Secuencia: 1, Rubro: "07", SecFunc: "0068", Clasificador: "2.6.8.1.4.3", Generica: "2.6", Monto: 197000.00, TipoCertificado: "Certificación"},
		{AnoEje: "2026", Certificado: 102, Secuencia: 2, Rubro: "07", SecFunc: "0068", Clasificador: "2.6.8.1.4.3", Generica: "2.6", Monto: 165600.00, TipoCertificado: "Compromiso Anual"},
		{AnoEje: "2026", Certificado: 1253, Secuencia: 1, Rubro: "07", SecFunc: "0063", Clasificador: "2.6.2.3.6.5", Generica: "2.6", Monto: 115100.00, TipoCertificado: "Certificación"},
		{AnoEje: "2026", Certificado: 1253, Secuencia: 2, Rubro: "07", SecFunc: "0063", Clasificador: "2.6.2.3.6.5", Generica: "2.6", Monto: 115100.00, TipoCertificado: "Compromiso Anual"},
	})
	if err != nil {
		t.Fatalf("GuardarCertificadosMEF falló: %v", err)
	}

	// 3. Cargar resumen de Formato A con ejecución mensual (incluyendo partida multi-TR en 0063 y un registro VF en Dic)
	err = repo.GuardarResumen(ctx, &parser.ResumenSIAF{
		NombreArchivo: "FORMATO_A_TEST.xlsx",
		EjecucionMensualDetalle: []*parser.EjecucionMensualDetalleItem{
			// Proyecto 2435698: SF 0018 TR C (Feb + Nov AX, más Dic en VF)
			{AnoEje: "2026", Mes: 2, Rubro: "07", TipoRecurso: "C", SecFunc: "0018", Clasificador: "2.6.2.3.2.3", Generica: "2.6", ProdPry: "2435698", Fase: "D", Monto: 258060.30, GrupoEstado: "AX"},
			{AnoEje: "2026", Mes: 11, Rubro: "07", TipoRecurso: "C", SecFunc: "0018", Clasificador: "2.6.2.3.2.3", Generica: "2.6", ProdPry: "2435698", Fase: "D", Monto: 1758145.20, GrupoEstado: "AX"},
			{AnoEje: "2026", Mes: 12, Rubro: "07", TipoRecurso: "C", SecFunc: "0018", Clasificador: "2.6.2.3.2.3", Generica: "2.6", ProdPry: "2435698", Fase: "D", Monto: 50000.00, GrupoEstado: "VF"},
			// Proyecto 2435698: SF 0068 TR A (Nov AX)
			{AnoEje: "2026", Mes: 11, Rubro: "07", TipoRecurso: "A", SecFunc: "0068", Clasificador: "2.6.8.1.4.3", Generica: "2.6", ProdPry: "2435698", Fase: "D", Monto: 45218.50, GrupoEstado: "AX"},
			// Fase Girado en SF 0068
			{AnoEje: "2026", Mes: 11, Rubro: "07", TipoRecurso: "A", SecFunc: "0068", Clasificador: "2.6.8.1.4.3", Generica: "2.6", ProdPry: "2435698", Fase: "G", Monto: 40000.00, GrupoEstado: "AX"},

			// Proyecto 2702354: SF 0063 misma partida (07, 0063, 2.6.2.3.6.5) ejecutada en DOS TR (A y C)
			{AnoEje: "2026", Mes: 3, Rubro: "07", TipoRecurso: "A", SecFunc: "0063", Clasificador: "2.6.2.3.6.5", Generica: "2.6", ProdPry: "2702354", Fase: "D", Monto: 70000.00, GrupoEstado: "AX"},
			{AnoEje: "2026", Mes: 5, Rubro: "07", TipoRecurso: "C", SecFunc: "0063", Clasificador: "2.6.2.3.6.5", Generica: "2.6", ProdPry: "2702354", Fase: "D", Monto: 45100.00, GrupoEstado: "AX"},
		},
	})
	if err != nil {
		t.Fatalf("GuardarResumen falló: %v", err)
	}

	// Caso A: Filtrar Proyecto 2435698 con Solo Aprobados (solo_ax) -> debe coincidir exactamente con el ejemplo del usuario
	repProy, err := repo.ObtenerReporteEjecucionMensual(ctx, ejecucionmensual.FiltroEjecucionMensual{
		AnoEje:        "2026",
		Fase:          "D",
		AlcanceEstado: "solo_ax",
		ProdPry:       "2435698",
	})
	if err != nil {
		t.Fatalf("ObtenerReporteEjecucionMensual falló: %v", err)
	}
	if len(repProy.Grupos) != 1 {
		t.Fatalf("esperaba 1 grupo para proyecto 2435698, obtenido %d", len(repProy.Grupos))
	}
	g := repProy.Grupos[0]
	if g.Titulo != "PROYECTO: 2435698 MEJORAMIENTO DE LA CALLE AREQUIPA DE PUNCHANA" {
		t.Errorf("título inesperado: %q", g.Titulo)
	}
	if len(g.Filas) != 2 {
		t.Fatalf("esperaba 2 filas en proyecto 2435698, obtenido %d", len(g.Filas))
	}
	if g.Totales.Certificado != 3552126.48 || g.Totales.CompromisoAnual != 3520726.48 || g.Totales.TotalFase != 2061424.00 {
		t.Errorf("totales no coinciden con ejemplo: %+v", g.Totales)
	}
	if g.Totales.Meses[1] != 258060.30 || g.Totales.Meses[10] != 1803363.70 || g.Totales.Meses[11] != 0 {
		t.Errorf("meses en solo_ax inesperados: Feb=%.2f Nov=%.2f Dic=%.2f", g.Totales.Meses[1], g.Totales.Meses[10], g.Totales.Meses[11])
	}

	// Caso B: En modo prospectivo ("todos"), Diciembre debe incluir los 50,000.00 en VF
	repProsp, err := repo.ObtenerReporteEjecucionMensual(ctx, ejecucionmensual.FiltroEjecucionMensual{
		AnoEje:        "2026",
		Fase:          "D",
		AlcanceEstado: "todos",
		ProdPry:       "2435698",
	})
	if err != nil {
		t.Fatalf("consulta prospectiva falló: %v", err)
	}
	if repProsp.Grupos[0].Totales.Meses[11] != 50000.00 || repProsp.Grupos[0].Totales.TotalFase != 2111424.00 {
		t.Errorf("modo prospectivo debía sumar 50,000 en Dic; obtenido Dic=%.2f Total=%.2f",
			repProsp.Grupos[0].Totales.Meses[11], repProsp.Grupos[0].Totales.TotalFase)
	}

	// Caso C: Partida multi-TR en Proyecto 2702354 -> CE/CA solo en primera fila y sin duplicar en Totales
	repMulti, err := repo.ObtenerReporteEjecucionMensual(ctx, ejecucionmensual.FiltroEjecucionMensual{
		AnoEje:  "2026",
		Fase:    "D",
		ProdPry: "2702354",
	})
	if err != nil {
		t.Fatalf("consulta multi-TR falló: %v", err)
	}
	gm := repMulti.Grupos[0]
	if len(gm.Filas) != 2 {
		t.Fatalf("esperaba 2 filas (TR A y TR C), obtenido %d", len(gm.Filas))
	}
	if !gm.Filas[0].MostrarCECA || gm.Filas[0].Certificado != 115100.00 {
		t.Errorf("primera fila del grupo debía tener MostrarCECA=true y CE=115100: %+v", gm.Filas[0])
	}
	if gm.Filas[1].MostrarCECA || gm.Filas[1].Certificado != 0 || gm.Filas[1].CompromisoAnual != 0 {
		t.Errorf("segunda fila del grupo debía tener MostrarCECA=false y CE/CA=0: %+v", gm.Filas[1])
	}
	if gm.Totales.Certificado != 115100.00 || gm.Totales.CompromisoAnual != 115100.00 || gm.Totales.TotalFase != 115100.00 {
		t.Errorf("totales en partida multi-TR no deben duplicar CE/CA: %+v", gm.Totales)
	}

	// Caso D: Filtrar por Finalidad ("0000099") y Fase Girado ("G")
	repFinGir, err := repo.ObtenerReporteEjecucionMensual(ctx, ejecucionmensual.FiltroEjecucionMensual{
		AnoEje:    "2026",
		Fase:      "G",
		Finalidad: "0000099",
	})
	if err != nil {
		t.Fatalf("consulta por finalidad y fase G falló: %v", err)
	}
	if len(repFinGir.Grupos) != 1 || len(repFinGir.Grupos[0].Filas) != 1 {
		t.Fatalf("esperaba 1 grupo y 1 fila al filtrar por finalidad 0000099, obtenido %+v", repFinGir.Grupos)
	}
	if repFinGir.Grupos[0].Filas[0].SecFunc != "0068" || repFinGir.Grupos[0].Totales.TotalFase != 40000.00 {
		t.Errorf("resultado inesperado en fase G + finalidad: %+v", repFinGir.Grupos[0].Filas[0])
	}
}
