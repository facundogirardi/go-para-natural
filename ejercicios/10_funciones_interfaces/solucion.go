//go:build solucion

package funciones

import (
	"fmt"
	"strings"
)

func Aplicar(nums []int, f func(int) int) []int {
	res := make([]int, len(nums))
	for i, n := range nums {
		res[i] = f(n)
	}
	return res
}

func Filtrar(nums []int, pred func(int) bool) []int {
	var res []int
	for _, n := range nums {
		if pred(n) {
			res = append(res, n)
		}
	}
	return res
}

func Reducir(nums []int, inicial int, f func(acum, x int) int) int {
	acum := inicial
	for _, n := range nums {
		acum = f(acum, n)
	}
	return acum
}

func NuevoContador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func NuevoNumerador(prefijo string) func() string {
	siguiente := NuevoContador()
	return func() string {
		return fmt.Sprintf("%s-%08d", prefijo, siguiente())
	}
}

func redondear(valor int64) int64 {
	return (valor + 5000) / 10000
}

func (i IVA) Nombre() string { return "IVA" }

func (i IVA) Calcular(base int64) int64 {
	return redondear(base * i.TasaBP)
}

func (t TasaFija) Nombre() string { return "TASA FIJA" }

func (t TasaFija) Calcular(base int64) int64 { return t.Monto }

func (e Escalonado) Nombre() string { return "ESCALONADO" }

func (e Escalonado) Calcular(base int64) int64 {
	var acum, desde int64
	for _, tr := range e.Tramos {
		if base <= desde {
			break
		}
		hasta := tr.Hasta
		if hasta == 0 || hasta > base {
			hasta = base
		}
		acum += (hasta - desde) * tr.TasaBP
		desde = hasta
	}
	return redondear(acum)
}

func TotalImpuestos(base int64, impuestos []Impuesto) int64 {
	var total int64
	for _, imp := range impuestos {
		total += imp.Calcular(base)
	}
	return total
}

func Detalle(base int64, impuestos []Impuesto) string {
	lineas := make([]string, 0, len(impuestos))
	for _, imp := range impuestos {
		lineas = append(lineas, fmt.Sprintf("%-12s %10d", imp.Nombre(), imp.Calcular(base)))
	}
	return strings.Join(lineas, "\n")
}
