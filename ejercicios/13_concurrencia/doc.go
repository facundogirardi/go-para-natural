// Package concurrencia — Módulo 13 (bonus): Goroutines, canales y mutex.
//
// # ¿Por qué?
//
// En el mainframe el paralelismo lo maneja el scheduler: varios jobs de
// Natural batch en paralelo, cada uno con su rango de claves o su propio
// archivo, y ADABAS coordinando los accesos. En Go podés
// paralelizar DENTRO del programa: procesar un lote dividiéndolo en partes
// que se ejecutan al mismo tiempo.
//
// # Herramientas
//
//   - go f(x)            lanza f en una goroutine (un "hilo" liviano) y sigue.
//   - ch := make(chan int)  un canal: una "cola" para pasar datos entre goroutines.
//     ch <- 5   envía;   v := <-ch   recibe (espera si no hay nada).
//   - sync.WaitGroup     para esperar a que terminen N goroutines
//     (wg.Add(1) antes de lanzar, defer wg.Done() adentro, wg.Wait() para esperar).
//   - sync.Mutex         para que dos goroutines no modifiquen el mismo dato a la vez
//     (mu.Lock(); ...; mu.Unlock()). Es como el record hold de ADABAS: mientras uno lo tiene, el otro espera.
//
// # Regla de oro
//
// Si dos goroutines tocan la misma variable y al menos una escribe, hay que
// protegerla (mutex) o comunicarse por canales. Si no, el resultado es
// impredecible. "go test -race" detecta estos errores (requiere gcc/cgo).
//
// # Cómo practicar
//
//	go test ./ejercicios/13_concurrencia/
package concurrencia
