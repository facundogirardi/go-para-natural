package testspropios

import (
	"fmt"
	"strings"
	"testing"
)

// grabador cuenta los errores que reporta una verificación.
type grabador struct {
	errores []string
}

func (g *grabador) Errorf(format string, args ...any) {
	g.errores = append(g.errores, fmt.Sprintf(format, args...))
}

// ejecutar corre la verificación; si el mutante provoca un panic, cuenta como detectado.
func ejecutar(verificar func(Reportero)) (g *grabador) {
	g = &grabador{}
	defer func() {
		if r := recover(); r != nil {
			g.errores = append(g.errores, fmt.Sprint("panic: ", r))
		}
	}()
	verificar(g)
	return g
}

type mutante[F any] struct {
	pista string
	f     F
}

func probarMutantes[F any](t *testing.T, nombre string, verificar func(Reportero, F), correcta F, mutantes []mutante[F]) {
	t.Helper()
	g := ejecutar(func(r Reportero) { verificar(r, correcta) })
	if len(g.errores) > 0 {
		t.Errorf("tu verificación reporta errores con la función CORRECTA (¿un caso esperado mal calculado?):\n  %s",
			strings.Join(g.errores, "\n  "))
		return
	}
	vivos := 0
	for _, m := range mutantes {
		if g := ejecutar(func(r Reportero) { verificar(r, m.f) }); len(g.errores) == 0 {
			vivos++
			t.Errorf("mutante NO detectado: %s", m.pista)
		}
	}
	if vivos == 0 {
		t.Logf("%s: tu verificación detectó los %d mutantes", nombre, len(mutantes))
	}
}

// ---------- mutantes de CalcularDescuento ----------

func descuentoMut(bpOro, bpPlata, bpBronce, adicional, limite int64, mayorEstricto, trunca, adicionalSoloConCategoria, sinControlNegativo bool) func(int64, string) int64 {
	return func(importe int64, categoria string) int64 {
		if importe <= 0 && !sinControlNegativo {
			return 0
		}
		var bp int64
		switch categoria {
		case "ORO":
			bp = bpOro
		case "PLATA":
			bp = bpPlata
		case "BRONCE":
			bp = bpBronce
		}
		aplica := importe >= limite
		if mayorEstricto {
			aplica = importe > limite
		}
		if aplica && (!adicionalSoloConCategoria || bp > 0) {
			bp += adicional
		}
		if trunca {
			return importe * bp / 10000
		}
		return (importe*bp + 5000) / 10000
	}
}

func TestVerificarCalcularDescuento(t *testing.T) {
	probarMutantes(t, "CalcularDescuento", VerificarCalcularDescuento, CalcularDescuento, []mutante[func(int64, string) int64]{
		{"ORO calcula 10% en vez de 15%", descuentoMut(1000, 1000, 500, 500, 1000000, false, false, false, false)},
		{"PLATA calcula 5%", descuentoMut(1500, 500, 500, 500, 1000000, false, false, false, false)},
		{"BRONCE no tiene descuento", descuentoMut(1500, 1000, 0, 500, 1000000, false, false, false, false)},
		{"no aplica el 5% adicional", descuentoMut(1500, 1000, 500, 0, 1000000, false, false, false, false)},
		{"el adicional usa > en vez de >= (probá el importe exacto del límite)", descuentoMut(1500, 1000, 500, 500, 1000000, true, false, false, false)},
		{"el adicional empieza en 100.000 centavos", descuentoMut(1500, 1000, 500, 500, 100000, false, false, false, false)},
		{"trunca en vez de redondear (probá un caso con ,5)", descuentoMut(1500, 1000, 500, 500, 1000000, false, true, false, false)},
		{"sin categoría no recibe el adicional", descuentoMut(1500, 1000, 500, 500, 1000000, false, false, true, false)},
		{"no controla importes negativos", descuentoMut(1500, 1000, 500, 500, 1000000, false, false, false, true)},
		{"acepta categorías en minúsculas", func(i int64, c string) int64 { return CalcularDescuento(i, strings.ToUpper(c)) }},
	})
}

