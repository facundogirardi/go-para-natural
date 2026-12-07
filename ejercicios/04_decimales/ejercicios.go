//go:build !solucion

package decimales

// Ejercicio 4.1 — DividirRedondeando (COMPUTE ROUNDED)
//
// Devolvé a / b redondeado "mitad alejándose del cero", como COMPUTE ROUNDED de Natural.
// Suponé b > 0.
//
//	DividirRedondeando(7, 2)  => 4    (3,5 -> 4)
//	DividirRedondeando(-7, 2) => -4   (-3,5 -> -4)
//	DividirRedondeando(5, 3)  => 2    (1,66 -> 2)
//	DividirRedondeando(4, 3)  => 1    (1,33 -> 1)
//
// Pista: para a >= 0:  (a + b/2) / b   ...pensá qué pasa con negativos.
// Ojo: si b es impar, b/2 trunca. Una forma exacta: (2*a + b) / (2*b).
func DividirRedondeando(a, b int64) int64 {
	// TODO: implementar
	return 0
}

// Ejercicio 4.2 — CalcularPorcentaje
//
// Devolvé el porcentaje 'bp' (en puntos básicos: 21% = 2100) de un importe en
// centavos, redondeado como COMPUTE ROUNDED de Natural.
//
//	CalcularPorcentaje(10000, 2100) => 2100   (21% de 100,00 = 21,00)
//	CalcularPorcentaje(12345, 2100) => 2592   (21% de 123,45 = 25,9245 -> 25,92)
//
// Pista: reutilizá DividirRedondeando(centavos*bp, 10000).
func CalcularPorcentaje(centavos, bp int64) int64 {
	// TODO: implementar
	return 0
}

// Ejercicio 4.3 — ParsearImporte
//
// Convertí un texto con punto decimal a centavos.
//   - Se ignoran espacios al principio y al final.
//   - Puede tener signo + o - adelante.
//   - Debe tener al menos un dígito antes del punto.
//   - Si tiene punto, debe tener 1 o 2 dígitos después.
//   - Cualquier otra cosa => devolvé (0, ErrImporteInvalido).
//
// Ejemplos:
//
//	"12"       => 1200        "12.5"  => 1250       "-0.01" => -1
//	" 1234.56" => 123456      "+3.07" => 307
//	"1.234" "abc" "" "1." ".5" "1,50" "--1" => error
//
// Pistas: strings.TrimSpace, strings.Cut(s, "."), strconv.ParseInt.
// Cuidado: strconv.ParseInt acepta signo, así que "1.-5" podría colarse;
// validá que la parte decimal sean sólo dígitos.
func ParsearImporte(s string) (int64, error) {
	// TODO: implementar
	return 0, nil
}

// Ejercicio 4.4 — FormatearImporte (EM=-Z.ZZZ.ZZ9,99 con DC=',')
//
// Formato argentino: punto para miles, coma para decimales, siempre 2 decimales.
//
//	0          => "0,00"
//	5          => "0,05"
//	123456     => "1.234,56"
//	-123456789 => "-1.234.567,89"
//
// Pista: separá parte entera (abs/100) y decimal (abs%100); armá los miles
// recorriendo el texto de la parte entera de derecha a izquierda.
func FormatearImporte(centavos int64) string {
	// TODO: implementar
	return ""
}

// Ejercicio 4.5 — DistribuirEnCuotas
//
// Dividí un total (centavos, >= 0) en n cuotas. La suma de las cuotas debe dar
// EXACTAMENTE el total: los centavos sobrantes se suman de a 1 a las primeras
// cuotas. Si n <= 0 devolvé nil.
//
//	DistribuirEnCuotas(1000, 3) => [334, 333, 333]
//	DistribuirEnCuotas(5, 3)    => [2, 2, 1]
func DistribuirEnCuotas(total int64, n int) []int64 {
	// TODO: implementar
	return nil
}

// Ejercicio 4.6 — InteresSimple
//
// interés = capital * tasaAnual * dias / 365, redondeado.
// Capital en centavos, tasa en puntos básicos (36,5% = 3650).
//
//	InteresSimple(10000000, 3650, 30) => 300000  (100.000,00 al 36,5% por 30 días = 3.000,00)
func InteresSimple(capital, tasaAnualBP int64, dias int) int64 {
	// TODO: implementar
	return 0
}
