//go:build !solucion

package facturacion

import "io"

// Leé ENUNCIADO.md antes de empezar.

// ParsearImporte convierte "15000.50" en 1500050 centavos.
// Sin signo, 1 o 2 decimales opcionales, debe ser > 0. Si no: ErrImporteInvalido.
func ParsearImporte(s string) (int64, error) {
	// TODO: implementar
	return 0, nil
}

// ParsearLinea valida y convierte una línea en una Factura.
func ParsearLinea(linea string) (Factura, error) {
	// TODO: implementar
	return Factura{}, nil
}

// ProcesarArchivo lee todo el archivo y arma el Resumen.
func ProcesarArchivo(r io.Reader) (Resumen, error) {
	// TODO: implementar
	return Resumen{}, nil
}

// TopClientes devuelve los n clientes con mayor total (empate: alfabético).
func TopClientes(totales map[string]int64, n int) []string {
	// TODO: implementar
	return nil
}
