package main

import "fmt"

func main() {
	// Map inicializado con literal
	accesskeys := map[string]int{
		"Key-100": 1,
		"Key-200": 2,
		"Key-300": 3,
		"Key-400": 0, // Existe en el map, pero su stock es 0
	}

	fmt.Printf("Mapa inicial: %v | total claves: %d\n", accesskeys, len(accesskeys))

	// Agregar y actualizar valores
	accesskeys["Key-400"] = 1600
	accesskeys["Key-100"] = 400

	// Lectura segura con 'ok'
	key200, existe200 := accesskeys["Key-200"]
	key400, existe400 := accesskeys["Key-400"]

	fmt.Printf("Key-200 -> valor: %d | existe: %t\n", key200, existe200)
	fmt.Printf("Key-400 -> valor: %d | existe: %t\n", key400, existe400)

	// Eliminar un elemento
	delete(accesskeys, "Key-200")
	delete(accesskeys, "Key-300")
	fmt.Printf("Mapa final: %v | total claves: %d\n", accesskeys, len(accesskeys))
}
