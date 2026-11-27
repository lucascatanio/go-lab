package genericos

import "cmp"

func Mapear[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

func Filtrar[T any](s []T, pred func(T) bool) []T {
	var out []T
	for _, v := range s {
		if pred(v) {
			out = append(out, v)
		}
	}
	return out
}

func Reduzir[T, A any](s []T, inicial A, f func(A, T) A) A {
	acc := inicial
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

func Maximo[T cmp.Ordered](s []T) (T, bool) {
	var zero T
	if len(s) == 0 {
		return zero, false
	}
	m := s[0]
	for _, v := range s[1:] {
		m = max(m, v) // max/min são builtins desde Go 1.21
	}
	return m, true
}

func AgruparPor[T any, K comparable](s []T, f func(T) K) map[K][]T {
	grupos := make(map[K][]T)
	for _, v := range s {
		k := f(v)
		grupos[k] = append(grupos[k], v)
	}
	return grupos
}

type Pilha[T any] struct {
	itens []T
}

func (p *Pilha[T]) Empilhar(v T) { p.itens = append(p.itens, v) }

func (p *Pilha[T]) Desempilhar() (T, bool) {
	var zero T
	if len(p.itens) == 0 {
		return zero, false
	}
	ultimo := len(p.itens) - 1
	v := p.itens[ultimo]
	p.itens[ultimo] = zero // libera referência para o GC
	p.itens = p.itens[:ultimo]
	return v, true
}

func (p *Pilha[T]) Tamanho() int { return len(p.itens) }

type Numero interface {
	~int | ~int64 | ~float64
}

func Somar[T Numero](s []T) T {
	var total T
	for _, v := range s {
		total += v
	}
	return total
}
