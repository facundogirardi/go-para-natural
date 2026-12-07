package api

import (
	"errors"
	"sort"
	"sync"
)

// Cuenta tal como viaja en el JSON.
type Cuenta struct {
	Numero  string `json:"numero"`
	Titular string `json:"titular"`
	Saldo   int64  `json:"saldo"` // centavos
}

// PedidoImporte es el cuerpo de un depósito o extracción: {"importe": 500}
type PedidoImporte struct {
	Importe int64 `json:"importe"`
}

// RespuestaError es el cuerpo de una respuesta de error: {"error": "..."}
type RespuestaError struct {
	Error string `json:"error"`
}

// Errores de negocio.
var (
	ErrCuentaExistente   = errors.New("la cuenta ya existe")
	ErrCuentaInexistente = errors.New("la cuenta no existe")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
	ErrImporteInvalido   = errors.New("importe inválido")
	ErrDatosInvalidos    = errors.New("datos inválidos")
)

// Almacen es dónde se guardan las cuentas (memoria, SQLite, PostgreSQL, ADABAS vía SQL...).
type Almacen interface {
	Listar() ([]Cuenta, error)
	Buscar(numero string) (Cuenta, error)
	Alta(c Cuenta) error
	Depositar(numero string, importe int64) (Cuenta, error)
	Extraer(numero string, importe int64) (Cuenta, error)
}

// Servidor atiende los pedidos HTTP usando un Almacen.
type Servidor struct {
	almacen Almacen
}

// NuevoServidor crea un servidor sobre un almacén.
func NuevoServidor(a Almacen) *Servidor {
	return &Servidor{almacen: a}
}

// ---------- AlmacenMemoria (YA RESUELTO) ----------

// AlmacenMemoria guarda las cuentas en un map protegido por un mutex.
type AlmacenMemoria struct {
	mu      sync.Mutex
	cuentas map[string]Cuenta
}

// NuevoAlmacenMemoria crea un almacén con las cuentas iniciales.
func NuevoAlmacenMemoria(iniciales ...Cuenta) *AlmacenMemoria {
	a := &AlmacenMemoria{cuentas: map[string]Cuenta{}}
	for _, c := range iniciales {
		a.cuentas[c.Numero] = c
	}
	return a
}

func (a *AlmacenMemoria) Listar() ([]Cuenta, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	lista := make([]Cuenta, 0, len(a.cuentas))
	for _, c := range a.cuentas {
		lista = append(lista, c)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Numero < lista[j].Numero })
	return lista, nil
}

func (a *AlmacenMemoria) Buscar(numero string) (Cuenta, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c, ok := a.cuentas[numero]
	if !ok {
		return Cuenta{}, ErrCuentaInexistente
	}
	return c, nil
}

func (a *AlmacenMemoria) Alta(c Cuenta) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if c.Numero == "" || c.Titular == "" {
		return ErrDatosInvalidos
	}
	if c.Saldo < 0 {
		return ErrImporteInvalido
	}
	if _, ok := a.cuentas[c.Numero]; ok {
		return ErrCuentaExistente
	}
	a.cuentas[c.Numero] = c
	return nil
}

func (a *AlmacenMemoria) Depositar(numero string, importe int64) (Cuenta, error) {
	if importe <= 0 {
		return Cuenta{}, ErrImporteInvalido
	}
	return a.mover(numero, importe)
}

func (a *AlmacenMemoria) Extraer(numero string, importe int64) (Cuenta, error) {
	if importe <= 0 {
		return Cuenta{}, ErrImporteInvalido
	}
	return a.mover(numero, -importe)
}

func (a *AlmacenMemoria) mover(numero string, delta int64) (Cuenta, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c, ok := a.cuentas[numero]
	if !ok {
		return Cuenta{}, ErrCuentaInexistente
	}
	if c.Saldo+delta < 0 {
		return Cuenta{}, ErrSaldoInsuficiente
	}
	c.Saldo += delta
	a.cuentas[numero] = c
	return c, nil
}
