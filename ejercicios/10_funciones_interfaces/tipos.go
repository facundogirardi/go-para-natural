package funciones

// Impuesto es el contrato que cumplen todos los impuestos.
type Impuesto interface {
	Nombre() string
	Calcular(base int64) int64 // base y resultado en centavos
}

// IVA cobra un porcentaje fijo de la base (TasaBP en puntos básicos: 21% = 2100).
type IVA struct {
	TasaBP int64
}

// TasaFija cobra siempre el mismo monto, sin importar la base.
type TasaFija struct {
	Monto int64
}

// Tramo de un impuesto escalonado: la parte de la base hasta 'Hasta' paga TasaBP.
// Hasta == 0 significa "sin límite" (sólo puede ser el último tramo).
type Tramo struct {
	Hasta  int64
	TasaBP int64
}

// Escalonado es un impuesto progresivo por tramos (como Ganancias).
type Escalonado struct {
	Tramos []Tramo
}

// Verificación en tiempo de compilación de que los tipos cumplen la interface.
// Si a alguno le falta un método, el programa no compila.
var (
	_ Impuesto = IVA{}
	_ Impuesto = TasaFija{}
	_ Impuesto = Escalonado{}
)
