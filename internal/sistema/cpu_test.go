package sistema

import (
	"strings"
	"testing"
	"time"
)

func TestObtenerNumNucleos(t *testing.T) {

	nucleosFisicos, nucleosLogicos, err := ObtenerNumNucleos()
	if err != nil {
		t.Fatal(err)
	}
	if nucleosFisicos < 1 {
		t.Error("=======< ERROR: Núcleos físicos inferior a 1 >=======")
	}
	if nucleosLogicos < 1 {
		t.Error("=======< ERROR: Núcleos lógicos inferior a 1 >=======")
	}
	if nucleosLogicos < nucleosFisicos {
		t.Error("=======< ERROR: Núcleos lógicos inferior a núcleos físicos >=======")
	}

	t.Logf("=======< Test: Núcleos físicos: %v | Núcleos lógicos: %v >=======", nucleosFisicos, nucleosLogicos)

}

func TestObtenerNombreCPU(t *testing.T) {

	nombre, err := ObtenerNombreCPU()
	if err != nil {
		t.Fatal(err)
	}
	if nombre == "" {
		t.Error("=======< ERROR: Se ha recibido un nombre vacío >=======")
	}
	t.Logf("=======< Test: Nombre_cpu: %v >=======", nombre)
}

func TestObtenerTemperaturasCPU(t *testing.T) {

	temperaturas, err := ObtenerTemperaturasCPU()
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "Incompatible") || strings.Contains(msg, "Not Supported") {
			t.Skipf("=======< ERROR: Datos no disponibles en esta plataforma: { %v } >=======", err)
		}
		t.Fatalf("=======< ERROR: No se ha recibido la información solictada: { %v } >=======", err)
	}
	if temperaturas == nil {
		t.Error("=======< ERROR: Slice con valor 'nil' >=======") // El slice puede valer 0, pero no nil.
	}
	for _, sensor := range temperaturas {
		if sensor.Temperature < -1 || sensor.Temperature > 120 {
			t.Errorf("=======< ERROR: Temperatura fuera de rango para: %s: %.2f C >=======", sensor.SensorKey, sensor.Temperature)

		}
	}
	t.Logf("=======< Test: Sensores de temperatura recibidos: %d >=======", len(temperaturas))
	t.Logf("=======< Test: %v >=======", temperaturas)

}
func TestObtenerUsoCPU(t *testing.T) {

	usos, err := ObtenerUsoCPU(100 * time.Millisecond)
	if err != nil {
		t.Fatalf("=======< ERROR: No se ha obtenido información de CPU: { %v }>=======", err)
	}
	if usos == nil {
		t.Error("=======< ERROR: Se han obtenido datos nulos >=======")
	}
	for i, uso := range usos {
		if uso < 0 || uso > 100 {
			t.Errorf("=======< ERROR: Valor de CPU fuera de rango: { CPU: %d | Uso: %.2f} >=======", i, uso)
		}
	}
	t.Logf("=======< Test: Uso: %.2f >=======", usos)
}
