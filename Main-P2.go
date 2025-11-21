package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	// Taller base: 1 mecánico de cada tipo
	t := NuevoTaller(1, 1, 1)

	// Generamos 12 coches con un delay de 200ms
	t.GenerarCoches(12, 200*time.Millisecond)

	// Esperamos a los workers
	t.wg.Wait()

	fmt.Println("===== RESULTADO FINAL =====")
	t.Tiempos.Mostrar()
}
