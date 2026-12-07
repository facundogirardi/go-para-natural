package fechas

import (
	"errors"
	"testing"
	"time"
)

func fmtF(t time.Time) string { return t.Format("02/01/2006") }

func TestParsearAAAAMMDD(t *testing.T) {
	got, err := ParsearAAAAMMDD("20261206")
	if err != nil || !got.Equal(F(2026, 12, 6)) {
		t.Errorf("ParsearAAAAMMDD(20261206) = (%v, %v); se esperaba 06/12/2026", got, err)
	}
	if got, err := ParsearAAAAMMDD("20240229"); err != nil || !got.Equal(F(2024, 2, 29)) {
		t.Errorf("ParsearAAAAMMDD(20240229) = (%v, %v)", got, err)
	}
	for _, s := range []string{"20250229", "20261301", "2026120", "2026-12-06", "", "ABCDEFGH"} {
		if got, err := ParsearAAAAMMDD(s); !errors.Is(err, ErrFechaInvalida) || !got.IsZero() {
			t.Errorf("ParsearAAAAMMDD(%q) = (%v, %v); se esperaba (time.Time{}, ErrFechaInvalida)", s, got, err)
		}
	}
}

func TestFormatearDDMMAAAA(t *testing.T) {
	if got := FormatearDDMMAAAA(F(2026, 12, 6)); got != "06/12/2026" {
		t.Errorf("FormatearDDMMAAAA = %q; se esperaba \"06/12/2026\"", got)
	}
	if got := FormatearDDMMAAAA(F(1999, 1, 31)); got != "31/01/1999" {
		t.Errorf("FormatearDDMMAAAA = %q; se esperaba \"31/01/1999\"", got)
	}
}

func TestDiasEntre(t *testing.T) {
	casos := []struct {
		a, b time.Time
		want int
	}{
		{F(2026, 1, 1), F(2026, 3, 1), 59},
		{F(2024, 1, 1), F(2024, 3, 1), 60},
		{F(2026, 12, 6), F(2026, 12, 6), 0},
		{F(2026, 12, 31), F(2026, 12, 1), -30},
		{F(2000, 1, 1), F(2026, 1, 1), 9497},
	}
	for _, c := range casos {
		if got := DiasEntre(c.a, c.b); got != c.want {
			t.Errorf("DiasEntre(%s, %s) = %d; se esperaba %d", fmtF(c.a), fmtF(c.b), got, c.want)
		}
	}
}

func TestUltimoDiaDelMes(t *testing.T) {
	casos := map[time.Time]time.Time{
		F(2024, 2, 10): F(2024, 2, 29), F(2026, 2, 1): F(2026, 2, 28), F(2026, 12, 31): F(2026, 12, 31),
		F(2026, 4, 15): F(2026, 4, 30), F(1900, 2, 3): F(1900, 2, 28), F(2000, 2, 3): F(2000, 2, 29),
	}
	for in, want := range casos {
		if got := UltimoDiaDelMes(in); !got.Equal(want) {
			t.Errorf("UltimoDiaDelMes(%s) = %s; se esperaba %s", fmtF(in), fmtF(got), fmtF(want))
		}
	}
}

func TestSumarMeses(t *testing.T) {
	casos := []struct {
		in   time.Time
		n    int
		want time.Time
	}{
		{F(2026, 1, 31), 1, F(2026, 2, 28)},
		{F(2024, 1, 31), 1, F(2024, 2, 29)},
		{F(2026, 3, 31), -1, F(2026, 2, 28)},
		{F(2026, 1, 15), 13, F(2027, 2, 15)},
		{F(2026, 5, 31), 1, F(2026, 6, 30)},
		{F(2026, 12, 10), 1, F(2027, 1, 10)},
		{F(2026, 1, 10), -1, F(2025, 12, 10)},
		{F(2026, 8, 31), 0, F(2026, 8, 31)},
	}
	for _, c := range casos {
		if got := SumarMeses(c.in, c.n); !got.Equal(c.want) {
			t.Errorf("SumarMeses(%s, %d) = %s; se esperaba %s", fmtF(c.in), c.n, fmtF(got), fmtF(c.want))
		}
	}
}

