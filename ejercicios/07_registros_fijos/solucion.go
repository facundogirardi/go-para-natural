//go:build solucion

package registros

import (
	"bufio"
	"fmt"
	"io"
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

func ParsearCliente(linea string) (Cliente, error) {
	if len(linea) != LargoRegistro {
		return Cliente{}, fmt.Errorf("%w: tiene %d, se esperaba %d", ErrLargoInvalido, len(linea), LargoRegistro)
	}
	campoID := linea[0:6]
	campoNombre := linea[6:26]
	campoSigno := linea[26]
	campoSaldo := linea[27:38]
	campoEstado := linea[38]

	if !sonDigitos(campoID) {
		return Cliente{}, fmt.Errorf("%w: %q", ErrIDNoNumerico, campoID)
	}
	if (campoSigno != '+' && campoSigno != '-') || !sonDigitos(campoSaldo) {
		return Cliente{}, fmt.Errorf("%w: %q", ErrSaldoInvalido, linea[26:38])
	}
	if campoEstado != 'A' && campoEstado != 'B' {
		return Cliente{}, fmt.Errorf("%w: %q", ErrEstadoInvalido, campoEstado)
	}

	id, _ := strconv.Atoi(campoID)
	saldo, _ := strconv.ParseInt(campoSaldo, 10, 64)
	if campoSigno == '-' {
		saldo = -saldo
	}
	return Cliente{
		ID:     id,
		Nombre: strings.TrimRight(campoNombre, " "),
		Saldo:  saldo,
		Activo: campoEstado == 'A',
	}, nil
}

func FormatearCliente(c Cliente) string {
	signo := '+'
	saldo := c.Saldo
	if saldo < 0 {
		signo = '-'
		saldo = -saldo
	}
	estado := 'B'
	if c.Activo {
		estado = 'A'
	}
	return fmt.Sprintf("%06d%-20.20s%c%011d%c", c.ID, c.Nombre, signo, saldo, estado)
}

func LeerClientes(r io.Reader) ([]Cliente, int, error) {
	var validos []Cliente
	rechazados := 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		linea := sc.Text()
		if linea == "" {
			continue
		}
		c, err := ParsearCliente(linea)
		if err != nil {
			rechazados++
			continue
		}
		validos = append(validos, c)
	}
	return validos, rechazados, sc.Err()
}

func EscribirClientes(w io.Writer, clientes []Cliente) error {
	for _, c := range clientes {
		if _, err := fmt.Fprintln(w, FormatearCliente(c)); err != nil {
			return err
		}
	}
	return nil
}

func SaldoTotalActivos(clientes []Cliente) int64 {
	var total int64
	for _, c := range clientes {
		if c.Activo {
			total += c.Saldo
		}
	}
	return total
}
