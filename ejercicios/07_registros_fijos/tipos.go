package registros

import "errors"

// LargoRegistro es el largo fijo de un registro de clientes.
const LargoRegistro = 39

// Cliente es la representación en memoria de REG-CLIENTE.
type Cliente struct {
	ID     int
	Nombre string
	Saldo  int64 // en centavos, puede ser negativo
	Activo bool  // ESTADO = 'A'
}

// Errores de validación de un registro.
var (
	ErrLargoInvalido  = errors.New("largo de registro inválido")
	ErrIDNoNumerico   = errors.New("ID no numérico")
	ErrSaldoInvalido  = errors.New("saldo inválido")
	ErrEstadoInvalido = errors.New("estado inválido")
)