func TestNombreDia(t *testing.T) {
	// 07/12/2026 es lunes.
	want := []string{"LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO"}
	for i, w := range want {
		d := F(2026, 12, 7+i)
		if got := NombreDia(d); got != w {
			t.Errorf("NombreDia(%s) = %q; se esperaba %q", fmtF(d), got, w)
		}
	}
}

var feriados = Feriados{"20261208": true, "20261225": true, "20270101": true}

func TestEsDiaHabil(t *testing.T) {
	casos := map[time.Time]bool{
		F(2026, 12, 7): true, F(2026, 12, 8): false, F(2026, 12, 9): true,
		F(2026, 12, 12): false, F(2026, 12, 13): false, F(2026, 12, 25): false,
	}
	for d, want := range casos {
		if got := EsDiaHabil(d, feriados); got != want {
			t.Errorf("EsDiaHabil(%s %s) = %v; se esperaba %v", NombreDia(d), fmtF(d), got, want)
		}
	}
	if !EsDiaHabil(F(2026, 12, 8), nil) {
		t.Errorf("EsDiaHabil con feriados nil debe funcionar (08/12/2026 es martes)")
	}
}

func TestSumarDiasHabiles(t *testing.T) {
	casos := []struct {
		in   time.Time
		n    int
		want time.Time
	}{
		{F(2026, 12, 4), 1, F(2026, 12, 7)},   // viernes + 1 = lunes
		{F(2026, 12, 7), 1, F(2026, 12, 9)},   // lunes + 1 = miércoles (martes 8 feriado)
		{F(2026, 12, 4), 0, F(2026, 12, 4)},   // ya es hábil
		{F(2026, 12, 5), 0, F(2026, 12, 7)},   // sábado + 0 = lunes
		{F(2026, 12, 24), 1, F(2026, 12, 28)}, // jueves + 1: 25 feriado, 26-27 finde
		{F(2026, 12, 30), 2, F(2027, 1, 4)},   // 31, (1 feriado), 2-3 finde, 4
		{F(2026, 12, 1), 10, F(2026, 12, 16)},
	}
	for _, c := range casos {
		if got := SumarDiasHabiles(c.in, c.n, feriados); !got.Equal(c.want) {
			t.Errorf("SumarDiasHabiles(%s %s, %d) = %s %s; se esperaba %s",
				NombreDia(c.in), fmtF(c.in), c.n, NombreDia(got), fmtF(got), fmtF(c.want))
		}
	}
}

func TestEdad(t *testing.T) {
	casos := []struct {
		nac, hoy time.Time
		want     int
	}{
		{F(1980, 12, 6), F(2026, 12, 6), 46},
		{F(1980, 12, 7), F(2026, 12, 6), 45},
		{F(1980, 11, 30), F(2026, 12, 6), 46},
		{F(1980, 1, 15), F(2026, 1, 14), 45},
		{F(2000, 2, 29), F(2025, 2, 28), 24},
		{F(2000, 2, 29), F(2025, 3, 1), 25},
		{F(2026, 12, 6), F(2026, 12, 6), 0},
	}
	for _, c := range casos {
		if got := Edad(c.nac, c.hoy); got != c.want {
			t.Errorf("Edad(%s, %s) = %d; se esperaba %d", fmtF(c.nac), fmtF(c.hoy), got, c.want)
		}
	}
}

func TestVencimientos(t *testing.T) {
	got := Vencimientos(F(2026, 10, 31), 4, feriados)
	want := []time.Time{
		F(2026, 11, 2),  // 31/10 es sábado -> lunes 02/11
		F(2026, 11, 30), // 30/11 lunes
		F(2026, 12, 31), // 31/12 jueves
		F(2027, 2, 1),   // 31/01/2027 domingo -> lunes 01/02
	}
	if len(got) != len(want) {
		t.Fatalf("Vencimientos devolvió %d fechas; se esperaban %d", len(got), len(want))
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("cuota %d vence %s %s; se esperaba %s", i+1, NombreDia(got[i]), fmtF(got[i]), fmtF(want[i]))
		}
	}
}
