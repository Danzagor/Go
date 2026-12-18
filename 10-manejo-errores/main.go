package main

import (
	"errors"
	"fmt"
)

var (
	ErrUserNotFound = errors.New("User not found")
	ErrAccessDenied = errors.New("Access denied")
)

type ErrorValidation struct {
	Box    string
	Reason string
}

func (e ErrorValidation) Error() string {
	return fmt.Sprintf("Failed validation in %s: %s", e.Box, e.Reason)
}

func SearchForAUser(id int) (string, error) {
	if id <= 0 {
		return "", ErrorValidation{
			Box:    "id",
			Reason: "Must be greater than zero",
		}
	}
	if id == 404 {
		return "", fmt.Errorf("Repository query: %w", ErrUserNotFound)
	}
	if id == 403 {
		return "", fmt.Errorf("Permission verification: %w", ErrAccessDenied)
	}
	return "Ana", nil
}

func Result(id int) {
	nombre, err := SearchForAUser(id)
	if err == nil {
		fmt.Printf("ID %d -> OK: %s\n", id, nombre)
		return
	}

	var errVal ErrorValidation
	if errors.As(err, &errVal) {
		fmt.Printf("ID %d -> 400 Bad Request (%s)\n", id, errVal.Error())
		return
	}

	if errors.Is(err, ErrUserNotFound) {
		fmt.Printf("ID %d -> 404 Not Found (%v)\n", id, err)
		return
	}

	if errors.Is(err, ErrAccessDenied) {
		fmt.Printf("ID %d -> 403 Forbidden (%v)\n", id, err)
		return
	}

	fmt.Printf("ID %d -> 500 Internal Error: %v\n", id, err)
}

func main() {
	Result(1)
	Result(0)
	Result(404)
	Result(403)
}
