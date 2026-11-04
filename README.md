# Analizador de Ejecución Presupuestaria SIAF (Formato A)

Aplicación ligera, portable y de binario único diseñada para analizar archivos de ejecución de gasto del SIAF (Formato A), identificar saldos no ejecutados entre fases de gasto (`Compromiso > Devengado` y `Devengado > Girado`), y exportar reportes limpios a Excel.

---

## Características

* **Binario único portable (Zero-Install):** No requiere instalación de Python, Java, DLLs ni permisos de administrador.
* **Procesamiento de alto rendimiento:** Lectura en streaming (`excelize`) capaz de procesar hasta 80 000 filas en 1 a 2 segundos en memoria.
* **Mapeo dinámico de cabeceras:** Detecta automáticamente los nombres de columnas en la fila 8, adaptándose a cualquier variación de columnas del Formato A.
* **Lógica presupuestaria SIAF:** Suma algebraica considerando montos negativos para rebajas y anulaciones.
* **Detección y exclusión del pie de página:** Omite la fila combinada final de totales (`AO:AQ / AR`).
* **Interfaz Web Local (Localhost UI):** Estilos limpios y reactivos con Pico.css y HTMX incrustados mediante `//go:embed`.
* **Exportación a Excel estilizada:** Genera un archivo `.xlsx` con los resultados filtrados, resaltando visualmente los expedientes con saldos pendientes.

---

## Estructura del Proyecto

```text
ejec-report/
├── cmd/
│   └── app/
│       └── main.go              # Punto de entrada, apertura de navegador y server
├── internal/
│   ├── parser/
│   │   ├── models.go            # Estructuras de datos (OperacionSIAF, Filtro, Resumen)
│   │   ├── excel.go             # Parser streaming, cálculo de diferencias y exportación
│   │   └── excel_test.go        # Pruebas unitarias
│   └── server/
│       ├── server.go            # Endpoints HTTP (upload, filter, export, shutdown)
│       └── server_test.go       # Pruebas de integración HTTP
├── web/
│   ├── embed.go                 # Directiva //go:embed
│   ├── static/                  # CSS y JS embebidos (Pico.css, HTMX)
│   └── templates/               # Plantillas HTML (index, dashboard, tabla)
├── dist/
│   ├── siaf_analizador.exe      # Ejecutable portable para Windows (64-bit)
│   └── siaf_analizador_linux    # Ejecutable para Linux (Fedora)
├── scripts/
│   └── build.sh                 # Script de compilación y pruebas
├── go.mod
└── go.sum
```

---

## Cómo Usar

### En Windows (Producción)

1. Copia el archivo `dist/siaf_analizador.exe` a una memoria USB o al escritorio de cualquier computadora con Windows 10 u 11.
2. Haz doble clic sobre `siaf_analizador.exe`.
3. Se abrirá automáticamente tu navegador web predeterminado (Edge, Chrome, etc.) en `http://127.0.0.1:[puerto]`.
4. Arrastra tu archivo `Formato_A.xlsx` sobre el recuadro o haz clic para seleccionarlo.
5. El sistema procesará el archivo al instante, mostrando:
   * Tarjetas con el total de expedientes con saldo `C > D` y `D > G`.
   * Filtros dinámicos por Rubro (RB), Tipo de Recurso (TR) y tipo de saldo.
   * Tabla interactiva con saldos resaltados en color de alerta.
   * Botón **"📥 Exportar Excel"** para descargar el reporte filtrado en `.xlsx`.
6. Al finalizar, haz clic en el botón superior derecho **"Cerrar Aplicación"** o cierra la ventana de la consola.

### En Fedora 44 / Linux (Pruebas)

Puedes ejecutar el binario directamente desde la terminal:

```bash
./dist/siaf_analizador_linux
```

O para compilar y ejecutar en modo desarrollo:

```bash
go run cmd/app/main.go
```

Para volver a compilar ambos binarios:

```bash
./scripts/build.sh
```

---

## Pruebas Automatizadas

Para ejecutar la suite de pruebas unitarias y de integración:

```bash
go test ./... -v
```
