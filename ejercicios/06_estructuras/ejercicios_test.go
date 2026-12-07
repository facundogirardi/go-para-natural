package estructuras

import (
	"errors"
	"testing"
)

func TestNuevoEmpleado(t *testing.T) {
	e, err := NuevoEmpleado(42, "  JUAN PEREZ ", "VENTAS", 15000000)
	if err != nil {
		t.Fatalf("NuevoEmpleado válido devolvió error: %v", err)
	}
	want := Empleado{Legajo: 42, Nombre: "JUAN PEREZ", Sector: "VENTAS", Sueldo: 15000000}
	if e != want {
		t.Errorf("NuevoEmpleado = %+v; se esperaba %+v", e, want)
	}

	errores := []struct {
		legajo int
		nombre string
		sueldo int64
		want   error
	}{
		{0, "ANA", 100, ErrLegajoInvalido},
		{-3, "ANA", 100, ErrLegajoInvalido},
		{1, "   ", 100, ErrNombreVacio},
		{1, "ANA", -1, ErrSueldoNegativo},
	}
	for _, c := range errores {
		e, err := NuevoEmpleado(c.legajo, c.nombre, "X", c.sueldo)
		if !errors.Is(err, c.want) {
			t.Errorf("NuevoEmpleado(%d, %q, _, %d) error = %v; se esperaba %v", c.legajo, c.nombre, c.sueldo, err, c.want)
		}
		if e != (Empleado{}) {
			t.Errorf("con error se esperaba Empleado{} vacío, se obtuvo %+v", e)
		}
	}
}

func TestAumentar(t *testing.T) {
	e := Empleado{Sueldo: 100000}
	e.Aumentar(1000)
	if e.Sueldo != 110000 {
		t.Errorf("100000 + 10%% = %d; se esperaba 110000", e.Sueldo)
	}
	e = Empleado{Sueldo: 12345}
	e.Aumentar(1250) // 12345 * 12,5% = 1543,125 -> 1543
	if e.Sueldo != 13888 {
		t.Errorf("12345 + 12,5%% = %d; se esperaba 13888", e.Sueldo)
	}
	e = Empleado{Sueldo: 10}
	e.Aumentar(500) // 0,5 -> 1
	if e.Sueldo != 11 {
		t.Errorf("10 + 5%% = %d; se esperaba 11", e.Sueldo)
	}
}

func TestLinea(t *testing.T) {
	casos := []struct {
		e    Empleado
		want string
	}{
		{Empleado{42, "JUAN PEREZ", "VENTAS", 15000000}, "000042|JUAN PEREZ          |VENTAS    |000015000000"},
		{Empleado{123456, "MARIA DE LOS ANGELES GOMEZ", "ADMINISTRACION", 1}, "123456|MARIA DE LOS ANGELES|ADMINISTRA|000000000001"},
	}
	for _, c := range casos {
		if got := c.e.Linea(); got != c.want {
			t.Errorf("Linea() =\n  %q\nse esperaba\n  %q", got, c.want)
		}
	}
}

func empleadosDePrueba() []Empleado {
	return []Empleado{
		{1, "ANA", "VENTAS", 100000},
		{2, "LUIS", "SISTEMAS", 200000},
		{3, "SOFIA", "VENTAS", 300000},
		{4, "PEDRO", "RRHH", 150000},
	}
}

func TestTotalSueldos(t *testing.T) {
	if got := TotalSueldos(empleadosDePrueba()); got != 750000 {
		t.Errorf("TotalSueldos = %d; se esperaba 750000", got)
	}
	if got := TotalSueldos(nil); got != 0 {
		t.Errorf("TotalSueldos(nil) = %d; se esperaba 0", got)
	}
}

func TestBuscarPorLegajo(t *testing.T) {
	emps := empleadosDePrueba()
	e, ok := BuscarPorLegajo(emps, 3)
	if !ok || e.Nombre != "SOFIA" {
		t.Errorf("BuscarPorLegajo(3) = (%+v, %v); se esperaba SOFIA, true", e, ok)
	}
	e, ok = BuscarPorLegajo(emps, 99)
	if ok || e != (Empleado{}) {
		t.Errorf("BuscarPorLegajo(99) = (%+v, %v); se esperaba (Empleado{}, false)", e, ok)
	}
}

func TestAumentarSector(t *testing.T) {
	emps := empleadosDePrueba()
	n := AumentarSector(emps, "VENTAS", 1000)
	if n != 2 {
		t.Errorf("AumentarSector devolvió %d; se esperaba 2", n)
	}
	want := []int64{110000, 200000, 330000, 150000}
	for i, e := range emps {
		if e.Sueldo != want[i] {
			t.Errorf("empleado %d: sueldo %d; se esperaba %d (¿caíste en la trampa del range?)", e.Legajo, e.Sueldo, want[i])
		}
	}
}

func TestDireccionCompleta(t *testing.T) {
	c := Cliente{Nombre: "ACME", Direccion: Direccion{"Av. Corrientes", 1234, "CABA"}}
	if got := DireccionCompleta(c); got != "Av. Corrientes 1234, CABA" {
		t.Errorf("DireccionCompleta = %q; se esperaba %q", got, "Av. Corrientes 1234, CABA")
	}
}

func TestMudar(t *testing.T) {
	orig := Cliente{Nombre: "ACME", Direccion: Direccion{"Florida", 100, "CABA"}}
	nueva := Direccion{"San Martín", 50, "Rosario"}
	got := Mudar(orig, nueva)
	if got.Nombre != "ACME" || got.Direccion != nueva {
		t.Errorf("Mudar = %+v; se esperaba nombre ACME y dirección %+v", got, nueva)
	}
	if orig.Direccion.Calle != "Florida" {
		t.Errorf("Mudar modificó el cliente original: %+v", orig)
	}
}
