//go:build !solucion

package testspropios

// En este módulo NO implementás las funciones (ya están en funciones.go):
// escribís las VERIFICACIONES que las prueban. Leé doc.go.
//
// Cada verificación recibe:
//   - t: dónde reportar los errores (t.Errorf(...))
//   - f: la función a probar (puede ser la correcta o un mutante con errores)
//
// Probá SIEMPRE f, nunca la función original directamente.

// Ejercicio 15.1 — VerificarCalcularDescuento
//
// Escribí una tabla de casos (importe, categoria, descuento esperado) y
// reportá con t.Errorf cada caso donde f devuelva otra cosa.
// Pensá en: cada categoría, categoría desconocida, el borde 1.000.000
// (justo en el límite y uno menos), un caso que redondee hacia arriba,
// importe cero y negativo.
func VerificarCalcularDescuento(t Reportero, f func(importe int64, categoria string) int64) {
	// TODO: implementar
}

// Ejercicio 15.2 — VerificarValidarCUIT
//
// Tabla de casos (cuit, válido esperado). Incluí CUITs válidos e inválidos:
// con y sin guiones, guiones mal ubicados, dígito verificador incorrecto,
// el caso dv == 11 (verificador 0), largos incorrectos, letras.
// Tip: calculá a mano algún CUIT o usá los ejemplos de funciones.go.
func VerificarValidarCUIT(t Reportero, f func(cuit string) bool) {
	// TODO: implementar
}

// Ejercicio 15.3 — VerificarClasificarRiesgo
//
// Tabla de casos (saldo, días, resultado esperado). ¡Los bordes!
func VerificarClasificarRiesgo(t Reportero, f func(saldo int64, diasAtraso int) string) {
	// TODO: implementar
}
