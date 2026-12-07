//go:build !solucion

package mapas

// Ejercicio 8.1 — DescripcionProvincia (buscar en una tabla de códigos)
//
// Usá el map 'provincias' (en tipos.go). Devolvé (descripción, true) si el
// código existe; si no, ("CODIGO INEXISTENTE", false).
// Pista: desc, ok := provincias[codigo]
func DescripcionProvincia(codigo string) (string, bool) {
	// TODO: implementar
	return "", false
}

// Ejercicio 8.2 — TotalPorSucursal
//
// Acumulá el importe de las ventas por sucursal.
// Sin ventas => map vacío (no nil).
func TotalPorSucursal(ventas []Venta) map[string]int64 {
	// TODO: implementar
	return nil
}

// Ejercicio 8.3 — ClavesOrdenadas
//
// Devolvé las claves del map ordenadas alfabéticamente.
// Pista: recorré el map, armá un slice y usá sort.Strings o slices.Sort.
func ClavesOrdenadas(m map[string]int64) []string {
	// TODO: implementar
	return nil
}

// Ejercicio 8.4 — ProductoMasVendido
//
// Sumá el importe por producto y devolvé el de mayor total.
// En caso de empate, el primero alfabéticamente.
// Sin ventas => ("", false).
func ProductoMasVendido(ventas []Venta) (string, bool) {
	// TODO: implementar
	return "", false
}

// Ejercicio 8.5 — ContarPalabras
//
// Contá cuántas veces aparece cada palabra en el texto:
//   - en minúsculas ("Hola" y "HOLA" son la misma)
//   - separadas por espacios (strings.Fields)
//   - quitando de los extremos estos signos: . , ; : ! ?
//     (strings.Trim(p, ".,;:!?")). Si queda vacía, no se cuenta.
func ContarPalabras(texto string) map[string]int {
	// TODO: implementar
	return nil
}

// Ejercicio 8.6 — Unicos
//
// Devolvé los elementos sin repetir, manteniendo el orden de la primera
// aparición.  ["B","A","B","C","A"] => ["B","A","C"]
// Pista: un map[string]bool como "ya visto".
func Unicos(xs []string) []string {
	// TODO: implementar
	return nil
}

// Ejercicio 8.7 — InvertirMapa
//
// Devolvé un map nuevo donde las claves son los valores y viceversa.
// (Suponé que no hay valores repetidos.)
func InvertirMapa(m map[string]string) map[string]string {
	// TODO: implementar
	return nil
}

// Ejercicio 8.8 — AgruparPorSucursal
//
// Devolvé, para cada sucursal, la lista de productos vendidos en el orden en
// que aparecen (puede haber repetidos).
func AgruparPorSucursal(ventas []Venta) map[string][]string {
	// TODO: implementar
	return nil
}
