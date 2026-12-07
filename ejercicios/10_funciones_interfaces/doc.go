// Package funciones — Módulo 10: Funciones como valores, closures e interfaces.
//
// Este módulo trae ideas que Natural no tiene. Tomalo con calma: se usan
// mucho en Go "de verdad" (ordenar, servidores HTTP, tests).
//
// # Funciones como valores
//
// En Natural, para variar un comportamiento usás un flag y un DECIDE, o un
// CALLNAT con el nombre del subprograma en una variable:
//
//	#PROGRAMA := 'CALCIVA'
//	CALLNAT #PROGRAMA #BASE #RESULTADO
//
// En Go una función es un valor más: se puede guardar en una variable o
// pasar como parámetro, sin necesidad de un nombre de programa.
//
//	doble := func(x int) int { return x * 2 }
//	Aplicar([]int{1, 2, 3}, doble)   // [2 4 6]
//
// # Closures (funciones con memoria)
//
// Una función puede "recordar" variables del lugar donde se creó. En Natural
// la LOCAL de un subprograma se reinicia en cada CALLNAT; para que un dato
// sobreviva entre llamadas lo ponés en la GDA. Un closure es como un
// subprograma con su propia "GDA privada": cada closure que creás tiene su
// propia copia de esos datos (ejercicio NuevoContador).
//
// # Interfaces
//
// Una interface es un CONTRATO: una lista de métodos. Cualquier tipo que tenga
// esos métodos la cumple automáticamente (no hay que declararlo).
//
//	type Impuesto interface {
//	    Nombre() string
//	    Calcular(base int64) int64
//	}
//
// Así podés tener una lista []Impuesto con IVA, tasas fijas y escalonados, y
// recorrerla sin un DECIDE por tipo. Si mañana aparece un impuesto nuevo,
// agregás un tipo y no tocás el código que los suma.
//
// Analogía: es como una PDA estándar que todos los subprogramas de cálculo
// respetan, para que el programa principal pueda hacer CALLNAT a cualquiera
// de ellos de la misma forma, sin saber cuál es.
//
// # Cómo practicar
//
//	go test ./ejercicios/10_funciones_interfaces/
package funciones
