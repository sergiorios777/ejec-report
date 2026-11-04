# Módulo Flujo de Caja

## Características del módulo:
- Permite comparar los ingresos registrados en el módulo ingresos con los gastos procesados del Formato A en el módulo gastos, y obtener el saldo resultante (Ingreso menos Gasto).
- La comparación debe mostrar además los saldos acumulados.
- La tabla resultante debe mostrar un color diferente para aquellas líneas que tienen ingresos proyectados (falta implementar en la tabla de la bd de ingresos una bandera 'EsProyectado') en los meses donde están proyectados.
- Debe mostrar algunas "alertas" cuando el gasto acumulado es mayor al ingreso acumulado.
- La tabla resultante se debe poder filtrar utilizando los siguientes criterios:
  * Año.
  * Mes (como límite de comparación).
  * Rubro.
  * Tipo de Recurso.
  * Categoría (Gastos corrientes y Gastos de capital).

## Característica de la vista
- La vista tiene al menos 4 secciones:
  * Sección 1. Filtros.
  * Sección 2. Botones de informes.
  * Sección 3. Tabla de resultados.
  * Sección 4. Sección de alertas.
  
- La tabla de resultados propuesta tiene la siguiente estructura:
  * Sección 1. Ingresos. Esta sección debe mostrar en las filas la siguiente agrupación:
    - Categoría. Distribución para Gasto Corriente y Gasto de Capital. (Totalizado)
    - Rubro. Muestran los rubros registrados. (Totalizado)
    - Tipo de Recurso. Muestra los tipo de registro registrados.
    - Total Ingresos.
  * Sección 2. Gastos. Esta sección debe mostrar en las filas la siguiente agrupación:
    - Categoría. Distribución para Gasto Corriente y Gasto de Capital. (Totalizado)
    - Rubro. Muestran los rubros registrados. (Totalizado)
    - Tipo de Recurso. Muestra los tipo de registro registrados.
    - Total Ingresos.
  * Sección 3. Saldos. Esta sección debe mostrar en las filas la siguiente agrupación:
    - Categoría. Distribución para Gasto Corriente y Gasto de Capital. (Totalizado)
    - Rubro. Muestran los rubros registrados. (Totalizado)
    - Tipo de Recurso. Muestra los tipo de registro registrados.
    - Total Ingresos.
  * Sección 4. Flujo acumulado. Esta sección debe mostrar en las filas la siguiente agrupación:
    - Categoría. Distribución para Gasto Corriente y Gasto de Capital. (Totalizado)
    - Rubro. Muestran los rubros registrados. (Totalizado)
    - Tipo de Recurso. Muestra los tipo de registro registrados.
    - Total Ingresos.
