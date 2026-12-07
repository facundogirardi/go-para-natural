package sueldos

import (
	"errors"
	"maps"
	"slices"
	"testing"
)

func TestP10_Redondear(t *testing.T) {
	casos := []struct{ num, den, want int64 }{
		{7, 2, 4}, {5, 3, 2}, {4, 3, 1}, {0, 9, 0}, {15, 10, 2}, {14, 10, 1}, {69972000000, 10000, 6997200},
		{12345, 100, 123}, {12350, 100, 124},
	}
	for _, c := range casos {
		if got := Redondear(c.num, c.den); got != c.want {
			t.Errorf("Redondear(%d, %d) = %d; se esperaba %d", c.num, c.den, got, c.want)
		}
	}
}

func TestP10_BasicoCategoria(t *testing.T) {
	validos := map[string]int64{"A": 80000000, "B": 60000000, "C": 45000000}
	for cat, want := range validos {
		got, err := BasicoCategoria(cat)
		if err != nil || got != want {
			t.Errorf("BasicoCategoria(%q) = (%d, %v); se esperaba (%d, nil)", cat, got, err, want)
		}
	}
	for _, cat := range []string{"", "D", "a", "AA"} {
		if _, err := BasicoCategoria(cat); !errors.Is(err, ErrCategoriaInvalida) {
			t.Errorf("BasicoCategoria(%q) error = %v; se esperaba ErrCategoriaInvalida", cat, err)
		}
	}
}

func TestP15_LiquidarSoloBasico(t *testing.T) {
	got, err := Liquidar(Empleado{Legajo: 1, Nombre: "ANA", Categoria: "B"})
	want := Recibo{
		Legajo: 1, Categoria: "B", Basico: 60000000, Bruto: 60000000,
		Jubilacion: 6600000, ObraSocial: 1800000, Ley19032: 1800000, Neto: 49800000,
	}
	if err != nil || got != want {
		t.Errorf("Liquidar(cat B sin adicionales) =\n  (%+v, %v)\nse esperaba\n  (%+v, nil)", got, err, want)
	}
}

func TestP10_Antiguedad(t *testing.T) {
	got, err := Liquidar(Empleado{Legajo: 2, Categoria: "A", Antiguedad: 5})
	if err != nil || got.Antiguedad != 4000000 || got.Bruto != 84000000 {
		t.Errorf("Liquidar(cat A, 5 años): Antiguedad=%d Bruto=%d err=%v; se esperaba Antiguedad=4000000 Bruto=84000000",
			got.Antiguedad, got.Bruto, err)
	}
	got, _ = Liquidar(Empleado{Legajo: 2, Categoria: "C", Antiguedad: 33})
	if got.Antiguedad != 14850000 {
		t.Errorf("Liquidar(cat C, 33 años): Antiguedad=%d; se esperaba 14850000", got.Antiguedad)
	}
}

func TestP10_HorasExtra(t *testing.T) {
	casos := []struct {
		cat   string
		horas int
		want  int64
	}{
		{"C", 10, 3375000}, {"A", 10, 6000000}, {"B", 1, 450000}, {"C", 7, 2362500}, {"A", 0, 0},
	}
	for _, c := range casos {
		got, err := Liquidar(Empleado{Legajo: 3, Categoria: c.cat, HorasExtra: c.horas})
		if err != nil || got.HorasExtra != c.want {
			t.Errorf("Liquidar(cat %s, %d hs extra): HorasExtra=%d err=%v; se esperaba %d", c.cat, c.horas, got.HorasExtra, err, c.want)
		}
	}
}

func TestP10_Presentismo(t *testing.T) {
	got, _ := Liquidar(Empleado{Legajo: 4, Categoria: "A", Antiguedad: 5, Presentismo: true})
	if got.Presentismo != 6997200 {
		t.Errorf("Presentismo (cat A, 5 años) = %d; se esperaba 6997200", got.Presentismo)
	}
	got, _ = Liquidar(Empleado{Legajo: 4, Categoria: "C", Antiguedad: 1, Presentismo: true})
	// (45.000.000 + 450.000) * 8,33% = 3.785.985
	if got.Presentismo != 3785985 {
		t.Errorf("Presentismo (cat C, 1 año) = %d; se esperaba 3785985", got.Presentismo)
	}
	got, _ = Liquidar(Empleado{Legajo: 4, Categoria: "A", Antiguedad: 5, Presentismo: false})
	if got.Presentismo != 0 {
		t.Errorf("Presentismo sin presentismo = %d; se esperaba 0", got.Presentismo)
	}
}

