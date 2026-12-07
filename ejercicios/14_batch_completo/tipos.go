package batch

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

// LargoMovimiento es el largo fijo del registro de entrada.
const LargoMovimiento = 31

// Titulo es el título que va en el encabezado de cada página del listado.
const Titulo = "MOVIMIENTOS POR REGION, SUCURSAL Y CUENTA"

// Movimiento es un registro válido del archivo de entrada.
type Movimiento struct {
	Region   string
	Sucursal string
	Cuenta   string
	Fecha    string // AAAAMMDD
	Importe  int64  // centavos
}

// Rechazo es un registro inválido, con su número de línea en el archivo.
type Rechazo struct {
	NroRegistro int
	Linea       string
	Err         error
}

// Lector lee el archivo de movimientos devolviendo sólo los válidos
// (es la subrutina LEER del programa).
type Lector struct {
	sc       *bufio.Scanner
	nro      int       // número de línea física leída (cuenta también las vacías)
	Leidos   int       // registros leídos (sin contar líneas vacías)
	Rechazos []Rechazo // registros inválidos en el orden en que aparecieron
}

// Listado escribe líneas en w agregando encabezado y salto de página.
type Listado struct {
	w               io.Writer
	titulo          string
	lineasPorPagina int // líneas de detalle por página; <= 0 = sin cortes de página
	pagina          int // página actual (0 = todavía no se imprimió nada)
	lineasEnPagina  int // líneas de detalle impresas en la página actual
}

// Totales de control del proceso.
type Totales struct {
	Leidos       int
	Validos      int
	Rechazados   int
	Regiones     int
	Sucursales   int
	Cuentas      int
	ImporteTotal int64
	Paginas      int
}

// Errores de validación. Los mensajes van al archivo de rechazos.
var (
	ErrLargoInvalido    = errors.New("largo invalido")
	ErrClaveVacia       = errors.New("clave vacia")
	ErrFechaInvalida    = errors.New("fecha invalida")
	ErrImporteInvalido  = errors.New("importe invalido")
	ErrFueraDeSecuencia = errors.New("archivo fuera de secuencia")
)

// Importe formatea centavos como "1.234,56" (ya resuelto en el módulo 04).
func Importe(centavos int64) string {
	signo := ""
	if centavos < 0 {
		signo = "-"
		centavos = -centavos
	}
	entera := strconv.FormatInt(centavos/100, 10)
	var b strings.Builder
	for i, c := range entera {
		if i > 0 && (len(entera)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return signo + b.String() + "," + strconv.FormatInt(centavos%100+100, 10)[1:]
}
