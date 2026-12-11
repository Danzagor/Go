package main

import "fmt"

func main() {
	// Array de tamaño fijo
	fruits := [3]string{"apple", "blueberry", "watermelon"}
	fmt.Printf("Array fruits: %v | len=%d | cap=%d\n",
		fruits, len(fruits), cap(fruits))

	// Slice dinámico
	permissions := []string{"leer", "editar"}
	permissions = append(permissions, "ejecutar")
	// permissions = append(permissions, "eliminar", "crear")

	// Slice con capacidad inicial reservada
	idsUsers := make([]int, 0, 5)
	idsUsers = append(idsUsers, 101, 102, 103)

	// Rebanar un slice (del índice 0 al 2, sin incluir el 2)
	firsttwopermits := permissions[0:2]

	breakfast := []string{"eggs", "bread", "chocolate"}
	fmt.Printf("Breakfast: %v | len=%d | cap=%d\n",
		breakfast, len(breakfast), cap(breakfast))

	breakfast = append(breakfast, "coffee", "milk")
	fmt.Printf("Breakfast: %v | len=%d | cap=%d\n",
		breakfast, len(breakfast), cap(breakfast))

	fmt.Printf("Permissions: %v | len=%d | cap=%d\n",
		permissions, len(permissions), cap(permissions))
	fmt.Printf("First two permits: %v\n", firsttwopermits)
	fmt.Printf("IDs users: %v | len=%d | cap=%d\n",
		idsUsers, len(idsUsers), cap(idsUsers))
}
