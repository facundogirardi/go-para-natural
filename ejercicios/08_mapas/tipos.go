package mapas

// Venta es un registro del archivo de ventas.
type Venta struct {
	Sucursal string
	Producto string
	Importe  int64 // centavos
}

// provincias es una "tabla de códigos" fija, como las que se cargan con
// INIT en DEFINE DATA LOCAL (o se leen de un archivo de tablas).
var provincias = map[string]string{
	"B": "BUENOS AIRES",
	"C": "CIUDAD AUTONOMA DE BUENOS AIRES",
	"X": "CORDOBA",
	"S": "SANTA FE",
	"M": "MENDOZA",
	"U": "CHUBUT",
}
