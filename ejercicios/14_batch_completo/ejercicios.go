//go:build !solucion

package batch

import "io"

// Ejercicio 14.1 — ParsearMovimiento
//
// Convertí un registro de 31 caracteres (ver layout en doc.go) en un Movimiento.
// Validaciones, en este orden:
//
//	len(linea) != LargoMovimiento                          => ErrLargoInvalido
//	REGION, SUCURSAL o CUENTA en blanco                    => ErrClaveVacia
//	FECHA no son 8 dígitos o no es una fecha real          => ErrFechaInvalida
//	SIGNO no es '+' ni '-', o IMPORTE no son 11 dígitos    => ErrImporteInvalido
//
// Region, Sucursal y Cuenta se guardan sin espacios a la derecha.
// IMPORTANTE: devolvé el error TAL CUAL (return Movimiento{}, ErrFechaInvalida),
// sin envolverlo, porque su texto se graba en el archivo de rechazos.
//
// Pista para la fecha: time.Parse("20060102", fecha) devuelve error si no existe.
func ParsearMovimiento(linea string) (Movimiento, error) {
	// TODO: implementar
	return Movimiento{}, nil
}

// Ejercicio 14.2 — Lector (subrutina LEER)
//
// NuevoLector crea el lector sobre r (usá bufio.NewScanner(r)).
//
// Leer devuelve el siguiente movimiento VÁLIDO:
//   - por cada línea leída sumá 1 a l.nro (número de línea física);
//   - si la línea está en blanco, ignorala (no cuenta en Leidos);
//   - si no, sumá 1 a l.Leidos y parseala;
//   - si es inválida, agregá Rechazo{l.nro, linea, err} a l.Rechazos y seguí leyendo;
//   - si es válida, devolvé (mov, true, nil).
//
// Al llegar al fin de archivo (AT END OF FILE) devolvé (Movimiento{}, false, l.sc.Err()).
func NuevoLector(r io.Reader) *Lector {
	// TODO: implementar
	return &Lector{}
}

func (l *Lector) Leer() (Movimiento, bool, error) {
	// TODO: implementar
	return Movimiento{}, false, nil
}

// Ejercicio 14.3 — Listado paginado
//
// NuevoListado crea un listado que escribe en w.
//
// Imprimir escribe 'texto' + "\n". Antes, si corresponde, imprime el encabezado
// (lo que en Natural hacía AT TOP OF PAGE):
//   - cuando todavía no se imprimió nada (pagina == 0), o
//   - cuando lineasPorPagina > 0 y la página actual ya tiene lineasPorPagina líneas.
//
// Encabezado (incrementa la página y pone lineasEnPagina en 0):
//
//	si pagina > 1, escribir primero "\f" (salto de página, sin "\n")
//	fmt.Sprintf("%-50s PAGINA %3d\n", titulo, pagina)
//	strings.Repeat("-", 61) + "\n"
//
// Las líneas del encabezado NO cuentan en lineasEnPagina.
// Devolvé el primer error de escritura que ocurra.
//
// Paginas devuelve la cantidad de páginas impresas.
func NuevoListado(w io.Writer, titulo string, lineasPorPagina int) *Listado {
	// TODO: implementar
	return &Listado{}
}

func (l *Listado) Imprimir(texto string) error {
	// TODO: implementar
	return nil
}

func (l *Listado) Paginas() int {
	// TODO: implementar
	return 0
}

// Ejercicio 14.4 — ProcesarMovimientos (corte de control de 3 niveles)
//
// Leé 'entrada' con un Lector y escribí el listado con un Listado(listado,
// Titulo, lineasPorPagina). Formato de las líneas (cada una con Imprimir):
//
//	al empezar cada región:    fmt.Sprintf("REGION %s", region)
//	al empezar cada sucursal:  fmt.Sprintf("  SUCURSAL %s", sucursal)
//	al terminar cada cuenta:   fmt.Sprintf("    CUENTA %-6s MOVS %4d %16s", cuenta, cantidad, Importe(total))
//	al terminar cada sucursal: fmt.Sprintf("  TOTAL SUCURSAL %-3s %23s", sucursal, Importe(total))
//	al terminar cada región:   fmt.Sprintf("TOTAL REGION %-2s %28s", region, Importe(total))
//	                           y una línea vacía: ""
//	al final:                  fmt.Sprintf("TOTAL GENERAL %30s", Importe(totalGeneral))
//	                           ""
//	                           fmt.Sprintf("REGISTROS LEIDOS     %8d", leidos)
//	                           fmt.Sprintf("REGISTROS VALIDOS    %8d", validos)
//	                           fmt.Sprintf("REGISTROS RECHAZADOS %8d", rechazados)
//
// Al final, grabá en 'rechazos' una línea por cada rechazo del lector:
//
//	fmt.Fprintf(rechazos, "%06d %-20s %s\n", r.NroRegistro, r.Err.Error(), r.Linea)
//
// Control de secuencia: si un movimiento válido tiene clave (Region, Sucursal,
// Cuenta) MENOR que el movimiento válido anterior, devolvé
// (Totales{}, error que envuelva ErrFueraDeSecuencia).
//
// Devolvé los Totales (incluida la cantidad de páginas del listado).
func ProcesarMovimientos(entrada io.Reader, listado, rechazos io.Writer, lineasPorPagina int) (Totales, error) {
	// TODO: implementar
	return Totales{}, nil
}

// Ejercicio 14.5 — EjecutarBatch (el programa principal)
//
// Abrí el archivo de entrada (os.Open), creá los dos archivos de salida
// (os.Create), envolvé las salidas con bufio.NewWriter, llamá a
// ProcesarMovimientos y no te olvides de Flush() y de cerrar todo (defer).
//
// Si el archivo de entrada no existe, devolvé el error envuelto con %w
// (el test verifica errors.Is(err, fs.ErrNotExist)).
func EjecutarBatch(rutaEntrada, rutaListado, rutaRechazos string, lineasPorPagina int) (Totales, error) {
	// TODO: implementar
	return Totales{}, nil
}
