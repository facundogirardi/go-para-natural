package funciones

import (
	"slices"
	"testing"
)

func TestAplicar(t *testing.T) {
	got := Aplicar([]int{1, 2, 3}, func(x int) int { return x * 10 })
	if !slices.Equal(got, []int{10, 20, 30}) {
		t.Errorf("Aplicar(x*10) = %v; se esperaba [10 20 30]", got)
	}
	got = Aplicar([]int{-1, 5}, func(x int) int { return x * x })
	if !slices.Equal(got, []int{1, 25}) {
		t.Errorf("Aplicar(x*x) = %v; se esperaba [1 25]", got)
	}
}

func TestFiltrar(t *testing.T) {
	esPar := func(x int) bool { return x%2 == 0 }
	got := Filtrar([]int{1, 2, 3, 4, 5, 6}, esPar)
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Errorf("Filtrar(esPar) = %v; se esperaba [2 4 6]", got)
	}
}

func TestReducir(t *testing.T) {
	suma := func(a, x int) int { return a + x }
	mult := func(a, x int) int { return a * x }
	if got := Reducir([]int{1, 2, 3, 4}, 0, suma); got != 10 {
		t.Errorf("Reducir(suma) = %d; se esperaba 10", got)
	}
	if got := Reducir([]int{1, 2, 3, 4}, 1, mult); got != 24 {
		t.Errorf("Reducir(mult) = %d; se esperaba 24", got)
	}
	if got := Reducir(nil, 7, suma); got != 7 {
		t.Errorf("Reducir(nil, 7) = %d; se esperaba 7", got)
	}
}

func TestNuevoContador(t *testing.T) {
	c1 := NuevoContador()
	c2 := NuevoContador()
	for want := 1; want <= 3; want++ {
		if got := c1(); got != want {
			t.Errorf("c1() = %d; se esperaba %d", got, want)
		}
	}
	if got := c2(); got != 1 {
		t.Errorf("c2() = %d; se esperaba 1 (cada contador es independiente)", got)
	}
}

func TestNuevoNumerador(t *testing.T) {
	sig := NuevoNumerador("A-0001")
	for _, want := range []string{"A-0001-00000001", "A-0001-00000002", "A-0001-00000003"} {
		if got := sig(); got != want {
			t.Errorf("sig() = %q; se esperaba %q", got, want)
		}
	}
	otro := NuevoNumerador("B")
	if got := otro(); got != "B-00000001" {
		t.Errorf("otro() = %q; se esperaba \"B-00000001\"", got)
	}
}

func TestIVA(t *testing.T) {
	iva := IVA{TasaBP: 2100}
	if iva.Nombre() != "IVA" {
		t.Errorf("IVA.Nombre() = %q; se esperaba \"IVA\"", iva.Nombre())
	}
	casos := map[int64]int64{10000: 2100, 12345: 2592, 0: 0, 1: 0, 3: 1}
	for base, want := range casos {
		if got := iva.Calcular(base); got != want {
			t.Errorf("IVA 21%%.Calcular(%d) = %d; se esperaba %d", base, got, want)
		}
	}
}

func TestTasaFija(t *testing.T) {
	tf := TasaFija{Monto: 500}
	if tf.Nombre() != "TASA FIJA" {
		t.Errorf("TasaFija.Nombre() = %q; se esperaba \"TASA FIJA\"", tf.Nombre())
	}
	for _, base := range []int64{0, 1, 1000000} {
		if got := tf.Calcular(base); got != 500 {
			t.Errorf("TasaFija.Calcular(%d) = %d; se esperaba 500", base, got)
		}
	}
}

func TestEscalonado(t *testing.T) {
	e := Escalonado{Tramos: []Tramo{{100000, 0}, {500000, 1000}, {0, 2000}}}
	if e.Nombre() != "ESCALONADO" {
		t.Errorf("Escalonado.Nombre() = %q; se esperaba \"ESCALONADO\"", e.Nombre())
	}
	casos := map[int64]int64{
		0: 0, 50000: 0, 100000: 0, 300000: 20000, 500000: 40000, 1000000: 140000, 100005: 1,
	}
	for base, want := range casos {
		if got := e.Calcular(base); got != want {
			t.Errorf("Escalonado.Calcular(%d) = %d; se esperaba %d", base, got, want)
		}
	}
}

func TestTotalImpuestosYDetalle(t *testing.T) {
	imps := []Impuesto{IVA{2100}, TasaFija{500}, Escalonado{[]Tramo{{5000, 0}, {0, 1000}}}}
	if got := TotalImpuestos(10000, imps); got != 2100+500+500 {
		t.Errorf("TotalImpuestos = %d; se esperaba 3100", got)
	}
	if got := TotalImpuestos(10000, nil); got != 0 {
		t.Errorf("TotalImpuestos(sin impuestos) = %d; se esperaba 0", got)
	}
	want := "IVA                2100\nTASA FIJA           500\nESCALONADO          500"
	if got := Detalle(10000, imps); got != want {
		t.Errorf("Detalle =\n%s\nse esperaba\n%s", got, want)
	}
}
