# Análisis de códigos en 'Sec Est', 'Est Registro' y 'Estado Envío' en los registros del Formato A

## La columna 'Tipo Op.'

Para el análisis debemos incorporar el fitrado de los registros a través de la columna 'Tipo Op.' (tipo de operación), las operaciones recurrentes son:

| tipo de operación | nombre |
| --- | --- |
| A | Encargo interno |
| AV | Encargo interno para viáticos |
| C | Gasto - Fondo fijo para caja chica (apertura y/o ampliaciones) |
| N | Gasto - Adquisición de bienes y servicios |
| OG | Gasto - Otros gastos indefinidos (sin proveedor) |
| ON | Gasto - Planillas |
| PD | Pago de deuda pública |
| RC | Gasto - Fondo caja chica (rendición y reembolso) |
| S | Gasto - Sin clasificador |
| TF | Transferencia financiera otorgada |
| YG | Operación gasto ingreso |

## Códigos para tipo de operación 'A' Encargo interno

### Caso 1: No hay modificaciones al 'Expediente SIAF'
El siguiente cuadro contiene información de un registro "normal" (sin rebajas, anulaciones u otras acciones), específicamente para el 'Expediente SIAF' 3457, Rubro (RB) 07 y Tipo de recurso (TR) A:

| Mes Proceso | Sec Est | Estado Envío | Edición | C | D | G | P | R |
| 7 | N | A | (vacío) | 16730 | 16730 | 16730 |  |  |
| 7 | N | (vacío) | (vacío) |  |  |  | 16730 |  |
| 8 | H | A | N |  | -16730 | -16730 |  |  |
| 8 | H | (vacío) | N | -16730 |  |  |  |  |
| 8 | I | A | I |  | 16730 | 16730 |  |  |
| 8 | I | (vacío) | I | 16730 |  |  |  |  |
| 8 | N | A | N |  |  |  |  | 16730 |

El código N en 'Sec Est' es un estado normal, se combina con el código A (aprobado) de la columna 'Estado Envío' y se aplica para las fases C, D, G y R. La fase P no tiene un código en la columna 'Estado Envío' aunque la columna 'Sec Est' muestra el código N.
En el mes 8 'Sec Est' muestra los códigos H e I, los cuáles aparecen cuando existe un registro de rendición del encargo interno en el expediente 3457, el código H se combina con el código A de la columna 'Estado Envío' para las fases D y G, pero para la fase C la columna 'Estado Envío' no tiene código. Todos los valores de H son negativos y equivalente a los valores correspondientes a sus fases cuando el código 'Sec Est' era N. El código I de 'Sec Est' es similar a H con el cambio de que sus valores son positivos.

### Caso 2: Encargo interno con devolución parcial de efecto sin gastar
El siguiente cuadro contiene información de un registro con el giro de un monto y que a la rendición del encargo interno se devolvió una parte de lo devuelto, específicamente para el 'Expediente SIAF' 2791, Rubro (RB) 08 y Tipo de recurso (TR) 7:

| Mes Proceso | Sec Est | Estado Envío | Edición | C | D | G | P | R |
| 6 | D | R | (vacío) | -100 | -100 | -100 |  |  |
| 6 | N | A | (vacío) | 5200 | 5200 | 5200 |  |  |
| 6 | N | (vacío) | (vacío) |  |  |  | 5200 |  |
| 9 | H | A | N |  | -5100 | -5100 |  |  |
| 6 | H | (vacío) | N | -5100 |  |  |  |  |
| 6 | I | A | I |  | 5100 | 5100 |  |  |
| 6 | I | (vacío) | I | 5100 |  |  |  |  |
| 6 | N | A | N |  |  |  |  | 5100 |
| 10 | D | A | (vacío) | -100 | -100 | -100 |  |  |

Es aplicable lo indicado en el **Caso 1** para la combinación de códigos de las columnas 'Sec Est' y 'Estado Envío'; sin embargo, hay una adición crítica, el valor D (devolución) de la columna 'Sec Est', al combinarse con el valor A de la columna 'Estado Envío' equilibra el valor rendido de la fase R, pero cuando se combina con el valor R de la columna 'Estado Envío' muestra un valor negativo que desequilibra el valor rendido de la fase R, por lo tanto, debe excluirse la combinación de 'Sec Est' código D y 'Estado Envío' código R en el tipo de operación A encargo interno.

### Caso 3: Encargo interno con incremento del compromiso inicial
El siguiente cuadro contiene información de un registro con el incremento del monto inicial comprometido, específicamente para el 'Expediente SIAF' 3365, Rubro (RB) 08 y Tipo de recurso (TR) 7:

| Mes Proceso | Sec Est | Estado Envío | Edición | C | D | G | P | R |
| 7 | M | A | (vacío) | 40 |  |  |  |  |
| 7 | N | A | (vacío) | 5400 | 5440 | 5440 |  |  |
| 7 | N | (vacío) | (vacío) |  |  |  | 5440 |  |
| 8 | H | A | N |  | -5440 | -5440 |  |  |
| 8 | H | (vacío) | N | -5440 |  |  |  |  |
| 8 | I | A | I |  | 5440 | 5440 |  |  |
| 8 | I | (vacío) | I | 5440 |  |  |  |  |
| 8 | N | A | N |  |  |  |  | 5440 |

Es aplicable lo indicado en el **Caso 1** para la combinación de códigos de las columnas 'Sec Est' y 'Estado Envío'.
El código M de la columna 'Sec Est' combinada con el código A de la columna 'Estado Envío' se puede sumar sin problemas a todas las filas del Expediente SIAF 3365 para obtener los valores correctos de cada fase.

## Códigos para tipo de operación 'AV' Encargo interno para viáticos

**Le son aplicables todos los casos del tipo de operación 'A' encargos internos**. Aunque analizaremos otros casos con nuevas acciones:

### Caso 1: Anulación de registros


