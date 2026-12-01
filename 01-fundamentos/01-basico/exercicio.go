// Package basico: variáveis, tipos, funções, múltiplos retornos e controle de fluxo.
//
// Rode: go test ./01-fundamentos/01-basico/ -v
package basico

import (
	"errors"
	"fmt"
	"strings"
)

// ErrDivisaoPorZero é retornado por Dividir quando o divisor é zero.
var ErrDivisaoPorZero = errors.New("divisão por zero")

// FahrenheitParaCelsius converte uma temperatura. Fórmula: C = (F - 32) * 5 / 9
func FahrenheitParaCelsius(f float64) float64 {
	c := (f - 32) * 5 / 9
	return c
}

// Dividir retorna o quociente e o resto da divisão inteira de a por b.
// Se b for zero, retorna ErrDivisaoPorZero (e zeros nos outros valores).
func Dividir(a, b int) (quociente, resto int, err error) {
	if b == 0 {
		return 0, 0, ErrDivisaoPorZero
	}

	return a / b, a % b, nil
}

// Classificar retorna:
//   - "negativo" se n < 0
//   - "zero"     se n == 0
//   - "par"      se n > 0 e par
//   - "ímpar"    se n > 0 e ímpar
//
// Dica: use um switch sem expressão (switch { case n < 0: ... }).
func Classificar(n int) string {
	switch {
	case n < 0:
		return "negativo"
	case n == 0:
		return "zero"
	case n%2 == 0:
		return "par"
	case n%2 != 0:
		return "ímpar"
	default:
		return ""
	}
}

// SomaAte soma os inteiros de 1 até n (inclusive). Para n <= 0, retorna 0.
// Use um laço for (em Go, for é o único laço que existe).
func SomaAte(n int) int {
	if n < 1 {
		return 0
	}
	return n * (n + 1) / 2
}

// Saudacao retorna "Olá, <nome>!" removendo espaços nas pontas do nome.
// Se o nome estiver vazio (ou só com espaços), retorna "Olá, mundo!".
// Dica: pacote strings (strings.TrimSpace) e fmt.Sprintf.
func Saudacao(nome string) string {
	if strings.TrimSpace(nome) == "" {
		return "Olá, mundo!"
	}

	return fmt.Sprintf("Olá, %s!", strings.TrimSpace(nome))
}
