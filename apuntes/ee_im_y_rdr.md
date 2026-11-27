# Estados de Cuenta Electrónicos de las cuentas impuestos municipales y RDR
Los estados de cuenta electrónicos de las cuentas del Banco de la Nación (BN) impuestos municipales (RB 08) y recursos directamente recaudados (RB 09) sirven de base para la conciliación de ingresos y gastos de estos rubros que se recaudan por la municipalidad. En combinación con los reportes de 'techos financieros' y 'total girados' de la cuenta única del tesoro (CUT) permiten determinarel saldo disponible para comprometer gastos.

## Funcionamiento general y relación entre las cuentas del BN y de la CUT de los rubros 08 y 09
Las cuentas BN de los rubros 08 y 09 son cuentas de recaudo, en tanto que las subcuentas de la CUT (08 y 09) son cuentas de gastos. Sin embargo, hay situaciones en las cuáles se permite el gasto directo en las cuentas del BN utilizando cheques físicos, así como se permite depósitos de efectivo directamente en las subcuentas de la CUT.

Operativamente, las transferencias que se realizan desde las cuentas del BN hacia las subcuentas de la CUT se realizan a través de operación tipo 'YG' registrada en el SIAF, esta operación relaciona ambos tipos de cuentas y el monto de la operación se convierte en una medida de control.

Otra característica importante es el cambio de tipo de recurso entre las cuentas del BN y las subcuentas de la CUT. El rubro 08 en el BN tiene tipo de recurso 0 "normal" pero en la subcuenta de la CUT se convierte en el tipo de recurso 7 "sub cuenta - impuestos municipales". Por lo tanto, los ingresos o gastos excepcionales en cada tipo de cuenta se adaptan a los tipos de recursos correspondientes. La siguiente tabla muestra esta conversión:

| Rubro | TR en la cuenta BN | TR en la subcuenta cuenta CUT |
| ----- | ------------------ | ----------------------------- |
| 08    |         0          |                  7            |
| 09    |         1          |                  7            |

## Descripción del archivo excel de los estados de cuenta electrónico
Es generada a través del Sistema Bancario de las Entidades Púlicas (SIAFMIB). Es un archivo excel estandarizado con extensión '.xls'. Su estructura es la siguiente:

### Sección de información:
Celda H1: título del reporte "ESTADOS BANCARIOS ELECTRÓNICOS"
Celda D5: título "Entidad:". Celda G5: Nombre de la entidad "MUNICIPALIDAD DISTRITAL DE PUNCHANA (301429)", el número entre paréntesis es el código de unidad ejecutora de la entidad y es único.
Celda D6: título "Dirección:". Celda G6: Detalle de la dirección "AV LA MARINA 989"
Celda D8: título "Número de la [cuenta:]". Celda G8: número de la cuenta "00521042133"
Celda D9: título "Nombre de la [cuenta:]". Celda G9: nombre de la cuenta "MUNI.DIST.PUNCHANA           "
Celda D10: título "Estado de Cuenta Corriente MN:". Celda G10: periodo del reporte "Del 01/01/2026 Al 23/11/2026"

