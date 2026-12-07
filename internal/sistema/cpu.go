package sistema

import (
	"errors"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/sensors"
)

// ObtenerNumNucleos solicita a gopsutil devuelve el número de núcleos físicos y lógicos del procesador
func ObtenerNumNucleos() (nucleoFisico, nucleoLogico int, err error) {

	nucleoFisico, err = cpu.Counts(false)
	if err != nil {
		return 0, 0, err
	}
	nucleoLogico, err = cpu.Counts(true)
	if err != nil {
		return 0, 0, err
	}
	return nucleoFisico, nucleoLogico, nil

}

// ObtenerNombreCPU solicita a gopsutil y devuelve el nombre y modelo del procesador
func ObtenerNombreCPU() (string, error) {

	info, err := cpu.Info()
	if err != nil {
		return "", err
	}
	if len(info) == 0 {
		return "", errors.New("\n =< No se ha recibido información de CPU >= \n")
	}
	return info[0].ModelName, nil
}

// ObtenerTemperaturasCPU solicita a gopsutil y devuelve los sensores de temperatura en el sistema
func ObtenerTemperaturasCPU() ([]sensors.TemperatureStat, error) {

	temperaturas, err := sensors.SensorsTemperatures()
	if err != nil {
		return nil, err
	}
	return temperaturas, nil

}

// ObtenerUsoCPU solicita a gopsutil y devuelve los sensores de temperatura en el sistema
func ObtenerUsoCPU(intervalo time.Duration) ([]float64, error) {

	usos, err := cpu.Percent(intervalo, true)
	if err != nil {
		return nil, err
	}
	return usos, nil
}

// MostrarInfoCPU obtiene y muestra por consola la información del procesador
func MostrarInfoCPU() {

	fmt.Print("\n =======  C P U  ======= \n")
	nombreCPU, err := ObtenerNombreCPU()
	if err != nil {
		fmt.Println("\n Nombre de procesador: no disponible ")
	} else {
		fmt.Printf(" Nombre de procesador:     %s ", nombreCPU)
	}

	nucleosFisicos, nucleosLogicos, err := ObtenerNumNucleos()
	if err != nil {
		fmt.Println(" Núcleos físicos: no disponibles ")
		fmt.Println(" Núcleos lógicos: no disponibles ")

	} else {
		fmt.Printf("\n Núcleos físicos:        %d ", nucleosFisicos)
		fmt.Printf("\n Núcleos lógicos:        %d ", nucleosLogicos)
	}

	temperaturas, err := ObtenerTemperaturasCPU()
	if err != nil || len(temperaturas) == 0 {
		fmt.Print(" Temperatura no disponible ")
	} else {
		fmt.Printf("Temperatura:               %2.f C |", temperaturas[0].Temperature)
	}

	usoCPU, err := ObtenerUsoCPU(1 * time.Second)
	if err != nil {
		fmt.Println("Uso de CPU: no disponible ")
	} else {
		fmt.Printf("\n Uso de CPU: %.1f%% ", usoCPU)
		for nucleo, uso := range usoCPU {

			fmt.Println("")
			fmt.Printf(" Núcleo:     %v | Uso: %.2f %% \n", nucleo, uso)

		}

	}
}
