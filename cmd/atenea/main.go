package main

import (
	"fmt"

	"github.com/stabilitopatricio-cell/atenea/internal/sistema"
)

func main() {

	fmt.Print("\n =======  A t e n e a   —   I n f o r m a c i ó n   d e l   s i s t e m a  ======= \n")

	sistema.MostrarInfoRAM()
	sistema.MostrarInfoCPU()
	sistema.MostrarInfoDiscos()

}
