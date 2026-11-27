package basico

import (
	"errors"
	"fmt"
	"strings"
)

var ErrDivisaoPorZero = errors.New("divisão por zero")

func FahrenheitParaCelsius(f float64) float64 {
	return (f - 32) * 5 / 9
}

func Dividir(a, b int) (quociente, resto int, err error) {
	if b == 0 {
		return 0, 0, ErrDivisaoPorZero
	}
	return a / b, a % b, nil
}

func Classificar(n int) string {
	switch {
	case n < 0:
		return "negativo"
	case n == 0:
		return "zero"
	case n%2 == 0:
		return "par"
	default:
		return "ímpar"
	}
}

func SomaAte(n int) int {
	soma := 0
	for i := 1; i <= n; i++ {
		soma += i
	}
	return soma
}

func Saudacao(nome string) string {
	nome = strings.TrimSpace(nome)
	if nome == "" {
		nome = "mundo"
	}
	return fmt.Sprintf("Olá, %s!", nome)
}
