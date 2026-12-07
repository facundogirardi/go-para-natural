// Programa convertir: archivo de clientes de ancho fijo -> CSV o JSON.
//
//	go build -o convertir.exe ./ejercicios/19_programa_cli/cmd/convertir
//	.\convertir.exe -entrada ejemplos\02_batch_listado\clientes.dat -salida clientes.csv
package main

import (
	"os"

	programa "gonatural/ejercicios/19_programa_cli"
)

func main() {
	os.Exit(programa.Ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}
