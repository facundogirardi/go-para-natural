//go:build !solucion

package programa

import "io"

// Ejercicio 19.1 — ParsearParametros
//
// Interpretá los argumentos con un flag.FlagSet (ver doc.go):
//
//	-entrada <archivo>   obligatorio
//	-salida <archivo>    obligatorio
//	-formato csv|json    opcional, por defecto "csv"
//	-solo-activos        opcional (bool), por defecto false
//
// Errores (todos deben envolver ErrParametros, ej: fmt.Errorf("%w: falta -entrada", ErrParametros)):
//   - un flag desconocido o mal escrito (lo informa fs.Parse)
//   - falta -entrada o -salida
//   - formato distinto de "csv" o "json"
//   - sobran argumentos sueltos (fs.NArg() > 0)
//
// Con error devolvé Parametros{}.
func ParsearParametros(args []string) (Parametros, error) {
	// TODO: implementar
	return Parametros{}, nil
}

// Ejercicio 19.2 — Ejecutar (el programa completo)
//
//  1. ParsearParametros. Si falla: escribí en stderr "ERROR: <mensaje del error>\n"
//     y devolvé RCParametros.
//  2. Abrí la entrada. Si falla: "ERROR: <mensaje>\n" en stderr, RCErrorArchivo.
//  3. Leé línea por línea con ParsearRegistro (ignorá líneas vacías). Los inválidos
//     se cuentan como rechazados y por cada uno escribí en stderr:
//     fmt.Fprintf(stderr, "RECHAZADO linea %d: %v\n", nroLinea, err)
//     Si SoloActivos, los clientes inactivos no se graban (y no son rechazos).
//  4. Creá la salida (si falla: RCErrorArchivo) y grabá:
//     - csv:  EncabezadoCSV y una LineaCSV por cliente, cada una con "\n"
//     - json: el array con json.NewEncoder + SetIndent("", "  "); sin clientes => "[]\n"
//  5. Escribí en stdout:
//     fmt.Fprintf(stdout, "LEIDOS %d GRABADOS %d RECHAZADOS %d\n", leidos, grabados, rechazados)
//     (leidos = líneas no vacías)
//  6. Devolvé RCAdvertencia si hubo rechazados, si no RCOk.
func Ejecutar(args []string, stdout, stderr io.Writer) int {
	// TODO: implementar
	return -1
}
