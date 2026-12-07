//go:build solucion

package mapas

import (
	"sort"
	"strings"
)

func DescripcionProvincia(codigo string) (string, bool) {
	desc, ok := provincias[codigo]
	if !ok {
		return "CODIGO INEXISTENTE", false
	}
	return desc, true
}

func TotalPorSucursal(ventas []Venta) map[string]int64 {
	totales := make(map[string]int64)
	for _, v := range ventas {
		totales[v.Sucursal] += v.Importe
	}
	return totales
}

func ClavesOrdenadas(m map[string]int64) []string {
	claves := make([]string, 0, len(m))
	for k := range m {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	return claves
}

func ProductoMasVendido(ventas []Venta) (string, bool) {
	if len(ventas) == 0 {
		return "", false
	}
	totales := make(map[string]int64)
	for _, v := range ventas {
		totales[v.Producto] += v.Importe
	}
	mejor := ""
	var max int64
	for _, p := range ClavesOrdenadas(totales) { // orden alfabético resuelve el empate
		if mejor == "" || totales[p] > max {
			mejor, max = p, totales[p]
		}
	}
	return mejor, true
}

func ContarPalabras(texto string) map[string]int {
	conteo := make(map[string]int)
	for _, p := range strings.Fields(strings.ToLower(texto)) {
		p = strings.Trim(p, ".,;:!?")
		if p != "" {
			conteo[p]++
		}
	}
	return conteo
}

func Unicos(xs []string) []string {
	visto := make(map[string]bool)
	var res []string
	for _, x := range xs {
		if !visto[x] {
			visto[x] = true
			res = append(res, x)
		}
	}
	return res
}

func InvertirMapa(m map[string]string) map[string]string {
	inv := make(map[string]string, len(m))
	for k, v := range m {
		inv[v] = k
	}
	return inv
}

func AgruparPorSucursal(ventas []Venta) map[string][]string {
	grupos := make(map[string][]string)
	for _, v := range ventas {
		grupos[v.Sucursal] = append(grupos[v.Sucursal], v.Producto)
	}
	return grupos
}
