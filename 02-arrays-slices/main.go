package main

import "fmt"

func main() {
	// Array de tamaño fijo
	fruits := [3]string{"apple", "blueberry", "watermelon"}
	fmt.Printf("Array fruits: %v | len=%d | cap=%d\n",
		fruits, len(fruits), cap(fruits))

	// Slice dinámico
	permisos := []string{"leer", "editar"}
	permisos = append(permisos, "ejecutar")
	// permisos = append(permisos, "eliminar", "crear")

	// Slice con capacidad inicial reservada
	idsUsuarios := make([]int, 0, 5)
	idsUsuarios = append(idsUsuarios, 101, 102, 103)

	// Rebanar un slice (del índice 0 al 2, sin incluir el 2)
	primerosDosPermisos := permisos[0:2]

	fmt.Printf("Permisos: %v | len=%d | cap=%d\n",
		permisos, len(permisos), cap(permisos))
	fmt.Printf("Primeros dos permisos: %v\n", primerosDosPermisos)
	fmt.Printf("IDs usuarios: %v | len=%d | cap=%d\n",
		idsUsuarios, len(idsUsuarios), cap(idsUsuarios))
}
