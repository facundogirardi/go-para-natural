//go:build solucion

package fechas

import (
	"fmt"
	"time"
)

func ParsearAAAAMMDD(s string) (time.Time, error) {
	t, err := time.Parse("20060102", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q", ErrFechaInvalida, s)
	}
	return t, nil
}

func FormatearDDMMAAAA(t time.Time) string {
	return t.Format("02/01/2006")
}

func DiasEntre(desde, hasta time.Time) int {
	return int(hasta.Sub(desde).Hours() / 24)
}

func UltimoDiaDelMes(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC)
}

func SumarMeses(t time.Time, n int) time.Time {
	primero := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	ultimo := UltimoDiaDelMes(primero).Day()
	dia := min(t.Day(), ultimo)
	return time.Date(primero.Year(), primero.Month(), dia, 0, 0, 0, 0, time.UTC)
}

func NombreDia(t time.Time) string {
	nombres := [7]string{"DOMINGO", "LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO"}
	return nombres[t.Weekday()]
}

func EsDiaHabil(t time.Time, feriados Feriados) bool {
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return false
	}
	return !feriados[t.Format("20060102")]
}

func SumarDiasHabiles(t time.Time, n int, feriados Feriados) time.Time {
	for !EsDiaHabil(t, feriados) {
		t = t.AddDate(0, 0, 1)
	}
	for n > 0 {
		t = t.AddDate(0, 0, 1)
		if EsDiaHabil(t, feriados) {
			n--
		}
	}
	return t
}

func Edad(nacimiento, hoy time.Time) int {
	edad := hoy.Year() - nacimiento.Year()
	if hoy.Month() < nacimiento.Month() || (hoy.Month() == nacimiento.Month() && hoy.Day() < nacimiento.Day()) {
		edad--
	}
	return edad
}

func Vencimientos(primera time.Time, cuotas int, feriados Feriados) []time.Time {
	var res []time.Time
	for i := range cuotas {
		res = append(res, SumarDiasHabiles(SumarMeses(primera, i), 0, feriados))
	}
	return res
}
