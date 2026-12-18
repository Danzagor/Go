package main

import (
	"fmt"

	"packages-demo/model"
)

func main() {
	u := model.NewUser(5, "Daniel", "admin")
	fmt.Println(u.Resumen())

	// u.rol no compila aquí porque es un campo no exportado (minúscula)
}
