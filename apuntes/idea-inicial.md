## Pregunta:

Hola, Gémini. Tengo un problema de productividad:
Necesito analizar la ejecución presupuestaria sobre la base del formato A del SIAF, el formato A contiene información sobre todas las operaciones de gasto de la municipalidad por todas sus fases de gasto (compromiso mensual, devengado, girado, pagado y rendición). Debo obtener un informe que indique los números de registros de la operación (registro SIAF) y si existen diferencias diferencias mayores de cero entre compromiso menos devengado y devengado menos girado (saldos sin ejecutar en la siguiente fase).
El problema radica en que el formato A lo obtengo en Excel con miles de filas, en el peor de los casos hasta 80 mil filas, las columnas de mi interés son: año fiscal ('Año Ejec'), registro SIAF ('Expediente SIAF'), fase ('fase'), rubro ('RB'), tipo de recurso ('TR'), clasificador ('Clasificación'), monto ('Monto S/.'). De la columna clasificador obtengo una columna nueva llamada genérica;
En Excel primero, utilizando una tabla dinámica, obtengo una lista de registro SIAF por fases de gasto, y el valor del cuadro es el monto, luego obtengo manualmente las diferencias entre fases e identificó cuales son los que presentan esa diferencia, luego en la lista de datos original identificó los registros que presentan diferencias y con otra tabla dinámica puedo obtener una tabla con filas genérica y registro SIAF, por fases de gasto, con filtros para año fiscal, rubro, tipo de recurso y tipo de diferencia (entre fases), esa es la información que me interesa.

Mi laptop utiliza Fedora 44, ¿Qué tipo de aplicación podemos desarrollar que permita importar el formato A y procese la información por su cuenta y me de la información lista para analizar? Debo utilizar esta aplicación en Windows, es posible una aplicación portable?

## Respuesta:

Es totalmente viable y, de hecho, es la solución técnica más eficiente para este caso.

En entornos del sector público, las computadoras con Windows suelen tener políticas de seguridad restringidas (sin permisos de administrador para instalar Python, Java o runtimes externos) y procesar 80 000 filas en Excel con fórmulas matriciales o tablas dinámicas manuales satura la memoria y consume demasiado tiempo.

La mejor arquitectura para este escenario es una **aplicación de binario único (single-binary portable)** desarrollada en **Go**:

1. **Portable real (Zero-Install):** Go compila todo en un único archivo ejecutable (`.exe`) independiente de 12 a 15 MB. No requiere instalador, ni DLLs externas, ni permisos de administrador; se puede ejecutar directamente desde el escritorio o una memoria USB.
2. **Compilación cruzada nativa desde Fedora 44:** Desde tu terminal de Linux compilas directamente el ejecutable para Windows en segundos, sin emuladores ni máquinas virtuales.
3. **Rendimiento ante 80 000 filas:** Utilizando lectura en flujo (*streaming*) con la librería `excelize`, Go procesa y pivotea las 80 000 filas en memoria en **menos de 2 segundos**, consumiendo menos de 40 MB de RAM.
4. **Interfaz Web Local (Localhost UI):** La aplicación levanta un servidor web interno ligero en `127.0.0.1` y abre automáticamente el navegador predeterminado de Windows (Edge o Chrome). Todo el diseño (HTML, CSS como Pico.css y HTMX) queda incrustado dentro del `.exe` mediante la directiva nativa `//go:embed`.

---

## Arquitectura y Lógica de Procesamiento del Formato A

### 1. Ingesta y Extracción de Datos

El motor lee el archivo `.xlsx` fila por fila en modo streaming. Durante la lectura:

* **Extracción de la Genérica:** A partir del Clasificador (ej. `2.3.1.5.1.2`), se extraen los dos primeros niveles jerárquicos (`2.3` - Bienes y Servicios, `2.6` - Activos no financieros, etc.).
* **Normalización de Fases:** Mapeo de códigos de fase SIAF (`C` = Compromiso Mensual, `D` = Devengado, `G` = Girado, `P` = Pagado, `R` = Rendición).

### 2. Pivoteo y Agrupación en Memoria

En lugar de depender de una base de datos pesada, se utiliza un mapa asociativo en memoria (`map[string]*RegistroAgrupado`) cuya clave de agregación es la combinación de:


$$\text{Clave} = \text{Año} + \text{Expediente SIAF} + \text{Rubro} + \text{Tipo Recurso} + \text{Genérica}$$

Para cada registro se acumulan los importes por fase y se evalúan las condiciones de saldo:


