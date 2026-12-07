// Package ventas — Examen 4: Listado de ventas con corte de control. Ver ENUNCIADO.md.
package ventas

import (
	"errors"
	"strconv"
	"strings"
)

// LargoRegistro es el largo fijo del registro de ventas.
const LargoRegistro = 35

// Venta es un registro válido del archivo.
type Venta struct {
	Zona     string
	Vendedor string
	Fecha    string // AAAAMMDD
	Factura  string
	Importe  int64 // centavos
}

// TotalVendedor es el resultado del corte por vendedor.
type TotalVendedor struct {
	Vendedor string
	Facturas int
	Total    int64
	Comision int64
}

// TotalZona es el resultado del corte por zona.
type TotalZona struct {
	Zona       string
	Vendedores []TotalVendedor
	Facturas   int
	Total      int64
	Comision   int64
}

// Resumen es el resultado completo del proceso.
type Resumen struct {
	Leidos     int
	Validos    int
	Rechazados []int // números de línea física de los registros inválidos
	Zonas      []TotalZona
	Facturas   int
	Total      int64
	Comision   int64
	Paginas    int
}

// Errores.
var (
	ErrLargoInvalido    = errors.New("largo inválido")
	ErrCampoVacio       = errors.New("campo vacío")
	ErrFechaInvalida    = errors.New("fecha inválida")
	ErrImporteInvalido  = errors.New("importe inválido")
	ErrFueraDeSecuencia = errors.New("archivo fuera de secuencia")
)

// Importe formatea centavos como "1.234,56".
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
