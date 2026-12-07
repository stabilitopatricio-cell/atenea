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

	t.Logf("=======< Total: %v GB| Usado: %.2f %% >=======", (v.Total / 1024 / 1024 / 1024), v.UsedPercent)
}
