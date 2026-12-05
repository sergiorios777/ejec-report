package db

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "modernc.org/sqlite"
)

// DB envuelve la conexión a la base de datos SQLite
type DB struct {
	*sql.DB
}

// Conectar abre o crea la base de datos SQLite y aplica pragmas de rendimiento y migraciones
func Conectar(ruta string) (*DB, error) {
	dsn := fmt.Sprintf("%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)", ruta)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("error al abrir base de datos SQLite: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("error al verificar conexión SQLite: %w", err)
	}

	// SQLite funciona de forma óptima con 1 conexión concurrente de escritura
	sqlDB.SetMaxOpenConns(1)

	db := &DB{sqlDB}
	if err := db.migrar(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("error al ejecutar migraciones en SQLite: %w", err)
	}

	log.Printf("[DB] Base de datos SQLite inicializada en: %s", ruta)
	return db, nil
}

func (db *DB) migrar() error {
	schema := `
	CREATE TABLE IF NOT EXISTS metadatos (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		nombre_archivo TEXT NOT NULL,
		fecha_importacion DATETIME DEFAULT CURRENT_TIMESTAMP,
		total_filas_leidas INTEGER NOT NULL DEFAULT 0,
		filas_descartadas_dr INTEGER NOT NULL DEFAULT 0,
		con_estado_v INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS operaciones (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		expediente TEXT NOT NULL,
		rubro TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		generica TEXT NOT NULL,
		compromiso REAL NOT NULL DEFAULT 0,
		devengado REAL NOT NULL DEFAULT 0,
		girado REAL NOT NULL DEFAULT 0,
		pagado REAL NOT NULL DEFAULT 0,
		saldo_comp_dev REAL NOT NULL DEFAULT 0,
		saldo_dev_gir REAL NOT NULL DEFAULT 0,
		tiene_diferencia_comp_dev INTEGER NOT NULL DEFAULT 0,
		tiene_diferencia_dev_gir INTEGER NOT NULL DEFAULT 0,
		compromiso_ax REAL NOT NULL DEFAULT 0,
		devengado_ax REAL NOT NULL DEFAULT 0,
		girado_ax REAL NOT NULL DEFAULT 0,
		pagado_ax REAL NOT NULL DEFAULT 0,
		saldo_comp_dev_ax REAL NOT NULL DEFAULT 0,
		saldo_dev_gir_ax REAL NOT NULL DEFAULT 0,
		tiene_diferencia_comp_dev_ax INTEGER NOT NULL DEFAULT 0,
		tiene_diferencia_dev_gir_ax INTEGER NOT NULL DEFAULT 0,
		tiene_estado_v INTEGER NOT NULL DEFAULT 0,
		estado_vf TEXT NOT NULL DEFAULT ''
	);

	CREATE INDEX IF NOT EXISTS idx_operaciones_exp ON operaciones(expediente);
	CREATE INDEX IF NOT EXISTS idx_operaciones_rubro ON operaciones(rubro);
	CREATE INDEX IF NOT EXISTS idx_operaciones_tr ON operaciones(tipo_recurso);
	CREATE INDEX IF NOT EXISTS idx_operaciones_generica ON operaciones(generica);
	CREATE INDEX IF NOT EXISTS idx_operaciones_saldos ON operaciones(tiene_diferencia_comp_dev, tiene_diferencia_dev_gir);
	CREATE INDEX IF NOT EXISTS idx_operaciones_v ON operaciones(tiene_estado_v);

	CREATE TABLE IF NOT EXISTS operaciones_detalle (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		expediente TEXT NOT NULL,
		rubro TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		generica TEXT NOT NULL,
		clasificador TEXT NOT NULL,
		sec_func TEXT NOT NULL,
		certificado INTEGER NOT NULL DEFAULT 0,
		secuencia_cert INTEGER NOT NULL DEFAULT 0,
		tipo_operacion TEXT NOT NULL DEFAULT '',
		ruc_proveedor TEXT NOT NULL DEFAULT '',
		nombre_proveedor TEXT NOT NULL DEFAULT '',
		prod_pry TEXT NOT NULL DEFAULT '',
		fecha_aprobacion TEXT NOT NULL DEFAULT '',
		monto REAL NOT NULL DEFAULT 0,
		compromiso REAL NOT NULL DEFAULT 0,
		devengado REAL NOT NULL DEFAULT 0,
		girado REAL NOT NULL DEFAULT 0,
		saldo_comp_dev REAL NOT NULL DEFAULT 0,
		saldo_dev_gir REAL NOT NULL DEFAULT 0,
		tiene_diferencia_comp_dev INTEGER NOT NULL DEFAULT 0,
		tiene_diferencia_dev_gir INTEGER NOT NULL DEFAULT 0,
		compromiso_ax REAL NOT NULL DEFAULT 0,
		devengado_ax REAL NOT NULL DEFAULT 0,
		girado_ax REAL NOT NULL DEFAULT 0,
		saldo_comp_dev_ax REAL NOT NULL DEFAULT 0,
		saldo_dev_gir_ax REAL NOT NULL DEFAULT 0,
		tiene_diferencia_comp_dev_ax INTEGER NOT NULL DEFAULT 0,
		tiene_diferencia_dev_gir_ax INTEGER NOT NULL DEFAULT 0,
		tiene_estado_vf INTEGER NOT NULL DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_operaciones_detalle_exp ON operaciones_detalle(expediente);
	CREATE INDEX IF NOT EXISTS idx_operaciones_detalle_exp_rb_tr ON operaciones_detalle(expediente, rubro, tipo_recurso);
	CREATE INDEX IF NOT EXISTS idx_op_det_lookup ON operaciones_detalle(ano_eje, rubro, sec_func, clasificador);
	CREATE INDEX IF NOT EXISTS idx_op_det_cert_seq ON operaciones_detalle(ano_eje, certificado, secuencia_cert);
	CREATE TABLE IF NOT EXISTS catalogo_recursos_mef (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rubro TEXT NOT NULL,
		nombre_rubro TEXT NOT NULL,
		recurso_mef TEXT NOT NULL,
		nombre_recurso_mef TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		UNIQUE(rubro, recurso_mef)
	);

	CREATE INDEX IF NOT EXISTS idx_cat_mef_rb_rec ON catalogo_recursos_mef(rubro, recurso_mef);

	CREATE TABLE IF NOT EXISTS distribucion_reglas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rubro TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		porcentaje_corriente REAL NOT NULL DEFAULT 0.0,
		porcentaje_capital REAL NOT NULL DEFAULT 0.0,
		porcentaje_deuda REAL NOT NULL DEFAULT 0.0,
		descripcion TEXT NOT NULL DEFAULT '',
		UNIQUE(rubro, tipo_recurso)
	);

	CREATE TABLE IF NOT EXISTS cuentas_bancarias_siaf (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_cta TEXT NOT NULL,
		bnc TEXT NOT NULL,
		cta TEXT NOT NULL,
		origen TEXT NOT NULL DEFAULT 'BN',
		nombre_banco TEXT NOT NULL DEFAULT '',
		numero_cuenta TEXT NOT NULL DEFAULT '',
		nombre_cuenta TEXT NOT NULL DEFAULT '',
		esta_embargado INTEGER NOT NULL DEFAULT 0,
		UNIQUE(ano_cta, bnc, cta)
	);

	CREATE INDEX IF NOT EXISTS idx_cuentas_siaf_lookup ON cuentas_bancarias_siaf(ano_cta, bnc, cta);

	CREATE TABLE IF NOT EXISTS ingresos_municipales (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL CHECK (mes BETWEEN 1 AND 12),
		tipo_ingreso TEXT NOT NULL CHECK (tipo_ingreso IN ('A', 'I', 'S')),
		rubro TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		recurso_mef TEXT NOT NULL,
		origen TEXT NOT NULL CHECK (origen IN ('CUT', 'BN', 'BP')),
		monto_autorizado REAL NOT NULL DEFAULT 0.0,
		monto_acreditado REAL NOT NULL DEFAULT 0.0,
		porcentaje_corriente REAL NOT NULL DEFAULT 0.0,
		porcentaje_capital REAL NOT NULL DEFAULT 0.0,
		porcentaje_deuda REAL NOT NULL DEFAULT 0.0,
		monto_corriente REAL NOT NULL DEFAULT 0.0,
		monto_capital REAL NOT NULL DEFAULT 0.0,
		monto_deuda REAL NOT NULL DEFAULT 0.0,
		es_ajuste_manual INTEGER NOT NULL DEFAULT 0,
		nombre_cuenta TEXT NOT NULL DEFAULT '',
		esta_embargado INTEGER NOT NULL DEFAULT 0,
		es_proyectado INTEGER NOT NULL DEFAULT 0,
		fuente TEXT NOT NULL DEFAULT 'propia',
		ano_cta TEXT NOT NULL DEFAULT '',
		bnc TEXT NOT NULL DEFAULT '',
		cta TEXT NOT NULL DEFAULT '',
		grupo_estado TEXT NOT NULL DEFAULT 'AX',
		fecha_registro DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_ingresos_ano_mes ON ingresos_municipales(ano_eje, mes);
	CREATE INDEX IF NOT EXISTS idx_ingresos_rb_tr ON ingresos_municipales(rubro, tipo_recurso);

	CREATE TABLE IF NOT EXISTS gastos_mensuales (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL CHECK (mes BETWEEN 1 AND 12),
		rubro TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		generica TEXT NOT NULL,
		categoria TEXT NOT NULL,
		fase TEXT NOT NULL,
		monto REAL NOT NULL DEFAULT 0.0,
		grupo_estado TEXT NOT NULL DEFAULT 'AX'
	);

	CREATE INDEX IF NOT EXISTS idx_gm_lookup ON gastos_mensuales(ano_eje, mes, rubro, tipo_recurso, categoria, fase);

	CREATE TABLE IF NOT EXISTS ejecucion_mensual_detalle (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL CHECK (mes BETWEEN 1 AND 12),
		rubro TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		sec_func TEXT NOT NULL,
		clasificador TEXT NOT NULL,
		generica TEXT NOT NULL DEFAULT '',
		prod_pry TEXT NOT NULL DEFAULT '',
		act_obra TEXT NOT NULL DEFAULT '',
		fase TEXT NOT NULL CHECK (fase IN ('C', 'D', 'G')),
		monto REAL NOT NULL DEFAULT 0.0,
		grupo_estado TEXT NOT NULL DEFAULT 'AX'
	);

	CREATE INDEX IF NOT EXISTS idx_emd_lookup ON ejecucion_mensual_detalle(ano_eje, fase, grupo_estado, sec_func);
	CREATE INDEX IF NOT EXISTS idx_emd_rb_sf_cl ON ejecucion_mensual_detalle(ano_eje, rubro, sec_func, clasificador);

	CREATE TABLE IF NOT EXISTS certificados_mef (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		sec_ejec TEXT NOT NULL,
		certificado INTEGER NOT NULL,
		secuencia INTEGER NOT NULL,
		correlativo INTEGER NOT NULL,
		rubro TEXT NOT NULL,
		nombre_rubro TEXT NOT NULL,
		cod_doc TEXT NOT NULL,
		num_doc TEXT NOT NULL,
		fecha_doc TEXT NOT NULL,
		proveedor TEXT NOT NULL DEFAULT '',
		clasificador TEXT NOT NULL,
		nombre_clasificador TEXT NOT NULL,
		generica TEXT NOT NULL DEFAULT '',
		sec_func TEXT NOT NULL,
		moneda TEXT NOT NULL DEFAULT 'S/.',
		tipo_cambio REAL NOT NULL DEFAULT 0.0,
		fecha_proceso TEXT NOT NULL,
		monto REAL NOT NULL DEFAULT 0.0,
		tipo_certificado TEXT NOT NULL,
		tipo_registro TEXT NOT NULL,
		glosa TEXT NOT NULL DEFAULT ''
	);

	CREATE INDEX IF NOT EXISTS idx_cert_mef_ano_cert ON certificados_mef(ano_eje, certificado);
	CREATE INDEX IF NOT EXISTS idx_cert_mef_rubro ON certificados_mef(ano_eje, rubro);
	CREATE INDEX IF NOT EXISTS idx_cert_mef_gen ON certificados_mef(ano_eje, generica);
	CREATE INDEX IF NOT EXISTS idx_cert_mef_detalle ON certificados_mef(ano_eje, certificado, rubro, sec_func, clasificador);

	CREATE TABLE IF NOT EXISTS registro_cargas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		modulo TEXT NOT NULL,
		nombre_archivo TEXT NOT NULL,
		fecha_carga DATETIME DEFAULT CURRENT_TIMESTAMP,
		total_registros INTEGER NOT NULL DEFAULT 0,
		estado TEXT NOT NULL DEFAULT 'OK',
		mensaje_error TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_reg_cargas_mod ON registro_cargas(modulo, fecha_carga DESC);

	CREATE TABLE IF NOT EXISTS libro_auxiliar_movimientos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		fuente TEXT NOT NULL CHECK (fuente IN ('formato_a', 'formato_b')),
		tipo_movimiento TEXT NOT NULL CHECK (tipo_movimiento IN ('I', 'G')),
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL DEFAULT 0,
		fecha_doc_b TEXT NOT NULL DEFAULT '',
		expediente TEXT NOT NULL DEFAULT '',
		fase TEXT NOT NULL DEFAULT '',
		secuencia TEXT NOT NULL DEFAULT '',
		correlativo TEXT NOT NULL DEFAULT '',
		tipo_operacion TEXT NOT NULL DEFAULT '',
		tipo_giro TEXT NOT NULL DEFAULT '',
		rubro TEXT NOT NULL DEFAULT '',
		tipo_recurso TEXT NOT NULL DEFAULT '',
		clasificador TEXT NOT NULL DEFAULT '',
		generica TEXT NOT NULL DEFAULT '',
		ano_cta TEXT NOT NULL DEFAULT '',
		bnc TEXT NOT NULL DEFAULT '',
		cta TEXT NOT NULL DEFAULT '',
		cuenta_siaf TEXT NOT NULL DEFAULT '',
		cod_doc_b TEXT NOT NULL DEFAULT '',
		num_doc_b TEXT NOT NULL DEFAULT '',
		ruc_proveedor TEXT NOT NULL DEFAULT '',
		nombre_beneficiario TEXT NOT NULL DEFAULT '',
		detalle TEXT NOT NULL DEFAULT '',
		monto REAL NOT NULL DEFAULT 0.0,
		est_registro TEXT NOT NULL DEFAULT 'A',
		estado_envio TEXT NOT NULL DEFAULT '',
		es_saldo_balance INTEGER NOT NULL DEFAULT 0,
		es_sin_clasificador INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX IF NOT EXISTS idx_lam_ano_mes ON libro_auxiliar_movimientos(ano_eje, mes);
	CREATE INDEX IF NOT EXISTS idx_lam_fecha ON libro_auxiliar_movimientos(ano_eje, fecha_doc_b);
	CREATE INDEX IF NOT EXISTS idx_lam_rb_tr ON libro_auxiliar_movimientos(ano_eje, rubro, tipo_recurso);
	CREATE INDEX IF NOT EXISTS idx_lam_cta ON libro_auxiliar_movimientos(ano_eje, cuenta_siaf);
	CREATE INDEX IF NOT EXISTS idx_lam_exp ON libro_auxiliar_movimientos(ano_eje, expediente);
	CREATE INDEX IF NOT EXISTS idx_lam_fuente ON libro_auxiliar_movimientos(fuente, ano_eje);

	CREATE TABLE IF NOT EXISTS presupuesto_gastos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		departamento TEXT NOT NULL DEFAULT '',
		provincia TEXT NOT NULL DEFAULT '',
		pliego TEXT NOT NULL DEFAULT '',
		sec_ejec TEXT NOT NULL DEFAULT '',
		cod_programa TEXT NOT NULL DEFAULT '',
		desc_programa TEXT NOT NULL DEFAULT '',
		cod_tipo_prod TEXT NOT NULL DEFAULT '',
		desc_tipo_prod TEXT NOT NULL DEFAULT '',
		cod_prod_proy TEXT NOT NULL DEFAULT '',
		desc_prod_proy TEXT NOT NULL DEFAULT '',
		cod_tipo_act TEXT NOT NULL DEFAULT '',
		desc_tipo_act TEXT NOT NULL DEFAULT '',
		cod_act_obra TEXT NOT NULL DEFAULT '',
		desc_act_obra TEXT NOT NULL DEFAULT '',
		cod_funcion TEXT NOT NULL DEFAULT '',
		desc_funcion TEXT NOT NULL DEFAULT '',
		cod_division_fn TEXT NOT NULL DEFAULT '',
		desc_division_fn TEXT NOT NULL DEFAULT '',
		cod_grupo_fn TEXT NOT NULL DEFAULT '',
		desc_grupo_fn TEXT NOT NULL DEFAULT '',
		meta TEXT NOT NULL DEFAULT '',
		cod_finalidad TEXT NOT NULL DEFAULT '',
		desc_finalidad TEXT NOT NULL DEFAULT '',
		cod_unidad_medida TEXT NOT NULL DEFAULT '',
		desc_unidad_medida TEXT NOT NULL DEFAULT '',
		cant_meta_anual REAL NOT NULL DEFAULT 0,
		cant_meta_sem REAL NOT NULL DEFAULT 0,
		avan_fisico_anual REAL NOT NULL DEFAULT 0,
		avan_fisico_sem REAL NOT NULL DEFAULT 0,
		sec_func TEXT NOT NULL DEFAULT '',
		departamento_meta TEXT NOT NULL DEFAULT '',
		provincia_meta TEXT NOT NULL DEFAULT '',
		distrito_meta TEXT NOT NULL DEFAULT '',
		cod_fuente_financ TEXT NOT NULL DEFAULT '',
		desc_fuente_financ TEXT NOT NULL DEFAULT '',
		rubro TEXT NOT NULL DEFAULT '',
		nombre_rubro TEXT NOT NULL DEFAULT '',
		cod_categoria TEXT NOT NULL DEFAULT '',
		desc_categoria TEXT NOT NULL DEFAULT '',
		cod_tipo_trans TEXT NOT NULL DEFAULT '',
		desc_tipo_trans TEXT NOT NULL DEFAULT '',
		cod_generica TEXT NOT NULL DEFAULT '',
		generica TEXT NOT NULL DEFAULT '',
		nombre_generica TEXT NOT NULL DEFAULT '',
		cod_subgenerica TEXT NOT NULL DEFAULT '',
		desc_subgenerica TEXT NOT NULL DEFAULT '',
		cod_subgenerica_det TEXT NOT NULL DEFAULT '',
		desc_subgenerica_det TEXT NOT NULL DEFAULT '',
		cod_especifica TEXT NOT NULL DEFAULT '',
		desc_especifica TEXT NOT NULL DEFAULT '',
		cod_especifica_det TEXT NOT NULL DEFAULT '',
		desc_especifica_det TEXT NOT NULL DEFAULT '',
		clasificador TEXT NOT NULL DEFAULT '',
		pia REAL NOT NULL DEFAULT 0,
		modificaciones REAL NOT NULL DEFAULT 0,
		pim REAL NOT NULL DEFAULT 0,
		certificado REAL NOT NULL DEFAULT 0,
		compromiso_anual REAL NOT NULL DEFAULT 0,
		compromiso REAL NOT NULL DEFAULT 0,
		devengado REAL NOT NULL DEFAULT 0,
		girado REAL NOT NULL DEFAULT 0,
		pagado REAL NOT NULL DEFAULT 0,
		saldo_pim_ce REAL NOT NULL DEFAULT 0,
		saldo_ce_ca REAL NOT NULL DEFAULT 0,
		saldo_ca_c REAL NOT NULL DEFAULT 0,
		saldo_c_d REAL NOT NULL DEFAULT 0,
		saldo_d_g REAL NOT NULL DEFAULT 0,
		saldo_pim_d REAL NOT NULL DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_ppto_ano ON presupuesto_gastos(ano_eje);
	CREATE INDEX IF NOT EXISTS idx_ppto_rubro_gen ON presupuesto_gastos(ano_eje, rubro, generica);
	CREATE INDEX IF NOT EXISTS idx_ppto_sec_func ON presupuesto_gastos(ano_eje, sec_func);
	CREATE INDEX IF NOT EXISTS idx_ppto_prog ON presupuesto_gastos(ano_eje, cod_programa, cod_prod_proy, cod_act_obra);
	CREATE INDEX IF NOT EXISTS idx_ppto_func ON presupuesto_gastos(ano_eje, cod_funcion, cod_division_fn, cod_grupo_fn);
	CREATE INDEX IF NOT EXISTS idx_ppto_clasif ON presupuesto_gastos(ano_eje, clasificador);

	CREATE TABLE IF NOT EXISTS cut_techos_financieros (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL,
		dia INTEGER NOT NULL,
		fecha TEXT NOT NULL,
		rubro TEXT NOT NULL,
		nombre_rubro TEXT NOT NULL DEFAULT '',
		tipo_recurso TEXT NOT NULL,
		nombre_tipo_recurso TEXT NOT NULL DEFAULT '',
		cuenta_siaf TEXT NOT NULL DEFAULT '',
		concepto TEXT NOT NULL,
		monto REAL NOT NULL DEFAULT 0.0,
		entidad TEXT NOT NULL DEFAULT '',
		nombre_archivo TEXT NOT NULL DEFAULT '',
		fecha_carga DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_cut_techos_periodo ON cut_techos_financieros(ano_eje, mes, rubro, tipo_recurso);
	CREATE INDEX IF NOT EXISTS idx_cut_techos_fecha ON cut_techos_financieros(fecha, rubro, tipo_recurso);
	CREATE INDEX IF NOT EXISTS idx_cut_techos_cuenta ON cut_techos_financieros(ano_eje, cuenta_siaf);

	CREATE TABLE IF NOT EXISTS cut_total_girados (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL,
		dia INTEGER NOT NULL,
		fecha TEXT NOT NULL,
		rubro TEXT NOT NULL,
		nombre_rubro TEXT NOT NULL DEFAULT '',
		tipo_recurso TEXT NOT NULL,
		nombre_tipo_recurso TEXT NOT NULL DEFAULT '',
		cuenta_siaf TEXT NOT NULL DEFAULT '',
		expediente TEXT NOT NULL,
		expediente_num INTEGER NOT NULL DEFAULT 0,
		codigo_girado TEXT NOT NULL DEFAULT '',
		monto REAL NOT NULL DEFAULT 0.0,
		estado TEXT NOT NULL DEFAULT '',
		entidad TEXT NOT NULL DEFAULT '',
		nombre_archivo TEXT NOT NULL DEFAULT '',
		fecha_carga DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_cut_girados_periodo ON cut_total_girados(ano_eje, mes, rubro, tipo_recurso);
	CREATE INDEX IF NOT EXISTS idx_cut_girados_exp ON cut_total_girados(ano_eje, mes, expediente_num);
	CREATE INDEX IF NOT EXISTS idx_cut_girados_cuenta ON cut_total_girados(ano_eje, cuenta_siaf);

	CREATE TABLE IF NOT EXISTS eee_cuentas_mapa (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		numero_cuenta_bn TEXT NOT NULL UNIQUE,
		nombre_cuenta_bn TEXT NOT NULL DEFAULT '',
		rubro TEXT NOT NULL,
		tipo_recurso_bn TEXT NOT NULL DEFAULT '0',
		cuenta_siaf_bn TEXT NOT NULL,
		cuenta_siaf_cut TEXT NOT NULL DEFAULT '',
		tipo_recurso_cut TEXT NOT NULL DEFAULT '7',
		fecha_creacion DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS eee_movimientos_bn (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL,
		dia INTEGER NOT NULL,
		fecha TEXT NOT NULL,
		numero_cuenta_bn TEXT NOT NULL,
		nombre_cuenta_bn TEXT NOT NULL DEFAULT '',
		codigo_entidad TEXT NOT NULL DEFAULT '',
		entidad TEXT NOT NULL DEFAULT '',
		rubro TEXT NOT NULL DEFAULT '',
		tipo_recurso TEXT NOT NULL DEFAULT '0',
		cuenta_siaf TEXT NOT NULL DEFAULT '',
		transaccion TEXT NOT NULL,
		codificacion TEXT NOT NULL DEFAULT '',
		cheque_norm TEXT NOT NULL DEFAULT '',
		cargo REAL NOT NULL DEFAULT 0.0,
		abono REAL NOT NULL DEFAULT 0.0,
		saldo REAL NOT NULL DEFAULT 0.0,
		es_saldo_inicial INTEGER NOT NULL DEFAULT 0,
		orden_archivo INTEGER NOT NULL DEFAULT 0,
		periodo_desde TEXT NOT NULL DEFAULT '',
		periodo_hasta TEXT NOT NULL DEFAULT '',
		nombre_archivo TEXT NOT NULL DEFAULT '',
		fecha_carga DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_eee_bn_cta_fecha ON eee_movimientos_bn(ano_eje, numero_cuenta_bn, fecha);
	CREATE INDEX IF NOT EXISTS idx_eee_bn_rb_mes ON eee_movimientos_bn(ano_eje, rubro, mes);
	CREATE INDEX IF NOT EXISTS idx_eee_bn_cheque ON eee_movimientos_bn(ano_eje, cheque_norm);

	CREATE TABLE IF NOT EXISTS cut_saldos_iniciales (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		rubro TEXT NOT NULL,
		nombre_rubro TEXT NOT NULL DEFAULT '',
		tipo_recurso TEXT NOT NULL,
		nombre_tipo_recurso TEXT NOT NULL DEFAULT '',
		cuenta_siaf TEXT NOT NULL DEFAULT '',
		tiene_saldo_oficial INTEGER NOT NULL DEFAULT 0,
		saldo_oficial REAL NOT NULL DEFAULT 0.0,
		ano_proceso TEXT NOT NULL DEFAULT '',
		mes_proceso INTEGER NOT NULL DEFAULT 0,
		entidad TEXT NOT NULL DEFAULT '',
		fecha_generacion TEXT NOT NULL DEFAULT '',
		hora_generacion TEXT NOT NULL DEFAULT '',
		nombre_archivo TEXT NOT NULL DEFAULT '',
		fecha_carga DATETIME,
		tiene_saldo_manual INTEGER NOT NULL DEFAULT 0,
		saldo_manual REAL NOT NULL DEFAULT 0.0,
		observacion_manual TEXT NOT NULL DEFAULT '',
		fecha_actualizacion_manual DATETIME,
		UNIQUE(ano_eje, rubro, tipo_recurso)
	);

	CREATE INDEX IF NOT EXISTS idx_cut_saldos_ano_rb_tr ON cut_saldos_iniciales(ano_eje, rubro, tipo_recurso);
	`
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	// Migraciones seguras para bases de datos existentes
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN estado_vf TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN certificado INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_operaciones_detalle_cert ON operaciones_detalle(ano_eje, certificado)")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN secuencia_cert INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN tipo_operacion TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN ruc_proveedor TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN nombre_proveedor TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_op_det_ca ON operaciones_detalle(ano_eje, certificado, secuencia_cert)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_cert_mef_ca ON certificados_mef(ano_eje, certificado, secuencia, rubro)")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN nombre_cuenta TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN esta_embargado INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE distribucion_reglas ADD COLUMN porcentaje_deuda REAL NOT NULL DEFAULT 0.0")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN porcentaje_deuda REAL NOT NULL DEFAULT 0.0")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN monto_deuda REAL NOT NULL DEFAULT 0.0")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN es_proyectado INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN fuente TEXT NOT NULL DEFAULT 'propia'")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN ano_cta TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN bnc TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN cta TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE ingresos_municipales ADD COLUMN grupo_estado TEXT NOT NULL DEFAULT 'AX'")

	// Si ingresos_municipales fue creada con la restricción UNIQUE anterior (sin fuente/ano_cta/bnc/cta),
	// migrar la tabla para actualizar la clave única preservando todos los registros existentes.
	if err := db.migrarClaveUnicaIngresos(); err != nil {
		return fmt.Errorf("error migrando clave única de ingresos_municipales: %w", err)
	}

	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_ingresos_fuente ON ingresos_municipales(fuente, ano_eje, mes)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_ingresos_grupo_est ON ingresos_municipales(ano_eje, grupo_estado)")

	// Columnas paralelas A/X (Solo Aprobados) para operaciones, operaciones_detalle y gastos_mensuales
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN compromiso_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN devengado_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN girado_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN pagado_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN saldo_comp_dev_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN saldo_dev_gir_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN tiene_diferencia_comp_dev_ax INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones ADD COLUMN tiene_diferencia_dev_gir_ax INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_operaciones_saldos_ax ON operaciones(tiene_diferencia_comp_dev_ax, tiene_diferencia_dev_gir_ax)")
	_, _ = db.Exec(`UPDATE operaciones SET
		compromiso_ax = compromiso,
		devengado_ax = devengado,
		girado_ax = girado,
		pagado_ax = pagado,
		saldo_comp_dev_ax = saldo_comp_dev,
		saldo_dev_gir_ax = saldo_dev_gir,
		tiene_diferencia_comp_dev_ax = tiene_diferencia_comp_dev,
		tiene_diferencia_dev_gir_ax = tiene_diferencia_dev_gir
		WHERE compromiso_ax = 0 AND devengado_ax = 0 AND girado_ax = 0 AND pagado_ax = 0 AND tiene_estado_v = 0`)

	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN compromiso_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN devengado_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN girado_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN saldo_comp_dev_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN saldo_dev_gir_ax REAL NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN tiene_diferencia_comp_dev_ax INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN tiene_diferencia_dev_gir_ax INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN tiene_estado_vf INTEGER NOT NULL DEFAULT 0")
	_, _ = db.Exec(`UPDATE operaciones_detalle SET
		compromiso_ax = compromiso,
		devengado_ax = devengado,
		girado_ax = girado,
		saldo_comp_dev_ax = saldo_comp_dev,
		saldo_dev_gir_ax = saldo_dev_gir,
		tiene_diferencia_comp_dev_ax = tiene_diferencia_comp_dev,
		tiene_diferencia_dev_gir_ax = tiene_diferencia_dev_gir
		WHERE compromiso_ax = 0 AND devengado_ax = 0 AND girado_ax = 0 AND tiene_estado_vf = 0`)

	_, _ = db.Exec("ALTER TABLE gastos_mensuales ADD COLUMN grupo_estado TEXT NOT NULL DEFAULT 'AX'")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_gm_lookup_est ON gastos_mensuales(ano_eje, grupo_estado, mes, rubro, tipo_recurso, categoria, fase)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_lam_est_reg ON libro_auxiliar_movimientos(ano_eje, est_registro)")

	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN prod_pry TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN fecha_aprobacion TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN cod_doc_c TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN num_doc_c TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN cod_doc_d TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN num_doc_d TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN fecha_c TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN fecha_d TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN fecha_g TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("ALTER TABLE operaciones_detalle ADD COLUMN fecha_mas_reciente TEXT NOT NULL DEFAULT ''")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_op_det_prod_pry ON operaciones_detalle(ano_eje, prod_pry)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_op_det_fecha ON operaciones_detalle(ano_eje, fecha_aprobacion)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_op_det_top ON operaciones_detalle(ano_eje, tipo_operacion)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_cert_mef_glosa ON certificados_mef(ano_eje, glosa)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_cert_mef_fecha ON certificados_mef(ano_eje, fecha_proceso)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_cert_mef_prov ON certificados_mef(ano_eje, proveedor)")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_cert_mef_clasif ON certificados_mef(ano_eje, clasificador)")
	_, _ = db.Exec("UPDATE certificados_mef SET sec_func = printf('%04d', CAST(sec_func AS INTEGER)) WHERE sec_func != '' AND CAST(sec_func AS INTEGER) > 0 AND length(sec_func) < 4")
	_, _ = db.Exec("UPDATE operaciones_detalle SET sec_func = printf('%04d', CAST(sec_func AS INTEGER)) WHERE sec_func != '' AND CAST(sec_func AS INTEGER) > 0 AND length(sec_func) < 4")
	_, _ = db.Exec("UPDATE libro_auxiliar_movimientos SET detalle = REPLACE(detalle, ' | ', char(10)) WHERE detalle LIKE '% | %'")

	// Backfill inicial de ejecucion_mensual_detalle desde operaciones_detalle si aún no se ha recargado el Formato A
	if err := db.backfillEjecucionMensualDetalle(); err != nil {
		log.Printf("[DB] Aviso en backfill de ejecucion_mensual_detalle: %v", err)
	}

	// Sembrado de catálogo oficial de Recursos MEF vs TR SIAF
	seedCat := `
	INSERT OR IGNORE INTO catalogo_recursos_mef (rubro, nombre_rubro, recurso_mef, nombre_recurso_mef, tipo_recurso) VALUES
	('00', 'RECURSOS ORDINARIOS', '347', 'IMPUESTOS DEROGADOS', '0'),
	('00', 'RECURSOS ORDINARIOS', '348', 'PROYECTO TRANSPORTES RURALES PROVIAS', 'N'),
	('00', 'RECURSOS ORDINARIOS', '349', 'COMEDORES, ALIMENTOS POR TRABAJO, HOGARES Y ALBERGUES', 'P'),
	('00', 'RECURSOS ORDINARIOS', '356', 'PROGRAMA DEL VASO DE LECHE', 'L'),
	('00', 'RECURSOS ORDINARIOS', '388', 'PROGRAMA DE ALIMENTOS Y NUTRICION PARA EL PACIENTE CON TUBERCULOSIS Y FAMILIA', 'S'),
	('07', 'FONDO DE COMPENSACION MUNICIPAL', '011', 'FONCOMUN RPIF LEY 32387', 'C'),
	('07', 'FONDO DE COMPENSACION MUNICIPAL', '458', 'FONCOMUN', 'A'),
	('07', 'FONDO DE COMPENSACION MUNICIPAL', '547', 'SUB CUENTA - SALDOS DE TRANSFERENCIAS - FONCOMUN', '3'),
	('08', 'IMPUESTOS MUNICIPALES', '362', 'TRAGAMONEDAS', '3'),
	('08', 'IMPUESTOS MUNICIPALES', '729', 'IMPUESTOS MUNICIPALES', '7'),
	('09', 'RECURSOS DIRECTAMENTE RECAUDADOS', '516', 'RECURSOS DIRECTAMENTE RECAUDADOS', '7'),
	('18', 'CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES', '090', 'CANON MINERO', 'H'),
	('18', 'CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES', '352', 'RENTA DE ADUANAS', 'Q'),
	('18', 'CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES', '353', 'CANON Y SOBRECANON PETROLERO', 'K'),
	('18', 'CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES', '354', 'CANON FORESTAL', 'L'),
	('18', 'CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES', '507', 'PLAN DE INCENTIVOS A LA MEJORA DE LA GESTION Y MODERNIZACION MUNICIPAL', '13'),
	('18', 'CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES', '556', 'CANON Y SOBRECANON - IMPUESTO A LA RENTA', '17'),
	('13', 'DONACIONES Y TRANSFERENCIAS', '18', 'SUBCUENTA - TRANSFERENCIAS FINANCIERAS', '18'),
	('13', 'DONACIONES Y TRANSFERENCIAS', '21', 'SUBCUENTA - DONACIONES - DE ORGANISMOS INTERNACIONALES', '21'),
	('19', 'RECURSOS POR OPERACIONES OFICIALES DE CRÉDITO', 'B', 'ENDEUDAMIENTO INTERNO', 'B'),
	('19', 'RECURSOS POR OPERACIONES OFICIALES DE CRÉDITO', 'F', 'SUBCUENTA – ENDEUDAMIENTO – BONOS', 'F');
	`
	if _, err := db.Exec(seedCat); err != nil {
		return fmt.Errorf("error al sembrar catalogo MEF: %w", err)
	}

	// Sembrado de reglas iniciales de distribución Gasto Corriente / Gasto de Capital
	seedReglas := `
	INSERT OR IGNORE INTO distribucion_reglas (rubro, tipo_recurso, porcentaje_corriente, porcentaje_capital, descripcion) VALUES
	('07', 'A', 95.0, 5.0, 'FONCOMUN: 95% Corriente, 5% Capital'),
	('07', 'C', 95.0, 5.0, 'FONCOMUN RPIF: 95% Corriente, 5% Capital'),
	('08', '7', 100.0, 0.0, 'Impuestos Municipales: 100% Corriente'),
	('09', '7', 100.0, 0.0, 'Recursos Directamente Recaudados: 100% Corriente'),
	('18', 'H', 0.0, 100.0, 'Canon Minero: 100% Capital'),
	('18', 'L', 0.0, 100.0, 'Canon Forestal: 100% Capital'),
	('18', 'Q', 0.0, 100.0, 'Renta de Aduanas: 100% Capital'),
	('18', 'K', 20.0, 80.0, 'Canon Petrolero: 20% Corriente, 80% Capital'),
	('18', '17', 20.0, 80.0, 'Canon Impuesto Renta: 20% Corriente, 80% Capital'),
	('18', '13', 50.0, 50.0, 'Plan Incentivos: 50% Corriente, 50% Capital');
	`
	if _, err := db.Exec(seedReglas); err != nil {
		return fmt.Errorf("error al sembrar reglas de distribucion: %w", err)
	}

	// Sembrado de equivalencia inicial Cuentas Corrientes BN (SIAFMIB) <-> Cuentas SIAF (Rubros 08 y 09)
	seedMapaEEE := `
	INSERT OR IGNORE INTO eee_cuentas_mapa (numero_cuenta_bn, nombre_cuenta_bn, rubro, tipo_recurso_bn, cuenta_siaf_bn, cuenta_siaf_cut, tipo_recurso_cut) VALUES
	('00521042133', 'MUNI.DIST.PUNCHANA (Impuestos Municipales)', '08', '0', '2010-001-043', '2021-001-066', '7'),
	('00521049537', 'MUNI.DIST.PUNCHANA-RDR', '09', '0', '2014-001-051', '2022-001-067', '7');
	`
	if _, err := db.Exec(seedMapaEEE); err != nil {
		return fmt.Errorf("error al sembrar mapa de cuentas EEE BN: %w", err)
	}

	return nil
}

