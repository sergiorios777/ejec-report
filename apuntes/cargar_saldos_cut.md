# CARGA DE SALDOS CUT EN EL MÓDULO LIBRO AUXILIAR

## Objetivo:
Implementar la carga de un archivo excel con el saldo "oficial" de los rubros y tipos de recursos de la cuenta única del tesoro (CUT), que compare con el valor del saldo de balance del formato B.

## Precisiones:
- El saldo que se carga debe corresponder al mes de diciembre del año anterior al que se analiza.
- El archivo excel usualmente es de extensión "xls" puede ser también "xlsx". Es un formato estable.
- Debemos guardar los saldos en la BD e información relevante.
- La aplicación debe ser capaz de modificar este monto, más bien, agregar un monto manual adicional al saldo oficial de la CUT que debe utilizarse si no hay saldo oficial importado en el reporte del libro auxiliar.
- En caso de no disponer de saldo oficial importado o saldo manual ingresado, se debe utilizar el saldo de balance importado en el formato B.
- En la sección de la carga de archivos ('/carga') la tarjeta debe poder importar uno o varios archivos en simúltáneo.
- Recuerda que el módulo de libre auxiliar tine la url '/libro-auxiliar', analiza en cual pestaña de 'Verificación y Auditoría (CUT / SIAF MIB)' se deben presentar los valores oficiales importados o manuales ingresados.

## Características del archivo excel:
- Celda G1: Lleva el título del reporte "REPORTE DE SALDOS"
- Celda R2: Fecha de generación del reporte.
- Celda R4: Hora de generación del reporte.
- Celda E5: Nombre de la entidad.
- Celda E7: Nombre del rubro analizado.
- Celda E9: Nombre descriptivo del tipo de recurso, por ejemplo: "SUB CUENTA - FONCOMUN"
- Celda Q10: El monto del Saldo Oficial del rubro y tipo de recurso. En el excel se muestra como: 3,804,373.02
- Celda D13: Año del proceso.
- Celda F13: Mes del proceso.

