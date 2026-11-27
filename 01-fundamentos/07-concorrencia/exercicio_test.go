package concorrencia

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestProcessarEmParaleloOrdem(t *testing.T) {
	entradas := []int{1, 2, 3, 4, 5, 6, 7, 8}
	got := ProcessarEmParalelo(entradas, 3, func(n int) int { return n * n })
	esperado := []int{1, 4, 9, 16, 25, 36, 49, 64}
	if !slices.Equal(got, esperado) {
		t.Errorf("ProcessarEmParalelo = %v; esperado %v", got, esperado)
	}
}

func TestProcessarEmParaleloEhParalelo(t *testing.T) {
	entradas := make([]int, 10)
	inicio := time.Now()
	got := ProcessarEmParalelo(entradas, 10, func(n int) int {
		time.Sleep(50 * time.Millisecond)
		return n
	})
	duracao := time.Since(inicio)

	if len(got) != 10 {
		t.Fatalf("esperava 10 resultados, veio %d", len(got))
	}
	// Sequencial levaria 500ms. Com 10 workers, ~50ms.
	if duracao > 250*time.Millisecond {
		t.Errorf("demorou %v: parece que não está rodando em paralelo", duracao)
	}
}

func TestProcessarEmParaleloLimitaWorkers(t *testing.T) {
	var ativos, pico atomic.Int32
	entradas := make([]int, 20)
	ProcessarEmParalelo(entradas, 4, func(n int) int {
		atual := ativos.Add(1)
		for {
			p := pico.Load()
			if atual <= p || pico.CompareAndSwap(p, atual) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		ativos.Add(-1)
		return n
	})
	if p := pico.Load(); p > 4 || p == 0 {
		t.Errorf("pico de goroutines simultâneas = %d; esperado entre 1 e 4", p)
	}
}

func TestContadorSeguro(t *testing.T) {
	var c ContadorSeguro
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				c.Incrementar()
			}
		}()
	}
	wg.Wait()
	if c.Valor() != 100_000 {
		t.Errorf("Valor = %d; esperado 100000 (condição de corrida?)", c.Valor())
	}
}

func TestMesclar(t *testing.T) {
	saida := Mesclar(Gerar(3), Gerar(2), Gerar(4))

	var got []int
	timeout := time.After(2 * time.Second)
	for {
		select {
		case v, ok := <-saida:
			if !ok {
				slices.Sort(got)
				esperado := []int{1, 1, 1, 2, 2, 2, 3, 3, 4}
				if !slices.Equal(got, esperado) {
					t.Errorf("Mesclar = %v; esperado %v (em qualquer ordem)", got, esperado)
				}
				return
			}
			got = append(got, v)
		case <-timeout:
			t.Fatal("timeout: o channel de saída nunca foi fechado")
		}
	}
}