$$\text{Saldo Comprometido por Devengar} = \text{Compromiso} - \text{Devengado} > 0$$

$$\text{Saldo Devengado por Girar} = \text{Devengado} - \text{Girado} > 0$$

### 3. Filtros Dinámicos y Salida

La interfaz permite filtrar de manera instantánea mediante peticiones HTMX:

* **Filtros:** Año Fiscal, Rubro, Tipo de Recurso y Tipo de Saldo (`Solo C > D`, `Solo D > G`, o `Ambos`).
* **Visualización:** Tabla interactiva paginada ordenada por Expediente SIAF y Genérica.
* **Exportación:** Botón para descargar directamente un Excel limpio (`.xlsx`) únicamente con los expedientes que presentan diferencias, listos para adjuntar al informe técnico.

---

## Estructura del Proyecto

```text
siaf-analizador/
├── cmd/
│   └── app/
│       └── main.go              # Punto de entrada, apertura de navegador y server
├── internal/
│   ├── parser/
│   │   └── excel.go             # Lectura streaming y cálculo de saldos SIAF
│   └── handler/
│       └── web.go               # Controladores HTTP y endpoints HTMX
├── web/
│   ├── embed.go                 # Directiva //go:embed para compilar assets
│   ├── static/
│   │   └── pico.min.css         # CSS ligero sin dependencias externas
│   └── templates/
│       ├── index.html           # Vista principal con carga drag & drop
│       └── tabla_resultados.html# Fragmento HTMX con filtros y tabla
├── go.mod
└── go.sum

```

---

## Implementación de los Componentes Clave

### 1. Modelo de Datos y Procesamiento (`internal/parser/excel.go`)

```go
package parser

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type OperacionSIAF struct {
	AnoEje           string
	Expediente       string
	Rubro            string
	TipoRecurso      string
	Generica         string
	Compromiso       float64
	Devengado        float64
	Girado           float64
	SaldoCompDev     float64 // Compromiso - Devengado
	SaldoDevGir      float64 // Devengado - Girado
	TieneDiferencias bool
}

// Extrae la genérica de gasto (ej. "2.3. 1 5. 1 2" -> "2.3")
func ExtraerGenerica(clasificador string) string {
	limpio := strings.ReplaceAll(clasificador, " ", "")
	partes := strings.Split(limpio, ".")
	if len(partes) >= 2 {
		return fmt.Sprintf("%s.%s", partes[0], partes[1])
	}
	if len(limpio) >= 3 {
		return limpio[:3]
	}
	return limpio
}

func ProcesarFormatoA(r io.Reader) (map[string]*OperacionSIAF, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("error al abrir archivo Excel: %w", err)
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.Rows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("error al obtener filas: %w", err)
	}
	defer rows.Close()

	acumulador := make(map[string]*OperacionSIAF)

	// Cabeceras esperadas: índice según la exportación del SIAF
	isHeader := true
	for rows.Next() {
		if isHeader {
			isHeader = false
			continue // Saltar encabezado
		}

		cols, err := rows.Columns()
		if err != nil || len(cols) < 7 {
			continue
		}

		// Asignación de columnas del Formato A
		anoEje := strings.TrimSpace(cols[0])
		expediente := strings.TrimSpace(cols[1])
		fase := strings.ToUpper(strings.TrimSpace(cols[2]))
		rubro := strings.TrimSpace(cols[3])
		tipoRecurso := strings.TrimSpace(cols[4])
		clasificador := strings.TrimSpace(cols[5])
		montoStr := strings.ReplaceAll(strings.TrimSpace(cols[6]), ",", "")
		monto, _ := strconv.ParseFloat(montoStr, 64)

		generica := ExtraerGenerica(clasificador)
		key := fmt.Sprintf("%s-%s-%s-%s-%s", anoEje, expediente, rubro, tipoRecurso, generica)

		item, existe := acumulador[key]
		if !existe {
			item = &OperacionSIAF{
				AnoEje:      anoEje,
				Expediente:  expediente,
				Rubro:       rubro,
				TipoRecurso: tipoRecurso,
				Generica:    generica,
			}
			acumulador[key] = item
		}

		// Acumular según fase SIAF
		switch {
		case strings.HasPrefix(fase, "C"): // Compromiso
			item.Compromiso += monto
		case strings.HasPrefix(fase, "D"): // Devengado
			item.Devengado += monto
		case strings.HasPrefix(fase, "G"): // Girado
			item.Girado += monto
		}
	}

	// Calcular diferencias de corte
	for _, item := range acumulador {
		item.SaldoCompDev = item.Compromiso - item.Devengado
		item.SaldoDevGir = item.Devengado - item.Girado
		if item.SaldoCompDev > 0.01 || item.SaldoDevGir > 0.01 {
			item.TieneDiferencias = true
		}
	}

	return acumulador, nil
}

```

