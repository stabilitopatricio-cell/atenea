package sistema

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/disk"
)

// ObtenerInfoDiscos devuelve la información de uso de espacio de las particiones montadas y activas
func ObtenerInfoDiscos() ([]*disk.UsageStat, error) {

	particiones, err := disk.Partitions(false)
	if err != nil {
		return nil, err
	}

	infoDiscos := make([]*disk.UsageStat, 0, len(particiones))
	for _, particion := range particiones {
		uso, err := disk.Usage(particion.Mountpoint)
		if err != nil {
			continue
		}
		infoDiscos = append(infoDiscos, uso)
	}

	return infoDiscos, nil

}

// MostrarInfoDiscos obtiene y muestra por consola la información de uso de espacio de las particiones activas
func MostrarInfoDiscos() {

	fmt.Print("\n =======  D I S C O S  ======= \n")

	particiones, err := ObtenerInfoDiscos()
	if err != nil {
		fmt.Printf("Información no disponible | %v ", err)
	}
	for _, unidad := range particiones {

		fmt.Printf(" Punto de montaje:    %s \n ", unidad.Path)
		fmt.Printf(" Sistema de archivos: %s \n ", unidad.Fstype)
		fmt.Printf(" Tamaño:              %.2f GB \n ", float64(unidad.Total)/1024/1024/1024)
		fmt.Printf(" Espacio usado:       %.2f GB \n ", float64(unidad.Used)/1024/1024/1024)
		fmt.Printf(" Porcentaje usado:    %.2f %% \n ", unidad.UsedPercent)
		fmt.Printf(" Espacio libre:       %.2f GB \n ", float64(unidad.Free)/1024/1024/1024)
		fmt.Printf(" Porcentaje libre:    %.2f %% \n ", 100-unidad.UsedPercent)
		fmt.Println("")

	}

}
