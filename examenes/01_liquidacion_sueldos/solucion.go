//go:build solucion

package sueldos

func Redondear(num, den int64) int64 {
	return (2*num + den) / (2 * den)
}

func BasicoCategoria(cat string) (int64, error) {
	switch cat {
	case "A":
		return 80000000, nil
	case "B":
		return 60000000, nil
	case "C":
		return 45000000, nil
	default:
		return 0, ErrCategoriaInvalida
	}
}

func Liquidar(e Empleado) (Recibo, error) {
	if e.Legajo <= 0 {
		return Recibo{}, ErrLegajoInvalido
	}
	if e.Antiguedad < 0 || e.HorasExtra < 0 {
		return Recibo{}, ErrDatoNegativo
	}
	basico, err := BasicoCategoria(e.Categoria)
	if err != nil {
		return Recibo{}, err
	}

	r := Recibo{Legajo: e.Legajo, Categoria: e.Categoria, Basico: basico}
	r.Antiguedad = Redondear(basico*int64(e.Antiguedad), 100)
	r.HorasExtra = Redondear(basico*int64(e.HorasExtra)*150, 200*100)
	if e.Presentismo {
		r.Presentismo = Redondear((basico+r.Antiguedad)*833, 10000)
	}
	r.Bruto = r.Basico + r.Antiguedad + r.HorasExtra + r.Presentismo
	r.Jubilacion = Redondear(r.Bruto*11, 100)
	r.ObraSocial = Redondear(r.Bruto*3, 100)
	r.Ley19032 = Redondear(r.Bruto*3, 100)
	r.Neto = r.Bruto - r.Jubilacion - r.ObraSocial - r.Ley19032
	return r, nil
}

func LiquidarNomina(emps []Empleado) ([]Recibo, []int) {
	var recibos []Recibo
	var rechazados []int
	for _, e := range emps {
		r, err := Liquidar(e)
		if err != nil {
			rechazados = append(rechazados, e.Legajo)
			continue
		}
		recibos = append(recibos, r)
	}
	return recibos, rechazados
}

func TotalNetoPorCategoria(recibos []Recibo) map[string]int64 {
	tot := make(map[string]int64)
	for _, r := range recibos {
		tot[r.Categoria] += r.Neto
	}
	return tot
}
