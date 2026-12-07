//go:build !solucion

package ventas

import "io"

// Leé ENUNCIADO.md antes de empezar.

// ParsearVenta valida y convierte un registro de 35 caracteres.
func ParsearVenta(linea string) (Venta, error) {
	// TODO: implementar
	return Venta{}, nil
}

// Comision calcula la comisión de un vendedor sobre su total vendido.
func Comision(total int64) int64 {
	// TODO: implementar
	return 0
}

// Procesar lee las ventas, hace el corte de control y escribe el listado paginado.
func Procesar(entrada io.Reader, listado io.Writer, lineasPorPagina int, fechaProceso string) (Resumen, error) {
	// TODO: implementar
	return Resumen{}, nil
}

// Ejecutar corre el proceso completo sobre archivos en disco.
func Ejecutar(rutaEntrada, rutaListado string, lineasPorPagina int, fechaProceso string) (Resumen, error) {
	// TODO: implementar
	return Resumen{}, nil
}
