//go:build solucion

package ordenamiento

import (
	"cmp"
	"slices"
)

func OrdenarBurbuja(nums []int) {
	for i := 0; i < len(nums)-1; i++ {
		huboCambio := false
		for j := 0; j < len(nums)-1-i; j++ {
			if nums[j] > nums[j+1] {
				nums[j], nums[j+1] = nums[j+1], nums[j]
				huboCambio = true
			}
		}
		if !huboCambio {
			return
		}
	}
}

func EstaOrdenado(nums []int) bool {
	for i := 1; i < len(nums); i++ {
		if nums[i] < nums[i-1] {
			return false
		}
	}
	return true
}

func OrdenarAlumnos(alumnos []Alumno) {
	slices.SortFunc(alumnos, func(a, b Alumno) int {
		if c := cmp.Compare(a.Curso, b.Curso); c != 0 {
			return c
		}
		if c := cmp.Compare(b.Promedio, a.Promedio); c != 0 {
			return c
		}
		return cmp.Compare(a.Nombre, b.Nombre)
	})
}

func Mezclar(a, b []int) []int {
	res := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	res = append(res, a[i:]...)
	res = append(res, b[j:]...)
	return res
}

func TopN(alumnos []Alumno, n int) []Alumno {
	copia := slices.Clone(alumnos)
	slices.SortFunc(copia, func(a, b Alumno) int {
		if c := cmp.Compare(b.Promedio, a.Promedio); c != 0 {
			return c
		}
		return cmp.Compare(a.Nombre, b.Nombre)
	})
	if n < len(copia) {
		copia = copia[:n]
	}
	return copia
}

func Mediana(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	s := slices.Clone(nums)
	slices.Sort(s)
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m]) / 2
}
