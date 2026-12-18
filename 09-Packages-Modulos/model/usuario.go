package model

import "fmt"

type User struct {
	ID   int
	Name string
	role string // no exportado: solo accesible dentro de package modelo
}

func NewUser(id int, name, role string) User {
	if role == "" {
		role = "user"
	}
	return User{
		ID:   id,
		Name: name,
		role: role,
	}
}

func (u User) Resumen() string {
	return fmt.Sprintf("#%d %s (role: %s)", u.ID, u.Name, u.role)
}
