# Módulo de ingresos

## Funciones principales:
El módulo de ingresos permitirá realizar lo siguiente:
- Registrar los ingresos de la municipalidad por rubro y tipo de recurso.
- Identificará si un ingreso es una asignación (transferencias del tesoro, recursos autorizados, transferencias financieras, recaudación directa, etc.), interés o saldo de balance. Sugiero los códigos: A, I, S.
- Identificará si el origen (más ubicación del ingreso) es la cuenta única del tesoro (CUT), una cuenta en el banco de la Nación (BN) o alguna cuenta en otros bancos privados (BP).
- Creará registros distribuidos en 'gasto corriente' y 'gasto de capital' de los ingresos por rubros y tipos de recursos, utilizando un porcentaje que se utilizará durante todos los meses, pero, permitirá la modificación manual para realizar ajustes no previstos en el porcentaje. Por ejemplo, el rubro 07 fondo de compensación municipal, para los tipos de recurso 'A' y 'C' tiene una distribución del ingreso para gasto de: 95% para gasto corriente y 5% para gasto de capital; el rubro 18 canon y sobrecanon, regalías, renta de aduanas y participaciones, para los tipos de recurso 'H', 'L' y 'Q' tiene una distribución para gasto de capital de 100%, para los tipos de recurso 'K' y '17' tiene una ditribución de: 20% para gasto corriente y 80% para gasto de capital y para el tipo de recurso '13' se utilizará una distribución de 50% para gasto corriente y 50% para gasto de capital aunque casi siempre será modificado manualmente luego de que sea priorizado correctamente. Se debe permitir la edición de estos porcentajes, hay que guardarlos en la BD.

## Vista de trabajo:
- La vista de trabajo debe tener un resumen de los ingresos totales por rubros y tipos de recursos, de preferencia en una tabla con las filas rubro y tipo de recurso, y las columnas meses y total general.
- Si es posible un gráfico que muestre por defecto los ingresos del rubro 07 fondo de compensación municipal (foncomun) y el tipo de recurso (TR) A. Este gráfico debe permitir seleccionar los rubros y tr disponibles.
- En la parte de abajo se deben mostrar una tabla con la información de ingresos, paginada a 100 registros por página, en la cual se muestren los ingresos registrados y se puedan editar.
- Es necesario un formulario emergente para el ingreso manual mensual y la edición de los registros existentes.
- Es necesrio un modal para crear o editar los porcentajes de distribución por rubro y tipo de recurso.

## Importación de excel:
- Debido a la dinámica de trabajo y análisis, es necesario contar un un "importador" de ingresos que utilice un archivo de excel o de libreoffice (extrensión "ods") que permita agregar, o reemplazar registros existentes de los ingresos, esta archivo contendrá una lista ordenada con las siguientes columnas:
'Tipo Ingreso', 'Año', 'Rubro', 'Recurso', 'Origen', 'Mes', 'Monto Autorizado', 'Monto Acreditado'

Las claves son:
    Tipo Ingreso:
     - A: Asignación.
     - I: Interés.
     - S: Saldo de balance.

    Rubro:
     - 00: Recursos Ordinarios
     - 07: Fondo de Compensación Municipal
     - 08: Impuestos Municipales
     - 09: Recursos Directamente Recaudados
     - 13: Donaciones y Transferencias
     - 18: Canon y SobreCanon, Regalías, Renta de Aduanas y Participaciones.
     - 19: Créditos por Operaciones Oficiales de Crédito
     
    Recurso: (Se detallan más adelante)

    Origen:
     - CUT: Cuenta Única del Tesoro
     - BN: Cuenta del Banco de la Nación
     - BP: Cuenta de Bancos Privados.
     
    Mes: Expresión numérica del mes (ejemplo: 1: enero, 12: diciembre)
 
- La columna 'Monto Acreditado' es el monto que debe ser importado en la aplicación.
- La lista empieza tiene encabezado y empieza en la celda 'A1'.

## Los Rubros y Tipos de Recurso
El MEF publica las transferencias (asignaciones) de los ingresos a los gobiernos locales utilizando un código de recurso que difiere del utilizado en el SIAF para la ejecución de gastos, el siguiente cuadro relaciona estos códigos para unificar criterios de utilización en la aplicación:

| Rubro | Nombre del Rubro | Recurso (MEF) | Nombre Recurso (MEF) | Tipo de Recurso (TR) |
| --- | --- | --- | --- | --- |
| 00 | RECURSOS ORDINARIOS | 347 | IMPUESTOS DEROGADOS  | 0 |
| 00 | RECURSOS ORDINARIOS | 348 | PROYECTO TRANSPORTES RURALES PROVIAS | N |
| 00 | RECURSOS ORDINARIOS | 349 | COMEDORES, ALIMENTOS POR TRABAJO, HOGARES Y ALBERGUES  | P |
| 00 | RECURSOS ORDINARIOS | 356 | PROGRAMA DEL VASO DE LECHE  | L |
| 00 | RECURSOS ORDINARIOS | 388 | PROGRAMA DE ALIMENTOS Y NUTRICION PARA EL PACIENTE CON TUBERCULOSIS Y FAMILIA | S |
| 07 | FONDO DE COMPENSACION MUNICIPAL  | 011 | FONCOMUN RPIF LEY 32387  | C |
| 07 | FONDO DE COMPENSACION MUNICIPAL  | 458 | FONCOMUN | A |
| 07 | FONDO DE COMPENSACION MUNICIPAL  | 547 | SUB CUENTA - SALDOS DE TRANSFERENCIAS - FONCOMUN  | 3 |
| 08 | IMPUESTOS MUNICIPALES | 362 | TRAGAMONEDAS | 3 |
| 08 | IMPUESTOS MUNICIPALES | 729 | IMPUESTOS MUNICIPALES | 7 |
| 09 | RECURSOS DIRECTAMENTE RECAUDADOS | 516 | RECURSOS DIRECTAMENTE RECAUDADOS | 7 |
| 18 | CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES | 090 | CANON MINERO | H |
| 18 | CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES | 352 | RENTA DE ADUANAS | Q |
| 18 | CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES | 353 | CANON Y SOBRECANON PETROLERO | K |
| 18 | CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES | 354 | CANON FORESTAL | L |
| 18 | CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES | 507 | PLAN DE INCENTIVOS A LA MEJORA DE LA GESTION Y MODERNIZACION MUNICIPAL | 13 |
| 18 | CANON Y SOBRECANON, REGALIAS, RENTA DE ADUANAS Y PARTICIPACIONES | 556 | CANON Y SOBRECANON - IMPUESTO A LA RENTA | 17 |
| 13 | DONACIONES Y TRANSFERENCIAS | 18 | SUBCUENTA - TRANSFERENCIAS FINANCIERAS | 18 |
| 13 | DONACIONES Y TRANSFERENCIAS | 21 | SUBCUENTA - DONACIONES - DE ORGANISMOS INTERNACIONALES  | 21 |
| 19 | RECURSOS POR OPERACIONES OFICIALES DE CRÉDITO | B | ENDEUDAMIENTO INTERNO | B |
| 19 | RECURSOS POR OPERACIONES OFICIALES DE CRÉDITO | F | SUBCUENTA – ENDEUDAMIENTO – BONOS | F |

Esta información debe preservarse para consultas en la BD.
