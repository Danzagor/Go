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
	key200, exists200 := accesskeys["Key-200"]
	key400, exists400 := accesskeys["Key-400"]

	fmt.Printf("Key-200 -> valor: %d | existe: %t\n", key200, exists200)
	fmt.Printf("Key-400 -> valor: %d | existe: %t\n", key400, exists400)

	// Eliminar un elemento
	delete(accesskeys, "Key-200")
	delete(accesskeys, "Key-300")
	fmt.Printf("Mapa final: %v | total claves: %d\n", accesskeys, len(accesskeys))

	foodcodes := map[string]string{
		"100": "Hamburguesa",
		"200": "Pizza",
		"300": "Tacos",
		"400": "Perro caliente",
	}

	fmt.Printf("Food codes: %v | total codes: %d\n", foodcodes, len(foodcodes))

	foodcodes["100"] = "Hamburguesa con papas fritas"
	foodcodes["200"] = "Pizza con gaseosa"

	food100, exists100 := foodcodes["100"]
	food200, exists200 := foodcodes["200"]

	fmt.Printf("Food code 100 -> valor: %s | existe: %t\n", food100, exists100)
	fmt.Printf("Food code 200 -> valor: %s | existe: %t\n", food200, exists200)

	delete(foodcodes, "300")
	delete(foodcodes, "400")
	fmt.Printf("Food codes final: %v | total codes: %d\n", foodcodes, len(foodcodes))
}
