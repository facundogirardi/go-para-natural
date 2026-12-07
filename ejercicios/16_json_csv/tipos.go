package formatos

import "errors"

// Cliente con etiquetas JSON.
type Cliente struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Email  string `json:"email,omitempty"`
	Saldo  int64  `json:"saldo_centavos"`
	Activo bool   `json:"activo"`
}

// ErrDatoInvalido indica un dato con formato o valor incorrecto.
var ErrDatoInvalido = errors.New("dato inválido")
