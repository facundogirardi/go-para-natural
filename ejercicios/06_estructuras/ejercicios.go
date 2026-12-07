//go:build !solucion

package estructuras

// Ejercicio 6.1 — NuevoEmpleado (constructor con validación)
//
// Creá y devolvé un Empleado validando:
//   - legajo > 0                       si no: ErrLegajoInvalido
//   - nombre no vacío (tras TrimSpace) si no: ErrNombreVacio
//   - sueldo >= 0                      si no: ErrSueldoNegativo
//
// El nombre se guarda sin espacios sobrantes. Si hay error devolvé
// (Empleado{}, err).
func NuevoEmpleado(legajo int, nombre, sector string, sueldo int64) (Empleado, error) {
	// TODO: implementar
	return Empleado{}, nil
}

// Ejercicio 6.2 — Aumentar (método con receptor puntero)
//
// Aumenta el sueldo del empleado en 'bp' puntos básicos (10% = 1000),
// redondeando la mitad hacia arriba: aumento = (sueldo*bp + 5000) / 10000.
// Como modifica el empleado, el receptor es *Empleado.
func (e *Empleado) Aumentar(bp int64) {
	// TODO: implementar
}

// Ejercicio 6.3 — Linea (método con receptor por valor)
//
// Devolvé una línea de ancho fijo, como un registro de salida:
//
//	legajo: 6 dígitos con ceros
//	"|"
//	nombre: 20 caracteres, alineado a la izquierda, truncado si es más largo
//	"|"
//	sector: 10 caracteres, igual que nombre
//	"|"
//	sueldo: 12 dígitos con ceros
//
// Ejemplo: "000042|JUAN PEREZ          |VENTAS    |000015000000"
//
// Pista: fmt.Sprintf("%06d|%-20.20s|...") — el ".20" trunca, el "-" alinea a la izquierda.
func (e Empleado) Linea() string {
	// TODO: implementar
	return ""
}

// Ejercicio 6.4 — TotalSueldos
func TotalSueldos(emps []Empleado) int64 {
	// TODO: implementar
	return 0
}

// Ejercicio 6.5 — BuscarPorLegajo
//
// Devolvé (empleado, true) si existe, o (Empleado{}, false).
func BuscarPorLegajo(emps []Empleado, legajo int) (Empleado, bool) {
	// TODO: implementar
	return Empleado{}, false
}

// Ejercicio 6.6 — AumentarSector
//
// Aplicá Aumentar(bp) a todos los empleados del sector indicado, MODIFICANDO
// el slice recibido. Devolvé cuántos empleados se aumentaron.
// ¡Cuidado con la trampa del range! (ver doc.go)
func AumentarSector(emps []Empleado, sector string, bp int64) int {
	// TODO: implementar
	return 0
}

// Ejercicio 6.7 — DireccionCompleta (struct anidado)
//
//	Cliente{Nombre: "ACME", Direccion: Direccion{"Av. Corrientes", 1234, "CABA"}}
//	=> "Av. Corrientes 1234, CABA"
func DireccionCompleta(c Cliente) string {
	// TODO: implementar
	return ""
}

// Ejercicio 6.8 — Mudar
//
// Devolvé una COPIA del cliente con la nueva dirección. El cliente original
// no debe cambiar. (Los structs en Go se copian al asignarlos o pasarlos.)
func Mudar(c Cliente, nueva Direccion) Cliente {
	// TODO: implementar
	return Cliente{}
}
