//go:build solucion

package estructuras

import (
	"fmt"
	"strings"
)

func NuevoEmpleado(legajo int, nombre, sector string, sueldo int64) (Empleado, error) {
	nombre = strings.TrimSpace(nombre)
	switch {
	case legajo <= 0:
		return Empleado{}, ErrLegajoInvalido
	case nombre == "":
		return Empleado{}, ErrNombreVacio
	case sueldo < 0:
		return Empleado{}, ErrSueldoNegativo
	}
	return Empleado{Legajo: legajo, Nombre: nombre, Sector: sector, Sueldo: sueldo}, nil
}

func (e *Empleado) Aumentar(bp int64) {
	e.Sueldo += (e.Sueldo*bp + 5000) / 10000
}

func (e Empleado) Linea() string {
	return fmt.Sprintf("%06d|%-20.20s|%-10.10s|%012d", e.Legajo, e.Nombre, e.Sector, e.Sueldo)
}

func TotalSueldos(emps []Empleado) int64 {
	var total int64
	for _, e := range emps {
		total += e.Sueldo
	}
	return total
}

func BuscarPorLegajo(emps []Empleado, legajo int) (Empleado, bool) {
	for _, e := range emps {
		if e.Legajo == legajo {
			return e, true
		}
	}
	return Empleado{}, false
}

func AumentarSector(emps []Empleado, sector string, bp int64) int {
	n := 0
	for i := range emps {
		if emps[i].Sector == sector {
			emps[i].Aumentar(bp)
			n++
		}
	}
	return n
}

func DireccionCompleta(c Cliente) string {
	d := c.Direccion
	return fmt.Sprintf("%s %d, %s", d.Calle, d.Numero, d.Localidad)
}

func Mudar(c Cliente, nueva Direccion) Cliente {
	c.Direccion = nueva
	return c
}
