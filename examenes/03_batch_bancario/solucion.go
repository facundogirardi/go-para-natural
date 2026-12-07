//go:build solucion

package batchbancario

import (
	"fmt"
	"strings"
)

func validarSecuencia(maestro []Cuenta, novedades []Novedad) error {
	for i := 1; i < len(maestro); i++ {
		if maestro[i].Numero <= maestro[i-1].Numero {
			return fmt.Errorf("%w: maestro, registro %d", ErrFueraDeSecuencia, i+1)
		}
	}
	for i := 1; i < len(novedades); i++ {
		if novedades[i].Numero < novedades[i-1].Numero {
			return fmt.Errorf("%w: novedades, registro %d", ErrFueraDeSecuencia, i+1)
		}
	}
	return nil
}

// aplicar recibe el estado actual (nil = no existe) y devuelve el nuevo estado.
func aplicar(actual *Cuenta, n Novedad, est *Estadisticas) (*Cuenta, error) {
	switch n.Tipo {
	case 'A':
		if actual != nil {
			return actual, ErrCuentaExistente
		}
		if n.Importe < 0 {
			return actual, ErrImporteInvalido
		}
		est.Altas++
		return &Cuenta{Numero: n.Numero, Titular: n.Titular, Saldo: n.Importe}, nil
	case 'B':
		if actual == nil {
			return nil, ErrCuentaInexistente
		}
		if actual.Saldo != 0 {
			return actual, ErrBajaConSaldo
		}
		est.Bajas++
		return nil, nil
	case 'D':
		if actual == nil {
			return nil, ErrCuentaInexistente
		}
		if n.Importe <= 0 {
			return actual, ErrImporteInvalido
		}
		actual.Saldo += n.Importe
		est.Depositos++
		return actual, nil
	case 'E':
		if actual == nil {
			return nil, ErrCuentaInexistente
		}
		if n.Importe <= 0 {
			return actual, ErrImporteInvalido
		}
		if actual.Saldo < n.Importe {
			return actual, ErrSaldoInsuficiente
		}
		actual.Saldo -= n.Importe
		est.Extracciones++
		return actual, nil
	default:
		return actual, ErrTipoInvalido
	}
}

func Procesar(maestro []Cuenta, novedades []Novedad) (Resultado, error) {
	if err := validarSecuencia(maestro, novedades); err != nil {
		return Resultado{}, err
	}
	var res Resultado
	i, j := 0, 0
	for i < len(maestro) || j < len(novedades) {
		// Clave menor entre ambos archivos (un valor "infinito" cuando uno terminó).
		var clave string
		switch {
		case i >= len(maestro):
			clave = novedades[j].Numero
		case j >= len(novedades):
			clave = maestro[i].Numero
		default:
			clave = min(maestro[i].Numero, novedades[j].Numero)
		}

		var actual *Cuenta
		if i < len(maestro) && maestro[i].Numero == clave {
			c := maestro[i]
			actual = &c
			i++
		}
		for j < len(novedades) && novedades[j].Numero == clave {
			n := novedades[j]
			nuevo, err := aplicar(actual, n, &res.Estadisticas)
			if err != nil {
				res.Rechazos = append(res.Rechazos, Rechazo{Numero: n.Numero, Tipo: n.Tipo, Err: err})
				res.Estadisticas.Rechazos++
			} else {
				actual = nuevo
			}
			j++
		}
		if actual != nil {
			res.Maestro = append(res.Maestro, *actual)
		}
	}
	return res, nil
}

func GenerarListado(r Resultado) string {
	var b strings.Builder
	var total int64
	for _, c := range r.Maestro {
		fmt.Fprintf(&b, "%-10s %-20.20s %14s\n", c.Numero, c.Titular, Importe(c.Saldo))
		total += c.Saldo
	}
	fmt.Fprintf(&b, "CUENTAS: %d\n", len(r.Maestro))
	fmt.Fprintf(&b, "SALDO TOTAL: %s\n", Importe(total))
	return b.String()
}
