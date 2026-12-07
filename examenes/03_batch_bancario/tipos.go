// Package batchbancario — Examen 3: actualización de maestro de cuentas. Ver ENUNCIADO.md.
package batchbancario

import (
	"errors"
	"strconv"
	"strings"
)

// Cuenta es un registro del maestro.
type Cuenta struct {
	Numero  string
	Titular string
	Saldo   int64 // centavos
}

// Novedad es un registro del archivo de novedades.
type Novedad struct {
	Numero  string
	Tipo    byte // 'A' alta, 'B' baja, 'D' depósito, 'E' extracción
	Titular string
	Importe int64
}

// Rechazo describe una novedad que no se pudo aplicar.
type Rechazo struct {
	Numero string
	Tipo   byte
	Err    error
}

// Estadisticas del proceso.
type Estadisticas struct {
	Altas        int
	Bajas        int
	Depositos    int
	Extracciones int
	Rechazos     int
}

// Resultado del proceso.
type Resultado struct {
	Maestro      []Cuenta
	Rechazos     []Rechazo
	Estadisticas Estadisticas
}

// Errores.
var (
	ErrFueraDeSecuencia  = errors.New("archivo fuera de secuencia")
	ErrCuentaExistente   = errors.New("la cuenta ya existe")
	ErrCuentaInexistente = errors.New("la cuenta no existe")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
	ErrBajaConSaldo      = errors.New("no se puede dar de baja una cuenta con saldo")
	ErrTipoInvalido      = errors.New("tipo de novedad inválido")
	ErrImporteInvalido   = errors.New("importe inválido")
)

// Importe formatea centavos como "1.234,56".
func Importe(centavos int64) string {
	signo := ""
	if centavos < 0 {
		signo = "-"
		centavos = -centavos
	}
	entera := strconv.FormatInt(centavos/100, 10)
	var b strings.Builder
	for i, c := range entera {
		if i > 0 && (len(entera)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return signo + b.String() + "," + strconv.FormatInt(centavos%100+100, 10)[1:]
}