func (db *DB) obtenerColumnasTabla(tabla string) map[string]bool {
	columnas := make(map[string]bool)
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", tabla))
	if err != nil {
		return columnas
	}
	defer rows.Close()

	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			columnas[strings.ToLower(name)] = true
		}
	}
	return columnas
}

func (db *DB) migrarClaveUnicaIngresos() error {
	var createSQL string
	err := db.QueryRow("SELECT sql FROM sqlite_master WHERE type='table' AND name='ingresos_municipales'").Scan(&createSQL)
	if err != nil {
		return nil
	}

	// Si la tabla ya no tiene restricción UNIQUE rígida (permite múltiples registros por mes/rubro/TR), no hacer nada
	if !strings.Contains(strings.ToUpper(createSQL), "UNIQUE") {
		return nil
	}

	// Detectar dinámicamente qué columnas existen en la tabla antigua ANTES de iniciar la transacción,
	// evitando deadlocks al tener MaxOpenConns = 1
	columnas := db.obtenerColumnasTabla("ingresos_municipales")

	colPctDeuda := "0.0"
	if columnas["porcentaje_deuda"] {
		colPctDeuda = "COALESCE(porcentaje_deuda, 0.0)"
	}
	colMontoDeuda := "0.0"
	if columnas["monto_deuda"] {
		colMontoDeuda = "COALESCE(monto_deuda, 0.0)"
	}
	colNombreCuenta := "''"
	if columnas["nombre_cuenta"] {
		colNombreCuenta = "COALESCE(nombre_cuenta, '')"
	}
	colEstaEmbargado := "0"
	if columnas["esta_embargado"] {
		colEstaEmbargado = "COALESCE(esta_embargado, 0)"
	}
	colEsProyectado := "0"
	if columnas["es_proyectado"] {
		colEsProyectado = "COALESCE(es_proyectado, 0)"
	}
	colFuente := "'propia'"
	if columnas["fuente"] {
		colFuente = "COALESCE(NULLIF(fuente, ''), 'propia')"
	}
	colAnoCta := "''"
	if columnas["ano_cta"] {
		colAnoCta = "COALESCE(ano_cta, '')"
	}
	colBnc := "''"
	if columnas["bnc"] {
		colBnc = "COALESCE(bnc, '')"
	}
	colCta := "''"
	if columnas["cta"] {
		colCta = "COALESCE(cta, '')"
	}
	colGrupoEst := "'AX'"
	if columnas["grupo_estado"] {
		colGrupoEst = "COALESCE(NULLIF(grupo_estado, ''), 'AX')"
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	migSQL := fmt.Sprintf(`
	CREATE TABLE ingresos_municipales_new (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ano_eje TEXT NOT NULL,
		mes INTEGER NOT NULL CHECK (mes BETWEEN 1 AND 12),
		tipo_ingreso TEXT NOT NULL CHECK (tipo_ingreso IN ('A', 'I', 'S')),
		rubro TEXT NOT NULL,
		tipo_recurso TEXT NOT NULL,
		recurso_mef TEXT NOT NULL,
		origen TEXT NOT NULL CHECK (origen IN ('CUT', 'BN', 'BP')),
		monto_autorizado REAL NOT NULL DEFAULT 0.0,
		monto_acreditado REAL NOT NULL DEFAULT 0.0,
		porcentaje_corriente REAL NOT NULL DEFAULT 0.0,
		porcentaje_capital REAL NOT NULL DEFAULT 0.0,
		porcentaje_deuda REAL NOT NULL DEFAULT 0.0,
		monto_corriente REAL NOT NULL DEFAULT 0.0,
		monto_capital REAL NOT NULL DEFAULT 0.0,
		monto_deuda REAL NOT NULL DEFAULT 0.0,
		es_ajuste_manual INTEGER NOT NULL DEFAULT 0,
		nombre_cuenta TEXT NOT NULL DEFAULT '',
		esta_embargado INTEGER NOT NULL DEFAULT 0,
		es_proyectado INTEGER NOT NULL DEFAULT 0,
		fuente TEXT NOT NULL DEFAULT 'propia',
		ano_cta TEXT NOT NULL DEFAULT '',
		bnc TEXT NOT NULL DEFAULT '',
		cta TEXT NOT NULL DEFAULT '',
		grupo_estado TEXT NOT NULL DEFAULT 'AX',
		fecha_registro DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	INSERT INTO ingresos_municipales_new (
		id, ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
		monto_autorizado, monto_acreditado,
		porcentaje_corriente, porcentaje_capital, porcentaje_deuda,
		monto_corriente, monto_capital, monto_deuda,
		es_ajuste_manual, nombre_cuenta, esta_embargado, es_proyectado,
		fuente, ano_cta, bnc, cta, grupo_estado, fecha_registro
	)
	SELECT
		id, ano_eje, mes, tipo_ingreso, rubro, tipo_recurso, recurso_mef, origen,
		monto_autorizado, monto_acreditado,
		porcentaje_corriente, porcentaje_capital, %s,
		monto_corriente, monto_capital, %s,
		es_ajuste_manual, %s, %s, %s,
		%s, %s, %s, %s, %s, fecha_registro
	FROM ingresos_municipales;

	DROP TABLE ingresos_municipales;
	ALTER TABLE ingresos_municipales_new RENAME TO ingresos_municipales;

	CREATE INDEX IF NOT EXISTS idx_ingresos_ano_mes ON ingresos_municipales(ano_eje, mes);
	CREATE INDEX IF NOT EXISTS idx_ingresos_rb_tr ON ingresos_municipales(rubro, tipo_recurso);
	CREATE INDEX IF NOT EXISTS idx_ingresos_fuente ON ingresos_municipales(fuente, ano_eje, mes);
	CREATE INDEX IF NOT EXISTS idx_ingresos_lookup ON ingresos_municipales(ano_eje, mes, rubro, tipo_recurso, fuente);
	CREATE INDEX IF NOT EXISTS idx_ingresos_grupo_est ON ingresos_municipales(ano_eje, grupo_estado);
	`, colPctDeuda, colMontoDeuda, colNombreCuenta, colEstaEmbargado, colEsProyectado, colFuente, colAnoCta, colBnc, colCta, colGrupoEst)

	if _, err := tx.Exec(migSQL); err != nil {
		return err
	}

	return tx.Commit()
}

func (db *DB) backfillEjecucionMensualDetalle() error {
	var countEMD, countOD int
	_ = db.QueryRow("SELECT COUNT(*) FROM ejecucion_mensual_detalle").Scan(&countEMD)
	if countEMD > 0 {
		return nil
	}
	_ = db.QueryRow("SELECT COUNT(*) FROM operaciones_detalle").Scan(&countOD)
	if countOD == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	fases := []struct {
		letra   string
		colTot  string
		colAX   string
		colFech string
	}{
		{"C", "compromiso", "compromiso_ax", "fecha_c"},
		{"D", "devengado", "devengado_ax", "fecha_d"},
		{"G", "girado", "girado_ax", "fecha_g"},
	}

	for _, f := range fases {
		mesExpr := fmt.Sprintf("CAST(SUBSTR(COALESCE(NULLIF(%s, ''), fecha_aprobacion), 6, 2) AS INTEGER)", f.colFech)
		rbExpr := "CASE WHEN LENGTH(TRIM(rubro)) = 1 AND TRIM(rubro) GLOB '[0-9]' THEN '0' || TRIM(rubro) ELSE TRIM(rubro) END"
		sfExpr := "CASE WHEN TRIM(sec_func) != '' AND CAST(sec_func AS INTEGER) > 0 THEN PRINTF('%04d', CAST(sec_func AS INTEGER)) ELSE TRIM(sec_func) END"
		clExpr := "REPLACE(TRIM(clasificador), ' ', '')"

		// Aprobados (AX)
		qAX := fmt.Sprintf(`
			INSERT INTO ejecucion_mensual_detalle (
				ano_eje, mes, rubro, tipo_recurso, sec_func, clasificador, generica, prod_pry, act_obra, fase, monto, grupo_estado
			)
			SELECT
				ano_eje,
				%s AS mes,
				%s AS rb,
				UPPER(TRIM(tipo_recurso)) AS tr,
				%s AS sf,
				%s AS cl,
				MAX(generica),
				MAX(prod_pry),
				'',
				'%s',
				ROUND(SUM(%s), 2),
				'AX'
			FROM operaciones_detalle
			WHERE %s BETWEEN 1 AND 12
			GROUP BY ano_eje, mes, rb, tr, sf, cl
			HAVING ABS(ROUND(SUM(%s), 2)) > 0.0001
		`, mesExpr, rbExpr, sfExpr, clExpr, f.letra, f.colAX, mesExpr, f.colAX)
		if _, err := tx.Exec(qAX); err != nil {
			return err
		}

		// En trámite (VF = total - AX)
		qVF := fmt.Sprintf(`
			INSERT INTO ejecucion_mensual_detalle (
				ano_eje, mes, rubro, tipo_recurso, sec_func, clasificador, generica, prod_pry, act_obra, fase, monto, grupo_estado
			)
			SELECT
				ano_eje,
				%s AS mes,
				%s AS rb,
				UPPER(TRIM(tipo_recurso)) AS tr,
				%s AS sf,
				%s AS cl,
				MAX(generica),
				MAX(prod_pry),
				'',
				'%s',
				ROUND(SUM(%s - %s), 2),
				'VF'
			FROM operaciones_detalle
			WHERE %s BETWEEN 1 AND 12
			GROUP BY ano_eje, mes, rb, tr, sf, cl
			HAVING ABS(ROUND(SUM(%s - %s), 2)) > 0.0001
		`, mesExpr, rbExpr, sfExpr, clExpr, f.letra, f.colTot, f.colAX, mesExpr, f.colTot, f.colAX)
		if _, err := tx.Exec(qVF); err != nil {
			return err
		}
	}

	return tx.Commit()
}
