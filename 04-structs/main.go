package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Perfil struct {
	Country string
	Rol     string
}

type Usuario struct {
	ID     int
	Name   string
	Email  string
	Active bool
	Perfil Perfil
}

func ReadText(scanner *bufio.Scanner, mensaje string) string {
	fmt.Print(mensaje)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var users []Usuario

	for {
		fmt.Println("\n    New user    ")

		idTexto := ReadText(scanner, "User ID  (integer): ")
		id, err := strconv.Atoi(idTexto)
		if err != nil {
			fmt.Println("Invalid ID; 0 will be used by default.")
			id = 0
		}

		name := ReadText(scanner, "Name: ")
		email := ReadText(scanner, "Email: ")
		country := ReadText(scanner, "Country: ")
		rol := ReadText(scanner, "Role (e.g., admin, user): ")

		activeText := strings.ToLower(ReadText(scanner, "Is active? (y/n): "))
		activo := activeText == "y" || activeText == "yes" || activeText == "true"

		nuevoUsuario := Usuario{
			ID:     id,
			Name:   name,
			Email:  email,
			Active: activo,
			Perfil: Perfil{
				Country: country,
				Rol:     rol,
			},
		}

		users = append(users, nuevoUsuario)

		continuar := strings.ToLower(ReadText(scanner, "Do you want to add another user? (y/n): "))
		if continuar != "y" && continuar != "yes" && continuar != "sí" {
			break
		}
	}

	fmt.Printf("\n    Total de usuarios registrados: %d    \n", len(users))
	for i, u := range users {
		fmt.Printf("[%d] ID=%d | %s (%s) | Country=%s | Role=%s | Active=%t\n",
			i+1, u.ID, u.Name, u.Email, u.Perfil.Country, u.Perfil.Rol, u.Active)
	}
}
