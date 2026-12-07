package decimales

import "errors"

// ErrImporteInvalido se devuelve cuando un texto no representa un importe válido.
// En Go los errores son valores: se declaran como variables y se comparan con
// errors.Is (lo vemos a fondo en el módulo 09).
var ErrImporteInvalido = errors.New("importe inválido")
