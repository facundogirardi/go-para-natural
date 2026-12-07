package testspropios

// Estas son las funciones a PROBAR. Ya están implementadas y son correctas.
// Leé bien la especificación de cada una: tus tests tienen que comprobarla.

// Reportero es lo que usan tus verificaciones para informar un error.
// *testing.T lo cumple.
type Reportero interface {
	Errorf(format string, args ...any)
}

// CalcularDescuento devuelve el descuento (en centavos) de una compra.
//
//   - Si importe <= 0, el descuento es 0.
//   - Porcentaje por categoría: "ORO" 15%, "PLATA" 10%, "BRONCE" 5%,
//     cualquier otra categoría (o vacía) 0%. Las categorías van en mayúsculas.
//   - Si importe >= 1.000.000 centavos (10.000,00) se suma un 5% ADICIONAL,
//     tenga o no categoría.
//   - Se redondea una sola vez, la mitad hacia arriba:
//     descuento = (importe * puntosBasicos + 5000) / 10000
func CalcularDescuento(importe int64, categoria string) int64 {
	if importe <= 0 {
		return 0
	}
	var bp int64
	switch categoria {
	case "ORO":
		bp = 1500
	case "PLATA":
		bp = 1000
	case "BRONCE":
		bp = 500
	}
	if importe >= 1000000 {
		bp += 500
	}
	return (importe*bp + 5000) / 10000
}

// ValidarCUIT informa si un CUIT es válido.
//
//   - Se acepta con 11 dígitos ("20123456786") o con guiones en las posiciones
//     exactas "XX-XXXXXXXX-X" ("20-12345678-6"). Otro formato es inválido.
//   - Dígito verificador: se multiplican los 10 primeros dígitos por
//     5 4 3 2 7 6 5 4 3 2 y se suman. dv = 11 - (suma % 11).
//     Si dv == 11, el verificador es 0. Si dv == 10, el CUIT es inválido.
//   - El CUIT es válido si el último dígito es igual a dv.
//
// Ejemplos válidos: "20123456786", "20-12345678-6", "30500010912", "23000000000".
func ValidarCUIT(cuit string) bool {
	if len(cuit) == 13 && cuit[2] == '-' && cuit[11] == '-' {
		cuit = cuit[:2] + cuit[3:11] + cuit[12:]
	}
	if len(cuit) != 11 {
		return false
	}
	for i := 0; i < len(cuit); i++ {
		if cuit[i] < '0' || cuit[i] > '9' {
			return false
		}
	}
	pesos := [10]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}
	suma := 0
	for i, p := range pesos {
		suma += int(cuit[i]-'0') * p
	}
	dv := 11 - suma%11
	if dv == 11 {
		dv = 0
	}
	if dv == 10 {
		return false
	}
	return dv == int(cuit[10]-'0')
}

// ClasificarRiesgo clasifica a un deudor.
//
//   - Si saldo <= 0: "SIN DEUDA" (sin importar los días de atraso).
//   - Si no, según los días de atraso:
//     0 a 30  => "NORMAL"
//     31 a 90 => "SEGUIMIENTO"
//     más de 90 => "MOROSO"
func ClasificarRiesgo(saldo int64, diasAtraso int) string {
	if saldo <= 0 {
		return "SIN DEUDA"
	}
	switch {
	case diasAtraso <= 30:
		return "NORMAL"
	case diasAtraso <= 90:
		return "SEGUIMIENTO"
	default:
		return "MOROSO"
	}
}
