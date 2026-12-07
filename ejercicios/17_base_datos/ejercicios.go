//go:build !solucion

package basedatos

// Ejercicio 17.1 — CrearTablas
//
// Ejecutá el DDL de la constante Esquema con r.db.Exec.
func (r *Repositorio) CrearTablas() error {
	// TODO: implementar
	return nil
}

// Ejercicio 17.2 — Alta (STORE)
//
// Insertá la cuenta. Si ya existe una con ese número, devolvé ErrCuentaExistente.
// Si el saldo es negativo, ErrImporteInvalido.
// Pista: primero buscá si existe (SELECT COUNT(*) ... WHERE numero = ?), o
// intentá el INSERT y, si falla, verificá si fue porque ya existía.
func (r *Repositorio) Alta(c Cuenta) error {
	// TODO: implementar
	return nil
}

// Ejercicio 17.3 — Buscar (FIND UNIQUE / GET)
//
// Devolvé la cuenta, o (Cuenta{}, ErrCuentaInexistente) si no está.
//
//	err := r.db.QueryRow("SELECT numero, titular, sucursal, saldo FROM cuentas WHERE numero = ?", numero).
//	           Scan(&c.Numero, &c.Titular, &c.Sucursal, &c.Saldo)
//	if errors.Is(err, sql.ErrNoRows) { ... }
func (r *Repositorio) Buscar(numero string) (Cuenta, error) {
	// TODO: implementar
	return Cuenta{}, nil
}

// Ejercicio 17.4 — ListarPorSucursal (FIND WITH descriptor SORTED BY)
//
// Todas las cuentas de la sucursal, ordenadas por número. Si no hay, slice
// vacío y no nil: inicializá con lista := []Cuenta{} (ver módulo 05).
// No te olvides de defer rows.Close() y de revisar rows.Err().
func (r *Repositorio) ListarPorSucursal(sucursal string) ([]Cuenta, error) {
	// TODO: implementar
	return nil, nil
}

// Ejercicio 17.5 — Depositar (UPDATE + STORE en una transacción)
//
// En UNA transacción:
//   - importe <= 0 => ErrImporteInvalido (sin abrir la transacción)
//   - UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?
//     si no actualizó ninguna fila (result.RowsAffected() == 0) => ErrCuentaInexistente
//   - INSERT INTO movimientos (numero, tipo, importe) VALUES (?, 'DEP', ?)
//   - Commit
func (r *Repositorio) Depositar(numero string, importe int64) error {
	// TODO: implementar
	return nil
}

// Ejercicio 17.6 — Transferir (la transacción clásica)
//
// En UNA transacción:
//   - importe <= 0                         => ErrImporteInvalido
//   - origen o destino inexistentes        => ErrCuentaInexistente
//   - saldo del origen < importe           => ErrSaldoInsuficiente
//   - descontar del origen, sumar al destino
//   - registrar DOS movimientos tipo 'TRF': (origen, -importe) y (destino, +importe)
//   - Commit
//
// Si algo falla, NADA debe quedar modificado (Rollback). Leé el saldo con tx, no con db.
func (r *Repositorio) Transferir(origen, destino string, importe int64) error {
	// TODO: implementar
	return nil
}

// Ejercicio 17.7 — Movimientos
//
// Los movimientos de una cuenta en el orden en que se grabaron (ORDER BY id).
func (r *Repositorio) Movimientos(numero string) ([]Movimiento, error) {
	// TODO: implementar
	return nil, nil
}

// Ejercicio 17.8 — TotalesPorSucursal (HISTOGRAM)
//
// Por cada sucursal: cantidad de cuentas y suma de saldos, ordenado por sucursal.
//
//	SELECT sucursal, COUNT(*), SUM(saldo) FROM cuentas GROUP BY sucursal ORDER BY sucursal
func (r *Repositorio) TotalesPorSucursal() ([]TotalSucursal, error) {
	// TODO: implementar
	return nil, nil
}

// Ejercicio 17.9 — Baja (DELETE)
//
// Borrá la cuenta.
//   - inexistente                  => ErrCuentaInexistente
//   - con saldo distinto de cero   => ErrImporteInvalido (no se da de baja una cuenta con saldo)
func (r *Repositorio) Baja(numero string) error {
	// TODO: implementar
	return nil
}
