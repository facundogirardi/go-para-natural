package decimales

import (
	"errors"
	"slices"
	"testing"
)

func TestDividirRedondeando(t *testing.T) {
	casos := []struct{ a, b, want int64 }{
		{7, 2, 4}, {-7, 2, -4}, {5, 3, 2}, {4, 3, 1}, {-4, 3, -1}, {-5, 3, -2},
		{1, 2, 1}, {-1, 2, -1}, {10, 5, 2}, {0, 7, 0}, {14, 4, 4}, {13, 4, 3},
		{25, 10, 3}, {24, 10, 2}, {-25, 10, -3},
	}
	for _, c := range casos {
		if got := DividirRedondeando(c.a, c.b); got != c.want {
			t.Errorf("DividirRedondeando(%d, %d) = %d; se esperaba %d", c.a, c.b, got, c.want)
		}
	}
}

func TestCalcularPorcentaje(t *testing.T) {
	casos := []struct{ c, bp, want int64 }{
		{10000, 2100, 2100}, {12345, 2100, 2592}, {333, 1050, 35}, {-12345, 2100, -2592},
		{100, 50, 1}, {99, 50, 0}, {0, 2100, 0},
	}
	for _, c := range casos {
		if got := CalcularPorcentaje(c.c, c.bp); got != c.want {
			t.Errorf("CalcularPorcentaje(%d, %d) = %d; se esperaba %d", c.c, c.bp, got, c.want)
		}
	}
}

func TestParsearImporte(t *testing.T) {
	validos := map[string]int64{
		"12": 1200, "12.5": 1250, "-0.01": -1, " 1234.56": 123456, "+3.07": 307,
		"0": 0, "0.00": 0, "1000000.99": 100000099, "-15": -1500,
	}
	for s, want := range validos {
		got, err := ParsearImporte(s)
		if err != nil || got != want {
			t.Errorf("ParsearImporte(%q) = (%d, %v); se esperaba (%d, nil)", s, got, err, want)
		}
	}
	invalidos := []string{"1.234", "abc", "", "1.", ".5", "1,50", "--1", "1.-5", "1.2.3", "12a", "+", " - 5"}
	for _, s := range invalidos {
		if _, err := ParsearImporte(s); !errors.Is(err, ErrImporteInvalido) {
			t.Errorf("ParsearImporte(%q) devolvió error %v; se esperaba ErrImporteInvalido", s, err)
		}
	}
}

func TestFormatearImporte(t *testing.T) {
	casos := map[int64]string{
		0: "0,00", 5: "0,05", 99: "0,99", 100: "1,00", 123456: "1.234,56",
		-123456789: "-1.234.567,89", 100000000: "1.000.000,00", 99999: "999,99", -50: "-0,50",
	}
	for c, want := range casos {
		if got := FormatearImporte(c); got != want {
			t.Errorf("FormatearImporte(%d) = %q; se esperaba %q", c, got, want)
		}
	}
}

func TestDistribuirEnCuotas(t *testing.T) {
	casos := []struct {
		total int64
		n     int
		want  []int64
	}{
		{1000, 3, []int64{334, 333, 333}},
		{5, 3, []int64{2, 2, 1}},
		{100, 4, []int64{25, 25, 25, 25}},
		{5, 7, []int64{1, 1, 1, 1, 1, 0, 0}},
		{0, 2, []int64{0, 0}},
	}
	for _, c := range casos {
		got := DistribuirEnCuotas(c.total, c.n)
		if !slices.Equal(got, c.want) {
			t.Errorf("DistribuirEnCuotas(%d, %d) = %v; se esperaba %v", c.total, c.n, got, c.want)
		}
	}
	if got := DistribuirEnCuotas(100, 0); got != nil {
		t.Errorf("DistribuirEnCuotas(100, 0) = %v; se esperaba nil", got)
	}
	// Propiedad: la suma siempre da el total.
	for total := int64(0); total < 200; total += 7 {
		for n := 1; n <= 12; n++ {
			var suma int64
			for _, c := range DistribuirEnCuotas(total, n) {
				suma += c
			}
			if suma != total {
				t.Fatalf("DistribuirEnCuotas(%d, %d): la suma da %d, debería dar %d", total, n, suma, total)
			}
		}
	}
}

func TestInteresSimple(t *testing.T) {
	casos := []struct {
		capital, tasa int64
		dias          int
		want          int64
	}{
		{10000000, 3650, 30, 300000},
		{100000, 1000, 1, 27},
		{0, 5000, 365, 0},
		{50000000, 4000, 365, 20000000},
	}
	for _, c := range casos {
		if got := InteresSimple(c.capital, c.tasa, c.dias); got != c.want {
			t.Errorf("InteresSimple(%d, %d, %d) = %d; se esperaba %d", c.capital, c.tasa, c.dias, got, c.want)
		}
	}
}
