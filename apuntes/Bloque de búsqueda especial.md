# Bloque de filtros de búsqueda especial

## Funciones del bloque:
   - Identificar los certificados, compromiso anual, y expedientes SIAF a través de criterios específicos.
   - Los criterios de búsqueda específicos son:
     * __Proveedor__. A través del número de RUC o Nombre del proveedor (razón social), esta información se encuentra en el Formato A, el formato `PCA_Certificaciones_Compromiso_*` solo tiene el número del RUC del proveedor.
     * __Clasificador__. A través del clasificador de gasto, en su forma de código (números y puntos), esta información se encuentra tanto en el Formato A como el formato `PCA_Certificaciones_Compromiso_*`.
     * __Tipo de Operación__. A través del tipo de operación del gasto (`A`, `AV`, `N`, `TF`, etc), esta información se encuentra en el Formato A.
     * __Proyecto__. A través del código de proyecto que se encuentra en la columna `Prod pry` del Formato A, El formato `PCA_Certificaciones_Compromiso_*` no tiene una columna específica para eso, pero se puede identificar a través de su columna `secFunc` (secuencia funcional o meta) si la comparamos con un valor equivalente en la columna `Sec.\nFunc.` del Formato A debe tenerse presente que el formato `PCA_Certificaciones_Compromiso_*` tienes valores numéricos enteros y el Formato A tiene valores de cadena con 4 dígitos numéricos con ceros a la izquierda (p.e.: '0002', '0069', '0136', etc.)
     * __Meta (Sec. Func.)__. A través del número de la meta presupuestal (secuencia funcional). Debe permitir ingresar tanto números simples como cadenas con valores numéricos (p.e.: '0002', '0069', '0136', etc.).
     * __Fecha inicial/final__. A través de la fecha de operación, en el Formato A podemos utilizar la columna `Fecha\nAprobación` y en el formato `PCA_Certificaciones_Compromiso_*` podemos utilizar la columna `fechaProceso`.
     * __Conjunto de números de expediente__. A través de un conjunto de expedientes escritos manualmente separados por comas hasta un máximo de 10.
     * __Texto de la glosa__. A través del texto de la glosa, solo para certificados y compomiso anual. 
     
## Sugerencias y preguntas
   - Es necesario revisar si el flujo de trabajo y la ingesta de información a partir de los formatos, permite realizar estas consultas.
   - No es necesario que sea un módulo separado, más bien puede ser otro bloque de filtros, que permanezca oculto dentro de una etiqueta semántica adecuada, que puede estar tanto en el módulo de gastos siaf (para consulta de expedientes siaf) como en el módulo de certificados (certificaciones, compromisos anuales y expedientes siaf).
