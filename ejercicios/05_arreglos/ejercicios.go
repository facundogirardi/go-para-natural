//go:build !solucion

package arreglos

// Ejercicio 5.1 — Sumar
//
// Suma de todos los elementos. Slice vacío => 0.
func Sumar(nums []int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 5.2 — Maximo
//
// Devolvé el mayor elemento y true. Si el slice está vacío devolvé (0, false).
// Este patrón (valor, ok) es muy usado en Go.
func Maximo(nums []int) (int, bool) {
	// TODO: implementar
	return 0, false
}

// Ejercicio 5.3 — Promedio
//
// Promedio como float64. Slice vacío => 0.
// Pista: float64(suma) / float64(len(nums))
func Promedio(nums []int) float64 {
	// TODO: implementar
	return 0
}

// Ejercicio 5.4 — Buscar (EXAMINE #T(*) ... GIVING INDEX)
//
// Devolvé el ÍNDICE (base 0) de la primera aparición de x, o -1 si no está.
func Buscar(nums []int, x int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 5.5 — BusquedaBinaria (búsqueda binaria)
//
// 'nums' está ordenado de menor a mayor. Devolvé el índice de x o -1.
// Implementalo a mano (no uses el paquete sort ni slices):
//
//	bajo, alto := 0, len(nums)-1
//	mientras bajo <= alto: medio := (bajo+alto)/2 ...
func BusquedaBinaria(nums []int, x int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 5.6 — Invertir
//
// Devolvé un slice NUEVO con los elementos en orden inverso.
// ¡No modifiques el slice original! (el test lo verifica)
func Invertir(nums []int) []int {
	// TODO: implementar
	return nil
}

// Ejercicio 5.7 — FiltrarMayores
//
// Devolvé un slice nuevo con los elementos estrictamente mayores a 'limite',
// en el mismo orden.
func FiltrarMayores(nums []int, limite int) []int {
	// TODO: implementar
	return nil
}

// Ejercicio 5.8 — AcumularPorMes
//
// Simula una tabla de 12 meses (N12/1:12). Recibe pares (mes, importe) donde
// mes va de 1 a 12. Devolvé un array [12]int64 con el total de cada mes
// (posición 0 = enero). Los meses fuera de 1..12 se ignoran.
//
// Nota: usamos un ARRAY (tamaño fijo) porque siempre son 12 meses.
func AcumularPorMes(meses []int, importes []int64) [12]int64 {
	// TODO: implementar
	return [12]int64{}
}

// Ejercicio 5.9 — SumarColumnas (array de dos dimensiones (N5/1:3,1:4))
//
// Recibe una matriz (todas las filas del mismo largo) y devuelve la suma de
// cada columna. Matriz vacía => nil.
//
//	[[1 2 3]
//	 [4 5 6]]  => [5 7 9]
func SumarColumnas(m [][]int) []int {
	// TODO: implementar
	return nil
}

// Ejercicio 5.10 — EliminarDuplicadosOrdenado
//
// 'nums' está ordenado. Devolvé un slice nuevo sin repetidos.
//
//	[1 1 2 3 3 3 7] => [1 2 3 7]
func EliminarDuplicadosOrdenado(nums []int) []int {
	// TODO: implementar
	return nil
}
