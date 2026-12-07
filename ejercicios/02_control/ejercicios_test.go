package control

import (
	"slices"
	"testing"
)

func TestClasificar(t *testing.T) {
	casos := map[int]string{
		-1: "INVALIDA", 101: "INVALIDA", 100: "EXCELENTE", 90: "EXCELENTE",
		89: "APROBADO", 70: "APROBADO", 69: "RECUPERATORIO", 40: "RECUPERATORIO",
		39: "DESAPROBADO", 0: "DESAPROBADO",
	}
	for nota, want := range casos {
		if got := Clasificar(nota); got != want {
			t.Errorf("Clasificar(%d) = %q; se esperaba %q", nota, got, want)
		}
	}
}

func TestDiaSemana(t *testing.T) {
	dias := []string{"ERROR", "LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO", "ERROR"}
	for i, want := range dias {
		if got := DiaSemana(i); got != want {
			t.Errorf("DiaSemana(%d) = %q; se esperaba %q", i, got, want)
		}
	}
	if got := DiaSemana(-3); got != "ERROR" {
		t.Errorf("DiaSemana(-3) = %q; se esperaba \"ERROR\"", got)
	}
}

func TestEsFinDeSemana(t *testing.T) {
	for i := 0; i <= 8; i++ {
		want := i == 6 || i == 7
		if got := EsFinDeSemana(i); got != want {
			t.Errorf("EsFinDeSemana(%d) = %v; se esperaba %v", i, got, want)
		}
	}
}

func TestSumarHasta(t *testing.T) {
	casos := map[int]int{-5: 0, 0: 0, 1: 1, 4: 10, 10: 55, 100: 5050}
	for n, want := range casos {
		if got := SumarHasta(n); got != want {
			t.Errorf("SumarHasta(%d) = %d; se esperaba %d", n, got, want)
		}
	}
}

func TestFactorial(t *testing.T) {
	casos := map[int]int{-1: 0, 0: 1, 1: 1, 5: 120, 10: 3628800}
	for n, want := range casos {
		if got := Factorial(n); got != want {
			t.Errorf("Factorial(%d) = %d; se esperaba %d", n, got, want)
		}
	}
}

func TestContarDigitos(t *testing.T) {
	casos := map[int]int{0: 1, 7: 1, 10: 2, 99: 2, 12345: 5, -123: 3, 1000000: 7}
	for n, want := range casos {
		if got := ContarDigitos(n); got != want {
			t.Errorf("ContarDigitos(%d) = %d; se esperaba %d", n, got, want)
		}
	}
}

func TestEsPrimo(t *testing.T) {
	primos := []int{2, 3, 5, 7, 11, 13, 97, 7919}
	noPrimos := []int{-7, 0, 1, 4, 9, 15, 100, 7917}
	for _, n := range primos {
		if !EsPrimo(n) {
			t.Errorf("EsPrimo(%d) = false; se esperaba true", n)
		}
	}
	for _, n := range noPrimos {
		if EsPrimo(n) {
			t.Errorf("EsPrimo(%d) = true; se esperaba false", n)
		}
	}
}

func TestMCD(t *testing.T) {
	casos := []struct{ a, b, want int }{
		{12, 18, 6}, {18, 12, 6}, {7, 13, 1}, {100, 75, 25}, {0, 5, 5}, {9, 0, 9},
	}
	for _, c := range casos {
		if got := MCD(c.a, c.b); got != c.want {
			t.Errorf("MCD(%d, %d) = %d; se esperaba %d", c.a, c.b, got, c.want)
		}
	}
}

func TestFizzBuzz(t *testing.T) {
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz", "16"}
	if got := FizzBuzz(16); !slices.Equal(got, want) {
		t.Errorf("FizzBuzz(16) = %v;\nse esperaba     %v", got, want)
	}
	if got := FizzBuzz(0); len(got) != 0 {
		t.Errorf("FizzBuzz(0) = %v; se esperaba vacío", got)
	}
}

func TestPrimerMultiplo(t *testing.T) {
	casos := []struct{ desde, hasta, m, want int }{
		{1, 10, 3, 3}, {10, 20, 7, 14}, {11, 13, 5, -1}, {20, 20, 4, 20},
	}
	for _, c := range casos {
		if got := PrimerMultiplo(c.desde, c.hasta, c.m); got != c.want {
			t.Errorf("PrimerMultiplo(%d, %d, %d) = %d; se esperaba %d", c.desde, c.hasta, c.m, got, c.want)
		}
	}
}
