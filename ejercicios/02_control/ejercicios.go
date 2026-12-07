//go:build !solucion

package control

// Ejercicio 2.1 — Clasificar (DECIDE FOR FIRST CONDITION)
//
// Devolvé la clasificación de una nota de 0 a 100:
//
//	nota < 0 o nota > 100  => "INVALIDA"
//	90 a 100               => "EXCELENTE"
//	70 a 89                => "APROBADO"
//	40 a 69                => "RECUPERATORIO"
//	0 a 39                 => "DESAPROBADO"
//
// Pista: switch { case nota < 0 || nota > 100: ... }
func Clasificar(nota int) string {
	// TODO: implementar
	return ""
}

// Ejercicio 2.2 — DiaSemana (DECIDE ON FIRST VALUE OF #DIA)
//
// 1 => "LUNES", 2 => "MARTES", ..., 7 => "DOMINGO". Cualquier otro => "ERROR".
// Los nombres van en mayúsculas y sin acentos: LUNES MARTES MIERCOLES JUEVES
// VIERNES SABADO DOMINGO.
func DiaSemana(n int) string {
	// TODO: implementar
	return ""
}

// Ejercicio 2.3 — EsFinDeSemana
//
// true para 6 y 7, false para el resto. Usá un case con dos valores: case 6, 7:
func EsFinDeSemana(n int) bool {
	// TODO: implementar
	return false
}

// Ejercicio 2.4 — SumarHasta (FOR #I = 1 TO #N)
//
// Devolvé 1 + 2 + ... + n. Si n <= 0 devolvé 0.
// Hacelo con un for, no con la fórmula de Gauss (es para practicar el bucle).
func SumarHasta(n int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 2.5 — Factorial
//
// n! = 1 * 2 * ... * n.  Factorial(0) = 1.  Si n < 0 devolvé 0.
func Factorial(n int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 2.6 — ContarDigitos (REPEAT UNTIL)
//
// Cantidad de dígitos de n. ContarDigitos(0) = 1, ContarDigitos(-123) = 3.
// Pista: dividí por 10 hasta que llegue a cero.
func ContarDigitos(n int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 2.7 — EsPrimo
//
// true si n es primo. Los números menores a 2 no son primos.
// Pista: alcanza con probar divisores mientras d*d <= n.
func EsPrimo(n int) bool {
	// TODO: implementar
	return false
}

// Ejercicio 2.8 — MCD (algoritmo de Euclides)
//
// Máximo común divisor de a y b (ambos >= 0, no los dos cero).
//
//	REPEAT UNTIL #B = 0
//	  DIVIDE #B INTO #A GIVING #Q REMAINDER #R
//	  #A := #B
//	  #B := #R
//	END-REPEAT
func MCD(a, b int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 2.9 — FizzBuzz
//
// Devolvé un slice con los textos para 1..n:
//   - múltiplo de 3 y de 5 => "FizzBuzz"
//   - múltiplo de 3        => "Fizz"
//   - múltiplo de 5        => "Buzz"
//   - otro                 => el número como texto ("7")
//
// Pistas: var res []string; res = append(res, x); strconv.Itoa(i)
func FizzBuzz(n int) []string {
	// TODO: implementar
	return nil
}

// Ejercicio 2.10 — PrimerMultiplo (break)
//
// Recorré los números desde 'desde' hasta 'hasta' (inclusive) y devolvé el
// primero que sea múltiplo de m. Si no hay ninguno devolvé -1.
// Usá break (o return) para cortar apenas lo encuentres.
func PrimerMultiplo(desde, hasta, m int) int {
	// TODO: implementar
	return 0
}