func TestP15_LiquidacionCompleta(t *testing.T) {
	got, err := Liquidar(Empleado{Legajo: 99, Nombre: "PEREZ", Categoria: "A", Antiguedad: 5, HorasExtra: 10, Presentismo: true})
	want := Recibo{
		Legajo: 99, Categoria: "A",
		Basico: 80000000, Antiguedad: 4000000, HorasExtra: 6000000, Presentismo: 6997200,
		Bruto: 96997200, Jubilacion: 10669692, ObraSocial: 2909916, Ley19032: 2909916, Neto: 80507676,
	}
	if err != nil || got != want {
		t.Errorf("Liquidar(completo) =\n  (%+v, %v)\nse esperaba\n  (%+v, nil)", got, err, want)
	}
	// Caso con redondeos en los descuentos.
	got, _ = Liquidar(Empleado{Legajo: 7, Categoria: "C", Antiguedad: 3, HorasExtra: 3, Presentismo: true})
	// básico 45.000.000; antig 1.350.000; HE 1.012.500; pres 3.860.955; bruto 51.223.455
	// jub 5.634.580,05 -> 5.634.580; OS 1.536.703,65 -> 1.536.704; ley idem
	want = Recibo{
		Legajo: 7, Categoria: "C",
		Basico: 45000000, Antiguedad: 1350000, HorasExtra: 1012500, Presentismo: 3860955,
		Bruto: 51223455, Jubilacion: 5634580, ObraSocial: 1536704, Ley19032: 1536704, Neto: 42515467,
	}
	if got != want {
		t.Errorf("Liquidar(con redondeos) =\n  %+v\nse esperaba\n  %+v", got, want)
	}
}

func TestP10_Validaciones(t *testing.T) {
	casos := []struct {
		e    Empleado
		want error
	}{
		{Empleado{Legajo: 0, Categoria: "A"}, ErrLegajoInvalido},
		{Empleado{Legajo: -1, Categoria: "Z"}, ErrLegajoInvalido},
		{Empleado{Legajo: 1, Categoria: "A", Antiguedad: -1}, ErrDatoNegativo},
		{Empleado{Legajo: 1, Categoria: "Z", HorasExtra: -2}, ErrDatoNegativo},
		{Empleado{Legajo: 1, Categoria: "Z"}, ErrCategoriaInvalida},
	}
	for _, c := range casos {
		got, err := Liquidar(c.e)
		if !errors.Is(err, c.want) {
			t.Errorf("Liquidar(%+v) error = %v; se esperaba %v", c.e, err, c.want)
		}
		if got != (Recibo{}) {
			t.Errorf("Liquidar(%+v) con error debe devolver Recibo{} vacío", c.e)
		}
	}
}

func TestP05_LiquidarNomina(t *testing.T) {
	emps := []Empleado{
		{Legajo: 10, Categoria: "A"},
		{Legajo: 11, Categoria: "X"},
		{Legajo: 12, Categoria: "B"},
		{Legajo: 0, Categoria: "B"},
		{Legajo: 14, Categoria: "C", HorasExtra: -1},
		{Legajo: 15, Categoria: "A"},
	}
	recibos, rechazados := LiquidarNomina(emps)
	var legajos []int
	for _, r := range recibos {
		legajos = append(legajos, r.Legajo)
	}
	if !slices.Equal(legajos, []int{10, 12, 15}) {
		t.Errorf("legajos liquidados = %v; se esperaba [10 12 15]", legajos)
	}
	if !slices.Equal(rechazados, []int{11, 0, 14}) {
		t.Errorf("legajos rechazados = %v; se esperaba [11 0 14]", rechazados)
	}
}

func TestP05_TotalNetoPorCategoria(t *testing.T) {
	recibos := []Recibo{
		{Categoria: "A", Neto: 100}, {Categoria: "B", Neto: 50}, {Categoria: "A", Neto: 25},
	}
	want := map[string]int64{"A": 125, "B": 50}
	if got := TotalNetoPorCategoria(recibos); !maps.Equal(got, want) {
		t.Errorf("TotalNetoPorCategoria = %v; se esperaba %v", got, want)
	}
}
