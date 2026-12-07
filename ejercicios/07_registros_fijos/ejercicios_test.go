package registros

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// Registros de prueba (39 caracteres cada uno).
const (
	regJuan  = "000042JUAN PEREZ          +00000123450A"
	regMaria = "000043MARIA GOMEZ         -00000005000B"
	regLuis  = "999999LUIS                +99999999999A"
)

func TestParsearClienteValido(t *testing.T) {
	casos := []struct {
		linea string
		want  Cliente
	}{
		{regJuan, Cliente{42, "JUAN PEREZ", 123450, true}},
		{regMaria, Cliente{43, "MARIA GOMEZ", -5000, false}},
		{regLuis, Cliente{999999, "LUIS", 99999999999, true}},
	}
	for _, c := range casos {
		got, err := ParsearCliente(c.linea)
		if err != nil {
			t.Errorf("ParsearCliente(%q) devolvió error: %v", c.linea, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParsearCliente(%q) = %+v; se esperaba %+v", c.linea, got, c.want)
		}
	}
}

func TestParsearClienteInvalido(t *testing.T) {
	casos := []struct {
		linea string
		want  error
	}{
		{"", ErrLargoInvalido},
		{regJuan + " ", ErrLargoInvalido},
		{regJuan[:38], ErrLargoInvalido},
		{"00A042JUAN PEREZ          +00000123450A", ErrIDNoNumerico},
		{"+00042JUAN PEREZ          +00000123450A", ErrIDNoNumerico},
		{"000042JUAN PEREZ           00000123450A", ErrSaldoInvalido},
		{"000042JUAN PEREZ          +0000012345XA", ErrSaldoInvalido},
		{"000042JUAN PEREZ          +00000123450X", ErrEstadoInvalido},
		{"000042JUAN PEREZ          +00000123450a", ErrEstadoInvalido},
	}
	for _, c := range casos {
		got, err := ParsearCliente(c.linea)
		if !errors.Is(err, c.want) {
			t.Errorf("ParsearCliente(%q) error = %v; se esperaba %v", c.linea, err, c.want)
		}
		if got != (Cliente{}) {
			t.Errorf("ParsearCliente(%q) con error debería devolver Cliente{}, devolvió %+v", c.linea, got)
		}
	}
}

func TestFormatearCliente(t *testing.T) {
	casos := []struct {
		c    Cliente
		want string
	}{
		{Cliente{42, "JUAN PEREZ", 123450, true}, regJuan},
		{Cliente{43, "MARIA GOMEZ", -5000, false}, regMaria},
		{Cliente{7, "UN NOMBRE MUY PERO MUY LARGO", 0, true}, "000007UN NOMBRE MUY PERO M+00000000000A"},
	}
	for _, c := range casos {
		got := FormatearCliente(c.c)
		if got != c.want {
			t.Errorf("FormatearCliente(%+v) =\n  %q\nse esperaba\n  %q", c.c, got, c.want)
		}
		if len(got) != LargoRegistro {
			t.Errorf("FormatearCliente(%+v) tiene largo %d; se esperaba %d", c.c, len(got), LargoRegistro)
		}
	}
}

func TestIdaYVuelta(t *testing.T) {
	c := Cliente{123, "ROUND TRIP", -987654, false}
	got, err := ParsearCliente(FormatearCliente(c))
	if err != nil || got != c {
		t.Errorf("ParsearCliente(FormatearCliente(c)) = (%+v, %v); se esperaba (%+v, nil)", got, err, c)
	}
}

func TestLeerClientes(t *testing.T) {
	archivo := strings.Join([]string{
		regJuan,
		"REGISTRO BASURA",
		"",
		regMaria,
		"00A042JUAN PEREZ          +00000123450A",
		regLuis,
	}, "\n")
	validos, rechazados, err := LeerClientes(strings.NewReader(archivo))
	if err != nil {
		t.Fatalf("LeerClientes devolvió error: %v", err)
	}
	if rechazados != 2 {
		t.Errorf("rechazados = %d; se esperaba 2", rechazados)
	}
	ids := []int{}
	for _, c := range validos {
		ids = append(ids, c.ID)
	}
	if !slices.Equal(ids, []int{42, 43, 999999}) {
		t.Errorf("IDs válidos = %v; se esperaba [42 43 999999]", ids)
	}
}

func TestEscribirClientes(t *testing.T) {
	var sb strings.Builder
	clientes := []Cliente{{42, "JUAN PEREZ", 123450, true}, {43, "MARIA GOMEZ", -5000, false}}
	if err := EscribirClientes(&sb, clientes); err != nil {
		t.Fatalf("EscribirClientes devolvió error: %v", err)
	}
	want := regJuan + "\n" + regMaria + "\n"
	if sb.String() != want {
		t.Errorf("EscribirClientes escribió:\n%q\nse esperaba:\n%q", sb.String(), want)
	}
}

func TestSaldoTotalActivos(t *testing.T) {
	clientes := []Cliente{{1, "A", 100, true}, {2, "B", 999, false}, {3, "C", -30, true}}
	if got := SaldoTotalActivos(clientes); got != 70 {
		t.Errorf("SaldoTotalActivos = %d; se esperaba 70", got)
	}
}
