package batchbancario

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func maestroBase() []Cuenta {
	return []Cuenta{
		{"0001", "ANA", 10000},
		{"0003", "BETO", 0},
		{"0005", "CARLA", 50000},
		{"0007", "DANI", 700},
	}
}

func procesarOK(t *testing.T, m []Cuenta, n []Novedad) Resultado {
	t.Helper()
	r, err := Procesar(m, n)
	if err != nil {
		t.Fatalf("Procesar devolvió error inesperado: %v", err)
	}
	return r
}

func numeros(cs []Cuenta) []string {
	var ns []string
	for _, c := range cs {
		ns = append(ns, c.Numero)
	}
	return ns
}

func verRechazos(t *testing.T, got []Rechazo, want []Rechazo) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("cantidad de rechazos = %d (%+v); se esperaban %d", len(got), got, len(want))
		return
	}
	for i := range want {
		if got[i].Numero != want[i].Numero || got[i].Tipo != want[i].Tipo || !errors.Is(got[i].Err, want[i].Err) {
			t.Errorf("rechazo %d = {%s %c %v}; se esperaba {%s %c %v}",
				i, got[i].Numero, got[i].Tipo, got[i].Err, want[i].Numero, want[i].Tipo, want[i].Err)
		}
	}
}

func TestP10_ControlDeSecuencia(t *testing.T) {
	casos := []struct {
		m []Cuenta
		n []Novedad
	}{
		{[]Cuenta{{"0002", "", 0}, {"0001", "", 0}}, nil},
		{[]Cuenta{{"0001", "", 0}, {"0001", "", 0}}, nil}, // repetido en maestro
		{maestroBase(), []Novedad{{"0005", 'D', "", 1}, {"0003", 'D', "", 1}}},
	}
	for _, c := range casos {
		r, err := Procesar(c.m, c.n)
		if !errors.Is(err, ErrFueraDeSecuencia) {
			t.Errorf("Procesar(%v, %v) error = %v; se esperaba ErrFueraDeSecuencia", c.m, c.n, err)
		}
		if !reflect.DeepEqual(r, Resultado{}) {
			t.Errorf("con error de secuencia se esperaba Resultado{} vacío")
		}
	}
	// Novedades repetidas para la misma cuenta SÍ están permitidas.
	if _, err := Procesar(maestroBase(), []Novedad{{"0001", 'D', "", 1}, {"0001", 'D', "", 1}}); err != nil {
		t.Errorf("novedades repetidas por cuenta deben aceptarse; error = %v", err)
	}
}

func TestP10_SinNovedades(t *testing.T) {
	r := procesarOK(t, maestroBase(), nil)
	if !slices.Equal(r.Maestro, maestroBase()) {
		t.Errorf("sin novedades el maestro debe quedar igual: %v", r.Maestro)
	}
	r = procesarOK(t, nil, nil)
	if len(r.Maestro) != 0 || len(r.Rechazos) != 0 {
		t.Errorf("sin entradas se esperaba resultado vacío: %+v", r)
	}
}

func TestP15_Altas(t *testing.T) {
	novs := []Novedad{
		{"0000", 'A', "PRIMERO", 100},
		{"0001", 'A', "REPETIDO", 0},
		{"0004", 'A', "MEDIO", 0},
		{"0006", 'A', "NEGATIVO", -1},
		{"0009", 'A', "ULTIMO", 999},
	}
	r := procesarOK(t, maestroBase(), novs)
	want := []Cuenta{
		{"0000", "PRIMERO", 100},
		{"0001", "ANA", 10000},
		{"0003", "BETO", 0},
		{"0004", "MEDIO", 0},
		{"0005", "CARLA", 50000},
		{"0007", "DANI", 700},
		{"0009", "ULTIMO", 999},
	}
	if !slices.Equal(r.Maestro, want) {
		t.Errorf("Maestro =\n  %v\nse esperaba\n  %v", r.Maestro, want)
	}
	verRechazos(t, r.Rechazos, []Rechazo{
		{"0001", 'A', ErrCuentaExistente},
		{"0006", 'A', ErrImporteInvalido},
	})
}

func TestP15_Bajas(t *testing.T) {
	novs := []Novedad{
		{"0001", 'B', "", 0}, // tiene saldo
		{"0002", 'B', "", 0}, // no existe
		{"0003", 'B', "", 0}, // ok
		{"0007", 'Z', "", 0}, // tipo inválido
	}
	r := procesarOK(t, maestroBase(), novs)
	if got := numeros(r.Maestro); !slices.Equal(got, []string{"0001", "0005", "0007"}) {
		t.Errorf("cuentas en el maestro = %v; se esperaba [0001 0005 0007]", got)
	}
	verRechazos(t, r.Rechazos, []Rechazo{
		{"0001", 'B', ErrBajaConSaldo},
		{"0002", 'B', ErrCuentaInexistente},
		{"0007", 'Z', ErrTipoInvalido},
	})
}

