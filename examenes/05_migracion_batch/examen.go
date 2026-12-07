//go:build !solucion

package migracion

import (
	"database/sql"
	"io"
)

// Leé ENUNCIADO.md antes de empezar.

// ParsearCuenta convierte un registro de 43 caracteres del maestro.
func ParsearCuenta(linea string) (Cuenta, error) {
	// TODO: implementar
	return Cuenta{}, nil
}

// CargarMaestro crea el esquema y da de alta las cuentas en una transacción.
func CargarMaestro(db *sql.DB, r io.Reader) (Carga, error) {
	// TODO: implementar
	return Carga{}, nil
}

// AplicarNovedades aplica depósitos y extracciones, cada uno en su transacción.
func AplicarNovedades(db *sql.DB, r io.Reader) (Aplicacion, error) {
	// TODO: implementar
	return Aplicacion{}, nil
}

// GenerarReporte escribe el reporte de saldos por sucursal.
func GenerarReporte(db *sql.DB, w io.Writer) error {
	// TODO: implementar
	return nil
}

// Ejecutar corre el proceso completo sobre archivos.
func Ejecutar(rutaMaestro, rutaNovedades, rutaBase, rutaReporte string) (Carga, Aplicacion, error) {
	// TODO: implementar
	return Carga{}, Aplicacion{}, nil
}
