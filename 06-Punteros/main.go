package main

import "fmt"

type ConfigServer struct {
	Host string
	Port int
}

// Intenta cambiar el puerto recibiendo una copia (no afecta al original)
func changePortToValue(cfg ConfigServer, newPort int) {
	cfg.Port = newPort
}

// Cambia el puerto recibiendo un puntero (sí afecta al original)
func changePortToPointer(cfg *ConfigServer, newPort int) {
	if cfg == nil {
		return
	}
	cfg.Port = newPort
}

func main() {
	cfg := ConfigServer{
		Host: "localhost",
		Port: 8080,
	}

	fmt.Printf("Original: %+v | address: %p\n", cfg, &cfg)

	changePortToValue(cfg, 9000)
	fmt.Printf("After going through the value: %+v (it didn't change)\n", cfg)

	changePortToPointer(&cfg, 9000)
	fmt.Printf("After going through the pointer: %+v (it did change)\n", cfg)

	// Puntero explícito a la variable cfg
	pCfg := &cfg
	fmt.Printf("Reading from pCfg: port=%d\n", pCfg.Port) // Go allows pCfg.Port instead of (*pCfg).Port

}
