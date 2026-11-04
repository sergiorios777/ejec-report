package certificados

import (
	"os"
	"strings"
	"testing"
)

func TestProcesarCertificadosCSVMock(t *testing.T) {
	csvData := `anoEje,sectorDpto,pliegoProvincia,ejecutora,descEjecutora,secEjec,certificado,secuencia,correlativo,rubro,nombreRubro,codDoc,numDoc,fechaDoc,proveedor,clasificador,nombreClasificador,secFunc,moneda,tipoCambio,fechaProceso,monto,tipoCertificado,tipoRegistro,glosa
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,34,1,7,07,FONDO DE COMPENSACION MUNICIPAL,000,OFIC N 040-2026-SGRH,15/01/2026,,2.1.1.8.1.1,OBREROS PERMANENTES,43,S/.,0,16/06/2026,-174000,Certificación,REBAJA,"(TR-07/A) REBAJA"
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,2257,1,1,07,FONDO DE COMPENSACION MUNICIPAL,086,8229-2026-GPO-MPM,16/06/2026,,2.1.1.8.1.1,OBREROS PERMANENTES,62,S/.,0,16/06/2026,3395.22,Certificación,OP.INICIAL,"POR LA PLANILLA PAP"
2026,16. LORETO,01. MAYNAS,001,MUNICIPALIDAD PROVINCIAL DE MAYNAS - IQUITOS,301422,2487,4,1,00,RECURSOS ORDINARIOS,230,OF NRO 1546-2026-SGG,14/07/2026,,2.1.1.8.1.1,OBREROS PERMANENTES,4,S/.,0,14/07/2026,26002.24,Compromiso Anual,OP.INICIAL,"COMPROMISO ANUAL POR PLANILLA"
`

	r := strings.NewReader(csvData)
	registros, resumen, err := ProcesarCertificadosCSV(r, "test.csv")
	if err != nil {
		t.Fatalf("ProcesarCertificadosCSV falló: %v", err)
	}

	if len(registros) != 3 {
		t.Fatalf("se esperaban 3 registros, obtenidos %d", len(registros))
	}

	if resumen.TotalCertificados != 3 {
		t.Errorf("TotalCertificados = %d; se esperaban 3", resumen.TotalCertificados)
	}

	if resumen.AnoEje != "2026" {
		t.Errorf("AnoEje = %s; se esperaba '2026'", resumen.AnoEje)
	}

	// Reg 1: Cert 34, Rebaja -174000
	reg1 := registros[0]
	if reg1.Certificado != 34 || reg1.Monto != -174000 || reg1.TipoCertificado != "Certificación" {
		t.Errorf("reg1 incorrecto: %+v", reg1)
	}

	// Reg 3: Cert 2487, Compromiso Anual 26002.24
	reg3 := registros[2]
	if reg3.Certificado != 2487 || reg3.Monto != 26002.24 || reg3.TipoCertificado != "Compromiso Anual" {
		t.Errorf("reg3 incorrecto: %+v", reg3)
	}
}

func TestProcesarCertificadosCSVArchivoReal(t *testing.T) {
	ruta := "../../apuntes/PCA_Certificaciones_Compromiso_2026_0_20261029092250.csv"
	f, err := os.Open(ruta)
	if err != nil {
		t.Skipf("archivo real no encontrado en %s, omitiendo test: %v", ruta, err)
	}
	defer f.Close()

	registros, resumen, err := ProcesarCertificadosCSV(f, "PCA_Certificaciones_Compromiso_2026_0_20261029092250.csv")
	if err != nil {
		t.Fatalf("error procesando archivo real: %v", err)
	}

	if len(registros) == 0 {
		t.Fatalf("no se cargaron registros del archivo real")
	}

	t.Logf("Archivo real procesado exitosamente: %d registros, %d certificados únicos, Año: %s, Total Cert: %.2f, Total CA: %.2f",
		len(registros), resumen.TotalCertificados, resumen.AnoEje, resumen.TotalMontoCertificado, resumen.TotalCompromisoAnual)

	if resumen.AnoEje != "2026" {
		t.Errorf("AnoEje esperado 2026, obtenido %s", resumen.AnoEje)
	}
	if resumen.TotalCertificados < 100 {
		t.Errorf("se esperaban cientos de certificados únicos, obtenido %d", resumen.TotalCertificados)
	}
}
