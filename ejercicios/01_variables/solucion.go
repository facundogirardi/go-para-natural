//go:build solucion

package variables

import (
	"fmt"
	"strings"
)

func Sumar(a, b int) int {
	return a + b
}

func EsPar(n int) bool {
	return n%2 == 0
}

func Intercambiar(a, b int) (int, int) {
	return b, a
}

func DividirConResto(a, b int) (int, int, bool) {
	if b == 0 {
		return 0, 0, false
	}
	return a / b, a % b, true
}

func FormatearN(n int, ancho int) string {
	if n < 0 {
		n = -n
	}
	s := fmt.Sprintf("%0*d", ancho, n)
	if len(s) > ancho {
		s = s[len(s)-ancho:]
	}
	return s
}

func FormatearA(s string, ancho int) string {
	r := []rune(s)
	if len(r) >= ancho {
		return string(r[:ancho])
	}
	return s + strings.Repeat(" ", ancho-len(r))
}

func SegundosAHMS(segundos int) (h, m, s int) {
	h = segundos / 3600
	m = (segundos % 3600) / 60
	s = segundos % 60
	return h, m, s
}

func HoraFormateada(segundos int) string {
	h, m, s := SegundosAHMS(segundos)
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
