package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func leerEntero(reader *bufio.Reader, mensaje string) (int, error) {
	fmt.Print(mensaje)
	linea, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(linea))
}

func leernombres(reader *bufio.Reader, mensaje string) (string, error) {
	fmt.Print(mensaje)
	linea, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(linea), nil
}

func main() {

	reader := bufio.NewReader(os.Stdin)

	num1, err := leerEntero(reader, "Ingresa el primer número entero: ")
	if err != nil {
		fmt.Println("Entrada inválida para el primer número:", err)
		return
	}

	num2, err := leerEntero(reader, "Ingresa el segundo número entero: ")
	if err != nil {
		fmt.Println("Entrada inválida para el segundo número:", err)
		return
	}

	nombre1, err := leernombres(reader, "Ingresa los nombres: ")
	if err != nil {
		fmt.Println("Entrada inválida para los nombres:", err)
		return
	}

	nombre2, err := leernombres(reader, "Ingresa los apellidos: ")
	if err != nil {
		fmt.Println("Entrada inválida para los apellidos:", err)
		return
	}

	fmt.Printf("La suma de %d y %d es %d \n", num1, num2, num1+num2)
	fmt.Printf("La resta de %d y %d es %d \n", num1, num2, num1-num2)
	fmt.Printf("La multiplicación de %d y %d es %d \n", num1, num2, num1*num2)
	if num2 != 0 {
		fmt.Printf("La división de %d entre %d es %.2f\n", num1, num2, float64(num1)/float64(num2))
	} else {
		fmt.Println("No se puede dividir entre cero")
	}

	fmt.Printf("El nombre completo es: %s %s \n", nombre1, nombre2)
}
