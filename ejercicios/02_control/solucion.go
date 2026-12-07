//go:build solucion

package control

import "strconv"

func Clasificar(nota int) string {
	switch {
	case nota < 0 || nota > 100:
		return "INVALIDA"
	case nota >= 90:
		return "EXCELENTE"
	case nota >= 70:
		return "APROBADO"
	case nota >= 40:
		return "RECUPERATORIO"
	default:
		return "DESAPROBADO"
	}
}

func DiaSemana(n int) string {
	switch n {
	case 1:
		return "LUNES"
	case 2:
		return "MARTES"
	case 3:
		return "MIERCOLES"
	case 4:
		return "JUEVES"
	case 5:
		return "VIERNES"
	case 6:
		return "SABADO"
	case 7:
		return "DOMINGO"
	default:
		return "ERROR"
	}
}

func EsFinDeSemana(n int) bool {
	switch n {
	case 6, 7:
		return true
	default:
		return false
	}
}

func SumarHasta(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i
	}
	return total
}

func Factorial(n int) int {
	if n < 0 {
		return 0
	}
	f := 1
	for i := 2; i <= n; i++ {
		f *= i
	}
	return f
}

func ContarDigitos(n int) int {
	if n < 0 {
		n = -n
	}
	digitos := 1
	for n >= 10 {
		n /= 10
		digitos++
	}
	return digitos
}

func EsPrimo(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func MCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func FizzBuzz(n int) []string {
	var res []string
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			res = append(res, "FizzBuzz")
		case i%3 == 0:
			res = append(res, "Fizz")
		case i%5 == 0:
			res = append(res, "Buzz")
		default:
			res = append(res, strconv.Itoa(i))
		}
	}
	return res
}

func PrimerMultiplo(desde, hasta, m int) int {
	for i := desde; i <= hasta; i++ {
		if i%m == 0 {
			return i
		}
	}
	return -1
}
