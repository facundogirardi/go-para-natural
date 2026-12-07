//go:build !solucion

package cadenas

// Ejercicio 3.1 — NombreCompleto (COMPRESS)
//
// Recibe nombre y apellido tal como vienen de un archivo (con espacios de relleno)
// y devuelve "APELLIDO, NOMBRE" en mayúsculas y sin espacios sobrantes.
//
//	NombreCompleto("juan      ", "  perez   ") => "PEREZ, JUAN"
func NombreCompleto(nombre, apellido string) string {
	// TODO: implementar
	return ""
}

// Ejercicio 3.2 — Separar (SEPARATE ... WITH DELIMITERS)
//
// Separa la línea por el separador y devuelve cada parte sin espacios alrededor.
//
//	Separar("123; PEREZ ;CABA", ";") => ["123", "PEREZ", "CABA"]
//
// Si la línea está vacía devolvé un slice vacío (nil está bien).
func Separar(linea, sep string) []string {
	// TODO: implementar
	return nil
}

// Ejercicio 3.3 — ContarCaracter (EXAMINE ... GIVING NUMBER)
//
// Cuántas veces aparece el carácter c en s.
//
//	ContarCaracter("BANANA", 'A') => 3
func ContarCaracter(s string, c rune) int {
	// TODO: implementar
	return 0
}

// Ejercicio 3.4 — ReemplazarTodos (EXAMINE ... REPLACE WITH)
//
//	ReemplazarTodos("A-B-C", "-", "/") => "A/B/C"
func ReemplazarTodos(s, viejo, nuevo string) string {
	// TODO: implementar
	return ""
}

// Ejercicio 3.5 — Subcadena (SUBSTR)
//
// Imitá SUBSTR(#X, inicio, largo) de Natural: 'inicio' empieza en 1.
//   - Si inicio < 1 o inicio > largo del texto, devolvé "".
//   - Si inicio+largo se pasa del final, devolvé hasta el final.
//   - Contá CARACTERES, no bytes (usá []rune).
//
// Ejemplos:
//
//	Subcadena("BUENOS AIRES", 8, 5) => "AIRES"
//	Subcadena("HOLA", 3, 10)        => "LA"
func Subcadena(s string, inicio, largo int) string {
	// TODO: implementar
	return ""
}

// Ejercicio 3.6 — EsNumerico (IF WS-X IS NUMERIC)
//
// true si s tiene al menos un carácter y TODOS son dígitos 0-9.
//
//	EsNumerico("00123") => true;  EsNumerico("12A") => false;  EsNumerico("") => false
func EsNumerico(s string) bool {
	// TODO: implementar
	return false
}

// Ejercicio 3.7 — QuitarCerosIzquierda
//
//	"000123" => "123";  "0000" => "0";  "100" => "100"
func QuitarCerosIzquierda(s string) string {
	// TODO: implementar
	return ""
}

// Ejercicio 3.8 — Invertir
//
// Devolvé el texto al revés, respetando caracteres como Ñ o tildes.
//
//	Invertir("AÑO") => "OÑA"
func Invertir(s string) string {
	// TODO: implementar
	return ""
}

// Ejercicio 3.9 — EsPalindromo
//
// true si se lee igual al derecho y al revés, ignorando espacios y
// mayúsculas/minúsculas.
//
//	EsPalindromo("Anita lava la tina") => true
func EsPalindromo(s string) bool {
	// TODO: implementar
	return false
}

// Ejercicio 3.10 — ContarPalabras
//
// Cantidad de palabras separadas por uno o más espacios.
//
//	ContarPalabras("  HOLA   MUNDO  NATURAL ") => 3
//
// Pista: strings.Fields.
func ContarPalabras(s string) int {
	// TODO: implementar
	return 0
}
