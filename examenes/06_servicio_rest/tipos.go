// Package servicio — Examen 6: servicio REST con SQLite y tests propios. Ver ENUNCIADO.md.
package servicio

import (
	"database/sql"
	"errors"
	"fmt"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

// Esquema de la base.
const Esquema = `
CREATE TABLE IF NOT EXISTS cuentas (
    numero  TEXT PRIMARY KEY,
    titular TEXT NOT NULL,
    saldo   INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS movimientos (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    numero      TEXT NOT NULL,
    tipo        TEXT NOT NULL,
    importe     INTEGER NOT NULL,
    descripcion TEXT NOT NULL
);`

// AbrirBase abre (o crea) la base SQLite.
func AbrirBase(ruta string) (*sql.DB, error) {
	return sql.Open("sqlite", ruta+"?_pragma=busy_timeout(3000)")
}

// Cuenta tal como se guarda y viaja en JSON.
type Cuenta struct {
	Numero  string `json:"numero"`
	Titular string `json:"titular"`
	Saldo   int64  `json:"saldo"`
}

// Movimiento registrado.
type Movimiento struct {
	ID          int64  `json:"id"`
	Tipo        string `json:"tipo"`
	Importe     int64  `json:"importe"`
	Descripcion string `json:"descripcion"`
}

// PedidoMovimiento es el cuerpo de POST /cuentas/{numero}/movimientos.
type PedidoMovimiento struct {
	Tipo        string `json:"tipo"`
	Importe     int64  `json:"importe"`
	Descripcion string `json:"descripcion"`
}

// RespuestaError es el cuerpo de las respuestas de error.
type RespuestaError struct {
	Error string `json:"error"`
}

// Errores.
var (
	ErrDatosInvalidos    = errors.New("datos inválidos")
	ErrCuentaExistente   = errors.New("la cuenta ya existe")
	ErrCuentaInexistente = errors.New("la cuenta no existe")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
)

// AlmacenSQLite guarda las cuentas en SQLite.
type AlmacenSQLite struct {
	db *sql.DB
}

// Servidor HTTP.
type Servidor struct {
	almacen *AlmacenSQLite
}

// NuevoServidor crea el servidor.
func NuevoServidor(a *AlmacenSQLite) *Servidor {
	return &Servidor{almacen: a}
}

// Reportero es lo que usa tu verificación de la Parte C (*testing.T lo cumple).
type Reportero interface {
	Errorf(format string, args ...any)
}

// TopeMovimiento es el importe máximo de un movimiento: 1.000.000,00.
const TopeMovimiento = 100000000

// ValidarMovimiento (YA IMPLEMENTADA) valida un pedido de movimiento:
//
//   - Tipo debe ser exactamente "D" (depósito) o "E" (extracción).
//   - Importe debe ser mayor a 0 y menor o igual a TopeMovimiento.
//   - Descripcion puede estar vacía y tener como máximo 30 CARACTERES
//     (no bytes: "ÑANDÚ" son 5 caracteres).
//
// Si algo no se cumple devuelve un error que envuelve ErrDatosInvalidos; si no, nil.
func ValidarMovimiento(p PedidoMovimiento) error {
	if p.Tipo != "D" && p.Tipo != "E" {
		return fmt.Errorf("%w: tipo %q", ErrDatosInvalidos, p.Tipo)
	}
	if p.Importe <= 0 || p.Importe > TopeMovimiento {
		return fmt.Errorf("%w: importe %d", ErrDatosInvalidos, p.Importe)
	}
	if utf8.RuneCountInString(p.Descripcion) > 30 {
		return fmt.Errorf("%w: descripción de más de 30 caracteres", ErrDatosInvalidos)
	}
	return nil
}
