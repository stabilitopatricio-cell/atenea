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

func MostrarInfoDiscos() {

	fmt.Print("\n =======  D I S C O S  ======= \n")

	particiones, err := ObtenerInfoDiscos()
	if err != nil {
		fmt.Printf("Información no disponible | %v ", err)
	}
	for _, unidad := range particiones {

		fmt.Printf(" Punto de montaje:    %s \n ", unidad.Path)
		fmt.Printf(" Sistema de archivos: %s \n ", unidad.Fstype)
		fmt.Printf(" Tamaño:              %v GB \n ", unidad.Total/1024/1024/1024)
		fmt.Printf(" Espacio usado:       %v GB \n ", unidad.Used/1024/1024/1024)
		fmt.Printf(" Porcentaje usado:    %v %% \n ", unidad.Used*100/unidad.Total)
		fmt.Printf(" Espacio libre:       %v GB \n ", unidad.Free/1024/1024/1024)
		fmt.Printf(" Porcentaje libre:    %v %% \n ", unidad.Free*100/unidad.Total)
		fmt.Println("")

	}

}
