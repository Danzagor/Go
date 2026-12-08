package main

import "fmt"

const appNombre = "API Pedidos"

func main() {
	// 1. Declaración con var y valores cero
	var intentosFallidos int
	var tokenActual string
	var bloqueado bool

	fmt.Printf("Inicial -> intentos: %d | token: %q | bloqueado: %t\n",
		intentosFallidos, tokenActual, bloqueado)

	// 2. Asignación corta (:=) y tipos primitivos
	servicio := appNombre
	reintentosMax := 3
	timeoutSeg := 2.5
	habilitado := true

	// 3. Conversión explícita de tipos
	tiempoTotalEstimado := float64(reintentosMax) * timeoutSeg

	fmt.Printf("Servicio: %s | Habilitado: %t | Tiempo máx: %.2fs\n",
		servicio, habilitado, tiempoTotalEstimado)
}
