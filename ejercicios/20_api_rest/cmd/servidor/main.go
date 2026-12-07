// Servidor de cuentas de prueba. Ejecutar:
//
//	go run ./ejercicios/20_api_rest/cmd/servidor
//
// y probar con curl.exe http://localhost:8080/cuentas (ver doc.go del módulo 20).
package main

import (
	"log"
	"net/http"

	api "gonatural/ejercicios/20_api_rest"
)

func main() {
	almacen := api.NuevoAlmacenMemoria(
		api.Cuenta{Numero: "1001", Titular: "ANA", Saldo: 150000},
		api.Cuenta{Numero: "1002", Titular: "BETO", Saldo: 0},
		api.Cuenta{Numero: "2001", Titular: "CARLA", Saldo: 9999},
	)
	srv := api.NuevoServidor(almacen)
	log.Println("Escuchando en http://localhost:8080  (Ctrl+C para terminar)")
	log.Fatal(http.ListenAndServe("localhost:8080", srv.Rutas()))
}
