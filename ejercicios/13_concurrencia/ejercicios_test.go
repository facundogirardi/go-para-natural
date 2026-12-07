package concurrencia

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestContadorSeguro(t *testing.T) {
	var c ContadorSeguro
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				c.Incrementar()
			}
		}()
	}
	wg.Wait()
	if got := c.Valor(); got != 10000 {
		t.Errorf("después de 100 goroutines x 100 incrementos, Valor() = %d; se esperaba 10000", got)
	}
}

func TestSumarParalelo(t *testing.T) {
	nums := make([]int, 1001)
	want := 0
	for i := range nums {
		nums[i] = i
		want += i
	}
	for _, partes := range []int{-1, 0, 1, 2, 3, 7, 1000, 5000} {
		if got := SumarParalelo(nums, partes); got != want {
			t.Errorf("SumarParalelo(0..1000, %d) = %d; se esperaba %d", partes, got, want)
		}
	}
	if got := SumarParalelo(nil, 4); got != 0 {
		t.Errorf("SumarParalelo(nil, 4) = %d; se esperaba 0", got)
	}
}

func TestProcesarEnParalelo(t *testing.T) {
	items := []string{"uno", "dos", "tres", "cuatro", "cinco", "seis", "siete", "ocho"}
	want := []string{"UNO", "DOS", "TRES", "CUATRO", "CINCO", "SEIS", "SIETE", "OCHO"}
	for _, w := range []int{0, 1, 3, 8, 20} {
		if got := ProcesarEnParalelo(items, w, strings.ToUpper); !slices.Equal(got, want) {
			t.Errorf("ProcesarEnParalelo(workers=%d) = %v; se esperaba %v", w, got, want)
		}
	}
}

func TestProcesarEnParaleloEsParalelo(t *testing.T) {
	var activos, maxActivos int32
	lento := func(s string) string {
		n := atomic.AddInt32(&activos, 1)
		for {
			m := atomic.LoadInt32(&maxActivos)
			if n <= m || atomic.CompareAndSwapInt32(&maxActivos, m, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&activos, -1)
		return s
	}
	items := make([]string, 8)
	ProcesarEnParalelo(items, 4, lento)
	if maxActivos < 2 {
		t.Errorf("con 4 workers nunca hubo más de %d tarea(s) en simultáneo: ¿estás usando goroutines?", maxActivos)
	}
	if maxActivos > 4 {
		t.Errorf("con 4 workers hubo %d tareas en simultáneo: no respetás el límite de workers", maxActivos)
	}
}
