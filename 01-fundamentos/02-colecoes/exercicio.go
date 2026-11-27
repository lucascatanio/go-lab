// Package colecoes: arrays, slices e maps.
//
// Rode: go test ./01-fundamentos/02-colecoes/ -v
package colecoes

// ContarPalavras conta quantas vezes cada palavra aparece no texto.
// Considere palavras separadas por espaços/quebras de linha e ignore maiúsculas/minúsculas.
// Ex.: "Go go GO rust" → map[go:3 rust:1]
// Dica: strings.Fields e strings.ToLower.
func ContarPalavras(texto string) map[string]int {
	// TODO: implemente
	return nil
}

// RemoverDuplicados retorna um NOVO slice sem repetições, mantendo a ordem da primeira aparição.
// Ex.: [3 1 3 2 1] → [3 1 2]
// Dica: um map[int]bool (ou map[int]struct{}) como "set".
func RemoverDuplicados(nums []int) []int {
	// TODO: implemente
	return nil
}

// Inverter retorna um NOVO slice com os elementos em ordem inversa.
// O slice original NÃO pode ser modificado (o teste verifica isso!).
func Inverter(nums []int) []int {
	// TODO: implemente
	return nil
}

// TopN retorna as n palavras com maior contagem, da maior para a menor.
// Em caso de empate, ordem alfabética. Se n for maior que o total, retorna todas.
// Ex.: map[go:3 c:1 rust:3 zig:2], n=3 → [go rust zig]
// Dica: extraia as chaves para um slice e use slices.SortFunc (pacote "slices") com cmp.Compare.
func TopN(contagem map[string]int, n int) []string {
	// TODO: implemente
	return nil
}
