# Módulo de certificados

## Funciones principales:
El módulo de certificados permitirá realizar lo siguiente:
- Importar información sobre certificados y su compromiso anual a partir del archivo descargado de HOGI MEF (se detalla más adelante), la información se guarda en la BD.
- Este módulo procesará la información importada para obtener informes de ejecución del certificado en las fases del compromiso anual, compromiso, devengado y girado.
- Utiliza información vinculada del Formato A, ya incorporada (quizá se deba modificar la importación de información del Formato A) a la BD, utilizando la columna 'Certificado'. Esto permitirá realizar una revisión a nivel de clasificador y meta, es decir, saber qué rubro, metas y clasificador se están ejecutando en las fases de compromiso anual (CA), compromiso (C), devengado (D) y girado (G). Los certificados no tienen un tipo de recurso asignado, por lo tanto, se debe totalizar a nivel de rubro, meta (sec. func.) y clasificador. 

## Vista de trabajo:
- La vista de trabajo debe tener un resumen anual de los ingresos totales por rubros y genéricas de gasto, de preferencia en una tabla con las filas rubro y genérica de gasto, y las columnas las fases Certificado (CE), CA, C, D, G, Saldo CE - CA, Saldo CA - C, Saldo C - D, Saldo D - G y Total Saldo (suma de las columnas 'Saldo')
- Si es posible un gráfico que muestre por defecto los la ejecución del rubro 07 fondo de compensación municipal (foncomun) y la genérica de gasto 2.3, en un gráfico de barras que comparen las fases CE, CA, C, D y G. Este gráfico debe permitir seleccionar los rubros y genéricas disponibles.
- En la parte de abajo se deben mostrar una tabla con la lista de los certificados disponibles, indicando rubro, generica, las fases de ejecución y los saldos correspondientes. Es conveniente que este cuadro esté paginado a máximo 100 certificados por página, pues pueden existir hasta 5000 certificados al año.
- Es conveniente disponer de un bloque de filtros para año, rubro, meta (sec. func.), generica y un campo para buscar número de certificado.
- Cada fila de la lista de certificados debe permitir visualizar un modal con el detalle de los rubros, metas y clasificadores de la certificación y su ejecución por las fases de ejecución y sus saldos.
- Es conviente tener una segunda pestaña en cual nos permita digitar un número de certificado y nos muestre los expedientes SIAF relacionados, indicar el TR afectado y las diferentes fases de ejecución (C, D, G, Saldos). Arriba de la tabla de expedientes siaf se puede mostrar el monto de compromiso anual para el certificado, de manera que tengamos de una vista mucha información relevante. 

## Importación de la información en archivo CSV:
- El MEF a través de su HOGI permitir la descarga de archivos CSV que facilitan el análisis. Para nuestro caso utilizaremos el formato llamado `PCA_Certificaciones_Compromiso_xxxxxxx.csv`. El archivo csv está separado por comas y un ejemplo de su contenido es el siguiente:

```csv
anoEje,sectorDpto,pliegoProvincia,ejecutora,descEjecutora,secEjec,certificado,secuencia,correlativo,rubro,nombreRubro,codDoc,numDoc,fechaDoc,proveedor,clasificador,nombreClasificador,secFunc,moneda,tipoCambio,fechaProceso,monto,tipoCertificado,tipoRegistro,glosa
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,34,1,7,07,FONDO DE COMPENSACION MUNICIPAL,000,OFIC N 040-2026-SGRH,15/01/2026,,2.1.1.8.1.1,OBREROS PERMANENTES,43,S/.,0,16/06/2026,-174000,Certificación,REBAJA,"(TR-07/A) POR LA COBERTURA PARA EL PAGO DE LA PLANILLA DEL PERSONAL PAP CORRESPONDIENTE DE ENERO A DICIEMBRE, PROV N280-2026-GPO"
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,2257,1,1,07,FONDO DE COMPENSACION MUNICIPAL,086,8229-2026-GPO-MPM,16/06/2026,,2.1.1.8.1.1,OBREROS PERMANENTES,62,S/.,0,16/06/2026,3395.22,Certificación,OP.INICIAL,"POR LA PLANILLA PAP GENERAL CORRESPONDIENTE AL MES DE JUNIO 2026, SEGUN OFICIO N° 1282-2026-SGGRH-GAF-MPM"
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,2487,4,1,00,RECURSOS ORDINARIOS,230,OF NRO 1546-2026-SGG,14/07/2026,,2.1.1.8.1.1,OBREROS PERMANENTES,4,S/.,0,14/07/2026,26002.24,Compromiso Anual,OP.INICIAL,"COMPROMISO ANUAL POR LA PLANILLA GENERAL PAP CORRESPONDIENTE AL MES DE JULIO 2026, SEGUN OFICIO N° 1546-2026-SGGRH-GAF-MPM"
```

- La primera fila son de encabezados.
- La columna 'monto' puede tener valores negativos o positivos, según lo indicado en la columna 'tipoRegistro', debe sumarse positivos y negativos para obtener un monto equilibrado final.
- La columna 'tipoCertificado' puede tener los valores 'Certificación' referida al certificado en sí mismo, y el valor 'Compromiso Anual' referida a la primer fase de ejecución del gasto, cuando se compromete un documento formal para su pago.

## La relación entre Certificado y Formato A
El certificado que se va a importar en la aplicación `PCA_Certificaciones_Compromiso` e identifica al certificado a través de su columna `certificado` que es un valor numérico entero. En el Formato A está presente la columna `Certificado`que tiene valores tipo cadena pero con dígitos numéricos de la forma: `0000000203`, `0000001596`, `0000003080`; los cuales deben ser convertidos a valores numéricos con la finalidad de poder relacionar la información de los dos formatos.
