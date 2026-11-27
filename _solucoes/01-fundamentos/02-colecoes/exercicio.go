package colecoes

import (
	"cmp"
	"slices"
	"strings"
)

func ContarPalavras(texto string) map[string]int {
	contagem := make(map[string]int)
	for _, p := range strings.Fields(texto) {
		contagem[strings.ToLower(p)]++
	}
	return contagem
}

func RemoverDuplicados(nums []int) []int {
	vistos := make(map[int]struct{}, len(nums))
	out := make([]int, 0, len(nums))
	for _, n := range nums {
		if _, ok := vistos[n]; ok {
			continue
		}
		vistos[n] = struct{}{}
		out = append(out, n)
	}
	return out
}

func Inverter(nums []int) []int {
	out := make([]int, len(nums))
	for i, v := range nums {
		out[len(nums)-1-i] = v
	}
	return out
}

func TopN(contagem map[string]int, n int) []string {
	palavras := make([]string, 0, len(contagem))
	for p := range contagem {
		palavras = append(palavras, p)
	}
	slices.SortFunc(palavras, func(a, b string) int {
		if c := cmp.Compare(contagem[b], contagem[a]); c != 0 {
			return c // maior contagem primeiro
		}
		return cmp.Compare(a, b) // empate: alfabética
	})
	if n > len(palavras) {
		n = len(palavras)
	}
	return palavras[:n]
}
