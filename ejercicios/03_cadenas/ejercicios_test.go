package cadenas

import (
	"slices"
	"testing"
)

func TestNombreCompleto(t *testing.T) {
	casos := []struct{ nombre, apellido, want string }{
		{"juan      ", "  perez   ", "PEREZ, JUAN"},
		{"MARIA", "GOMEZ", "GOMEZ, MARIA"},
		{" Ana Laura ", "Fernández", "FERNÁNDEZ, ANA LAURA"},
	}
	for _, c := range casos {
		if got := NombreCompleto(c.nombre, c.apellido); got != c.want {
			t.Errorf("NombreCompleto(%q, %q) = %q; se esperaba %q", c.nombre, c.apellido, got, c.want)
		}
	}
}

func TestSeparar(t *testing.T) {
	casos := []struct {
		linea, sep string
		want       []string
	}{
		{"123; PEREZ ;CABA", ";", []string{"123", "PEREZ", "CABA"}},
		{"A|B||C", "|", []string{"A", "B", "", "C"}},
		{"SOLO", ";", []string{"SOLO"}},
	}
	for _, c := range casos {
		if got := Separar(c.linea, c.sep); !slices.Equal(got, c.want) {
			t.Errorf("Separar(%q, %q) = %q; se esperaba %q", c.linea, c.sep, got, c.want)
		}
	}
	if got := Separar("", ";"); len(got) != 0 {
		t.Errorf("Separar(\"\", \";\") = %q; se esperaba vacío", got)
	}
}

func TestContarCaracter(t *testing.T) {
	casos := []struct {
		s    string
		c    rune
		want int
	}{
		{"BANANA", 'A', 3}, {"BANANA", 'Z', 0}, {"", 'A', 0}, {"AÑO NUEVO ÑANDÚ", 'Ñ', 2},
	}
	for _, c := range casos {
		if got := ContarCaracter(c.s, c.c); got != c.want {
			t.Errorf("ContarCaracter(%q, %q) = %d; se esperaba %d", c.s, c.c, got, c.want)
		}
	}
}

func TestReemplazarTodos(t *testing.T) {
	if got := ReemplazarTodos("A-B-C", "-", "/"); got != "A/B/C" {
		t.Errorf("ReemplazarTodos(\"A-B-C\", \"-\", \"/\") = %q; se esperaba \"A/B/C\"", got)
	}
	if got := ReemplazarTodos("2026.12.06", ".", ""); got != "20261206" {
		t.Errorf("ReemplazarTodos(\"2026.12.06\", \".\", \"\") = %q; se esperaba \"20261206\"", got)
	}
}

func TestSubcadena(t *testing.T) {
	casos := []struct {
		s             string
		inicio, largo int
		want          string
	}{
		{"BUENOS AIRES", 8, 5, "AIRES"},
		{"BUENOS AIRES", 1, 6, "BUENOS"},
		{"HOLA", 3, 10, "LA"},
		{"HOLA", 0, 2, ""},
		{"HOLA", 5, 1, ""},
		{"ÑANDÚ", 2, 3, "AND"},
		{"ÑANDÚ", 5, 1, "Ú"},
	}
	for _, c := range casos {
		if got := Subcadena(c.s, c.inicio, c.largo); got != c.want {
			t.Errorf("Subcadena(%q, %d, %d) = %q; se esperaba %q", c.s, c.inicio, c.largo, got, c.want)
		}
	}
}

func TestEsNumerico(t *testing.T) {
	casos := map[string]bool{"00123": true, "9": true, "12A": false, "": false, " 12": false, "-5": false, "1.5": false}
	for s, want := range casos {
		if got := EsNumerico(s); got != want {
			t.Errorf("EsNumerico(%q) = %v; se esperaba %v", s, got, want)
		}
	}
}

func TestQuitarCerosIzquierda(t *testing.T) {
	casos := map[string]string{"000123": "123", "0000": "0", "100": "100", "7": "7", "0": "0"}
	for s, want := range casos {
		if got := QuitarCerosIzquierda(s); got != want {
			t.Errorf("QuitarCerosIzquierda(%q) = %q; se esperaba %q", s, got, want)
		}
	}
}

func TestInvertir(t *testing.T) {
	casos := map[string]string{"AÑO": "OÑA", "NATURAL": "LARUTAN", "": "", "Go": "oG"}
	for s, want := range casos {
		if got := Invertir(s); got != want {
			t.Errorf("Invertir(%q) = %q; se esperaba %q", s, got, want)
		}
	}
}

func TestEsPalindromo(t *testing.T) {
	casos := map[string]bool{
		"Anita lava la tina": true, "NEUQUEN": true, "reconocer": true, "NATURAL": false, "Go": false,
	}
	for s, want := range casos {
		if got := EsPalindromo(s); got != want {
			t.Errorf("EsPalindromo(%q) = %v; se esperaba %v", s, got, want)
		}
	}
}

func TestContarPalabras(t *testing.T) {
	casos := map[string]int{"  HOLA   MUNDO  NATURAL ": 3, "": 0, "   ": 0, "UNA": 1}
	for s, want := range casos {
		if got := ContarPalabras(s); got != want {
			t.Errorf("ContarPalabras(%q) = %d; se esperaba %d", s, got, want)
		}
	}
}
