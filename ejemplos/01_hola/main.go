// Ejemplo 01 — El programa más simple, comparado con Natural.
//
//	/* Programa HOLA
//	DEFINE DATA LOCAL
//	1 #NOMBRE    (A10) INIT <'MUNDO'>
//	1 #CONTADOR  (N2)
//	END-DEFINE
//	WRITE 'HOLA,' #NOMBRE
//	FOR #CONTADOR = 1 TO 3
//	  WRITE 'VUELTA' #CONTADOR
//	END-FOR
//	END
//
// Ejecutar:  go run ./ejemplos/01_hola
package main // "package main" + "func main()" = programa ejecutable (un objeto tipo P)

import "fmt" // los paquetes que usa el programa (como los USING de las LDA)

func main() {
	nombre := "MUNDO" // DEFINE DATA LOCAL: en Go se declara donde se usa
	fmt.Println("HOLA,", nombre)

	for contador := 1; contador <= 3; contador++ {
		fmt.Printf("VUELTA %02d\n", contador) // %02d = dos dígitos con ceros, como un (N2)
	}
	// No hace falta END: el programa termina al salir de main.
}
