// Package concorrencia: goroutines, channels, WaitGroup, Mutex, worker pool e fan-in.
//
// Rode: go test ./01-fundamentos/07-concorrencia/ -v
// No Linux, rode também com o detector de corrida: go test -race ./01-fundamentos/07-concorrencia/
package concorrencia

import "sync"

// ProcessarEmParalelo aplica f a cada entrada usando no máximo `workers` goroutines (worker pool).
// O resultado deve manter a MESMA ORDEM das entradas.
// Se workers <= 0, use 1.
//
// Dica: um channel de "jobs" com o índice, N goroutines lendo dele,
// cada uma escrevendo em resultados[i]. sync.WaitGroup para esperar todas.
func ProcessarEmParalelo(entradas []int, workers int, f func(int) int) []int {
	// TODO: implemente
	return nil
}

// ContadorSeguro pode ser incrementado por várias goroutines ao mesmo tempo.
type ContadorSeguro struct {
	// TODO: adicione um sync.Mutex e proteja o acesso a valor
	valor int
}

func (c *ContadorSeguro) Incrementar() {
	// TODO: proteja com o mutex
	c.valor++
}

func (c *ContadorSeguro) Valor() int {
	// TODO: proteja com o mutex
	return c.valor
}

// Mesclar (fan-in) junta vários channels em um só.
// O channel retornado deve ser FECHADO quando todos os de entrada forem fechados.
// A ordem dos valores não importa.
func Mesclar(canais ...<-chan int) <-chan int {
	// TODO: uma goroutine por canal repassando valores para `saida`;
	// um WaitGroup + uma goroutine extra que fecha `saida` quando todas terminarem.
	saida := make(chan int)
	close(saida) // remova esta linha quando implementar
	return saida
}

// Gerar retorna um channel que emite os números de 1 até n e depois é fechado.
// (função de apoio para você testar o Mesclar; já está pronta)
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

// garante que o import de sync é usado mesmo antes de você implementar
var _ sync.Mutex
