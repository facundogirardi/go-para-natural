package arreglos

import (
	"math"
	"slices"
	"testing"
)

func TestSumar(t *testing.T) {
	casos := []struct {
		nums []int
		want int
	}{
		{nil, 0}, {[]int{5}, 5}, {[]int{1, 2, 3, 4}, 10}, {[]int{-1, 1, -2, 2}, 0},
	}
	for _, c := range casos {
		if got := Sumar(c.nums); got != c.want {
			t.Errorf("Sumar(%v) = %d; se esperaba %d", c.nums, got, c.want)
		}
	}
}

func TestMaximo(t *testing.T) {
	casos := []struct {
		nums []int
		want int
		ok   bool
	}{
		{nil, 0, false}, {[]int{7}, 7, true}, {[]int{3, 9, 2}, 9, true}, {[]int{-5, -2, -9}, -2, true},
	}
	for _, c := range casos {
		got, ok := Maximo(c.nums)
		if got != c.want || ok != c.ok {
			t.Errorf("Maximo(%v) = (%d, %v); se esperaba (%d, %v)", c.nums, got, ok, c.want, c.ok)
		}
	}
}

func TestPromedio(t *testing.T) {
	casos := []struct {
		nums []int
		want float64
	}{
		{nil, 0}, {[]int{4}, 4}, {[]int{1, 2}, 1.5}, {[]int{10, 20, 30}, 20},
	}
	for _, c := range casos {
		if got := Promedio(c.nums); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Promedio(%v) = %v; se esperaba %v", c.nums, got, c.want)
		}
	}
}

func TestBuscar(t *testing.T) {
	nums := []int{4, 8, 15, 16, 23, 42, 15}
	casos := map[int]int{4: 0, 15: 2, 42: 5, 99: -1}
	for x, want := range casos {
		if got := Buscar(nums, x); got != want {
			t.Errorf("Buscar(%v, %d) = %d; se esperaba %d", nums, x, got, want)
		}
	}
	if got := Buscar(nil, 1); got != -1 {
		t.Errorf("Buscar(nil, 1) = %d; se esperaba -1", got)
	}
}

func TestBusquedaBinaria(t *testing.T) {
	nums := []int{2, 5, 8, 12, 16, 23, 38, 56, 72, 91}
	for i, n := range nums {
		if got := BusquedaBinaria(nums, n); got != i {
			t.Errorf("BusquedaBinaria(..., %d) = %d; se esperaba %d", n, got, i)
		}
	}
	for _, x := range []int{0, 3, 57, 100} {
		if got := BusquedaBinaria(nums, x); got != -1 {
			t.Errorf("BusquedaBinaria(..., %d) = %d; se esperaba -1", x, got)
		}
	}
	if got := BusquedaBinaria(nil, 5); got != -1 {
		t.Errorf("BusquedaBinaria(nil, 5) = %d; se esperaba -1", got)
	}
}

func TestInvertir(t *testing.T) {
	orig := []int{1, 2, 3, 4}
	got := Invertir(orig)
	if !slices.Equal(got, []int{4, 3, 2, 1}) {
		t.Errorf("Invertir([1 2 3 4]) = %v; se esperaba [4 3 2 1]", got)
	}
	if !slices.Equal(orig, []int{1, 2, 3, 4}) {
		t.Errorf("Invertir modificó el slice original: ahora vale %v", orig)
	}
	if got := Invertir(nil); len(got) != 0 {
		t.Errorf("Invertir(nil) = %v; se esperaba vacío", got)
	}
}

func TestFiltrarMayores(t *testing.T) {
	got := FiltrarMayores([]int{5, 1, 10, 7, 3, 7}, 5)
	if !slices.Equal(got, []int{10, 7, 7}) {
		t.Errorf("FiltrarMayores([5 1 10 7 3 7], 5) = %v; se esperaba [10 7 7]", got)
	}
	if got := FiltrarMayores([]int{1, 2}, 10); len(got) != 0 {
		t.Errorf("FiltrarMayores([1 2], 10) = %v; se esperaba vacío", got)
	}
}

func TestAcumularPorMes(t *testing.T) {
	meses := []int{1, 3, 1, 12, 13, 0, 3}
	importes := []int64{100, 50, 25, 999, 7, 7, 50}
	got := AcumularPorMes(meses, importes)
	want := [12]int64{125, 0, 100, 0, 0, 0, 0, 0, 0, 0, 0, 999}
	if got != want {
		t.Errorf("AcumularPorMes = %v; se esperaba %v", got, want)
	}
}

func TestSumarColumnas(t *testing.T) {
	m := [][]int{{1, 2, 3}, {4, 5, 6}}
	if got := SumarColumnas(m); !slices.Equal(got, []int{5, 7, 9}) {
		t.Errorf("SumarColumnas(%v) = %v; se esperaba [5 7 9]", m, got)
	}
	m2 := [][]int{{10}, {20}, {30}}
	if got := SumarColumnas(m2); !slices.Equal(got, []int{60}) {
		t.Errorf("SumarColumnas(%v) = %v; se esperaba [60]", m2, got)
	}
	if got := SumarColumnas(nil); got != nil {
		t.Errorf("SumarColumnas(nil) = %v; se esperaba nil", got)
	}
}

func TestEliminarDuplicadosOrdenado(t *testing.T) {
	casos := []struct{ in, want []int }{
		{[]int{1, 1, 2, 3, 3, 3, 7}, []int{1, 2, 3, 7}},
		{[]int{5, 5, 5}, []int{5}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{nil, nil},
	}
	for _, c := range casos {
		if got := EliminarDuplicadosOrdenado(c.in); !slices.Equal(got, c.want) {
			t.Errorf("EliminarDuplicadosOrdenado(%v) = %v; se esperaba %v", c.in, got, c.want)
		}
	}
}
