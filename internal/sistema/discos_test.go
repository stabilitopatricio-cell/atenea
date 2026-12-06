package sistema

import (
	"testing"
)

func TestObtenerInfoDiscos(t *testing.T) {

	discos, err := ObtenerInfoDiscos()
	if err != nil {
		t.Fatalf("=======< ERROR: No se ha obtenido información de discos | %v >=======", err)
	}

	if len(discos) == 0 {
		t.Error("=======< ERROR: Se ha obtenido 0 discos >=======")
	}

	for _, unidad := range discos {
		if unidad.Path == "" {
			t.Error("=======< ERROR: Punto de montaje vacío >=======")
		}

		if unidad.Total == 0 {
			t.Errorf("=======< ERROR: Capacidad 0 en disco %s >=======", unidad.Path)
		}
		if unidad.UsedPercent < 0.01 || unidad.UsedPercent > 100.00 {
			t.Errorf("=======< ERROR: Uso de disco fuera de rango | %.2f %% en %s >=======", unidad.UsedPercent, unidad.Path)
		}
	}

	for _, unidad := range discos {
		t.Logf("=======< Unidad detectada: %v >=======", unidad)
	}

}
