// Package migracion — Examen 5: archivo → base de datos → reporte. Ver ENUNCIADO.md.
package migracion

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

// Esquema de la base.
const Esquema = `
CREATE TABLE IF NOT EXISTS cuentas (
    numero   TEXT PRIMARY KEY,
    titular  TEXT NOT NULL,
    sucursal TEXT NOT NULL,
    saldo    INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS movimientos (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    numero  TEXT NOT NULL,
    tipo    TEXT NOT NULL,
    importe INTEGER NOT NULL
);`

// AbrirBase abre (o crea) la base SQLite.
func AbrirBase(ruta string) (*sql.DB, error) {
	return sql.Open("sqlite", ruta+"?_pragma=busy_timeout(3000)")
}

// Cuenta del maestro.
type Cuenta struct {
	Numero   string
	Titular  string
	Sucursal string
	Saldo    int64
}

// Carga es el resultado de CargarMaestro.
type Carga struct {
	Cargados   int
	Rechazados []int // líneas físicas
}

// Rechazo de una novedad.
type Rechazo struct {
	Linea int
	Err   error
}

// Aplicacion es el resultado de AplicarNovedades.
type Aplicacion struct {
	Aplicadas int
	Rechazos  []Rechazo
}

// Errores.
var (
	ErrRegistroInvalido  = errors.New("registro inválido")
	ErrCuentaInexistente = errors.New("la cuenta no existe")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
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
