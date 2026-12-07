package errores

import (
	"errors"
	"fmt"
)

// Errores del banco: funcionan como los números de error (*ERROR-NR) o los
// response codes de ADABAS, pero con nombre.
var (
	ErrCuentaExistente   = errors.New("la cuenta ya existe")
	ErrCuentaInexistente = errors.New("la cuenta no existe")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
	ErrImporteInvalido   = errors.New("importe inválido")
)

// Banco guarda el saldo (en centavos) de cada cuenta.
// El campo es privado (minúscula): sólo se accede por los métodos.
type Banco struct {
	cuentas map[string]int64
}

// ErrorValidacion es un error CON DATOS: indica qué campo falló y por qué.
// Cualquier tipo que tenga el método Error() string es un error en Go.
type ErrorValidacion struct {
	Campo  string
	Motivo string
}

func (e *ErrorValidacion) Error() string {
	return fmt.Sprintf("campo %s: %s", e.Campo, e.Motivo)
}
