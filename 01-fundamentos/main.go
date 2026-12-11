package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readinteger(reader *bufio.Reader, message string) (int, error) {
	fmt.Print(message)
	line, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(line))
}

func readnames(reader *bufio.Reader, message string) (string, error) {
	fmt.Print(message)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func main() {

	reader := bufio.NewReader(os.Stdin)

	num1, err := readinteger(reader, "Enter the first integer: ")
	if err != nil {
		fmt.Println("Invalid input for the first number:", err)
		return
	}

	num2, err := readinteger(reader, "Enter the second integer: ")
	if err != nil {
		fmt.Println("Invalid input for the second number:", err)
		return
	}

	nombre1, err := readnames(reader, "Enter the first name: ")
	if err != nil {
		fmt.Println("Invalid input for the first name:", err)
		return
	}

	nombre2, err := readnames(reader, "Enter the last name: ")
	if err != nil {
		fmt.Println("Invalid input for the last name:", err)
		return
	}

	fmt.Printf("The sum of %d and %d is %d \n", num1, num2, num1+num2)
	fmt.Printf("The difference of %d and %d is %d \n", num1, num2, num1-num2)
	fmt.Printf("The product of %d and %d is %d \n", num1, num2, num1*num2)
	if num2 != 0 {
		fmt.Printf("The division of %d by %d is %.2f\n", num1, num2, float64(num1)/float64(num2))
	} else {
		fmt.Println("Cannot divide by zero")
	}

	fmt.Printf("The full name is: %s %s \n", nombre1, nombre2)
}
