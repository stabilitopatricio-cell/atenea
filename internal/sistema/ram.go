package sistema

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"
)

// ObtenerInfoMemoria obtiene el uso de memoria RAM del sistema.
// Devuelve el estado de memoria o un error si no se puede obtener.
func ObtenerInfoRAM() (*mem.VirtualMemoryStat, error) {
	return mem.VirtualMemory()
}

// MostrarInfoMemoria obtiene y muestra el uso de memoria RAM del sistema.
// Devuelve un error si no se puede obtener la información.
func MostrarInfoRAM() {

	fmt.Print("\n =======  R A M  ======= \n")

	v, err := ObtenerInfoRAM()
	if err != nil {
		fmt.Println("\n | Información de RAM: no disponible |")
	}

	fmt.Printf(" Memoria total:        %.2f   GB\n", float64(v.Total)/1024/1024/1024)
	fmt.Printf(" Memoria usada:        %.2f   GB\n", float64(v.Used)/1024/1024/1024)
	fmt.Printf(" Memoria libre:        %.2f   GB\n", float64(v.Free)/1024/1024/1024)
	fmt.Printf(" Porcentaje de uso:    %.2f  %%\n", v.UsedPercent)

}
