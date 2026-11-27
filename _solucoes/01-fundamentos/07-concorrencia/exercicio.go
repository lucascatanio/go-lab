package concorrencia

import "sync"

func ProcessarEmParalelo(entradas []int, workers int, f func(int) int) []int {
	if workers <= 0 {
		workers = 1
	}
	resultados := make([]int, len(entradas))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				resultados[i] = f(entradas[i]) // cada índice é escrito por uma só goroutine: sem corrida
			}
		}()
	}

	for i := range entradas {
		jobs <- i
	}
	close(jobs) // sinaliza aos workers que acabou
	wg.Wait()
	return resultados
}

type ContadorSeguro struct {
	mu    sync.Mutex
	valor int
}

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

func Mesclar(canais ...<-chan int) <-chan int {
	saida := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range canais {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range ch {
				saida <- v
			}
		}()
	}
	go func() {
		wg.Wait()
		close(saida)
	}()
	return saida
}

func Gerar(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 1; i <= n; i++ {
			ch <- i
		}
	}()
	return ch
}
