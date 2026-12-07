//go:build solucion

package cadenas

import "strings"

func NombreCompleto(nombre, apellido string) string {
	return strings.ToUpper(strings.TrimSpace(apellido) + ", " + strings.TrimSpace(nombre))
}

func Separar(linea, sep string) []string {
	if linea == "" {
		return nil
	}
	partes := strings.Split(linea, sep)
	for i, p := range partes {
		partes[i] = strings.TrimSpace(p)
	}
	return partes
}

func ContarCaracter(s string, c rune) int {
	n := 0
	for _, r := range s {
		if r == c {
			n++
		}
	}
	return n
}

func ReemplazarTodos(s, viejo, nuevo string) string {
	return strings.ReplaceAll(s, viejo, nuevo)
}

func Subcadena(s string, inicio, largo int) string {
	r := []rune(s)
	if inicio < 1 || inicio > len(r) || largo <= 0 {
		return ""
	}
	desde := inicio - 1
	hasta := desde + largo
	if hasta > len(r) {
		hasta = len(r)
	}
	return string(r[desde:hasta])
}

func EsNumerico(s string) bool {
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

func QuitarCerosIzquierda(s string) string {
	r := strings.TrimLeft(s, "0")
	if r == "" {
		return "0"
	}
	return r
}

func Invertir(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func EsPalindromo(s string) bool {
	limpio := strings.ToLower(strings.ReplaceAll(s, " ", ""))
	return limpio == Invertir(limpio)
}

func ContarPalabras(s string) int {
	return len(strings.Fields(s))
}