func TestP15_DepositosYExtracciones(t *testing.T) {
	novs := []Novedad{
		{"0001", 'D', "", 500},
		{"0003", 'E', "", 1},     // saldo insuficiente
		{"0005", 'E', "", 50000}, // deja en 0
		{"0006", 'D', "", 10},    // inexistente
		{"0007", 'D', "", 0},     // importe inválido
		{"0008", 'E', "", 10},    // inexistente
	}
	r := procesarOK(t, maestroBase(), novs)
	want := []Cuenta{{"0001", "ANA", 10500}, {"0003", "BETO", 0}, {"0005", "CARLA", 0}, {"0007", "DANI", 700}}
	if !slices.Equal(r.Maestro, want) {
		t.Errorf("Maestro =\n  %v\nse esperaba\n  %v", r.Maestro, want)
	}
	verRechazos(t, r.Rechazos, []Rechazo{
		{"0003", 'E', ErrSaldoInsuficiente},
		{"0006", 'D', ErrCuentaInexistente},
		{"0007", 'D', ErrImporteInvalido},
		{"0008", 'E', ErrCuentaInexistente},
	})
}

func TestP15_VariasNovedadesMismaCuenta(t *testing.T) {
	novs := []Novedad{
		{"0001", 'E', "", 10000}, // queda en 0
		{"0001", 'B', "", 0},     // baja ok
		{"0001", 'D', "", 5},     // ya no existe
		{"0001", 'A', "ANA II", 7},
		{"0002", 'A', "NUEVA", 0},
		{"0002", 'D', "", 300},
		{"0002", 'E', "", 1000}, // insuficiente
		{"0002", 'E', "", 100},
		{"0005", 'B', "", 0},    // con saldo
		{"0005", 'E', "", 1000}, // ok -> 49000
		{"0099", 'D', "", 1},    // inexistente
		{"0099", 'A', "TARDE", 1},
	}
	r := procesarOK(t, maestroBase(), novs)
	want := []Cuenta{
		{"0001", "ANA II", 7},
		{"0002", "NUEVA", 200},
		{"0003", "BETO", 0},
		{"0005", "CARLA", 49000},
		{"0007", "DANI", 700},
		{"0099", "TARDE", 1},
	}
	if !slices.Equal(r.Maestro, want) {
		t.Errorf("Maestro =\n  %v\nse esperaba\n  %v", r.Maestro, want)
	}
	verRechazos(t, r.Rechazos, []Rechazo{
		{"0001", 'D', ErrCuentaInexistente},
		{"0002", 'E', ErrSaldoInsuficiente},
		{"0005", 'B', ErrBajaConSaldo},
		{"0099", 'D', ErrCuentaInexistente},
	})
}

func TestP10_Estadisticas(t *testing.T) {
	novs := []Novedad{
		{"0001", 'E', "", 10000},
		{"0001", 'B', "", 0},
		{"0002", 'A', "X", 0},
		{"0002", 'D', "", 50},
		{"0003", 'B', "", 0},
		{"0004", 'B', "", 0}, // rechazo
		{"0005", 'D', "", 1},
		{"0005", 'X', "", 1}, // rechazo
		{"0007", 'E', "", 1},
	}
	r := procesarOK(t, maestroBase(), novs)
	want := Estadisticas{Altas: 1, Bajas: 2, Depositos: 2, Extracciones: 2, Rechazos: 2}
	if r.Estadisticas != want {
		t.Errorf("Estadisticas = %+v; se esperaba %+v", r.Estadisticas, want)
	}
}

func TestP10_Listado(t *testing.T) {
	r := Resultado{Maestro: []Cuenta{
		{"0001", "ANA", 1050},
		{"0002", "MARIA DE LOS ANGELES PEREZ", 123456789},
		{"0003", "SALDO NEGATIVO", -5},
	}}
	want := "" +
		"0001       ANA                           10,50\n" +
		"0002       MARIA DE LOS ANGELES   1.234.567,89\n" +
		"0003       SALDO NEGATIVO                -0,05\n" +
		"CUENTAS: 3\n" +
		"SALDO TOTAL: 1.234.578,34\n"
	if got := GenerarListado(r); got != want {
		t.Errorf("GenerarListado =\n%s\nse esperaba\n%s", got, want)
	}
	if got := GenerarListado(Resultado{}); got != "CUENTAS: 0\nSALDO TOTAL: 0,00\n" {
		t.Errorf("GenerarListado(vacío) = %q", got)
	}
}
