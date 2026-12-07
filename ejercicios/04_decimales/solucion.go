//go:build solucion

package decimales

import (
	"strconv"
	"strings"
)

func DividirRedondeando(a, b int64) int64 {
	if a >= 0 {
		return (2*a + b) / (2 * b)
	}
	return -((2*(-a) + b) / (2 * b))
}

func CalcularPorcentaje(centavos, bp int64) int64 {
	return DividirRedondeando(centavos*bp, 10000)
}

func soloDigitos(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func ParsearImporte(s string) (int64, error) {
	s = strings.TrimSpace(s)
	negativo := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		negativo = s[0] == '-'
		s = s[1:]
	}
	entera, decimal, tienePunto := strings.Cut(s, ".")
	if !soloDigitos(entera) {
		return 0, ErrImporteInvalido
	}
	if tienePunto && (!soloDigitos(decimal) || len(decimal) > 2) {
		return 0, ErrImporteInvalido
	}
	if len(decimal) == 1 {
		decimal += "0"
	}
	if decimal == "" {
		decimal = "00"
	}
	n, err := strconv.ParseInt(entera+decimal, 10, 64)
	if err != nil {
		return 0, ErrImporteInvalido
	}
	if negativo {
		n = -n
	}
	return n, nil
}

func FormatearImporte(centavos int64) string {
	signo := ""
	if centavos < 0 {
		signo = "-"
		centavos = -centavos
	}
	entera := strconv.FormatInt(centavos/100, 10)
	var b strings.Builder
	for i, c := range entera {
		if i > 0 && (len(entera)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return signo + b.String() + "," + strconv.FormatInt(centavos%100+100, 10)[1:]
}

func DistribuirEnCuotas(total int64, n int) []int64 {
	if n <= 0 {
		return nil
	}
	base := total / int64(n)
	resto := total % int64(n)
	cuotas := make([]int64, n)
	for i := range cuotas {
		cuotas[i] = base
		if int64(i) < resto {
			cuotas[i]++
		}
	}
	return cuotas
}

func InteresSimple(capital, tasaAnualBP int64, dias int) int64 {
	return DividirRedondeando(capital*tasaAnualBP*int64(dias), 10000*365)
}
