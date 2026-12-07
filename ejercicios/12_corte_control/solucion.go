//go:build solucion

package cortecontrol

import (
	"fmt"
	"strings"
)

func CorteControl(movs []Movimiento) (Reporte, error) {
	// Control de secuencia previo.
	for i := 1; i < len(movs); i++ {
		ant, act := movs[i-1], movs[i]
		if act.Sucursal < ant.Sucursal || (act.Sucursal == ant.Sucursal && act.Cuenta < ant.Cuenta) {
			return Reporte{}, fmt.Errorf("%w: registro %d", ErrFueraDeSecuencia, i+1)
		}
	}

	var rep Reporte
	i := 0
	for i < len(movs) {
		suc := TotalSucursal{Sucursal: movs[i].Sucursal}
		for i < len(movs) && movs[i].Sucursal == suc.Sucursal {
			cta := TotalCuenta{Cuenta: movs[i].Cuenta}
			for i < len(movs) && movs[i].Sucursal == suc.Sucursal && movs[i].Cuenta == cta.Cuenta {
				cta.Cantidad++
				cta.Total += movs[i].Importe
				i++
			}
			// corte de cuenta
			suc.Cuentas = append(suc.Cuentas, cta)
			suc.Total += cta.Total
		}
		// corte de sucursal
		rep.Sucursales = append(rep.Sucursales, suc)
		rep.TotalGeneral += suc.Total
	}
	return rep, nil
}

func ImprimirReporte(r Reporte) string {
	var b strings.Builder
	for _, s := range r.Sucursales {
		fmt.Fprintf(&b, "SUCURSAL %s\n", s.Sucursal)
		for _, c := range s.Cuentas {
			fmt.Fprintf(&b, "  CUENTA %-8s MOVS %3d TOTAL %14s\n", c.Cuenta, c.Cantidad, Importe(c.Total))
		}
		fmt.Fprintf(&b, "  TOTAL SUCURSAL %s %14s\n", s.Sucursal, Importe(s.Total))
	}
	fmt.Fprintf(&b, "TOTAL GENERAL %14s\n", Importe(r.TotalGeneral))
	return b.String()
}

func Aparear(maestro []RegMaestro, novedades []Novedad) ([]RegMaestro, []string) {
	var nuevo []RegMaestro
	var errores []string
	i, j := 0, 0
	for i < len(maestro) || j < len(novedades) {
		switch {
		case j >= len(novedades) || (i < len(maestro) && maestro[i].Clave < novedades[j].Clave):
			// Maestro sin novedad: se copia.
			nuevo = append(nuevo, maestro[i])
			i++
		case i >= len(maestro) || maestro[i].Clave > novedades[j].Clave:
			// Novedad sin maestro.
			n := novedades[j]
			switch n.Tipo {
			case 'A':
				nuevo = append(nuevo, RegMaestro{Clave: n.Clave, Saldo: n.Saldo})
			case 'B':
				errores = append(errores, "BAJA INEXISTENTE "+n.Clave)
			case 'M':
				errores = append(errores, "MODIFICACION INEXISTENTE "+n.Clave)
			default:
				errores = append(errores, "TIPO INVALIDO "+n.Clave)
			}
			j++
		default:
			// Claves iguales.
			m, n := maestro[i], novedades[j]
			switch n.Tipo {
			case 'A':
				errores = append(errores, "ALTA EXISTENTE "+n.Clave)
				nuevo = append(nuevo, m)
			case 'B':
				// no se copia
			case 'M':
				m.Saldo = n.Saldo
				nuevo = append(nuevo, m)
			default:
				errores = append(errores, "TIPO INVALIDO "+n.Clave)
				nuevo = append(nuevo, m)
			}
			i++
			j++
		}
	}
	return nuevo, errores
}
