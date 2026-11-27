package genericos

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMapear(t *testing.T) {
	got := Mapear([]int{1, 2, 3}, strconv.Itoa)
	if !slices.Equal(got, []string{"1", "2", "3"}) {
		t.Errorf("Mapear(Itoa) = %v; esperado [1 2 3] como strings", got)
	}
	tamanhos := Mapear([]string{"go", "rust"}, func(s string) int { return len(s) })
	if !slices.Equal(tamanhos, []int{2, 4}) {
		t.Errorf("Mapear(len) = %v; esperado [2 4]", tamanhos)
	}
}

func TestFiltrar(t *testing.T) {
	pares := Filtrar([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(pares, []int{2, 4, 6}) {
		t.Errorf("Filtrar(pares) = %v; esperado [2 4 6]", pares)
	}
}

func TestReduzir(t *testing.T) {
	soma := Reduzir([]int{1, 2, 3, 4}, 0, func(acc, n int) int { return acc + n })
	if soma != 10 {
		t.Errorf("Reduzir(soma) = %d; esperado 10", soma)
	}
	frase := Reduzir([]string{"go", "é", "legal"}, "", func(acc, s string) string {
		return strings.TrimSpace(acc + " " + s)
	})
	if frase != "go é legal" {
		t.Errorf("Reduzir(concat) = %q; esperado %q", frase, "go é legal")
	}
}

func TestMaximo(t *testing.T) {
	if m, ok := Maximo([]int{3, 9, 2}); !ok || m != 9 {
		t.Errorf("Maximo(ints) = (%v, %v); esperado (9, true)", m, ok)
	}
	if m, ok := Maximo([]string{"banana", "uva", "abacaxi"}); !ok || m != "uva" {
		t.Errorf("Maximo(strings) = (%q, %v); esperado (uva, true)", m, ok)
	}
	if m, ok := Maximo([]float64{}); ok || m != 0 {
		t.Errorf("Maximo(vazio) = (%v, %v); esperado (0, false)", m, ok)
	}
}

func TestAgruparPor(t *testing.T) {
	palavras := []string{"go", "rust", "c", "zig", "java", "ts"}
	got := AgruparPor(palavras, func(s string) int { return len(s) })
	esperado := map[int][]string{1: {"c"}, 2: {"go", "ts"}, 3: {"zig"}, 4: {"rust", "java"}}
	if len(got) != len(esperado) {
		t.Fatalf("AgruparPor = %v; esperado %v", got, esperado)
	}
	for k, v := range esperado {
		if !slices.Equal(got[k], v) {
			t.Errorf("grupo %d = %v; esperado %v", k, got[k], v)
		}
	}
}

func TestPilha(t *testing.T) {
	var p Pilha[string] // zero value já é utilizável: idioma importante em Go
	p.Empilhar("a")
	p.Empilhar("b")
	p.Empilhar("c")
	if p.Tamanho() != 3 {
		t.Fatalf("Tamanho = %d; esperado 3", p.Tamanho())
	}
	for _, esperado := range []string{"c", "b", "a"} {
		v, ok := p.Desempilhar()
		if !ok || v != esperado {
			t.Errorf("Desempilhar = (%q, %v); esperado (%q, true)", v, ok, esperado)
		}
	}
	if _, ok := p.Desempilhar(); ok {
		t.Error("Desempilhar de pilha vazia deveria retornar ok=false")
	}
}

type Reais float64

func TestSomar(t *testing.T) {
	if s := Somar([]int{1, 2, 3}); s != 6 {
		t.Errorf("Somar(ints) = %v; esperado 6", s)
	}
	if s := Somar([]Reais{10.5, 4.5}); s != 15 {
		t.Errorf("Somar(Reais) = %v; esperado 15", s)
	}
}
