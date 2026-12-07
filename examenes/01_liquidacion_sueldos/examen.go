//go:build !solucion

package sueldos

// Leé ENUNCIADO.md antes de empezar.

// Redondear devuelve num/den redondeado mitad hacia arriba (num >= 0, den > 0).
func Redondear(num, den int64) int64 {
	// TODO: implementar
	return 0
}

// BasicoCategoria devuelve el básico de la categoría o ErrCategoriaInvalida.
func BasicoCategoria(cat string) (int64, error) {
	// TODO: implementar
	return 0, nil
}

// Liquidar calcula el recibo completo de un empleado.
func Liquidar(e Empleado) (Recibo, error) {
	// TODO: implementar
	return Recibo{}, nil
}

// LiquidarNomina liquida todos los empleados. Devuelve los recibos válidos y
// los legajos rechazados, ambos en el orden de entrada.
func LiquidarNomina(emps []Empleado) ([]Recibo, []int) {
	// TODO: implementar
	return nil, nil
}

// TotalNetoPorCategoria suma el neto de los recibos agrupando por categoría.
func TotalNetoPorCategoria(recibos []Recibo) map[string]int64 {
	// TODO: implementar
	return nil
}
