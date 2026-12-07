// Package sueldos — Examen 1: Liquidación de sueldos. Ver ENUNCIADO.md.
package sueldos

import "errors"

// Empleado es el registro de entrada de la novedad mensual.
type Empleado struct {
	Legajo      int
	Nombre      string
	Categoria   string // "A", "B" o "C"
	Antiguedad  int    // años
	HorasExtra  int
	Presentismo bool
}

// Recibo es el resultado de la liquidación. Todos los importes en centavos.
type Recibo struct {
	Legajo      int
	Categoria   string
	Basico      int64
	Antiguedad  int64
	HorasExtra  int64
	Presentismo int64
	Bruto       int64
	Jubilacion  int64
	ObraSocial  int64
	Ley19032    int64
	Neto        int64
}

// Errores de validación.
var (
	ErrLegajoInvalido    = errors.New("legajo inválido")
	ErrDatoNegativo      = errors.New("antigüedad u horas extra negativas")
	ErrCategoriaInvalida = errors.New("categoría inválida")
)
