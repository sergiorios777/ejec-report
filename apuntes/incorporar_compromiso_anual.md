# Incorporar Compromiso Anual en el módulo Certificados

## Relación entre Certificados, Compromisos Anuales y Expedientes SIAF
### Los certificados, estructura y operaciones
- Desde el punto de vista operativo un certificado es la denominación general para un conjunto de certificaciones, los cuáles se pueden definir como secuencias del certificado, generalmente cada secuencia del certificado (certificación) está asociado a un rubro solamente, aunque no descarto que varias certificaciones puedan tener el mismo rubro cuando se hacen manualmente, para la adquisición de bienes y servicios se generan en el SIGA.
- La estructura básica de una certificación tiene es: un rubro, una meta (secuencia funcional - sec. func.), clasificadores y sus montos.
- El formato `PCA_Certificaciones_Compromiso_*` contiene la información de los certificados en sus fases de certificación y Compromiso Anual, y se identifican a través de la columna `tipoCertificado` que puede tener los valores de `Certificación` o `Compromiso Anual`.
- En el formato `PCA_Certificaciones_Compromiso_*` cada certificado tiene un número único (columna `certificado`) y cada certificación asociada a un rubro específico se identifica en la columna `secuencia`. Por ejemplo:
  
  | certificado | secuencia | rubro |    monto  | tipoCertificado | tipoRegistro |
  | ----------- | --------- | ----- | --------- | --------------- | ------------ |
  |         289 |         1 |     7 | 405516.46 | Certificación   | OP.INICIAL   |
  |         289 |         2 |     8 | 292426.48 | Certificación   | OP.INICIAL   |
  |         289 |         3 |     9 | 880240.97 | Certificación   | OP.INICIAL   |
  
- De esta manera, aunque existe un certificado (el número 289) se pueden identificar tres certificaciones (secuencias) 1, 2 Y 3, asociados a un rubro específico dentro del certificado. Un identificador único para las certificaciones está dado por la combinación `certificado - secuencia`. 

- Sin embargo, para registrar operaciones de `AMPLIACION` o `REBAJA` sobre el certificado, se realizan a través de las certificaciones, y es necesario considerar los valores las columnas `SecFunc` (secuencia funcional también se llama meta) y `clasificador`, para conseguir el identificador único de la operación que se registra en el formato (OP.INICIAL, AMPLIACION, REBAJA), por ejemplo:

  | certificado | secuencia | rubro | secFunc | clasificador |    monto   | tipoCertificado | tipoRegistro |
  | ----------- | --------- | ----- | ------- | ------------ | ---------- | --------------- | ------------ |
  |         289 |         1 |     7 |      35 | 2.3.1.3.1.1  |  405516.46 | Certificación   | OP.INICIAL   |
  |         289 |         1 |     7 |      35 | 2.3.1.3.1.1  |  364079.73 | Certificación   | AMPLIACION   |
  |         289 |         1 |     7 |      35 | 2.3.1.3.1.1  | -364079.73 | Certificación   | REBAJA       |
  |         289 |         2 |     8 |       4 | 2.3.1.3.1.1  |  292426.48 | Certificación   | OP.INICIAL   |
  |         289 |         2 |     8 |       7 | 2.3.1.3.1.1  | 2539925.09 | Certificación   | OP.INICIAL   |
  |         289 |         2 |     8 |       4 | 2.3.1.3.1.1  |  -13094.43 | Certificación   | REBAJA       |
  |         289 |         2 |     8 |       4 | 2.3.1.3.1.1  | -166213.37 | Certificación   | REBAJA       |
  |         289 |         2 |     8 |       7 | 2.3.1.3.1.1  |  -43822.73 | Certificación   | REBAJA       |
  |         289 |         2 |     8 |       7 | 2.3.1.3.1.1  |    -394400 | Certificación   | REBAJA       |
  |         289 |         2 |     8 |       7 | 2.3.1.3.1.1  |  226423.64 | Certificación   | AMPLIACION   |
  |         289 |         2 |     8 |      75 | 2.3.1.3.1.1  |      48495 | Certificación   | AMPLIACION   |
  |         289 |         3 |     9 |       7 | 2.3.1.3.1.1  |     628611 | Certificación   | OP.INICIAL   |
  |         289 |         3 |     9 |      75 | 2.3.1.3.1.1  |  880240.97 | Certificación   | OP.INICIAL   |
  |         289 |         3 |     9 |      75 | 2.3.1.3.1.1  |     -74173 | Certificación   | REBAJA       |
  |         289 |         3 |     9 |       7 | 2.3.1.3.1.1  |    7529.96 | Certificación   | REBAJA       |
  |         289 |         3 |     9 |      75 | 2.3.1.3.1.1  |       0.73 | Certificación   | AMPLIACION   |
  
