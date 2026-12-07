package ordenamiento

import (
	"slices"
	"testing"
)

func TestOrdenarBurbuja(t *testing.T) {
	casos := [][]int{
		{5, 2, 9, 1, 5, 6},
		{1, 2, 3},
		{3, 2, 1},
		{},
		{42},
		{-3, 10, 0, -50, 7, 7, 2},
	}
	for _, c := range casos {
		got := slices.Clone(c)
		OrdenarBurbuja(got)
		want := slices.Clone(c)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("OrdenarBurbuja(%v) dejó %v; se esperaba %v", c, got, want)
		}
	}
}

func TestEstaOrdenado(t *testing.T) {
	casos := []struct {
		nums []int
		want bool
	}{
		{nil, true}, {[]int{1}, true}, {[]int{1, 1, 2}, true}, {[]int{1, 3, 2}, false}, {[]int{2, 1}, false},
	}
	for _, c := range casos {
		if got := EstaOrdenado(c.nums); got != c.want {
			t.Errorf("EstaOrdenado(%v) = %v; se esperaba %v", c.nums, got, c.want)
		}
	}
}

func alumnosDePrueba() []Alumno {
	return []Alumno{
		{"PEDRO", "2B", 7},
		{"ANA", "1A", 9},
		{"LUIS", "1A", 6},
		{"CARLA", "2B", 9},
		{"BETO", "1A", 9},
		{"ZOE", "2B", 7},
	}
}

func TestOrdenarAlumnos(t *testing.T) {
	as := alumnosDePrueba()
	OrdenarAlumnos(as)
	want := []Alumno{
		{"ANA", "1A", 9},
		{"BETO", "1A", 9},
		{"LUIS", "1A", 6},
		{"CARLA", "2B", 9},
		{"PEDRO", "2B", 7},
		{"ZOE", "2B", 7},
	}
	if !slices.Equal(as, want) {
		t.Errorf("OrdenarAlumnos =\n  %v\nse esperaba\n  %v", as, want)
	}
}

func TestMezclar(t *testing.T) {
	casos := []struct{ a, b, want []int }{
		{[]int{1, 4, 9}, []int{2, 3, 10, 11}, []int{1, 2, 3, 4, 9, 10, 11}},
		{nil, []int{1, 2}, []int{1, 2}},
		{[]int{5}, nil, []int{5}},
		{[]int{1, 1, 3}, []int{1, 2}, []int{1, 1, 1, 2, 3}},
	}
	for _, c := range casos {
		if got := Mezclar(c.a, c.b); !slices.Equal(got, c.want) {
			t.Errorf("Mezclar(%v, %v) = %v; se esperaba %v", c.a, c.b, got, c.want)
		}
	}
}

func TestTopN(t *testing.T) {
	as := alumnosDePrueba()
	orig := slices.Clone(as)
	got := TopN(as, 3)
	want := []Alumno{{"ANA", "1A", 9}, {"BETO", "1A", 9}, {"CARLA", "2B", 9}}
	if !slices.Equal(got, want) {
		t.Errorf("TopN(3) = %v; se esperaba %v", got, want)
	}
	if !slices.Equal(as, orig) {
		t.Errorf("TopN modificó el slice original")
	}
	if got := TopN(as, 100); len(got) != len(as) {
		t.Errorf("TopN(100) devolvió %d alumnos; se esperaban %d", len(got), len(as))
	}
}

func TestMediana(t *testing.T) {
	casos := []struct {
		nums []int
		want int
	}{
		{nil, 0}, {[]int{5}, 5}, {[]int{3, 1, 2}, 2}, {[]int{4, 1, 3, 2}, 2}, {[]int{10, 20}, 15}, {[]int{9, 1, 8, 2, 7}, 7},
	}
	for _, c := range casos {
		orig := slices.Clone(c.nums)
		if got := Mediana(c.nums); got != c.want {
			t.Errorf("Mediana(%v) = %d; se esperaba %d", c.nums, got, c.want)
		}
		if !slices.Equal(orig, c.nums) {
			t.Errorf("Mediana modificó el slice original")
		}
	}
}
