package cortecontrol

import (
	"errors"
	"strconv"
	"strings"
)

// ErrFueraDeSecuencia indica que el archivo de entrada no está ordenado.
var ErrFueraDeSecuencia = errors.New("archivo fuera de secuencia")

// Movimiento es un registro del archivo de movimientos (ordenado por Sucursal, Cuenta).
type Movimiento struct {
	Sucursal string
	Cuenta   string
	Importe  int64 // centavos
}

// TotalCuenta es el subtotal de un corte por cuenta.
type TotalCuenta struct {
	Cuenta   string
	Cantidad int   // cantidad de movimientos
	Total    int64 // suma de importes
}

// TotalSucursal es el subtotal de un corte por sucursal.
type TotalSucursal struct {
	Sucursal string
	Cuentas  []TotalCuenta
	Total    int64
}

// Reporte es el resultado completo del corte de control.
type Reporte struct {
	Sucursales   []TotalSucursal
	TotalGeneral int64
}

// RegMaestro es un registro del archivo maestro (ordenado por Clave, sin repetidos).
type RegMaestro struct {
	Clave string
	Saldo int64
}

// Novedad es un registro del archivo de novedades (ordenado por Clave, a lo
// sumo una novedad por clave).
//
//	Tipo 'A' = alta          (Saldo = saldo inicial)
//	Tipo 'B' = baja
//	Tipo 'M' = modificación  (Saldo = nuevo saldo)
type Novedad struct {
	Clave string
	Tipo  byte
	Saldo int64
}

// Importe formatea centavos como "1.234,56" (ya resuelto: es el ejercicio 4.4).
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