### Sección de movimientos
Los encabezados se ubican en la fila 13. Las columnas son:
Celda C13: "Fecha" de la forma "13/01/2026"
Celda F13: "Transacción", puede tener los valores: 'CHEQUES PAGADORES', 'ENTREGA CHEQUES MISMO BANCO', 'ENTREGA CHEQUES OTROS BANCO', 'ENTREGA EFECTIVO', 'NOTAS DE ABONO', 'NOTAS DE CARGO', 'SALDO INICIAL', 'TRANSFERENCIA INTERNA  ABONO'.
Celda K13: "Codificación / Nº Cheque", puede tener los valores: "80763852", "EE  0031", "NOT 05212", "OB  0044", "PB  0529", "TI  1721", "VA  3116". Tabla de ejemplo relacnionado las columnas transacción y codificación:
| Transacción | Codificación / Nº Cheque |
| ------ | ------------ |
| CHEQUES PAGADORES | 80763792  |
| CHEQUES PAGADORES | 80763793  |
| CHEQUES PAGADORES | 80763794  |
| CHEQUES PAGADORES | 80763795  |
| CHEQUES PAGADORES | 80763796  |
| CHEQUES PAGADORES | 80763797  |
| CHEQUES PAGADORES | 80763798  |
| CHEQUES PAGADORES | 80763799  |
| CHEQUES PAGADORES | 80763800  |
| CHEQUES PAGADORES | 80763802  |
| CHEQUES PAGADORES | 80763803  |
| CHEQUES PAGADORES | 80763804  |
| CHEQUES PAGADORES | 80763805  |
| CHEQUES PAGADORES | 80763807  |
| CHEQUES PAGADORES | 80763808  |
| CHEQUES PAGADORES | 80763809  |
| CHEQUES PAGADORES | 80763810  |
| CHEQUES PAGADORES | 80763811  |
| CHEQUES PAGADORES | 80763812  |
| CHEQUES PAGADORES | 80763813  |
| CHEQUES PAGADORES | 80763814  |
| CHEQUES PAGADORES | 80763815  |
| CHEQUES PAGADORES | 80763816  |
| CHEQUES PAGADORES | 80763817  |
| CHEQUES PAGADORES | 80763818  |
| CHEQUES PAGADORES | 80763819  |
| CHEQUES PAGADORES | 80763820  |
| CHEQUES PAGADORES | 80763821  |
| CHEQUES PAGADORES | 80763823  |
| CHEQUES PAGADORES | 80763826  |
| CHEQUES PAGADORES | 80763827  |
| CHEQUES PAGADORES | 80763828  |
| CHEQUES PAGADORES | 80763829  |
| CHEQUES PAGADORES | 80763830  |
| CHEQUES PAGADORES | 80763831  |
| CHEQUES PAGADORES | 80763832  |
| CHEQUES PAGADORES | 80763833  |
| CHEQUES PAGADORES | 80763834  |
| CHEQUES PAGADORES | 80763835  |
| CHEQUES PAGADORES | 80763836  |
| CHEQUES PAGADORES | 80763837  |
| CHEQUES PAGADORES | 80763838  |
| CHEQUES PAGADORES | 80763839  |
| CHEQUES PAGADORES | 80763841  |
| CHEQUES PAGADORES | 80763842  |
| CHEQUES PAGADORES | 80763844  |
| CHEQUES PAGADORES | 80763845  |
| CHEQUES PAGADORES | 80763846  |
| CHEQUES PAGADORES | 80763849  |
| CHEQUES PAGADORES | 80763851  |
| CHEQUES PAGADORES | 80763852  |
| CHEQUES PAGADORES | 80763853  |
| CHEQUES PAGADORES | 80763854  |
| ENTREGA CHEQUES MISMO BANCO | PB  0529  |
| ENTREGA CHEQUES OTROS BANCO | OB  0044  |
| ENTREGA CHEQUES OTROS BANCO | OB  0521  |
| ENTREGA CHEQUES OTROS BANCO | OB  0529  |
| ENTREGA CHEQUES OTROS BANCO | OB  0771  |
| ENTREGA EFECTIVO | EE  0014  |
| ENTREGA EFECTIVO | EE  0031  |
| ENTREGA EFECTIVO | EE  0098  |
| ENTREGA EFECTIVO | EE  0521  |
| ENTREGA EFECTIVO | EE  0529  |
| ENTREGA EFECTIVO | EE  0734  |
| NOTAS DE ABONO | VA  3116  |
| NOTAS DE CARGO | NOT 0521  |
| SALDO INICIAL |  |
| TRANSFERENCIA INTERNA  ABONO | TI  1721  |

Celda M13: "Cargos", tiene valores numéricos de montos.
Celda O13: "Abonos", tiene valores numéricos de montos.
Celda Q13: "Saldo", tiene valores numéricos de montos.

El detalle de los movimientos inicia en la fila 16 y siempre es el "SALDO INICIAL" y solo tiene un valor en la columna "Saldo".

La última fila es del total (columna F), totaliza las columnas de cargos y abonos y muestra un saldo final.