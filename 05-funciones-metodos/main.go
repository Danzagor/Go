package main

import (
	"errors"
	"fmt"
	"strings"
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

// Método con receptor por valor: solo consulta datos
func (u User) Summary() string {
	status := "inactive"
	if u.Active {
		status = "active"
	}
	return fmt.Sprintf("ID: %d | Name: %s | Email: %s | Role: %s | Status: %s",
		u.ID, u.Name, u.Email, u.Profile.Role, status)
}

// Método con receptor por puntero: modifica el estado del usuario
func (u *User) Disable() {
	u.Active = false
}

func NewUser(id int, name, email, country, role string) (User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	role = strings.TrimSpace(role)

	if id <= 0 {
		return User{}, errors.New("The ID must be greater than zero")
	}
	if name == "" {
		return User{}, errors.New("The name cannot be empty")
	}
	if !strings.Contains(email, "@") {
		return User{}, errors.New("The email does not appear to be valid")
	}
	if role == "" {
		role = "user"
	}

	return User{
		ID:     id,
		Name:   name,
		Email:  email,
		Active: true,
		Profile: Profile{
			Country: strings.TrimSpace(country),
			Role:    role,
		},
	}, nil
}

func main() {
	u1, err := NewUser(1, "Nelson", "Nelson@gmail.com", "Colombia", "admin")
	if err != nil {
		fmt.Println("Error creating u1:", err)
		return
	}

	fmt.Println("Create:", u1.Summary())

	u1.Disable()
	fmt.Println("After disabling:", u1.Summary())

	u2, errInvalido := NewUser(2, "Pedro", "Pedro@gmail.com", "Perú", "")
	if errInvalido != nil {
		fmt.Println("Expected validation failed:", errInvalido)
	} else {
		fmt.Println("Create:", u2.Summary())
	}
}
