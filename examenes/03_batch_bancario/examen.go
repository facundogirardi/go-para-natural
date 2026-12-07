//go:build !solucion

package batchbancario

// Leé ENUNCIADO.md antes de empezar.
//
// Sugerencia de diseño (no obligatoria):
//
//	- una función que valide la secuencia de cada entrada;
//	- una función aplicar(actual *Cuenta, n Novedad) (*Cuenta, error) que reciba
//	  el estado actual de la cuenta (nil si no existe) y devuelva el nuevo estado;
//	- el bucle de apareo: tomar la menor clave entre maestro[i] y novedades[j],
//	  cargar la cuenta del maestro si coincide, aplicar TODAS las novedades de esa
//	  clave, y grabar la cuenta si al final sigue existiendo.

// Procesar aplica las novedades al maestro.
func Procesar(maestro []Cuenta, novedades []Novedad) (Resultado, error) {
	// TODO: implementar
	return Resultado{}, nil
}

// GenerarListado arma el listado del nuevo maestro.
func GenerarListado(r Resultado) string {
	// TODO: implementar
	return ""
}
