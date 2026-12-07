//go:build !solucion

package servicio

import (
	"database/sql"
	"net/http"
)

// Leé ENUNCIADO.md antes de empezar.

// ---------- Parte A: almacén ----------

// NuevoAlmacenSQLite crea las tablas y devuelve el almacén.
func NuevoAlmacenSQLite(db *sql.DB) (*AlmacenSQLite, error) {
	// TODO: implementar
	return &AlmacenSQLite{db: db}, nil
}

// Alta da de alta una cuenta.
func (a *AlmacenSQLite) Alta(c Cuenta) error {
	// TODO: implementar
	return nil
}

// Buscar devuelve una cuenta.
func (a *AlmacenSQLite) Buscar(numero string) (Cuenta, error) {
	// TODO: implementar
	return Cuenta{}, nil
}

// Mover registra un depósito o una extracción en una transacción.
func (a *AlmacenSQLite) Mover(numero string, p PedidoMovimiento) (Cuenta, error) {
	// TODO: implementar
	return Cuenta{}, nil
}

// Movimientos devuelve los movimientos de una cuenta ordenados por id.
func (a *AlmacenSQLite) Movimientos(numero string) ([]Movimiento, error) {
	// TODO: implementar
	return nil, nil
}

// ---------- Parte B: API ----------

// Rutas arma el ServeMux con las 4 rutas del enunciado.
func (s *Servidor) Rutas() http.Handler {
	// TODO: implementar
	return http.NewServeMux()
}

// ---------- Parte C: tus tests ----------

// VerificarValidarMovimiento prueba f con una tabla de casos válidos e inválidos.
func VerificarValidarMovimiento(t Reportero, f func(PedidoMovimiento) error) {
	// TODO: implementar
}
