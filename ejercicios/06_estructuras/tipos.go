package estructuras

import "errors"

// Empleado es el equivalente de la estructura 1 #EMPLEADO de una LDA.
type Empleado struct {
	Legajo int
	Nombre string
	Sector string
	Sueldo int64 // en centavos
}

// Direccion es un "nivel 2" agrupador dentro de Cliente.
type Direccion struct {
	Calle     string
	Numero    int
	Localidad string
}

// Cliente contiene una Direccion anidada.
type Cliente struct {
	Nombre    string
	Direccion Direccion
}

// Errores de validación de NuevoEmpleado.
var (
	ErrLegajoInvalido = errors.New("legajo inválido")
	ErrNombreVacio    = errors.New("nombre vacío")
	ErrSueldoNegativo = errors.New("sueldo negativo")
)
