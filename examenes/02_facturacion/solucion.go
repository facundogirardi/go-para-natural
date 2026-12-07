//go:build solucion

package facturacion

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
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

func ParsearImporte(s string) (int64, error) {
	entera, dec, punto := strings.Cut(s, ".")
	if !sonDigitos(entera) || (punto && (!sonDigitos(dec) || len(dec) > 2)) {
		return 0, ErrImporteInvalido
	}
	for len(dec) < 2 {
		dec += "0"
	}
	n, err := strconv.ParseInt(entera+dec, 10, 64)
	if err != nil || n <= 0 {
		return 0, ErrImporteInvalido
	}
	return n, nil
}

func numeroValido(n string) bool {
	return len(n) == 14 &&
		(n[0] == 'A' || n[0] == 'B' || n[0] == 'C') &&
		sonDigitos(n[1:5]) && n[5] == '-' && sonDigitos(n[6:])
}

func ParsearLinea(linea string) (Factura, error) {
	campos := strings.Split(linea, ";")
	if len(campos) != 4 {
		return Factura{}, fmt.Errorf("%w: %d", ErrCantidadCampos, len(campos))
	}
	for i := range campos {
		campos[i] = strings.TrimSpace(campos[i])
	}
	numero, cliente, fecha, importe := campos[0], campos[1], campos[2], campos[3]

	if !numeroValido(numero) {
		return Factura{}, fmt.Errorf("%w: %q", ErrNumeroInvalido, numero)
	}
	if cliente == "" {
		return Factura{}, ErrClienteVacio
	}
	if len(fecha) != 8 || !sonDigitos(fecha) {
		return Factura{}, fmt.Errorf("%w: %q", ErrFechaInvalida, fecha)
	}
	if _, err := time.Parse("20060102", fecha); err != nil {
		return Factura{}, fmt.Errorf("%w: %q", ErrFechaInvalida, fecha)
	}
	imp, err := ParsearImporte(importe)
	if err != nil {
		return Factura{}, fmt.Errorf("%w: %q", err, importe)
	}
	return Factura{Numero: numero, Cliente: cliente, Fecha: fecha, Importe: imp}, nil
}

func ProcesarArchivo(r io.Reader) (Resumen, error) {
	res := Resumen{
		TotalPorCliente: make(map[string]int64),
		TotalPorMes:     make(map[string]int64),
	}
	vistas := make(map[string]bool)
	sc := bufio.NewScanner(r)
	nroLinea := 0
	for sc.Scan() {
		nroLinea++
		linea := sc.Text()
		limpia := strings.TrimSpace(linea)
		if limpia == "" || strings.HasPrefix(limpia, "#") {
			continue
		}
		f, err := ParsearLinea(linea)
		if err == nil && vistas[f.Numero] {
			err = fmt.Errorf("%w: %s", ErrDuplicada, f.Numero)
		}
		if err != nil {
			res.Rechazos = append(res.Rechazos, Rechazo{Linea: nroLinea, Err: err})
			continue
		}
		vistas[f.Numero] = true
		res.Validas++
		res.TotalPorCliente[f.Cliente] += f.Importe
		res.TotalPorMes[f.Fecha[:6]] += f.Importe
		res.TotalGeneral += f.Importe
	}
	return res, sc.Err()
}

func TopClientes(totales map[string]int64, n int) []string {
	clientes := make([]string, 0, len(totales))
	for c := range totales {
		clientes = append(clientes, c)
	}
	slices.SortFunc(clientes, func(a, b string) int {
		if c := cmp.Compare(totales[b], totales[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	if n < len(clientes) {
		clientes = clientes[:n]
	}
	return clientes
}
