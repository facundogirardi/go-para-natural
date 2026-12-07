//go:build solucion

package basedatos

import (
	"database/sql"
	"errors"
)

func (r *Repositorio) CrearTablas() error {
	_, err := r.db.Exec(Esquema)
	return err
}

func (r *Repositorio) Alta(c Cuenta) error {
	if c.Saldo < 0 {
		return ErrImporteInvalido
	}
	var n int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM cuentas WHERE numero = ?", c.Numero).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrCuentaExistente
	}
	_, err := r.db.Exec("INSERT INTO cuentas (numero, titular, sucursal, saldo) VALUES (?, ?, ?, ?)",
		c.Numero, c.Titular, c.Sucursal, c.Saldo)
	return err
}

func (r *Repositorio) Buscar(numero string) (Cuenta, error) {
	var c Cuenta
	err := r.db.QueryRow("SELECT numero, titular, sucursal, saldo FROM cuentas WHERE numero = ?", numero).
		Scan(&c.Numero, &c.Titular, &c.Sucursal, &c.Saldo)
	if errors.Is(err, sql.ErrNoRows) {
		return Cuenta{}, ErrCuentaInexistente
	}
	if err != nil {
		return Cuenta{}, err
	}
	return c, nil
}

func (r *Repositorio) ListarPorSucursal(sucursal string) ([]Cuenta, error) {
	rows, err := r.db.Query(
		"SELECT numero, titular, sucursal, saldo FROM cuentas WHERE sucursal = ? ORDER BY numero", sucursal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cuentas := []Cuenta{}
	for rows.Next() {
		var c Cuenta
		if err := rows.Scan(&c.Numero, &c.Titular, &c.Sucursal, &c.Saldo); err != nil {
			return nil, err
		}
		cuentas = append(cuentas, c)
	}
	return cuentas, rows.Err()
}

func (r *Repositorio) Depositar(numero string, importe int64) error {
	if importe <= 0 {
		return ErrImporteInvalido
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec("UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?", importe, numero)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrCuentaInexistente
	}
	if _, err := tx.Exec("INSERT INTO movimientos (numero, tipo, importe) VALUES (?, 'DEP', ?)", numero, importe); err != nil {
		return err
	}
	return tx.Commit()
}

func saldoTx(tx *sql.Tx, numero string) (int64, error) {
	var saldo int64
	err := tx.QueryRow("SELECT saldo FROM cuentas WHERE numero = ?", numero).Scan(&saldo)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCuentaInexistente
	}
	return saldo, err
}

func (r *Repositorio) Transferir(origen, destino string, importe int64) error {
	if importe <= 0 {
		return ErrImporteInvalido
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	saldoOrigen, err := saldoTx(tx, origen)
	if err != nil {
		return err
	}
	if _, err := saldoTx(tx, destino); err != nil {
		return err
	}
	if saldoOrigen < importe {
		return ErrSaldoInsuficiente
	}
	pasos := []struct {
		sql  string
		args []any
	}{
		{"UPDATE cuentas SET saldo = saldo - ? WHERE numero = ?", []any{importe, origen}},
		{"UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?", []any{importe, destino}},
		{"INSERT INTO movimientos (numero, tipo, importe) VALUES (?, 'TRF', ?)", []any{origen, -importe}},
		{"INSERT INTO movimientos (numero, tipo, importe) VALUES (?, 'TRF', ?)", []any{destino, importe}},
	}
	for _, p := range pasos {
		if _, err := tx.Exec(p.sql, p.args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Repositorio) Movimientos(numero string) ([]Movimiento, error) {
	rows, err := r.db.Query("SELECT id, numero, tipo, importe FROM movimientos WHERE numero = ? ORDER BY id", numero)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	movs := []Movimiento{}
	for rows.Next() {
		var m Movimiento
		if err := rows.Scan(&m.ID, &m.Numero, &m.Tipo, &m.Importe); err != nil {
			return nil, err
		}
		movs = append(movs, m)
	}
	return movs, rows.Err()
}

func (r *Repositorio) TotalesPorSucursal() ([]TotalSucursal, error) {
	rows, err := r.db.Query("SELECT sucursal, COUNT(*), SUM(saldo) FROM cuentas GROUP BY sucursal ORDER BY sucursal")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tots := []TotalSucursal{}
	for rows.Next() {
		var t TotalSucursal
		if err := rows.Scan(&t.Sucursal, &t.Cantidad, &t.Saldo); err != nil {
			return nil, err
		}
		tots = append(tots, t)
	}
	return tots, rows.Err()
}

func (r *Repositorio) Baja(numero string) error {
	c, err := r.Buscar(numero)
	if err != nil {
		return err
	}
	if c.Saldo != 0 {
		return ErrImporteInvalido
	}
	_, err = r.db.Exec("DELETE FROM cuentas WHERE numero = ?", numero)
	return err
}
