package variables

import "testing"

func TestSumar(t *testing.T) {
	casos := []struct{ a, b, want int }{
		{1, 2, 3}, {-5, 5, 0}, {0, 0, 0}, {1000, 2500, 3500}, {-3, -4, -7},
	}
	for _, c := range casos {
		if got := Sumar(c.a, c.b); got != c.want {
			t.Errorf("Sumar(%d, %d) = %d; se esperaba %d", c.a, c.b, got, c.want)
		}
	}
}

func TestEsPar(t *testing.T) {
	casos := []struct {
		n    int
		want bool
	}{
		{0, true}, {1, false}, {2, true}, {-4, true}, {-3, false}, {99, false},
	}
	for _, c := range casos {
		if got := EsPar(c.n); got != c.want {
			t.Errorf("EsPar(%d) = %v; se esperaba %v", c.n, got, c.want)
		}
	}
}

func TestIntercambiar(t *testing.T) {
	a, b := Intercambiar(1, 2)
	if a != 2 || b != 1 {
		t.Errorf("Intercambiar(1, 2) = (%d, %d); se esperaba (2, 1)", a, b)
	}
	a, b = Intercambiar(-7, 7)
	if a != 7 || b != -7 {
		t.Errorf("Intercambiar(-7, 7) = (%d, %d); se esperaba (7, -7)", a, b)
	}
}

func TestDividirConResto(t *testing.T) {
	casos := []struct {
		a, b, coc, res int
		ok             bool
	}{
		{10, 3, 3, 1, true},
		{9, 3, 3, 0, true},
		{2, 5, 0, 2, true},
		{7, 0, 0, 0, false},
	}
	for _, c := range casos {
		coc, res, ok := DividirConResto(c.a, c.b)
		if coc != c.coc || res != c.res || ok != c.ok {
			t.Errorf("DividirConResto(%d, %d) = (%d, %d, %v); se esperaba (%d, %d, %v)",
				c.a, c.b, coc, res, ok, c.coc, c.res, c.ok)
		}
	}
}

func TestFormatearN(t *testing.T) {
	casos := []struct {
		n, ancho int
		want     string
	}{
		{42, 5, "00042"},
		{0, 3, "000"},
		{12345, 5, "12345"},
		{123456, 5, "23456"},
		{-7, 3, "007"},
		{987654321, 4, "4321"},
	}
	for _, c := range casos {
		if got := FormatearN(c.n, c.ancho); got != c.want {
			t.Errorf("FormatearN(%d, %d) = %q; se esperaba %q", c.n, c.ancho, got, c.want)
		}
	}
}

func TestFormatearA(t *testing.T) {
	casos := []struct {
		s     string
		ancho int
		want  string
	}{
		{"HOLA", 6, "HOLA  "},
		{"BUENOS AIRES", 6, "BUENOS"},
		{"", 3, "   "},
		{"EXACTO", 6, "EXACTO"},
		{"ÑANDÚ", 7, "ÑANDÚ  "},
		{"ÑANDÚ", 3, "ÑAN"},
	}
	for _, c := range casos {
		if got := FormatearA(c.s, c.ancho); got != c.want {
			t.Errorf("FormatearA(%q, %d) = %q; se esperaba %q", c.s, c.ancho, got, c.want)
		}
	}
}

func TestSegundosAHMS(t *testing.T) {
	casos := []struct{ seg, h, m, s int }{
		{0, 0, 0, 0}, {59, 0, 0, 59}, {60, 0, 1, 0}, {3725, 1, 2, 5}, {86399, 23, 59, 59},
	}
	for _, c := range casos {
		h, m, s := SegundosAHMS(c.seg)
		if h != c.h || m != c.m || s != c.s {
			t.Errorf("SegundosAHMS(%d) = (%d, %d, %d); se esperaba (%d, %d, %d)",
				c.seg, h, m, s, c.h, c.m, c.s)
		}
	}
}

func TestHoraFormateada(t *testing.T) {
	casos := map[int]string{0: "00:00:00", 3725: "01:02:05", 86399: "23:59:59", 45296: "12:34:56"}
	for seg, want := range casos {
		if got := HoraFormateada(seg); got != want {
			t.Errorf("HoraFormateada(%d) = %q; se esperaba %q", seg, got, want)
		}
	}
}
