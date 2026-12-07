// Package facturacion — Examen 2: Procesamiento de facturación. Ver ENUNCIADO.md.
package facturacion

import "errors"

// Factura es un registro válido del archivo.
type Factura struct {
	Numero  string
	Cliente string
	Fecha   string // AAAAMMDD
	Importe int64  // centavos
}

// Rechazo describe una línea inválida.
type Rechazo struct {
	Linea int
	Err   error
}

// Resumen es el resultado de procesar el archivo.
type Resumen struct {
	Validas         int
	Rechazos        []Rechazo
	TotalPorCliente map[string]int64
	TotalPorMes     map[string]int64 // clave AAAAMM
	TotalGeneral    int64
}

// Errores de validación.
var (
	ErrCantidadCampos  = errors.New("cantidad de campos incorrecta")
	ErrNumeroInvalido  = errors.New("número de factura inválido")
	ErrClienteVacio    = errors.New("cliente vacío")
	ErrFechaInvalida   = errors.New("fecha inválida")
	ErrImporteInvalido = errors.New("importe inválido")
	ErrDuplicada       = errors.New("factura duplicada")
)