- De la tabla anterior podemos observar lo siguiente:
  * La combinación `certificado - secuencia` identifica las certificaciones del certificado y cada certificación solo tiene un rubro asociado.
  * Una certificación puede tener uno o varias secuencias funcionales (metas) y aunque no es explícito en nuestro ejemplo, también cada meta puede tener uno o varios clasificadores.
  * Al crearse una certificación la combinación de las columnas `certificado - secuencia - secFunc - clasificador` parece crear un identificador único y se le asigna el tipo de registro (`tipoRegistro`) Operación Inicial `OP.INICIAL`. Sin embargo, la combinación de columnas anterior puede variar y lograr mantener su propiedad de identificador único, para hacerlo debemos reemplazar `secuencia` por `rubro`.
  * La operación (`tipoRegistro`) de `REBAJA` opera su valor negativo sobre un certificado, secuencia, secuencia funcional y clasificador específico, es decir, afecta a la fila utilizando el identificador `certificado - secuencia - secFunc - clasificador`.
  * La operación (`tipoRegistro`) de `AMPLIACION` opera su valor sobre un certificado, secuencia, secuencia funcional y clasificador específico, es decir, afecta a la fila utilizando el identificador `certificado - secuencia - secFunc - clasificador`. Sin embargo, también puede crear una combinación nueva como observaciones en la línea Certificado 289, secuencia 2, rubro 8, secuencia funcional 75, clasificador 2.3.1.3.1.1.
  
### El Compromiso Anual
- Los certificados pueden tener uno o varios Compromisos Anuales.
- Cada Compromiso Anual tiene su propio número en la columna `secuencia`, y se puede identificar de manera similar a las certificaciones mediante la combinación de las columnas `certificado - secuencia`. Por ejemplo:

  | certificado | secuencia | rubro |    monto  |  tipoCertificado  | tipoRegistro |
  | ----------- | --------- | ----- | --------- | ----------------- | ------------ |
  |         289 |         4 |     7 | 405516.46 | Compromiso Anual  | OP.INICIAL   |
  |         289 |         5 |     8 | 292426.48 | Compromiso Anual  | OP.INICIAL   |
  |         289 |         6 |     9 | 880240.97 | Compromiso Anual  | OP.INICIAL   |

- Para identificar la certificación al que está asociado el compromiso anual se debe verificar y comparar (con el tipoCertificado `Certificación`) la combinación de las columnas `certificado - rubro - secFunc - clasificador`. ¿Sería conveniente crear tablas para listar e identificar rápidamente los certificados sus certificaciones y compromisos anuales rápidamente para el procesamiento de la información?
- Al revisar las columnas Secuencia funcional (`secFunc`) y `clasificador` para el tipo de registro `Compromiso Anual` podemos analizar las operaciones sobre los compromisos anuales y la identificación de las certificaciones asociales, por ejemplo:

  | certificado | secuencia | rubro | secFunc | clasificador |    monto   | tipoCertificado  | tipoRegistro |
  | ----------- | --------- | ----- | ------- | ------------ | ---------- | ---------------- | ------------ |
  | 289 | 4 | 7 | 35 | 2.3.1.3.1.1 | 405516.46 | Compromiso Anual | OP.INICIAL |
  | 289 | 5 | 8 | 4 | 2.3.1.3.1.1 | 292426.48 | Compromiso Anual | OP.INICIAL |
  | 289 | 5 | 8 | 7 | 2.3.1.3.1.1 | 2539925.09 | Compromiso Anual | OP.INICIAL |
  | 289 | 6 | 9 | 7 | 2.3.1.3.1.1 | 628611 | Compromiso Anual | OP.INICIAL |
  | 289 | 6 | 9 | 75 | 2.3.1.3.1.1 | 880240.97 | Compromiso Anual | OP.INICIAL |
  | 289 | 4 | 7 | 35 | 2.3.1.3.1.1 | -364049.73 | Compromiso Anual | REBAJA |
  | 289 | 5 | 8 | 7 | 2.3.1.3.1.1 | -438222.73 | Compromiso Anual | REBAJA |
  | 289 | 6 | 9 | 75 | 2.3.1.3.1.1 | -89850.27 | Compromiso Anual | REBAJA |
  | 289 | 4 | 7 | 35 | 2.3.1.3.1.1 | 364049.73 | Compromiso Anual | AMPLIACION |
  | 289 | 6 | 9 | 7 | 2.3.1.3.1.1 | -7529.96 | Compromiso Anual | REBAJA |
  | 289 | 4 | 7 | 35 | 2.3.1.3.1.1 | -333981.81 | Compromiso Anual | REBAJA |
  | 289 | 5 | 8 | 7 | 2.3.1.3.1.1 | 438222.73 | Compromiso Anual | AMPLIACION |
  | 289 | 6 | 9 | 75 | 2.3.1.3.1.1 | 74173 | Compromiso Anual | AMPLIACION |
  | 289 | 4 | 7 | 35 | 2.3.1.3.1.1 | 333981.81 | Compromiso Anual | AMPLIACION |
  | 289 | 5 | 8 | 7 | 2.3.1.3.1.1 | -240971.36 | Compromiso Anual | REBAJA |
  | 289 | 5 | 8 | 4 | 2.3.1.3.1.1 | -13094.43 | Compromiso Anual | REBAJA |
  | 289 | 5 | 8 | 7 | 2.3.1.3.1.1 | -169537.79 | Compromiso Anual | REBAJA |
  | 289 | 5 | 8 | 4 | 2.3.1.3.1.1 | -166213.37 | Compromiso Anual | REBAJA |
  | 289 | 5 | 8 | 7 | 2.3.1.3.1.1 | -1499804.82 | Compromiso Anual | REBAJA |

