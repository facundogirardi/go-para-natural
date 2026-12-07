//go:build !solucion

package registros

import "io"

// Ejercicio 7.1 — ParsearCliente
//
// Convertí un registro de 39 caracteres en un Cliente (ver layout en doc.go).
// Validaciones, en este orden:
//   - len(linea) != LargoRegistro               => ErrLargoInvalido
//   - ID (pos 1-6) no son 6 dígitos             => ErrIDNoNumerico
//   - signo (pos 27) no es '+' ni '-', o los 11
//     dígitos (pos 28-38) no son numéricos      => ErrSaldoInvalido
//   - ESTADO (pos 39) no es 'A' ni 'B'          => ErrEstadoInvalido
//
// El nombre se devuelve sin los espacios de relleno de la derecha
// (strings.TrimRight(nombre, " ")).
// Si hay error devolvé (Cliente{}, err). Podés envolver el error con
// fmt.Errorf("%w: ...", ErrX, ...) para dar detalle; el test usa errors.Is.
//
// Pista: strconv.Atoi acepta signos, así que "+12345" pasaría como ID. Validá
// que sean dígitos antes de convertir.
func ParsearCliente(linea string) (Cliente, error) {
	// TODO: implementar
	return Cliente{}, nil
}

// Ejercicio 7.2 — FormatearCliente
//
// La operación inversa: armá el registro de 39 caracteres.
//   - ID con 6 dígitos (ceros a la izquierda).
//   - Nombre a 20 caracteres (relleno con espacios o truncado).
//   - Saldo: '+' o '-' y 11 dígitos del valor absoluto.
//   - 'A' si Activo, 'B' si no.
//
// Debe cumplirse: ParsearCliente(FormatearCliente(c)) == c (si el nombre entra
// en 20 caracteres y no termina en espacios).
func FormatearCliente(c Cliente) string {
	// TODO: implementar
	return ""
}

// Ejercicio 7.3 — LeerClientes (READ ... AT END)
//
// Leé todas las líneas de r. Por cada una:
//   - si es válida, agregala a 'validos'
//   - si no, sumá 1 a 'rechazados' (y seguí leyendo)
//
// Las líneas vacías se ignoran (no cuentan como rechazadas).
// 'err' sólo se usa para errores de lectura (sc.Err()), no de validación.
//
// Pista:
//
//	sc := bufio.NewScanner(r)
//	for sc.Scan() { linea := sc.Text() ... }
//	if err := sc.Err(); err != nil { ... }
func LeerClientes(r io.Reader) (validos []Cliente, rechazados int, err error) {
	// TODO: implementar
	return nil, 0, nil
}

// Ejercicio 7.4 — EscribirClientes (WRITE)
//
// Escribí cada cliente formateado en w, uno por línea, terminando en "\n".
// Devolvé el primer error de escritura si lo hubiera.
// Pista: fmt.Fprintln(w, FormatearCliente(c)) o io.WriteString.
func EscribirClientes(w io.Writer, clientes []Cliente) error {
	// TODO: implementar
	return nil
}

// Ejercicio 7.5 — SaldoTotalActivos
//
// Sumá el saldo de los clientes activos.
func SaldoTotalActivos(clientes []Cliente) int64 {
	// TODO: implementar
	return 0
}
