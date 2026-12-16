package main

import (
	"fmt"
)

type Profile struct {
	Country string
	Role    string
}

type User struct {
	ID      int
	Name    string
	Email   string
	Active  bool
	Profile Profile
}

func main() {
	u1 := User{
		ID:     1,
		Name:   "Ana",
		Email:  "ana@gmail.com",
		Active: true,
		Profile: Profile{
			Country: "Colombia",
			Role:    "admin",
		},
	}

	u2 := User{
		ID:    1,
		Name:  "Ana",
		Email: "ana@gmail.com",
	}

	// Modificar campos con el operador punto
	u2.Active = true
	u2.Profile.Country = "Colombia"
	u2.Profile.Role = "admin"

	fmt.Printf("Usuario 1: %+v\n", u1)
	fmt.Printf("Usuario 2: ID: %d | Name: %s | Email: %s | Role: %s | Active: %t | Country: %s | Role: %s\n",
		u2.ID, u2.Name, u2.Email, u2.Profile.Role, u2.Active, u2.Profile.Country, u2.Profile.Role)
	fmt.Printf("¿u1 y u2 son iguales? %t\n", u1 == u2)
}

/*func ReadText(scanner *bufio.Scanner, mensaje string) string {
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
		role := ReadText(scanner, "Role (e.g., admin, user): ")

		activeText := strings.ToLower(ReadText(scanner, "Is active? (y/n): "))
		activo := activeText == "y" || activeText == "yes" || activeText == "true"

		nuevoUsuario := Usuario{
			ID:     id,
			Name:   name,
			Email:  email,
			Active: activo,
			Profile: Profile{
				Country: country,
				Role:     role,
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
			i+1, u.ID, u.Name, u.Email, u.Profile.Country, u.Profile.Role, u.Active)
	}
}*/
