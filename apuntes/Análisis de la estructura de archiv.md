# Análisis de la estructura de archivos Excel generados en la aplicación CUT MEF

## Reporte techos financieros
Es un archivo de Excel con extensión '.xls'
Tiene una estructura un poco desordenada, pero cumple con las siguientes características:

### Sección de identificación

| Celda | Información que contiene |
| ----- | ----------- |
| E8    | Nombre de la entidad, por ejemplo, "MUNICIPALIDAD DISTRITAL DE PUNCHANA" |
| E9    | Nombre descriptivo del rubro, por ejemplo, "FONDO DE COMPENSACION MUNICIPAL" |
| E10   | Nombre descriptivo del tipo de recurso, por ejemplo, "SUB CUENTA - FONCOMUN" |

### Sección de información tabulada
Contiene la información de los ingresos del tipo de recursos, a esto en la CUT MEF se llama Techo Financiero.
El encabezado se encuentra en la fila 11:

| Celda | Información que contiene |
| ----- | ------------------------ |
| F11   | Encabezado "AÑO" |
| I11   | Encabezado "MES" |
| N11   | Encabezado "DIA" |
| Q11   | Encabezado "TECHO FINANCIERO" |
| V11   | Encabezado "CONCEPTO" |

Los datos se encuentran a partir de la fila 12:

| Celdas | Información que contiene |
| ----- | ------------------------ |
| F12...n   | Valor para año, por ejemplo, "2026" |
| I12...n   | Valor para mes, por ejemplo, "Octubre" |
| N12...n   | valor para día, por ejemplo, "13" |
| R12...n   | valor para techo financiero, por ejemplo, "2,261,222.67" |
| V12...n   | valor para concepto, por ejemplo, "ASIGNACION", "INTERESES" |

Fin de los datos en la tabla tabulada: En el Excel se puede identificar el fin de los datos tabulados si en la Columna L (la última fila) tiene el texto "TOTAL"; también la última fila de la columna R es el monto total acumulado.
