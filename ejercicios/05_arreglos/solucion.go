//go:build solucion

package arreglos

func Sumar(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func Maximo(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	max := nums[0]
	for _, n := range nums[1:] {
		if n > max {
			max = n
		}
	}
	return max, true
}

func Promedio(nums []int) float64 {
	if len(nums) == 0 {
		return 0
	}
	return float64(Sumar(nums)) / float64(len(nums))
}

func Buscar(nums []int, x int) int {
	for i, n := range nums {
		if n == x {
			return i
		}
	}
	return -1
}

func BusquedaBinaria(nums []int, x int) int {
	bajo, alto := 0, len(nums)-1
	for bajo <= alto {
		medio := (bajo + alto) / 2
		switch {
		case nums[medio] == x:
			return medio
		case nums[medio] < x:
			bajo = medio + 1
		default:
			alto = medio - 1
		}
	}
	return -1
}

func Invertir(nums []int) []int {
	res := make([]int, len(nums))
	for i, n := range nums {
		res[len(nums)-1-i] = n
	}
	return res
}

func FiltrarMayores(nums []int, limite int) []int {
	var res []int
	for _, n := range nums {
		if n > limite {
			res = append(res, n)
		}
	}
	return res
}

func AcumularPorMes(meses []int, importes []int64) [12]int64 {
	var tabla [12]int64
	for i, mes := range meses {
		if mes >= 1 && mes <= 12 {
			tabla[mes-1] += importes[i]
		}
	}
	return tabla
}

func SumarColumnas(m [][]int) []int {
	if len(m) == 0 {
		return nil
	}
	res := make([]int, len(m[0]))
	for _, fila := range m {
		for j, v := range fila {
			res[j] += v
		}
	}
	return res
}

func EliminarDuplicadosOrdenado(nums []int) []int {
	var res []int
	for i, n := range nums {
		if i == 0 || n != nums[i-1] {
			res = append(res, n)
		}
	}
	return res
}
