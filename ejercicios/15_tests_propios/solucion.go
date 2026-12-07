//go:build solucion

package testspropios

func VerificarCalcularDescuento(t Reportero, f func(importe int64, categoria string) int64) {
	casos := []struct {
		nombre    string
		importe   int64
		categoria string
		want      int64
	}{
		{"oro", 10000, "ORO", 1500},
		{"plata", 10000, "PLATA", 1000},
		{"bronce", 10000, "BRONCE", 500},
		{"sin categoría", 10000, "", 0},
		{"categoría desconocida", 10000, "DIAMANTE", 0},
		{"minúsculas no son categoría", 10000, "oro", 0},
		{"redondeo hacia arriba", 1010, "ORO", 152}, // 151,5
		{"redondeo hacia abajo", 1003, "ORO", 150},  // 150,45
		{"justo debajo del adicional", 999999, "PLATA", 100000},
		{"borde exacto del adicional", 1000000, "PLATA", 150000},
		{"adicional sin categoría", 1000000, "", 50000},
		{"adicional oro", 2000000, "ORO", 400000},
		{"importe cero", 0, "ORO", 0},
		{"importe negativo", -10000, "ORO", 0},
	}
	for _, c := range casos {
		if got := f(c.importe, c.categoria); got != c.want {
			t.Errorf("%s: CalcularDescuento(%d, %q) = %d; se esperaba %d", c.nombre, c.importe, c.categoria, got, c.want)
		}
	}
}

func VerificarValidarCUIT(t Reportero, f func(cuit string) bool) {
	casos := []struct {
		cuit string
		want bool
	}{
		{"20123456786", true},
		{"20-12345678-6", true},
		{"30500010912", true},
		{"23000000000", true}, // dv 11 -> 0
		{"20123456785", false},
		{"20-12345678-5", false},
		{"201-2345678-6", false},
		{"2012345678-6", false},
		{"20-123456786", false},
		{"2012345678", false},
		{"201234567860", false},
		{"2012345678A", false},
		{"", false},
		{"20010000000", false}, // suma 12 -> dv 10 -> inválido siempre
	}
	for _, c := range casos {
		if got := f(c.cuit); got != c.want {
			t.Errorf("ValidarCUIT(%q) = %v; se esperaba %v", c.cuit, got, c.want)
		}
	}
}

func VerificarClasificarRiesgo(t Reportero, f func(saldo int64, diasAtraso int) string) {
	casos := []struct {
		saldo int64
		dias  int
		want  string
	}{
		{0, 200, "SIN DEUDA"},
		{-100, 200, "SIN DEUDA"},
		{1, 0, "NORMAL"},
		{1, 30, "NORMAL"},
		{1, 31, "SEGUIMIENTO"},
		{1, 60, "SEGUIMIENTO"},
		{1, 90, "SEGUIMIENTO"},
		{1, 91, "MOROSO"},
		{500000, 365, "MOROSO"},
	}
	for _, c := range casos {
		if got := f(c.saldo, c.dias); got != c.want {
			t.Errorf("ClasificarRiesgo(%d, %d) = %q; se esperaba %q", c.saldo, c.dias, got, c.want)
		}
	}
}
