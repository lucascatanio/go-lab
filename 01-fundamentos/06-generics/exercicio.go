// Package genericos: funções e tipos genéricos, constraints e o pacote cmp.
//
// Rode: go test ./01-fundamentos/06-generics/ -v
package genericos

import "cmp"

// Mapear aplica f a cada elemento e retorna um novo slice. (o "Select" do LINQ)
func Mapear[T, U any](s []T, f func(T) U) []U {
	// TODO: implemente
	return nil
}

// Filtrar retorna só os elementos em que pred é true. (o "Where")
func Filtrar[T any](s []T, pred func(T) bool) []T {
	// TODO: implemente
	return nil
}

// Reduzir acumula os elementos a partir de um valor inicial. (o "Aggregate")
func Reduzir[T, A any](s []T, inicial A, f func(A, T) A) A {
	// TODO: implemente
	return inicial
}

// Maximo retorna o maior elemento. Para slice vazio, retorna (zero, false).
// cmp.Ordered aceita qualquer tipo que suporte < > (ints, floats, strings).
func Maximo[T cmp.Ordered](s []T) (T, bool) {
	// TODO: implemente
	var zero T
	return zero, false
}

// AgruparPor agrupa os elementos pela chave retornada por f. (o "GroupBy")
// K precisa ser comparable para ser chave de map.
func AgruparPor[T any, K comparable](s []T, f func(T) K) map[K][]T {
	// TODO: implemente
	return nil
}

// Pilha é uma pilha (LIFO) genérica.
type Pilha[T any] struct {
	itens []T
}

// Empilhar adiciona v no topo.
func (p *Pilha[T]) Empilhar(v T) {
	// TODO: implemente
}

// Desempilhar remove e retorna o topo. Se vazia, retorna (zero, false).
func (p *Pilha[T]) Desempilhar() (T, bool) {
	// TODO: implemente
	var zero T
	return zero, false
}

// Tamanho retorna a quantidade de itens.
func (p *Pilha[T]) Tamanho() int {
	// TODO: implemente
	return 0
}

// Numero é uma constraint customizada: o ~ significa "qualquer tipo cujo tipo base seja este".
// Assim, `type Reais float64` também é aceito.
type Numero interface {
	~int | ~int64 | ~float64
}

// Somar soma todos os números do slice.
func Somar[T Numero](s []T) T {
	// TODO: implemente
	var zero T
	return zero
}
