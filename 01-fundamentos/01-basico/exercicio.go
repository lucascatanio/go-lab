// Package basico: variáveis, tipos, funções, múltiplos retornos e controle de fluxo.
//
// Rode: go test ./01-fundamentos/01-basico/ -v
package basico

import "errors"

// ErrDivisaoPorZero é retornado por Dividir quando o divisor é zero.
var ErrDivisaoPorZero = errors.New("divisão por zero")

// FahrenheitParaCelsius converte uma temperatura. Fórmula: C = (F - 32) * 5 / 9
func FahrenheitParaCelsius(f float64) float64 {
	// TODO: implemente
	return 0
}

// Dividir retorna o quociente e o resto da divisão inteira de a por b.
// Se b for zero, retorna ErrDivisaoPorZero (e zeros nos outros valores).
func Dividir(a, b int) (quociente, resto int, err error) {
	// TODO: implemente
	return 0, 0, nil
}

// Classificar retorna:
//   - "negativo" se n < 0
//   - "zero"     se n == 0
//   - "par"      se n > 0 e par
//   - "ímpar"    se n > 0 e ímpar
//
// Dica: use um switch sem expressão (switch { case n < 0: ... }).
func Classificar(n int) string {
	// TODO: implemente
	return ""
}

// SomaAte soma os inteiros de 1 até n (inclusive). Para n <= 0, retorna 0.
// Use um laço for (em Go, for é o único laço que existe).
func SomaAte(n int) int {
	// TODO: implemente
	return 0
}

// Saudacao retorna "Olá, <nome>!" removendo espaços nas pontas do nome.
// Se o nome estiver vazio (ou só com espaços), retorna "Olá, mundo!".
// Dica: pacote strings (strings.TrimSpace) e fmt.Sprintf.
func Saudacao(nome string) string {
	// TODO: implemente
	return ""
}
