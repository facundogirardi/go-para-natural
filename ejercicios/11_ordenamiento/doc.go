// Package ordenamiento — Módulo 11: SORT y apareo.
//
// # De Natural a Go
//
//	Natural                                       Go
//	--------------------------------------------  ------------------------------------------
//	READ WORK FILE 1 #REG                         for sc.Scan() {
//	  ...                                             alumnos = append(alumnos, a)   // armar el slice
//	END-ALL                                       }
//	SORT BY #CURSO ASCENDING                      slices.SortFunc(alumnos, func(a, b Alumno) int {
//	        #PROMEDIO DESCENDING                      if a.Curso != b.Curso {
//	        USING #NOMBRE                                 return cmp.Compare(a.Curso, b.Curso)
//	                                                  }
//	                                                  return cmp.Compare(b.Promedio, a.Promedio) // desc
//	                                              })
//	  ... (lo que va dentro del SORT)             for _, a := range alumnos { ... }
//	END-SORT
//	READ CUENTAS BY NUMERO                        el orden lo da la base: ORDER BY (módulo 17)
//	  (ADABAS devuelve ordenado por descriptor)
//	Ordenar un array con FOR anidados             slices.Sort(nums)  (o burbuja a mano, ejercicio 11.1)
//
// # La función de comparación
//
// slices.SortFunc recibe una función cmp(a, b) que devuelve:
//
//	negativo  si a va ANTES que b
//	cero      si son iguales para el orden
//	positivo  si a va DESPUÉS que b
//
// cmp.Compare(x, y) hace eso para números y strings. Para invertir el orden
// (DESCENDING) se invierten los argumentos: cmp.Compare(y, x).
//
// Si dos elementos son iguales para el orden y necesitás que queden como
// venían, usá slices.SortStableFunc (ordenamiento estable).
//
// También existe sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
// que vas a ver mucho en código existente.
//
// # Apareo
//
// Cuando tenés dos work files ordenados por la misma clave y querés juntarlos
// o compararlos, se leen los dos a la vez avanzando el de clave menor
// (ejercicio Mezclar). Es la base de la actualización de maestros del módulo 12.
//
// # Cómo practicar
//
//	go test ./ejercicios/11_ordenamiento/
package ordenamiento
