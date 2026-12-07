//go:build solucion

package concurrencia

import "sync"

func (c *ContadorSeguro) Incrementar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.valor++
}

func (c *ContadorSeguro) Valor() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.valor
}

func SumarParalelo(nums []int, partes int) int {
	if partes < 1 {
		partes = 1
	}
	tam := (len(nums) + partes - 1) / partes
	if tam == 0 {
		return 0
	}
	ch := make(chan int)
	trozos := 0
	for desde := 0; desde < len(nums); desde += tam {
		hasta := min(desde+tam, len(nums))
		trozos++
		go func(t []int) {
			s := 0
			for _, n := range t {
				s += n
			}
			ch <- s
		}(nums[desde:hasta])
	}
	total := 0
	for range trozos {
		total += <-ch
	}
	return total
}

func ProcesarEnParalelo(items []string, workers int, f func(string) string) []string {
	if workers < 1 {
		workers = 1
	}
	res := make([]string, len(items))
	trabajo := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range trabajo {
				res[i] = f(items[i])
			}
		}()
	}
	for i := range items {
		trabajo <- i
	}
	close(trabajo)
	wg.Wait()
	return res
}
