// Package estructuras — Módulo 06: Estructuras de una LDA y vistas ADABAS → struct y métodos.
//
// # De Natural a Go
//
//	Natural (LDA-EMP)                         Go
//	----------------------------------------  ----------------------------------------
//	1 #EMPLEADO                               type Empleado struct {
//	  2 #LEGAJO  (N6)                             Legajo int
//	  2 #NOMBRE  (A30)                            Nombre string
//	  2 #SECTOR  (A10)                            Sector string
//	  2 #SUELDO  (P9.2)                           Sueldo int64 // centavos
//	                                          }
//
//	1 #CLIENTE                                type Cliente struct {
//	  2 #NOMBRE  (A30)                            Nombre    string
//	  2 #DIRECCION                                Direccion Direccion  // struct anidado
//	    3 #CALLE  (A30)                       }
//	    3 #NUMERO (N5)
//
//	1 EMP VIEW OF EMPLEADOS                   el mismo struct Empleado: una vista
//	  2 LEGAJO                                ADABAS también se representa con un struct
//	  2 NOMBRE
//
//	#EMPLEADO.#NOMBRE := 'PEREZ'              e.Nombre = "PEREZ"
//	MOVE BY NAME #EMP-1 TO #EMP-2             e2 = e1          // copia completa
//	RESET #EMPLEADO                           e = Empleado{}
//	DEFINE DATA LOCAL USING LDA-EMP           usar el tipo definido en otro archivo o paquete
//
// # Punteros (* y &) en dos minutos
//
// En Natural, CALLNAT pasa los parámetros POR REFERENCIA: si el subprograma
// cambia #SALDO, el programa que llamó ve el cambio. En Go es al revés: todo
// se pasa POR VALOR (una copia), salvo que pases un PUNTERO.
//
//	e := Empleado{Sueldo: 100}
//	p := &e            // &e = "la dirección de e"; p es de tipo *Empleado
//	p.Sueldo = 200     // modifica e (Go resuelve el puntero solo)
//
//	func subirCopia(e Empleado)     { e.Sueldo++ } // recibe una copia: el llamador NO ve el cambio
//	func subirOriginal(e *Empleado) { e.Sueldo++ } // recibe el puntero: el llamador SÍ (como CALLNAT)
//
//	subirOriginal(&e)  // se pasa la dirección con &
//
// Reglas prácticas:
//   - *Empleado en un parámetro o receptor = "lo voy a modificar"
//     (como un parámetro de CALLNAT sin (AD=O)).
//   - &Empleado{...} crea un registro y devuelve su dirección. Lo vas a ver en
//     los "constructores": func NuevoBanco() *Banco { return &Banco{...} }
//   - Un puntero sin asignar vale nil; usarlo detiene el programa con un panic.
//   - Los elementos de un slice y de un map ya se comparten sin usar *.
//
// # Métodos
//
// En Go podés "pegarle" funciones a un tipo. Es como tener las subrutinas que
// operan sobre un registro junto a la definición del registro:
//
//	func (e Empleado) Linea() string { ... }    // receptor por VALOR: trabaja sobre una copia
//	func (e *Empleado) Aumentar(bp int64) { ... } // receptor PUNTERO: modifica el original
//
// Regla práctica: si el método MODIFICA el registro, usá puntero (*Empleado).
//
// # Trampa clásica con range
//
//	for _, e := range empleados { e.Sueldo += 100 }   // NO modifica nada: e es una copia
//	for i := range empleados { empleados[i].Sueldo += 100 }  // así sí
//
// # Mayúsculas = público
//
// Los nombres que empiezan con mayúscula (Empleado, Legajo) son visibles desde
// otros paquetes; los que empiezan con minúscula son privados del paquete
// (como los datos de la LOCAL frente a los de la GLOBAL o la PARAMETER).
//
// # Cómo practicar
//
//	go test ./ejercicios/06_estructuras/
package estructuras