- De la tabla anterior podemos indicar lo siguiente:
  * **Relación entre la `Certificación` y el `Compromiso Anual`**. En las líneas con la secuencia número 4, observamos la combinación de columnas: certificado 289, rubro 7, y al compararlas con las `certificaciones`, vistas anteriormente podemos deducir que corresponde a la certificación con la combinación `certificado - secuencia` '289 - 1'. De manera similar si observamos las líneas con la secuencia número 5 tienen la combinación de columnas certificado 289 y rubro 8 y al compararlas con las `certificaciones` podemos deducir que corresponde a la certificación con la combinación `certificado - secuencia` '289 - 2' y las filas con la secuencia número 6 que muestran la combinación `certificado - rubro` '289 - 9', corresponde a a la certificación con la combinación `certificado - secuencia` '289 - 3'.
  * Las operaciones de `AMPLIACION` Y `REBAJA` tienen las mismas reglas que las indicadas anteriormente para la certificación.
  
### Relación del Compromiso Anual con el Expediente SIAF en el Formato A
- En Formato A los Expedientes SIAF se relaciona directamente con el compromiso anual a través de dos columnas llamadas `Certificado` y `Certificado Secuencia`(en el Formato A). La columna `Certificado Secuencia` tiene un saldo de línea entre palabras, en el formato A en realidad es así `Certificado\nSecuencia`. Por ejemplo, si vemos solo las columnas `Expediente SIAF`, `Certificado` y `Certificado Secuencia` del Formatos A, se ven así:

| Expediente SIAF | Fase | Sub Reg. | Corr. | Secuencia Padre | Certificado | Certificado Secuencia |
| --------------- | ---- | -------- | ----- | --------------- | ----------- | --------------------- |
| 0000003711 | G | 0003 | 0001 | 1 | 0000000289 | 0002 |
| 0000003741 | G | 0003 | 0001 | 1 | 0000000289 | 0002 |
| 0000003742 | G | 0005 | 0001 | 1 | 0000000289 | 0002 |
| 0000003742 | G | 0006 | 0001 | 2 | 0000000289 | 0002 |
| 0000003744 | G | 0003 | 0001 | 1 | 0000000289 | 0002 |
| 0000004056 | G | 0003 | 0001 | 1 | 0000000289 | 0002 |
| 0000000268 | C | 0001 | 0001 | 1 | 0000000289 | 0004 |
| 0000000268 | C | 0002 | 0001 | 2 | 0000000289 | 0005 |
| 0000000268 | C | 0003 | 0001 | 3 | 0000000289 | 0006 |
| 0000000268 | C | 0003 | 0001 | 3 | 0000000289 | 0006 |
| 0000000268 | D | 0004 | 0001 | 1 | 0000000289 | 0004 |
| 0000000268 | D | 0005 | 0001 | 2 | 0000000289 | 0005 |
| 0000000268 | D | 0006 | 0001 | 3 | 0000000289 | 0006 |
| 0000000268 | D | 0006 | 0001 | 3 | 0000000289 | 0006 |
| 0000000268 | G | 0007 | 0001 | 1 | 0000000289 | 0004 |
| 0000000268 | P | 0007 | 0001 | 1 | 0000000289 | 0004 |
| 0000000268 | P | 0008 | 0001 | 2 | 0000000289 | 0005 |
| 0000000268 | G | 0008 | 0001 | 2 | 0000000289 | 0005 |
| 0000000268 | G | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000268 | G | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000268 | P | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000268 | P | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | C | 0001 | 0001 | 1 | 0000000289 | 0004 |
| 0000000269 | C | 0002 | 0001 | 2 | 0000000289 | 0005 |
| 0000000269 | C | 0003 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | C | 0003 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | D | 0004 | 0001 | 1 | 0000000289 | 0004 |
| 0000000269 | D | 0005 | 0001 | 2 | 0000000289 | 0005 |
| 0000000269 | D | 0006 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | D | 0006 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | G | 0007 | 0001 | 1 | 0000000289 | 0004 |
| 0000000269 | P | 0007 | 0001 | 1 | 0000000289 | 0004 |
| 0000000269 | G | 0008 | 0001 | 2 | 0000000289 | 0005 |
| 0000000269 | P | 0008 | 0001 | 2 | 0000000289 | 0005 |
| 0000000269 | G | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | G | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | P | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000269 | P | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | C | 0001 | 0001 | 1 | 0000000289 | 0004 |
| 0000000270 | C | 0002 | 0001 | 2 | 0000000289 | 0005 |
| 0000000270 | C | 0003 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | C | 0003 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | D | 0004 | 0001 | 1 | 0000000289 | 0004 |
| 0000000270 | D | 0005 | 0001 | 2 | 0000000289 | 0005 |
| 0000000270 | D | 0006 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | D | 0006 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | G | 0007 | 0001 | 1 | 0000000289 | 0004 |
| 0000000270 | P | 0007 | 0001 | 1 | 0000000289 | 0004 |
| 0000000270 | P | 0008 | 0001 | 2 | 0000000289 | 0005 |
| 0000000270 | G | 0008 | 0001 | 2 | 0000000289 | 0005 |
| 0000000270 | G | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | P | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | P | 0009 | 0001 | 3 | 0000000289 | 0006 |
| 0000000270 | G | 0009 | 0001 | 3 | 0000000289 | 0006 |

