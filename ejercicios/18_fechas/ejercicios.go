//go:build !solucion

package fechas

import "time"

// Ejercicio 18.1 — ParsearAAAAMMDD
//
// Convertí "20261206" en un time.Time (UTC, 00:00). Si no es una fecha
// válida, devolvé (time.Time{}, error que envuelva ErrFechaInvalida).
// Pista: time.Parse("20060102", s) ya devuelve la fecha en UTC.
func ParsearAAAAMMDD(s string) (time.Time, error) {
	// TODO: implementar
	return time.Time{}, nil
}

// Ejercicio 18.2 — FormatearDDMMAAAA
//
//	F(2026, 12, 6) => "06/12/2026"
func FormatearDDMMAAAA(t time.Time) string {
	// TODO: implementar
	return ""
}

// Ejercicio 18.3 — DiasEntre
//
// Cantidad de días de 'desde' a 'hasta' (negativo si hasta es anterior).
//
//	DiasEntre(F(2026,1,1), F(2026,3,1)) => 59
func DiasEntre(desde, hasta time.Time) int {
	// TODO: implementar
	return 0
}

// Ejercicio 18.4 — UltimoDiaDelMes
//
//	F(2024, 2, 10) => F(2024, 2, 29)
//
// Pista: el día 0 del mes siguiente es el último día de este mes:
// time.Date(anio, mes+1, 0, ...)
func UltimoDiaDelMes(t time.Time) time.Time {
	// TODO: implementar
	return time.Time{}
}

// Ejercicio 18.5 — SumarMeses (sin el desborde de AddDate)
//
// Sumá n meses (n puede ser negativo). Si el día no existe en el mes destino,
// usá el último día de ese mes.
//
//	SumarMeses(F(2026,1,31), 1)  => F(2026,2,28)
//	SumarMeses(F(2024,1,31), 1)  => F(2024,2,29)
//	SumarMeses(F(2026,3,31), -1) => F(2026,2,28)
//	SumarMeses(F(2026,1,15), 13) => F(2027,2,15)
func SumarMeses(t time.Time, n int) time.Time {
	// TODO: implementar
	return time.Time{}
}

// Ejercicio 18.6 — NombreDia
//
// "LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO".
func NombreDia(t time.Time) string {
	// TODO: implementar
	return ""
}

// Ejercicio 18.7 — EsDiaHabil
//
// true si no es sábado ni domingo y no está en feriados (clave AAAAMMDD).
func EsDiaHabil(t time.Time, feriados Feriados) bool {
	// TODO: implementar
	return false
}

// Ejercicio 18.8 — SumarDiasHabiles
//
// Avanzá n días HÁBILES (n >= 0) desde t. Con n = 0 devolvé t si es hábil,
// o el siguiente hábil si no lo es.
//
//	viernes 04/12/2026 + 1 hábil => lunes 07/12/2026
func SumarDiasHabiles(t time.Time, n int, feriados Feriados) time.Time {
	// TODO: implementar
	return time.Time{}
}

// Ejercicio 18.9 — Edad
//
// Años cumplidos a la fecha 'hoy'. Ojo: si todavía no llegó el cumpleaños
// de este año, es un año menos. Quien nació un 29/02 cumple el 01/03 en
// los años no bisiestos.
func Edad(nacimiento, hoy time.Time) int {
	// TODO: implementar
	return 0
}

// Ejercicio 18.10 — Vencimientos
//
// Plan de cuotas: la cuota i (1..cuotas) vence SumarMeses(primera, i-1); si ese
// día no es hábil, el vencimiento pasa al siguiente día hábil.
func Vencimientos(primera time.Time, cuotas int, feriados Feriados) []time.Time {
	// TODO: implementar
	return nil
}
