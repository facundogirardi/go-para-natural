//go:build !solucion

package funciones

// ---------- Parte A: funciones como parámetro ----------

// Ejercicio 10.1 — Aplicar
//
// Devolvé un slice nuevo con f aplicada a cada elemento.
//
//	Aplicar([1 2 3], func(x int) int { return x * 10 }) => [10 20 30]
func Aplicar(nums []int, f func(int) int) []int {
	// TODO: implementar
	return nil
}

// Ejercicio 10.2 — Filtrar
//
// Devolvé los elementos para los que pred devuelve true.
func Filtrar(nums []int, pred func(int) bool) []int {
	// TODO: implementar
	return nil
}

// Ejercicio 10.3 — Reducir
//
// Acumulá los elementos usando f, empezando por 'inicial'.
//
//	Reducir([1 2 3 4], 0, suma)          => 10
//	Reducir([1 2 3 4], 1, multiplicacion) => 24
func Reducir(nums []int, inicial int, f func(acum, x int) int) int {
	// TODO: implementar
	return 0
}

// ---------- Parte B: closures ----------

// Ejercicio 10.4 — NuevoContador
//
// Devolvé una función que, cada vez que se llama, devuelve 1, 2, 3, ...
// Cada contador creado es independiente.
func NuevoContador() func() int {
	// TODO: implementar
	return func() int { return 0 }
}

// Ejercicio 10.5 — NuevoNumerador
//
// Generador de números de comprobante. Cada llamada devuelve el siguiente:
//
//	sig := NuevoNumerador("A-0001")
//	sig() => "A-0001-00000001"
//	sig() => "A-0001-00000002"
//
// Formato: prefijo + "-" + número con 8 dígitos.
func NuevoNumerador(prefijo string) func() string {
	// TODO: implementar
	return func() string { return "" }
}

// ---------- Parte C: interfaces ----------
// Implementá los métodos Nombre() y Calcular() de cada tipo (ver tipos.go).
// Redondeo en todos los casos: mitad hacia arriba (para valores >= 0):
//   (valor + 5000) / 10000

// Ejercicio 10.6 — IVA: Nombre() = "IVA"; Calcular = base * TasaBP / 10000 redondeado.
func (i IVA) Nombre() string {
	// TODO: implementar
	return ""
}

func (i IVA) Calcular(base int64) int64 {
	// TODO: implementar
	return 0
}

// Ejercicio 10.7 — TasaFija: Nombre() = "TASA FIJA"; Calcular = Monto (siempre).
func (t TasaFija) Nombre() string {
	// TODO: implementar
	return ""
}

func (t TasaFija) Calcular(base int64) int64 {
	// TODO: implementar
	return 0
}

// Ejercicio 10.8 — Escalonado: Nombre() = "ESCALONADO".
//
// Calcular: cada tramo grava la PORCIÓN de la base que cae en él.
// Ejemplo con tramos [{100000, 0}, {500000, 1000}, {0, 2000}]:
//
//	de 0 a 100.000      => 0%
//	de 100.000 a 500.000 => 10%
//	más de 500.000       => 20%
//
//	base 1.000.000 => 400.000*10% + 500.000*20% = 140.000
//
// Sumá porcion*TasaBP de todos los tramos y redondeá UNA sola vez al final.
func (e Escalonado) Nombre() string {
	// TODO: implementar
	return ""
}

func (e Escalonado) Calcular(base int64) int64 {
	// TODO: implementar
	return 0
}

// Ejercicio 10.9 — TotalImpuestos
//
// Sumá lo que calcula cada impuesto de la lista para la misma base.
func TotalImpuestos(base int64, impuestos []Impuesto) int64 {
	// TODO: implementar
	return 0
}

// Ejercicio 10.10 — Detalle
//
// Devolvé una línea por impuesto con el formato "%-12s %10d" (nombre, monto),
// unidas con "\n" (sin "\n" al final).
//
//	"IVA                2100\nTASA FIJA           500"
func Detalle(base int64, impuestos []Impuesto) string {
	// TODO: implementar
	return ""
}