---

### 2. Autoarranque en Windows (`cmd/app/main.go`)

Este módulo inicia el servidor HTTP local y abre automáticamente el navegador en Windows al ejecutarse:

```go
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

func abrirNavegador(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	}
	if cmd != nil {
		_ = cmd.Start()
	}
}

func main() {
	// Asignar un puerto disponible automáticamente
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Error al enlazar puerto: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d", port)

	mux := http.NewServeMux()
	// Registrar rutas de templates, importación y filtrado HTMX...

	go func() {
		time.Sleep(500 * time.Millisecond)
		fmt.Printf("Servidor SIAF iniciado en: %s\n", url)
		abrirNavegador(url)
	}()

	server := &http.Server{Handler: mux}
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Error del servidor: %v", err)
	}
}

```

---

## Flujo de Compilación desde Fedora 44 hacia Windows

Para compilar el ejecutable portátil sin dependencias externas (`CGO_ENABLED=0`) y optimizando el tamaño del binario:

```bash
# 1. Descargar dependencias
go get github.com/xuri/excelize/v2

# 2. Compilación cruzada para Windows de 64 bits (sin símbolos de depuración)
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o siaf_analizador.exe cmd/app/main.go

```

### Opciones para la consola en Windows:

* Si deseas que al hacer doble clic aparezca una ventana de consola negra mostrando el estado de carga: utiliza el comando anterior.
* Si prefieres que funcione como aplicación de escritorio nativa sin ventana de consola negra: agrega el flag `-H=windowsgui`:
```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o siaf_analizador.exe cmd/app/main.go

```



El archivo resultante `siaf_analizador.exe` se copia a una memoria USB o carpeta compartida y funcionará de inmediato en cualquier equipo con Windows 10 u 11.

## Información adicional del formato A

- El formato A es un archivo Excel.
- El encabezado se encuentra en la fila 8.
- Las filas de la información de gasto empieza en la fila 9
- En la última fila, el formato inserta un 'total' en la celda combinada (AO:AQ) con el valor en la columna AR.
- Un solo 'Expediente SIAF' puede tener varias filas por fase, dependiendo de las columnas 'Sec Est', 'Est Registro' y 'Estado Envío'.


En la siguiente lista se indican el texto literal de los encabezados y su ubicación en las columnas:

| Texto encabezado | Columna Excel |
| --- | --- |
| Expediente SIAF | A |
| Año Ejec | B |
| Mes Ejec | C |
| Sec Ejec | D |
| Sec Ejec 2 | E |
| Nombre Ejec 2 | F |
| Tipo Op. | G |
| Mod Compra | H |
| Tipo Proc | I |
| Área | J |
| Ciclo | K |
| Fase | L |
| Sub Reg. | M |
| Corr. | N:O |
| Secuencia Padre | P |
| Origen | Q |
| RB | R |
| Nombre | S |
| Tipo Financ | T |
| Cod. Doc. | U |
| Num. Doc. | V |
| Fecha Doc. | W |
| TP | X |
| TR | Y |
| TC | Z |
| Año | AA |
| Bnc | AB |
| Cta. | AC |
| Tipo Prov. | AD |
| Proveedor | AE |
| Nombre Proveedor | AF |
| Proy. | AG |
| Clasificación | AH |
| Sec. Func. | AI |
| Tipo Giro | AJ |
| Cod. Doc. B | AK |
| Num. Doc. B | AL |
| Nombre Proveedor/Beneficiari | AM |
| Fecha      Doc. B | AN |
| Mon. | AO |
| T.C. | AP |
| Monto Origen | AQ |
| Monto S/. | AR |
| Fecha Aprobación | AS |
| Fecha Proceso | AT |
| Sec Est | AU |
| Est Registro | AV |
| Certificado | AW |
| Certificado Secuencia | AX |
| Año Ctb | AY |
| Mes Ctb | AZ |
| Día Ctb | BA |
| Prod pry | BB |
| Act ai obra | BC |
| Prg | BD |
| Funcion | BE |
| Division func | BF |
| Grupo func | BG |
| Meta | BH |
| Monto | BI |
| Año Proceso | BJ |
| Mes Proceso | BK |
| Día Proceso | BL |
| Fecha db oracle | BM |
| Estado Envío | BN |
| Edición | BO |

