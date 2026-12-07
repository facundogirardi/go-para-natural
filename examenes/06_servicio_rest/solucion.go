//go:build solucion

package servicio

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ---------- Parte A ----------

func NuevoAlmacenSQLite(db *sql.DB) (*AlmacenSQLite, error) {
	if _, err := db.Exec(Esquema); err != nil {
		return nil, err
	}
	return &AlmacenSQLite{db: db}, nil
}

func (a *AlmacenSQLite) Alta(c Cuenta) error {
	if strings.TrimSpace(c.Numero) == "" || strings.TrimSpace(c.Titular) == "" || c.Saldo < 0 {
		return ErrDatosInvalidos
	}
	var n int
	if err := a.db.QueryRow("SELECT COUNT(*) FROM cuentas WHERE numero = ?", c.Numero).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrCuentaExistente
	}
	_, err := a.db.Exec("INSERT INTO cuentas (numero, titular, saldo) VALUES (?, ?, ?)", c.Numero, c.Titular, c.Saldo)
	return err
}

type consultor interface {
	QueryRow(query string, args ...any) *sql.Row
}

func buscar(q consultor, numero string) (Cuenta, error) {
	var c Cuenta
	err := q.QueryRow("SELECT numero, titular, saldo FROM cuentas WHERE numero = ?", numero).Scan(&c.Numero, &c.Titular, &c.Saldo)
	if errors.Is(err, sql.ErrNoRows) {
		return Cuenta{}, ErrCuentaInexistente
	}
	if err != nil {
		return Cuenta{}, err
	}
	return c, nil
}

func (a *AlmacenSQLite) Buscar(numero string) (Cuenta, error) {
	return buscar(a.db, numero)
}

func (a *AlmacenSQLite) Mover(numero string, p PedidoMovimiento) (Cuenta, error) {
	if err := ValidarMovimiento(p); err != nil {
		return Cuenta{}, err
	}
	tx, err := a.db.Begin()
	if err != nil {
		return Cuenta{}, err
	}
	defer tx.Rollback()
	c, err := buscar(tx, numero)
	if err != nil {
		return Cuenta{}, err
	}
	delta := p.Importe
	if p.Tipo == "E" {
		if c.Saldo < p.Importe {
			return Cuenta{}, ErrSaldoInsuficiente
		}
		delta = -p.Importe
	}
	if _, err := tx.Exec("UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?", delta, numero); err != nil {
		return Cuenta{}, err
	}
	if _, err := tx.Exec("INSERT INTO movimientos (numero, tipo, importe, descripcion) VALUES (?, ?, ?, ?)",
		numero, p.Tipo, delta, p.Descripcion); err != nil {
		return Cuenta{}, err
	}
	if err := tx.Commit(); err != nil {
		return Cuenta{}, err
	}
	c.Saldo += delta
	return c, nil
}

func (a *AlmacenSQLite) Movimientos(numero string) ([]Movimiento, error) {
	if _, err := a.Buscar(numero); err != nil {
		return nil, err
	}
	rows, err := a.db.Query("SELECT id, tipo, importe, descripcion FROM movimientos WHERE numero = ? ORDER BY id", numero)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	movs := []Movimiento{}
	for rows.Next() {
		var m Movimiento
		if err := rows.Scan(&m.ID, &m.Tipo, &m.Importe, &m.Descripcion); err != nil {
			return nil, err
		}
		movs = append(movs, m)
	}
	return movs, rows.Err()
}

// ---------- Parte B ----------

func responderJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func responderError(w http.ResponseWriter, err error) {
	status, msg := http.StatusInternalServerError, "error interno"
	switch {
	case errors.Is(err, ErrDatosInvalidos):
		status = http.StatusBadRequest
	case errors.Is(err, ErrCuentaInexistente):
		status = http.StatusNotFound
	case errors.Is(err, ErrCuentaExistente):
		status = http.StatusConflict
	case errors.Is(err, ErrSaldoInsuficiente):
		status = http.StatusUnprocessableEntity
	}
	if status != http.StatusInternalServerError {
		msg = err.Error()
	}
	responderJSON(w, status, RespuestaError{Error: msg})
}

func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /cuentas/{numero}", func(w http.ResponseWriter, r *http.Request) {
		c, err := s.almacen.Buscar(r.PathValue("numero"))
		if err != nil {
			responderError(w, err)
			return
		}
		responderJSON(w, http.StatusOK, c)
	})
	mux.HandleFunc("POST /cuentas", func(w http.ResponseWriter, r *http.Request) {
		var c Cuenta
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			responderError(w, fmt.Errorf("%w: json inválido", ErrDatosInvalidos))
			return
		}
		if err := s.almacen.Alta(c); err != nil {
			responderError(w, err)
			return
		}
		responderJSON(w, http.StatusCreated, c)
	})
	mux.HandleFunc("POST /cuentas/{numero}/movimientos", func(w http.ResponseWriter, r *http.Request) {
		var p PedidoMovimiento
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			responderError(w, fmt.Errorf("%w: json inválido", ErrDatosInvalidos))
			return
		}
		c, err := s.almacen.Mover(r.PathValue("numero"), p)
		if err != nil {
			responderError(w, err)
			return
		}
		responderJSON(w, http.StatusCreated, c)
	})
	mux.HandleFunc("GET /cuentas/{numero}/movimientos", func(w http.ResponseWriter, r *http.Request) {
		movs, err := s.almacen.Movimientos(r.PathValue("numero"))
		if err != nil {
			responderError(w, err)
			return
		}
		responderJSON(w, http.StatusOK, movs)
	})
	return mux
}

// ---------- Parte C ----------

func VerificarValidarMovimiento(t Reportero, f func(PedidoMovimiento) error) {
	validos := []PedidoMovimiento{
		{"D", 1, ""},
		{"E", 500, "PAGO"},
		{"D", TopeMovimiento, "TOPE EXACTO"},
		{"D", 10, "123456789012345678901234567890"}, // 30 caracteres
		{"E", 10, "ÑANDÚ ÑANDÚ ÑANDÚ ÑANDÚ ÑANDÚ"},  // 29 caracteres, más de 30 bytes
	}
	for _, p := range validos {
		if err := f(p); err != nil {
			t.Errorf("ValidarMovimiento(%+v) = %v; se esperaba nil", p, err)
		}
	}
	invalidos := []PedidoMovimiento{
		{"X", 10, ""},
		{"d", 10, ""},
		{"", 10, ""},
		{"DE", 10, ""},
		{"D", 0, ""},
		{"E", -5, ""},
		{"D", TopeMovimiento + 1, ""},
		{"D", 10, "1234567890123456789012345678901"}, // 31 caracteres
	}
	for _, p := range invalidos {
		if err := f(p); !errors.Is(err, ErrDatosInvalidos) {
			t.Errorf("ValidarMovimiento(%+v) = %v; se esperaba un error ErrDatosInvalidos", p, err)
		}
	}
}
