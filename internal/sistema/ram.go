package sistema

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"
)

// ObtenerInfoRAM obtiene el uso de memoria RAM del sistema. Devuelve el estado de memoria o un error si no se puede obtener.
func ObtenerInfoRAM() (*mem.VirtualMemoryStat, error) {
	return mem.VirtualMemory() // Debo resolver este conjunto de funciones. Considerar error mal gestionado y responsabilidades mal distribuidas.
}

// MostrarInfoRAM obtiene y muestra el uso de memoria RAM del sistema. No devuelve error; si la obtención falla, muestra "no disponible" y continúa.
func MostrarInfoRAM() {

	fmt.Print("\n =======  R A M  ======= \n")

	valor, err := ObtenerInfoRAM()
	if err != nil {
		fmt.Println("\n | Información de RAM: no disponible |")
		return
	}

	fmt.Printf(" Memoria total:        %.2f   GB\n", float64(valor.Total)/1024/1024/1024)
	fmt.Printf(" Memoria usada:        %.2f   GB\n", float64(valor.Used)/1024/1024/1024)
	fmt.Printf(" Memoria libre:        %.2f   GB\n", float64(valor.Free)/1024/1024/1024)
	fmt.Printf(" Porcentaje de uso:    %.2f  %%\n", valor.UsedPercent)

}
