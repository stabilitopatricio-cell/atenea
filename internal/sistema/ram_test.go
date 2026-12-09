package sistema

import (
	"testing"
)

func TestObtenerInfoRAM(t *testing.T) {

	v, err := ObtenerInfoRAM()
	if err != nil {
		t.Fatal(err)
	}
	if v == nil {
		t.Fatal("=======< ERROR: No se ha obtenido información del sistema >=======")
	}
	if v.Total == 0 {
		t.Error("=======< ERROR: Valor 'Total' = 0 >=======")
	}
	if v.UsedPercent <= 1 || v.UsedPercent > 100 {
		t.Error("=======< ERROR: Porcentaje fuera de rango >=======")
	} else {
		t.Log("=======< Comprobada la recepción de información de RAM >=======")
	}

	t.Logf("=======< Total: %.2f GB | Usado: %.2f %% >=======", float64(v.Total)/1024/1024/1024, v.UsedPercent)
}
