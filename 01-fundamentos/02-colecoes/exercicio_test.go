package colecoes

import (
	"maps"
	"slices"
	"testing"
)

func TestContarPalavras(t *testing.T) {
	got := ContarPalavras("Go go GO rust\n  zig  rust")
	esperado := map[string]int{"go": 3, "rust": 2, "zig": 1}
	if !maps.Equal(got, esperado) {
		t.Errorf("ContarPalavras = %v; esperado %v", got, esperado)
	}

	if vazio := ContarPalavras(""); vazio == nil || len(vazio) != 0 {
		t.Errorf("texto vazio deveria retornar um map vazio (não nil), veio %#v", vazio)
	}
}

func TestRemoverDuplicados(t *testing.T) {
	entrada := []int{3, 1, 3, 2, 1, 3}
	got := RemoverDuplicados(entrada)
	esperado := []int{3, 1, 2}
	if !slices.Equal(got, esperado) {
		t.Errorf("RemoverDuplicados(%v) = %v; esperado %v", entrada, got, esperado)
	}
}

func TestInverter(t *testing.T) {
	original := []int{1, 2, 3, 4}
	copia := slices.Clone(original)

	got := Inverter(original)
	if !slices.Equal(got, []int{4, 3, 2, 1}) {
		t.Errorf("Inverter = %v; esperado [4 3 2 1]", got)
	}
	if !slices.Equal(original, copia) {
		t.Errorf("o slice original foi modificado: %v (slices compartilham o array por baixo!)", original)
	}
	if got := Inverter([]int{}); len(got) != 0 {
		t.Errorf("Inverter([]) = %v; esperado []", got)
	}
}

func TestTopN(t *testing.T) {
	contagem := map[string]int{"go": 3, "c": 1, "rust": 3, "zig": 2}

	casos := []struct {
		n        int
		esperado []string
	}{
		{1, []string{"go"}},
		{3, []string{"go", "rust", "zig"}},
		{10, []string{"go", "rust", "zig", "c"}},
	}
	for _, tc := range casos {
		if got := TopN(contagem, tc.n); !slices.Equal(got, tc.esperado) {
			t.Errorf("TopN(n=%d) = %v; esperado %v", tc.n, got, tc.esperado)
		}
	}
}
