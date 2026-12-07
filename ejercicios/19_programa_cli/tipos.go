package programa

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Códigos de retorno.
const (
	RCOk           = 0
	RCAdvertencia  = 4
	RCParametros   = 8
	RCErrorArchivo = 12
)

// Parametros del programa (el PARM).
type Parametros struct {
	Entrada     string
	Salida      string
	Formato     string // "csv" o "json"
	SoloActivos bool
}

// ErrParametros indica parámetros inválidos.
var ErrParametros = errors.New("parámetros inválidos")

// Cliente (layout del módulo 07) con etiquetas JSON.
type Cliente struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Saldo  int64  `json:"saldo_centavos"`
	Activo bool   `json:"activo"`
}

// ParsearRegistro convierte un registro de 39 caracteres (YA RESUELTO: es el módulo 07).
func ParsearRegistro(l string) (Cliente, error) {
	if len(l) != 39 {
		return Cliente{}, fmt.Errorf("largo %d", len(l))
	}
	id, err := strconv.Atoi(l[0:6])
	if err != nil || strings.ContainsAny(l[0:6], "+- ") {
		return Cliente{}, fmt.Errorf("id inválido %q", l[0:6])
	}
	saldo, err := strconv.ParseInt(l[27:38], 10, 64)
	if err != nil || (l[26] != '+' && l[26] != '-') || strings.ContainsAny(l[27:38], "+- ") {
		return Cliente{}, fmt.Errorf("saldo inválido %q", l[26:38])
	}
	if l[26] == '-' {
		saldo = -saldo
	}
	if l[38] != 'A' && l[38] != 'B' {
		return Cliente{}, fmt.Errorf("estado inválido %q", l[38])
	}
	return Cliente{ID: id, Nombre: strings.TrimRight(l[6:26], " "), Saldo: saldo, Activo: l[38] == 'A'}, nil
}

// LineaCSV formatea un cliente como "id;nombre;saldo;activo" (YA RESUELTO).
// El encabezado del CSV es EncabezadoCSV.
func LineaCSV(c Cliente) string {
	signo, s := "", c.Saldo
	if s < 0 {
		signo, s = "-", -s
	}
	activo := "N"
	if c.Activo {
		activo = "S"
	}
	return fmt.Sprintf("%d;%s;%s%d.%02d;%s", c.ID, c.Nombre, signo, s/100, s%100, activo)
}

// EncabezadoCSV es la primera línea del CSV.
const EncabezadoCSV = "id;nombre;saldo;activo"
