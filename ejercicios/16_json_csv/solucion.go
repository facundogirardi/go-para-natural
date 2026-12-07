//go:build solucion

package formatos

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func ClienteAJSON(c Cliente) (string, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func JSONACliente(s string) (Cliente, error) {
	var c Cliente
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return Cliente{}, fmt.Errorf("json inválido: %w", err)
	}
	if c.ID <= 0 || strings.TrimSpace(c.Nombre) == "" {
		return Cliente{}, ErrDatoInvalido
	}
	return c, nil
}

func LeerClientesJSON(r io.Reader) ([]Cliente, error) {
	var lista []Cliente
	if err := json.NewDecoder(r).Decode(&lista); err != nil {
		return nil, err
	}
	return lista, nil
}

func EscribirClientesJSON(w io.Writer, clientes []Cliente) error {
	if clientes == nil {
		clientes = []Cliente{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(clientes)
}

func parsearSaldo(s string) (int64, bool) {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	entera, dec, ok := strings.Cut(s, ".")
	if !ok || len(dec) != 2 || !sonDigitos(entera) || !sonDigitos(dec) {
		return 0, false
	}
	n, err := strconv.ParseInt(entera+dec, 10, 64)
	if err != nil {
		return 0, false
	}
	if neg {
		n = -n
	}
	return n, true
}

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

func formatearSaldo(c int64) string {
	signo := ""
	if c < 0 {
		signo, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", signo, c/100, c%100)
}

func LeerCSV(r io.Reader) ([]Cliente, error) {
	cr := csv.NewReader(r)
	cr.Comma = ';'
	filas, err := cr.ReadAll()
	if err != nil {
		var pe *csv.ParseError
		linea := 0
		if errors.As(err, &pe) {
			linea = pe.Line
		}
		return nil, fmt.Errorf("linea %d: %w: %v", linea, ErrDatoInvalido, err)
	}
	var res []Cliente
	for i, f := range filas {
		if i == 0 {
			continue // encabezado
		}
		nro := i + 1
		invalido := fmt.Errorf("linea %d: %w", nro, ErrDatoInvalido)
		id, err := strconv.Atoi(f[0])
		if err != nil || id <= 0 {
			return nil, invalido
		}
		saldo, ok := parsearSaldo(f[3])
		if !ok || (f[4] != "S" && f[4] != "N") {
			return nil, invalido
		}
		res = append(res, Cliente{ID: id, Nombre: f[1], Email: f[2], Saldo: saldo, Activo: f[4] == "S"})
	}
	return res, nil
}

func EscribirCSV(w io.Writer, clientes []Cliente) error {
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	cw.Write([]string{"id", "nombre", "email", "saldo", "activo"})
	for _, c := range clientes {
		activo := "N"
		if c.Activo {
			activo = "S"
		}
		cw.Write([]string{strconv.Itoa(c.ID), c.Nombre, c.Email, formatearSaldo(c.Saldo), activo})
	}
	cw.Flush()
	return cw.Error()
}

func ConvertirFijoAJSON(r io.Reader, w io.Writer) (int, error) {
	var clientes []Cliente
	sc := bufio.NewScanner(r)
	nro := 0
	for sc.Scan() {
		nro++
		l := sc.Text()
		if strings.TrimSpace(l) == "" {
			continue
		}
		invalido := fmt.Errorf("linea %d: %w", nro, ErrDatoInvalido)
		if len(l) != 39 || !sonDigitos(l[0:6]) || (l[26] != '+' && l[26] != '-') || !sonDigitos(l[27:38]) ||
			(l[38] != 'A' && l[38] != 'B') {
			return 0, invalido
		}
		id, _ := strconv.Atoi(l[0:6])
		saldo, _ := strconv.ParseInt(l[27:38], 10, 64)
		if l[26] == '-' {
			saldo = -saldo
		}
		clientes = append(clientes, Cliente{ID: id, Nombre: strings.TrimRight(l[6:26], " "), Saldo: saldo, Activo: l[38] == 'A'})
	}
	if err := sc.Err(); err != nil {
		return 0, err
	}
	if err := EscribirClientesJSON(w, clientes); err != nil {
		return 0, err
	}
	return len(clientes), nil
}
