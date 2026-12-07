//go:build !solucion

package variables

// Ejercicio 1.1 — Sumar
//
// Natural:  COMPUTE #C = #A + #B
//
// Devolvé la suma de a y b.
func Sumar(a, b int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 1.2 — EsPar
//
// Natural:  DIVIDE 2 INTO #N GIVING #Q REMAINDER #R
//
//	IF #R = 0 ...
//
// Devolvé true si n es par (también para negativos y el cero).
// Pista: en Go el resto (el REMAINDER de Natural) se calcula con el operador %.
func EsPar(n int) bool {
	// TODO: implementar
	return false
}

// Ejercicio 1.3 — Intercambiar
//
// Natural:  #AUX := #A   #A := #B   #B := #AUX
//
// Devolvé los dos valores intercambiados: Intercambiar(1, 2) => (2, 1).
// Pista: en Go una función puede devolver varios valores: return b, a
func Intercambiar(a, b int) (int, int) {
	// TODO: implementar
	return 0, 0
}

// Ejercicio 1.4 — DividirConResto
//
// Natural:  DIVIDE #B INTO #A GIVING #COCIENTE REMAINDER #RESTO
//
// Devolvé cociente y resto de la división entera a / b.
// Si b es 0 devolvé (0, 0, false); en caso contrario (cociente, resto, true).
// (En Natural dividir por cero termina con un error NAT; en Go el programa se
// detiene con un panic, así que chequeamos ANTES de dividir.)
func DividirConResto(a, b int) (cociente int, resto int, ok bool) {
	// TODO: implementar
	return 0, 0, false
}

// Ejercicio 1.5 — FormatearN
//
// Armá un campo numérico (Nn) para un work file de ancho fijo, como el que
// queda grabado con WRITE WORK FILE:
//   - Sin signo: si n es negativo usá su valor absoluto.
//   - Se rellena con ceros a la izquierda.
//   - Si el número tiene más dígitos que el ancho, se quedan los de la
//     DERECHA (en Natural sería un error de desborde; acá el layout de
//     intercambio pide truncar por la izquierda).
//
// Ejemplos:
//
//	FormatearN(42, 5)     => "00042"
//	FormatearN(123456, 5) => "23456"
//	FormatearN(-7, 3)     => "007"
//
// Pistas: fmt.Sprintf("%0*d", ancho, n) rellena con ceros; s[len(s)-ancho:]
// se queda con los últimos 'ancho' caracteres.
func FormatearN(n int, ancho int) string {
	// TODO: implementar
	return ""
}

// Ejercicio 1.6 — FormatearA
//
// Simulá MOVE de un texto a un campo (Ancho):
//   - Si es más corto, se rellena con blancos a la DERECHA.
//   - Si es más largo, se trunca por la DERECHA.
//
// Ejemplos:
//
//	FormatearA("HOLA", 6)         => "HOLA  "
//	FormatearA("BUENOS AIRES", 6) => "BUENOS"
//
// Pista: trabajá con []rune(s) para que la "Ñ" o los acentos cuenten como
// un solo carácter. strings.Repeat(" ", n) genera n espacios.
func FormatearA(s string, ancho int) string {
	// TODO: implementar
	return ""
}

// Ejercicio 1.7 — SegundosAHMS
//
// Convertí una cantidad de segundos en horas, minutos y segundos.
// SegundosAHMS(3725) => (1, 2, 5)
func SegundosAHMS(segundos int) (h, m, s int) {
	// TODO: implementar
	return 0, 0, 0
}

// Ejercicio 1.8 — HoraFormateada
//
// Igual que el anterior pero devolvé el texto "HH:MM:SS" (con ceros), como
// MOVE EDITED #T (EM=HH:II:SS) en Natural.
// HoraFormateada(3725) => "01:02:05"
// Pista: reutilizá SegundosAHMS y fmt.Sprintf("%02d", x).
func HoraFormateada(segundos int) string {
	// TODO: implementar
	return ""
}
