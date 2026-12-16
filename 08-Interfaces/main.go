package main

import "fmt"

type Notifier interface {
	Send(destination, message string) error
}

type NotifierEmail struct {
	Remitente string
}

func (n NotifierEmail) Send(destination, message string) error {
	fmt.Printf("[EMAIL desde %s] Para: %s | Mensaje: %s\n", n.Remitente, destination, message)
	return nil
}

type NotifierSMS struct {
	Proveedor string
}

func (n NotifierSMS) Send(destination, message string) error {
	fmt.Printf("[SMS vía %s] Para: %s | Mensaje: %s\n", n.Proveedor, destination, message)
	return nil
}

func notificarUsuario(n Notifier, destination, message string) {
	if err := n.Send(destination, message); err != nil {
		fmt.Println("Error al notificar:", err)
	}
}

func main() {

	email := NotifierEmail{Remitente: "bussines@gmail.com"}
	sms := NotifierSMS{Proveedor: "WOM"}

	notificarUsuario(email, "ana@gmail.com", "Tu pedido fue confirmado")
	notificarUsuario(sms, "+573001112233", "Código de acceso: 4829")
}
