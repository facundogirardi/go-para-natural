package fechas

import (
	"errors"
	"time"
)

// ErrFechaInvalida indica un texto que no es una fecha válida.
var ErrFechaInvalida = errors.New("fecha inválida")

// Feriados es el conjunto de feriados, con clave AAAAMMDD.
type Feriados map[string]bool

// F es un atajo para construir fechas en UTC a las 00:00 (lo usan los tests).
func F(anio int, mes time.Month, dia int) time.Time {
	return time.Date(anio, mes, dia, 0, 0, 0, 0, time.UTC)
}
