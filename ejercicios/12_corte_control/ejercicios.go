//go:build !solucion

package cortecontrol

// Ejercicio 12.1 — CorteControl
//
// Recorré los movimientos (ordenados por Sucursal y luego Cuenta) y armá el
// Reporte con los subtotales por cuenta, por sucursal y el total general.
// Es lo que en Natural harías con AT BREAK OF #CUENTA / AT BREAK OF #SUCURSAL
// y SUM(): acá lo programás vos (ver doc.go).
//
// Si encontrás un movimiento fuera de secuencia (su Sucursal es menor que la
// anterior, o es la misma Sucursal y la Cuenta es menor que la anterior),
// devolvé (Reporte{}, error) envolviendo ErrFueraDeSecuencia, por ejemplo:
//
//	fmt.Errorf("%w: registro %d", ErrFueraDeSecuencia, i+1)
//
// Sin movimientos => (Reporte{}, nil).
//
// Recomendación: escribilo con el esquema de bucles anidados del doc.go.
// Es el ejercicio más importante del curso para un programador batch.
func CorteControl(movs []Movimiento) (Reporte, error) {
	// TODO: implementar
	return Reporte{}, nil
}

// Ejercicio 12.2 — ImprimirReporte
//
// Generá el listado como texto. Por cada sucursal:
//
//	fmt.Sprintf("SUCURSAL %s\n", sucursal)
//	por cada cuenta:
//	  fmt.Sprintf("  CUENTA %-8s MOVS %3d TOTAL %14s\n", cuenta, cantidad, Importe(total))
//	fmt.Sprintf("  TOTAL SUCURSAL %s %14s\n", sucursal, Importe(total))
//
// Y al final:
//
//	fmt.Sprintf("TOTAL GENERAL %14s\n", Importe(totalGeneral))
//
// Importe() ya está implementada en tipos.go.
// Usá un strings.Builder para ir armando el texto.
func ImprimirReporte(r Reporte) string {
	// TODO: implementar
	return ""
}

// Ejercicio 12.3 — Aparear (actualización de maestro)
//
// Generá el nuevo maestro aplicando las novedades. Ambos están ordenados por
// Clave y hay a lo sumo una novedad por clave.
//
//	Novedad 'A' sobre clave inexistente => se agrega {Clave, Saldo}
//	Novedad 'A' sobre clave existente   => error "ALTA EXISTENTE <clave>"   (el maestro queda igual)
//	Novedad 'B' sobre clave existente   => se elimina
//	Novedad 'B' sobre clave inexistente => error "BAJA INEXISTENTE <clave>"
//	Novedad 'M' sobre clave existente   => se reemplaza el Saldo
//	Novedad 'M' sobre clave inexistente => error "MODIFICACION INEXISTENTE <clave>"
//	Otro tipo                           => error "TIPO INVALIDO <clave>"   (el maestro, si existe, queda igual)
//
// Devolvé el nuevo maestro (ordenado) y la lista de errores en el orden en
// que se encontraron.
//
// Hacelo con el algoritmo de apareo (dos índices), NO cargando todo en un map.
func Aparear(maestro []RegMaestro, novedades []Novedad) ([]RegMaestro, []string) {
	// TODO: implementar
	return nil, nil
}