- La equivalencia entre columnas del formato `PCA_Certificaciones_Compromiso_*` y del `Formato A`es:

| Columna en `PCA_Certificaciones_Compromiso_*` | Columna en `Formato A` |
| --------------------------------------------- | ---------------------- |
| `certificado`                                 | `Certificado`          |
| `secuencia`                                   | `Certificado Secuencia` o `Certificado\nSecuencia` |

- El formato de las columnas `Certificado` y `Certificado Secuencia` (Formato A) son una cadena de 10 dígitos con ceros a la izquierda, p.e. '0000000289', '0000001110', '0000002358'; y una cadena de 4 dígitos con ceros a la izquierda, p.e.: '0001', '0002', '0003', respectivamente.

## Pestaña Compromiso Anual
En el módulo Certificados de la aplicación, es necesario agregar la pestaña 'Compromiso Anual' en la cual se debe ingresar un número de certificado y ver en la tabla resultante los compromisos anuales, por ejemplo:

[Tabla de resultado]:
| CA Nº | Rubro | Tipo Oper. | CA | C | D | G | Saldo CA - C | Saldo C - D | Saldo D - G |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 204-001 | 07 | N | 500.00 | 500.00 | 400.00 | 300.00 | 0.00 | 100.00 | 100.00 |

* Tipo Oper. : Es tipo de operación y se encuentra en el Formato A, que se relaciona con el Compromiso Anual, solo es necesario identificar el tipo de operación de un solo Expediente SIAF para identificar el tipo de operación del Compromiso Anual.
* Si el tipo de operación es 'N' la tabla debe mostrar el RUC y Razón Social/Nombre del proveedor (también se encuentra en el Formato A). 
* Se puede agregar el botón 'Exp. SIAF' y mostrarlo en la pestaña 'Expedientes SIAF'.

## Modificar Pestañas Expedientes SIAF
- La tabla de resultados debe agregar el compromiso anual asociado al expediente siaf, se puede mostrar la combinación de columnas 'certificado-secuencia' para identificarlos.

## Sugerencias y Preguntas
- Analiza si la aplicación se puede beneficiar si normalizamos la información de la base de datos:
  * Asignar un id a los certificados (el número único actual puede servir).
  * Las certificaciones también necesitan un id, en el formato los podemos identificar con la combinación de `certificado` y `secuencia` cuando la columna `tipoCertificado` = 'Certificación', aunque podemos intercambiar la columna `secuencia` por la columna `rubro`.
  * Asignar un id a los compromisos anuales, en el formato los podemos identificar con la combinación de `certificado` y `secuencia` cuando la columna `tipoCertificado` = 'Compromiso Anual' y se relaciona con la certificación mediante la combinación `certificado - rubro`.
  * Cada una de estas tablas puede almacenar información específica para ser consultada rápidamente.
  
## Archivos de ejemplo
- Se puede encontrar el Formato A en: `@apuntes/Formato_A.xlsx`
- Se puede encontrar el formato `PCA_Certificaciones_Compromiso_*.csv` en: `@apuntes/PCA_Certificaciones_Compromiso_2026.csv`
