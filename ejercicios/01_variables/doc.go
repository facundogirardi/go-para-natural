// Package variables — Módulo 01: Variables, tipos y formato de campos.
//
// # De Natural a Go
//
//	Natural                                 Go
//	--------------------------------------  ---------------------------------------
//	DEFINE DATA LOCAL ... END-DEFINE        (las variables se declaran donde se usan)
//	1 #CONTADOR (N5)                        var contador int        // vale 0
//	1 #INDICE   (I4)                        var indice int
//	1 #NOMBRE   (A20)                       var nombre string       // vale ""
//	1 #IMPORTE  (P7.2)  o  (N7.2)           var importe int64       // en centavos (módulo 04)
//	1 #ES-SI    (L)                         var esSi bool           // vale false
//	1 #FECHA    (D)                         var fecha time.Time     // módulo 18
//	1 #IVA (N2) CONST <21>                  const iva = 21
//	#B := #A    /  MOVE #A TO #B            b = a
//	ADD #A TO #B                            b += a
//	SUBTRACT 1 FROM #C                      c--
//	COMPUTE #C = #A * #B                    c := a * b
//	DIVIDE #B INTO #A GIVING #Q             q, r := a/b, a%b
//	       REMAINDER #R
//	RESET #REG                              reg = Registro{}
//
// En Go las variables no llevan "#": se escriben en minúscula (privadas) o
// con mayúscula inicial (públicas, se ven desde otros paquetes).
//
// # Cómo leer una función de Go
//
// En Natural un subprograma recibe sus datos en DEFINE DATA PARAMETER. En Go
// los parámetros y lo que devuelve la función van en la primera línea:
//
//	func DividirConResto(a, b int) (cociente int, resto int, ok bool) {
//	    // nombre:    DividirConResto
//	    // recibe:    a y b, los dos de tipo int
//	    // devuelve:  cociente, resto y ok (tres valores)
//	    return a / b, a % b, true
//	}
//
//	q, r, ok := DividirConResto(17, 5)   // q=3, r=2, ok=true
//
// Para tener en cuenta:
//   - El tipo va DESPUÉS del nombre: "a int" (en Natural: 1 #A (I4)).
//   - Go pasa los parámetros POR VALOR (una copia). CALLNAT de Natural los pasa
//     por referencia: si el subprograma cambia #A, el llamador lo ve. En Go los
//     resultados se devuelven con return (y en el módulo 06 vemos los punteros).
//
// # Diferencias clave
//
//   - En Go las variables NO tienen largo fijo: un string crece lo que necesite
//     y un int tiene 64 bits. El largo de un (A20) o un (N5) es un tema de
//     FORMATO al mostrar o grabar un work file, no de almacenamiento.
//   - Un (A20) de Natural siempre ocupa 20 posiciones (se rellena con blancos).
//     Un string de Go mide lo que mide su contenido: si un archivo de ancho fijo
//     te pide 20 posiciones, el relleno lo programás vos (ejercicio FormatearA).
//   - Toda variable en Go nace con su "valor cero" (0, "", false). Es como si
//     siempre hicieras RESET.
//   - Go es estrictamente tipado: int e int64 son tipos distintos y para
//     mezclarlos hay que convertir explícitamente: int64(x). Tampoco mezcla
//     números y textos: "A" + 1 no compila.
//   - := declara y asigna en un paso (sólo dentro de funciones).
//   - Las funciones pueden devolver VARIOS valores: q, r := dividir(a, b).
//
// # Cómo practicar
//
//  1. Abrí ejercicios.go y completá cada función marcada con TODO.
//  2. Ejecutá:  go test ./ejercicios/01_variables/
//  3. Para ver el detalle de cada test:  go test -v ./ejercicios/01_variables/
//  4. Repetí hasta ver "ok". No abras solucion.go hasta intentarlo de verdad.
package variables
