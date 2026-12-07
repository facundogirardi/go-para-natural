// Package arreglos — Módulo 05: Arrays de Natural → arrays y slices de Go.
//
// # De Natural a Go
//
//	Natural                                     Go
//	------------------------------------------  ---------------------------------------
//	1 #MES (N5/1:12)                            var mes [12]int        // array: tamaño fijo
//	1 #T (A10/1:*)  +  EXPAND ARRAY             var t []string         // slice: tamaño variable
//	                                            t = append(t, x)       // agrega y crece solo
//	#MES(1) := 10                               mes[0] = 10            // ¡Natural empieza en 1, Go en 0!
//	FOR #I = 1 TO 12                            for i := 0; i < len(mes); i++ {
//	  ... #MES(#I) ...                          // o mejor:
//	END-FOR                                     for i, valor := range mes {
//	*OCC(#T)                                    len(t)
//	EXAMINE #T(*) FOR 'X' GIVING INDEX #I       i := slices.Index(t, "X")   // -1 si no está
//	#MES(*) := 0  /  RESET #MES(*)              mes = [12]int{}
//	1 #MATRIZ (N5/1:3,1:4)                      var matriz [3][4]int   o   [][]int
//
// # Campos múltiples (MU) y grupos periódicos (PE) de ADABAS
//
// En una vista, un MU o un PE se define con un rango (1:10) y C*CAMPO te dice
// cuántas ocurrencias tiene el registro. En Go eso es un slice dentro del
// struct, y la cantidad es len():
//
//	1 CLI VIEW OF CLIENTES                      type Cliente struct {
//	  2 NOMBRE                                      Nombre    string
//	  2 C*TELEFONO                                  Telefonos []string   // len(c.Telefonos)
//	  2 TELEFONO (1:10)                         }
//
// # Slices: lo más importante
//
//   - Un slice es una "vista" sobre un array que puede crecer con append:
//     nums = append(nums, 42)   // SIEMPRE reasigná el resultado de append
//   - len(s) es la cantidad de elementos (como *OCC). No hay que llevar un
//     contador aparte.
//   - Los índices van de 0 a len(s)-1. Acceder fuera de rango detiene el
//     programa con "panic: index out of range" (como el error NAT1316 de Natural).
//   - make([]int, n) crea un slice de n ceros.
//   - Copiar un slice (b := a) NO copia los datos: ambos ven el mismo array.
//     Para una copia real: b := slices.Clone(a)  o  copy(b, a).
//   - for i, v := range s  —  v es una COPIA del elemento.
//
// # Slice nil y slice vacío
//
//	var a []int      // nil: "no hay tabla". len(a) == 0, se puede recorrer y hacer append.
//	b := []int{}     // vacío: "hay tabla, sin elementos". len(b) == 0.
//
// Casi siempre se comportan igual. La diferencia aparece al convertir a JSON
// (nil se escribe null, vacío se escribe []) y cuando un test pide
// expresamente "slice vacío (no nil)": en ese caso inicializalo con []T{}.
//
// # Cómo practicar
//
//	go test ./ejercicios/05_arreglos/
package arreglos
