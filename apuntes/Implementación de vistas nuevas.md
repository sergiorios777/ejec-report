# Implementación de vistas de carga de archivos y vista de reportes

## Cambios generales:

### Uso de layouts
- Actualmente la vista index y las vistas iniciales de los hace las veces de un layouts en la aplicación, sin embargo, debemos avanzar a darle un poquito más de complejidad en nuestra gestión de vistas a cambio de una estructura más mantenible.
- Evalúa las vistas en la carpeta `@web/templates` para utilizar templates adecuados, por ahora sugiero uno que tenga una estructura sencilla: una sección superior (tipo línea como ahora) donde ubiquenos información relevante como nombre la aplicación y nombre del usuario (implementación futura), un sidebar donde coloquemos los accesos de los módulos que desarrollamos y podemos ir agregando, según vayamos evolucionando la aplicación, y un cuerpo del lado derecho que hace las veces de nuestro contenedor principal.
- Analiza las mejores prácticas de la industria en Go para estos casos.

### Uso de estilos en `@static\css`
- Varias vistas principales de `@web/templates` tiene declaración de estilos personalizados en la misma vista, por favor analiza con detalle y mueve estos estilos a un archivo 'app.css'.

## Vista dedicada de Carga de Archivos:
- Sin hacer modificaciones al funcionamiento actual de los módulos, por favor, diseña una vista dedicada para la carga de archivos y su procesamiento, así también, agrega una línea informativa por archivo para saber la fecha que fue 'subida' y procesada por la aplicación.
- Los archivos a procesar son:

  | Módulo | Archivo | Tipo |
  | ------ | ------- | ---- |
  | Ingresos municipales | formato de ingresos según modelo | .xlsx, .ods |
  | Ingresos municipales | Formato B SIAF (por implementar, solo mostrarlo) | .xlsx |
  | Gastos SIAF | Formato A SIAF | .xlsx |
  | Certificados | Formato `PCA_Certificaciones_Compromisos_*` | .csv |

## Vista dedicada de Reportes:
- Sin hacer modificaciones al funcionamiento actual de los módulos, por favor, crea una vista dedicada a los reportes, por ahora contendrá en lista de reportes uno solo: 'Certificado, Compromiso Anual y Expedientes detallado'.

### Vista de exportación del reporte
- Este reporte 'Certificado, Compromiso Anual y Expedientes detallado' debe enviarnos a una vista dedicada que tendrá dos secciones, una sección de filtros (ver los filtros simples y avanzados del módulo de certificados) y dos botones de exportación, uno para excel y otro para pdf. Esta vista dedicada del reporte no mostrará los registros resultantes, sino que solo se podrán exportar. Cuando se exporte en pdf, por favor, que se abra en una pestaña nueva.
- La estructura del reporte, es una estructura en "Cascada", es decir, es de varios niveles:
  * 1. Certificado. Agrupa a compromisos anuales y expedientes SIAF.
  * 2. Compromiso Anual. Agrupa a los expedientes SIAF.
  * 3. Expedientes SIAF. 
- Cada uno de los niveles debe indicar cosas importantes.
  * 1. Certificado. Debe indicar la glosa, el documento de aprobación, fecha de aprobación y última fecha de compromiso anual (deberá evaluar sus compromisos anuales y determinar la fecha más reciente).
  * 2. Compromiso Anual. De indicar el proveedor (ruc y nombre), el tipo de operación, la glosa, el documento de aprobación, fecha de aprobación y última fecha de fase compromiso, deberá evaluar todas fase de compromiso (C) de sus expedientes SIAF y determibar la fecha más reciente.
  * 3. Expediente SIAF. Debe indicar el rubro, tipo de recurso, tipo y número de documento de las fases C y D, fecha de aprobación y última fecha de registro de la fase más reciente, es decir, deberá evaluar todas las fases del expediente SIAF (C, D y G) y determinar la más reciente.
- Los niveles deben tener adicionalmente la siguiente información de montos:
  1. Certificación (CE). Monto total certificado (Solo es aplicable al nivel Certificado).
  2. Compromiso Anual (CA). Monto total del compromiso anual (Solo es aplicable el nivel de CA).
  3. Compromiso (C). Monto total de la fase compromiso del expediente siaf.
  4. Devengado (D). Monto total de la fase devengado del expediente siaf.
  5. Girado (D). Monto total de la fase girado del expediente siaf.
  6. Saldo CE - CA. Diferencia del monto del certificado y totales de sus compromisos anuales, solo aplicable al nivel de certificado.
  7. Saldo CA - C. Diferencia del monto del compromiso anual y totales de sus fases compromisos de sus expedientes siaf, solo aplicable al nivel de compromiso anual.
  8. Saldo C - D. Diferencia del monto de la fase Compromiso y la fase devengado del expediente siaf.
  9. Saldo D - G. Diferencia del monto de la fase Devengado y la fase girado del expediente siaf.
- Debe existir una fila de totales por cada una de las nueve columnas indicadas.
- En la parte final, luego del detalle de los niveles indicados anteriormente deben existir las siguientes líneas:
  * Saldo CE - CA: total de la columna Saldo CE - CA.
  * Saldo CE - C: Suma del total de las columnas 'Saldo CE - CA' + 'Saldo CA - C'
  * Saldo CE - D: Suma del total de las columnas 'Saldo CE - CA' + 'Saldo CA - C' + 'Saldo C - D'
  * Saldo CE - G: Suma del total de las columnas 'Saldo CE - CA' + 'Saldo CA - C' + 'Saldo C - D' + + 'Saldo D - G'

