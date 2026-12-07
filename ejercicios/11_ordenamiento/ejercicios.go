//go:build !solucion

package ordenamiento

// Ejercicio 11.1 — OrdenarBurbuja
//
// Ordená 'nums' de menor a mayor EN EL MISMO SLICE, implementando el método
// de burbuja a mano (sin paquetes sort/slices). Es el clásico de los
// FOR anidados.
// Pista: intercambio en Go:  nums[j], nums[j+1] = nums[j+1], nums[j]
func OrdenarBurbuja(nums []int) {
	// TODO: implementar
}

// Ejercicio 11.2 — EstaOrdenado (control de secuencia)
//
// true si cada elemento es >= al anterior. Vacío o de un elemento => true.
func EstaOrdenado(nums []int) bool {
	// TODO: implementar
	return false
}

// Ejercicio 11.3 — OrdenarAlumnos
//
// Natural:  SORT BY #CURSO ASCENDING #PROMEDIO DESCENDING #NOMBRE ASCENDING
//
// Ordená el slice en el lugar. Usá slices.SortFunc y cmp.Compare.
func OrdenarAlumnos(alumnos []Alumno) {
	// TODO: implementar
}

// Ejercicio 11.4 — Mezclar (apareo de dos archivos ordenados)
//
// a y b están ordenados de menor a mayor. Devolvé un slice nuevo con todos los
// elementos de ambos, ordenado, recorriendo los dos a la vez (NO concatenes y
// ordenes: hacé el apareo con dos índices, como cuando leés dos work files
// ordenados por la misma clave).
//
//	Mezclar([1 4 9], [2 3 10 11]) => [1 2 3 4 9 10 11]
func Mezclar(a, b []int) []int {
	// TODO: implementar
	return nil
}

// Ejercicio 11.5 — TopN
//
// Devolvé los n alumnos de mayor promedio (empate: por nombre ascendente).
// Si n > len(alumnos), devolvé todos. NO modifiques el slice original
// (trabajá sobre una copia: slices.Clone).
func TopN(alumnos []Alumno, n int) []Alumno {
	// TODO: implementar
	return nil
}

// Ejercicio 11.6 — Mediana
//
// Devolvé la mediana de los números (sin modificar el original):
//   - cantidad impar: el del medio una vez ordenados
//   - cantidad par: el promedio entero (truncado) de los dos del medio
//   - vacío: 0
func Mediana(nums []int) int {
	// TODO: implementar
	return 0
}