// ---------- mutantes de ValidarCUIT ----------

func cuitMut(sinGuiones, guionesEnCualquierLado, sinVerificador, dv11NoEsCero, dv10EsCero, sinControlLargo bool) func(string) bool {
	return func(cuit string) bool {
		switch {
		case guionesEnCualquierLado:
			cuit = strings.ReplaceAll(cuit, "-", "")
		case !sinGuiones && len(cuit) == 13 && cuit[2] == '-' && cuit[11] == '-':
			cuit = cuit[:2] + cuit[3:11] + cuit[12:]
		}
		if sinControlLargo {
			if len(cuit) < 11 {
				return false
			}
			cuit = cuit[:11]
		}
		if len(cuit) != 11 {
			return false
		}
		for i := 0; i < len(cuit); i++ {
			if cuit[i] < '0' || cuit[i] > '9' {
				return false
			}
		}
		if sinVerificador {
			return true
		}
		pesos := [10]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}
		suma := 0
		for i, p := range pesos {
			suma += int(cuit[i]-'0') * p
		}
		dv := 11 - suma%11
		if dv == 11 && !dv11NoEsCero {
			dv = 0
		}
		if dv == 10 {
			if !dv10EsCero {
				return false
			}
			dv = 0
		}
		return dv == int(cuit[10]-'0')
	}
}

func TestVerificarValidarCUIT(t *testing.T) {
	probarMutantes(t, "ValidarCUIT", VerificarValidarCUIT, ValidarCUIT, []mutante[func(string) bool]{
		{"no acepta el formato con guiones", cuitMut(true, false, false, false, false, false)},
		{"acepta guiones en cualquier posición", cuitMut(false, true, false, false, false, false)},
		{"no controla el dígito verificador", cuitMut(false, false, true, false, false, false)},
		{"cuando dv da 11 no lo convierte en 0 (buscá un CUIT con verificador 0)", cuitMut(false, false, false, true, false, false)},
		{"cuando dv da 10 lo toma como 0 (buscá un CUIT cuya suma % 11 sea 1)", cuitMut(false, false, false, false, true, false)},
		{"acepta CUITs de más de 11 dígitos", cuitMut(false, false, false, false, false, true)},
		{"acepta letras", func(c string) bool {
			return ValidarCUIT(c) || (len(c) == 11 && strings.ContainsAny(c, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"))
		}},
	})
}

// ---------- mutantes de ClasificarRiesgo ----------

func riesgoMut(limNormal, limSeguimiento int, saldoCeroEsDeuda, ignoraSaldo bool) func(int64, int) string {
	return func(saldo int64, dias int) string {
		if !ignoraSaldo && (saldo < 0 || (saldo == 0 && !saldoCeroEsDeuda)) {
			return "SIN DEUDA"
		}
		switch {
		case dias <= limNormal:
			return "NORMAL"
		case dias <= limSeguimiento:
			return "SEGUIMIENTO"
		default:
			return "MOROSO"
		}
	}
}

func TestVerificarClasificarRiesgo(t *testing.T) {
	probarMutantes(t, "ClasificarRiesgo", VerificarClasificarRiesgo, ClasificarRiesgo, []mutante[func(int64, int) string]{
		{"NORMAL llega sólo hasta 29 días (probá 30)", riesgoMut(29, 90, false, false)},
		{"NORMAL llega hasta 31 días (probá 31)", riesgoMut(31, 90, false, false)},
		{"SEGUIMIENTO llega sólo hasta 89 días (probá 90)", riesgoMut(30, 89, false, false)},
		{"SEGUIMIENTO llega hasta 91 días (probá 91)", riesgoMut(30, 91, false, false)},
		{"saldo 0 se considera deuda", riesgoMut(30, 90, true, false)},
		{"ignora el saldo (probá saldo negativo con mucho atraso)", riesgoMut(30, 90, false, true)},
		{"MOROSO desde 61 días", riesgoMut(30, 60, false, false)},
	})
}
