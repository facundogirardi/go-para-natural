//go:build !solucion

package errores

// Ejercicio 9.1 — NuevoBanco
//
// Devolvé un *Banco listo para usar (¡con el map inicializado!).
func NuevoBanco() *Banco {
	// TODO: implementar
	return &Banco{}
}

// Ejercicio 9.2 — Abrir
//
// Crea la cuenta con un saldo inicial.
//   - saldoInicial < 0      => ErrImporteInvalido
//   - la cuenta ya existe   => ErrCuentaExistente
func (b *Banco) Abrir(cuenta string, saldoInicial int64) error {
	// TODO: implementar
	return nil
}

// Ejercicio 9.3 — Saldo
//
// Devolvé el saldo, o (0, ErrCuentaInexistente).
func (b *Banco) Saldo(cuenta string) (int64, error) {
	// TODO: implementar
	return 0, nil
}

// Ejercicio 9.4 — Depositar
//
//   - importe <= 0          => ErrImporteInvalido
//   - cuenta inexistente    => ErrCuentaInexistente
func (b *Banco) Depositar(cuenta string, importe int64) error {
	// TODO: implementar
	return nil
}

// Ejercicio 9.5 — Extraer
//
//   - importe <= 0          => ErrImporteInvalido
//   - cuenta inexistente    => ErrCuentaInexistente
//   - saldo < importe       => ErrSaldoInsuficiente (y el saldo NO cambia)
func (b *Banco) Extraer(cuenta string, importe int64) error {
	// TODO: implementar
	return nil
}

// Ejercicio 9.6 — Transferir
//
// Mueve 'importe' de origen a destino. Debe ser ATÓMICO: si algo falla, ninguna
// cuenta cambia (como un BACKOUT TRANSACTION).
// Validá TODO antes de modificar: importe, existencia de ambas cuentas, saldo.
//
// Si hay error, devolvelo ENVUELTO con este formato:
//
//	fmt.Errorf("transferencia %s -> %s: %w", origen, destino, err)
//
// Así el llamador puede usar errors.Is(err, ErrSaldoInsuficiente) y además
// el mensaje dice qué operación falló.
func (b *Banco) Transferir(origen, destino string, importe int64) error {
	// TODO: implementar
	return nil
}

// Ejercicio 9.7 — ValidarFecha ((N8) AAAAMMDD)
//
// Devolvé nil si la fecha es válida, o un *ErrorValidacion indicando el campo:
//
//	Campo "formato": no tiene 8 caracteres o no son todos dígitos
//	Campo "anio":    año 0000
//	Campo "mes":     mes fuera de 01..12
//	Campo "dia":     día fuera de rango para ese mes (¡contemplá bisiestos!)
//
// El Motivo es libre (ej: "mes 13 fuera de rango").
// Bisiesto: divisible por 4 y (no divisible por 100 o divisible por 400).
//
// Ejemplo de retorno: return &ErrorValidacion{Campo: "mes", Motivo: "..."}
// Si es válida:       return nil       (¡no un *ErrorValidacion nil!)
func ValidarFecha(fecha string) error {
	// TODO: implementar
	return nil
}
