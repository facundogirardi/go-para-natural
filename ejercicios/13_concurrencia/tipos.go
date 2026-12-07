package concurrencia

import "sync"

// ContadorSeguro es un contador que puede incrementarse desde varias
// goroutines a la vez sin perder cuentas.
type ContadorSeguro struct {
	mu    sync.Mutex
	valor int
}
