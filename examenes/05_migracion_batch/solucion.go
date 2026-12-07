//go:build solucion

package migracion

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func sonDigitos(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func ParsearCuenta(l string) (Cuenta, error) {
	if len(l) != 43 {
		return Cuenta{}, fmt.Errorf("%w: largo %d", ErrRegistroInvalido, len(l))
	}
	c := Cuenta{
		Numero:   strings.TrimRight(l[0:8], " "),
		Titular:  strings.TrimRight(l[8:28], " "),
		Sucursal: strings.TrimRight(l[28:31], " "),
	}
	if strings.TrimSpace(c.Numero) == "" || strings.TrimSpace(c.Titular) == "" || strings.TrimSpace(c.Sucursal) == "" {
		return Cuenta{}, fmt.Errorf("%w: campo en blanco", ErrRegistroInvalido)
	}
	if (l[31] != '+' && l[31] != '-') || !sonDigitos(l[32:43]) {
		return Cuenta{}, fmt.Errorf("%w: saldo %q", ErrRegistroInvalido, l[31:43])
	}
	c.Saldo, _ = strconv.ParseInt(l[32:43], 10, 64)
	if l[31] == '-' {
		c.Saldo = -c.Saldo
	}
	return c, nil
}

func CargarMaestro(db *sql.DB, r io.Reader) (Carga, error) {
	if _, err := db.Exec(Esquema); err != nil {
		return Carga{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return Carga{}, err
	}
	defer tx.Rollback()

	var carga Carga
	sc := bufio.NewScanner(r)
	nro := 0
	for sc.Scan() {
		nro++
		linea := sc.Text()
		if strings.TrimSpace(linea) == "" {
			continue
		}
		c, err := ParsearCuenta(linea)
		if err != nil {
			carga.Rechazados = append(carga.Rechazados, nro)
			continue
		}
		var existe int
		if err := tx.QueryRow("SELECT COUNT(*) FROM cuentas WHERE numero = ?", c.Numero).Scan(&existe); err != nil {
			return Carga{}, err
		}
		if existe > 0 {
			carga.Rechazados = append(carga.Rechazados, nro)
			continue
		}
		if _, err := tx.Exec("INSERT INTO cuentas (numero, titular, sucursal, saldo) VALUES (?, ?, ?, ?)",
			c.Numero, c.Titular, c.Sucursal, c.Saldo); err != nil {
			return Carga{}, err
		}
		carga.Cargados++
	}
	if err := sc.Err(); err != nil {
		return Carga{}, err
	}
	if err := tx.Commit(); err != nil {
		return Carga{}, err
	}
	return carga, nil
}

func parsearImporte(s string) (int64, bool) {
	entera, dec, ok := strings.Cut(s, ".")
	if !ok || len(dec) != 2 || !sonDigitos(entera) || !sonDigitos(dec) {
		return 0, false
	}
	n, err := strconv.ParseInt(entera+dec, 10, 64)
	return n, err == nil && n > 0
}

func aplicar(db *sql.DB, numero, tipo string, importe int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var saldo int64
	err = tx.QueryRow("SELECT saldo FROM cuentas WHERE numero = ?", numero).Scan(&saldo)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCuentaInexistente
	}
	if err != nil {
		return err
	}
	delta := importe
	if tipo == "E" {
		if saldo < importe {
			return ErrSaldoInsuficiente
		}
		delta = -importe
	}
	if _, err := tx.Exec("UPDATE cuentas SET saldo = saldo + ? WHERE numero = ?", delta, numero); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO movimientos (numero, tipo, importe) VALUES (?, ?, ?)", numero, tipo, delta); err != nil {
		return err
	}
	return tx.Commit()
}

func AplicarNovedades(db *sql.DB, r io.Reader) (Aplicacion, error) {
	var ap Aplicacion
	sc := bufio.NewScanner(r)
	nro := 0
	for sc.Scan() {
		nro++
		linea := sc.Text()
		if nro == 1 || strings.TrimSpace(linea) == "" {
			continue
		}
		campos := strings.Split(linea, ";")
		var err error
		if len(campos) != 3 || (campos[1] != "D" && campos[1] != "E") {
			err = ErrRegistroInvalido
		} else if importe, ok := parsearImporte(campos[2]); !ok {
			err = ErrRegistroInvalido
		} else {
			err = aplicar(db, campos[0], campos[1], importe)
		}
		switch {
		case err == nil:
			ap.Aplicadas++
		case errors.Is(err, ErrRegistroInvalido), errors.Is(err, ErrCuentaInexistente), errors.Is(err, ErrSaldoInsuficiente):
			ap.Rechazos = append(ap.Rechazos, Rechazo{Linea: nro, Err: err})
		default:
			return Aplicacion{}, err
		}
	}
	if err := sc.Err(); err != nil {
		return Aplicacion{}, err
	}
	return ap, nil
}

func GenerarReporte(db *sql.DB, w io.Writer) error {
	rows, err := db.Query("SELECT sucursal, COUNT(*), SUM(saldo) FROM cuentas GROUP BY sucursal ORDER BY sucursal")
	if err != nil {
		return err
	}
	defer rows.Close()
	fmt.Fprint(w, "REPORTE DE SALDOS POR SUCURSAL\n")
	fmt.Fprintf(w, "%-4s %7s %16s\n", "SUC", "CUENTAS", "SALDO")
	var totCant int
	var totSaldo int64
	for rows.Next() {
		var suc string
		var cant int
		var saldo int64
		if err := rows.Scan(&suc, &cant, &saldo); err != nil {
			return err
		}
		fmt.Fprintf(w, "%-4s %7d %16s\n", suc, cant, Importe(saldo))
		totCant += cant
		totSaldo += saldo
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%-4s %7d %16s\n", "TOT", totCant, Importe(totSaldo))
	return err
}

func Ejecutar(rutaMaestro, rutaNovedades, rutaBase, rutaReporte string) (Carga, Aplicacion, error) {
	maestro, err := os.Open(rutaMaestro)
	if err != nil {
		return Carga{}, Aplicacion{}, fmt.Errorf("abrir maestro: %w", err)
	}
	defer maestro.Close()
	novedades, err := os.Open(rutaNovedades)
	if err != nil {
		return Carga{}, Aplicacion{}, fmt.Errorf("abrir novedades: %w", err)
	}
	defer novedades.Close()
	db, err := AbrirBase(rutaBase)
	if err != nil {
		return Carga{}, Aplicacion{}, fmt.Errorf("abrir base: %w", err)
	}
	defer db.Close()

	carga, err := CargarMaestro(db, maestro)
	if err != nil {
		return Carga{}, Aplicacion{}, fmt.Errorf("cargar maestro: %w", err)
	}
	ap, err := AplicarNovedades(db, novedades)
	if err != nil {
		return Carga{}, Aplicacion{}, fmt.Errorf("aplicar novedades: %w", err)
	}
	salida, err := os.Create(rutaReporte)
	if err != nil {
		return Carga{}, Aplicacion{}, fmt.Errorf("crear reporte: %w", err)
	}
	defer salida.Close()
	w := bufio.NewWriter(salida)
	if err := GenerarReporte(db, w); err != nil {
		return Carga{}, Aplicacion{}, fmt.Errorf("generar reporte: %w", err)
	}
	if err := w.Flush(); err != nil {
		return Carga{}, Aplicacion{}, err
	}
	return carga, ap, nil
}
