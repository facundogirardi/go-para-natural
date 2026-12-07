package basedatos

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite" // driver de SQLite (Go puro); el "_" lo registra con el nombre "sqlite"
)

// Esquema es el DDL de la base (como el DDM de ADABAS).
const Esquema = `
CREATE TABLE IF NOT EXISTS cuentas (
    numero   TEXT PRIMARY KEY,
    titular  TEXT NOT NULL,
    sucursal TEXT NOT NULL,
    saldo    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cuentas_sucursal ON cuentas(sucursal);
CREATE TABLE IF NOT EXISTS movimientos (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    numero  TEXT NOT NULL,
    tipo    TEXT NOT NULL,
    importe INTEGER NOT NULL
);`

// AbrirBase abre (o crea) la base SQLite en el archivo indicado.
func AbrirBase(ruta string) (*sql.DB, error) {
	return sql.Open("sqlite", ruta+"?_pragma=busy_timeout(3000)")
}

// Cuenta es una fila de la tabla cuentas.
type Cuenta struct {
	Numero   string
	Titular  string
	Sucursal string
	Saldo    int64 // centavos
}

// Movimiento es una fila de la tabla movimientos.
type Movimiento struct {
	ID      int64
	Numero  string
	Tipo    string // "DEP", "EXT", "TRF"
	Importe int64  // positivo = crédito, negativo = débito
}

// TotalSucursal es una fila del "histograma" por sucursal.
type TotalSucursal struct {
	Sucursal string
	Cantidad int
	Saldo    int64
}

// Repositorio agrupa las operaciones sobre la base.
type Repositorio struct {
	db *sql.DB
}

// NuevoRepositorio crea un repositorio sobre una base abierta.
func NuevoRepositorio(db *sql.DB) *Repositorio {
	return &Repositorio{db: db}
}

// Errores de negocio.
var (
	ErrCuentaExistente   = errors.New("la cuenta ya existe")
	ErrCuentaInexistente = errors.New("la cuenta no existe")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
	ErrImporteInvalido   = errors.New("importe inválido")
)
