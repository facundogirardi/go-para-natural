//go:build !solucion

package concurrencia

// Ejercicio 13.1 — Incrementar / Valor (sync.Mutex)
//
// Incrementar suma 1 al contador protegiendo el acceso con c.mu.
// Valor devuelve el valor actual (también protegido).
//
//	c.mu.Lock()
//	defer c.mu.Unlock()
func (c *ContadorSeguro) Incrementar() {
	// TODO: implementar
}

func (c *ContadorSeguro) Valor() int {
	// TODO: implementar
	return 0
}

// Ejercicio 13.2 — SumarParalelo
//
// Dividí 'nums' en 'partes' trozos (si partes < 1, usá 1), sumá cada trozo
// en su propia goroutine y combiná los resultados usando un canal.
//
//	ch := make(chan int)
//	for cada trozo { go func(t []int) { ch <- suma(t) }(trozo) }
//	for range cantidadDeTrozos { total += <-ch }
//
// El resultado debe ser igual a la suma secuencial.
func SumarParalelo(nums []int, partes int) int {
	// TODO: implementar
	return 0
}

// Ejercicio 13.3 — ProcesarEnParalelo (pool de workers)
//
// Aplicá f a cada item usando 'workers' goroutines (si workers < 1, usá 1).
// El resultado debe mantener el ORDEN de entrada: res[i] = f(items[i]).
//
// Pista: un canal de índices como "cola de trabajo"; cada worker toma un
// índice, calcula y guarda en res[i] (cada worker escribe posiciones
// distintas, así que no hace falta mutex). Usá sync.WaitGroup para esperar.
func ProcesarEnParalelo(items []string, workers int, f func(string) string) []string {
	// TODO: implementar
	return nil
}
