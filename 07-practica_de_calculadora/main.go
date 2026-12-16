package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func sum(a, b int) int {
	return a + b
}

func subtracts(a, b int) int {
	return a - b
}

func multiplication(a, b int) int {
	return a * b
}

func division(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func readinteger(reader *bufio.Reader, message string) (int, error) {
	fmt.Print(message)
	line, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(line))
}

func Readoption(reader *bufio.Reader) (int, error) {
	fmt.Print("Elige una opción: ")
	entrada, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(entrada))
}

func main() {

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n BIENVENIDO A MI CALCULADORA ")
		fmt.Println("1. Sum")
		fmt.Println("2. Subtract")
		fmt.Println("3. Multiply")
		fmt.Println("4. Divide")
		fmt.Println("0. Salir")

		opcion, err := Readoption(reader)
		if err != nil {
			fmt.Println("Entrada inválida: escribe un número.")
			continue
		}

		switch opcion {
		case 1:
			reader := bufio.NewReader(os.Stdin)

			a, err := readinteger(reader, "Enter the first integer: ")
			if err != nil {
				fmt.Println("Invalid input for the first number:", err)
				return
			}

			b, err := readinteger(reader, "Enter the second integer: ")
			if err != nil {
				fmt.Println("Invalid input for the second number:", err)
				return
			}

			result := sum(a, b)
			fmt.Printf("The sum of %d and %d is %d \n", a, b, result)

		case 2:
			reader := bufio.NewReader(os.Stdin)

			a, err := readinteger(reader, "Enter the first integer: ")
			if err != nil {
				fmt.Println("Invalid input for the first number:", err)
				return
			}

			b, err := readinteger(reader, "Enter the second integer: ")
			if err != nil {
				fmt.Println("Invalid input for the second number:", err)
				return
			}

			fmt.Printf("The difference of %d and %d is %d \n", a, b, subtracts(a, b))
		case 3:
			reader := bufio.NewReader(os.Stdin)

			a, err := readinteger(reader, "Enter the first integer: ")
			if err != nil {
				fmt.Println("Invalid input for the first number:", err)
				return
			}

			b, err := readinteger(reader, "Enter the second integer: ")
			if err != nil {
				fmt.Println("Invalid input for the second number:", err)
				return
			}

			result := multiplication(a, b)
			fmt.Printf("The product of %d and %d is %d \n", a, b, result)

		case 4:
			reader := bufio.NewReader(os.Stdin)

			a, err := readinteger(reader, "Enter the first integer: ")
			if err != nil {
				fmt.Println("Invalid input for the first number:", err)
				return
			}

			b, err := readinteger(reader, "Enter the second integer: ")
			if err != nil {
				fmt.Println("Invalid input for the second number:", err)
				return
			}

			result, err := division(float64(a), float64(b))
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Printf("The quotient of %d and %d is %.2f \n", a, b, result)

		case 0:
			fmt.Println("¡Hasta luego!")
			return
		default:
			fmt.Println("Opción no válida, intenta de nuevo.")
		}
	}
}
