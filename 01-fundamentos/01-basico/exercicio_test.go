package basico

import (
	"errors"
	"math"
	"testing"
)

func TestFahrenheitParaCelsius(t *testing.T) {
	casos := []struct {
		f, c float64
	}{
		{32, 0},
		{212, 100},
		{-40, -40},
		{98.6, 37},
	}
	for _, tc := range casos {
		got := FahrenheitParaCelsius(tc.f)
		if math.Abs(got-tc.c) > 0.01 {
			t.Errorf("FahrenheitParaCelsius(%v) = %v; esperado %v", tc.f, got, tc.c)
		}
	}
}

func TestDividir(t *testing.T) {
	q, r, err := Dividir(17, 5)
	if err != nil || q != 3 || r != 2 {
		t.Errorf("Dividir(17, 5) = (%d, %d, %v); esperado (3, 2, nil)", q, r, err)
	}

	_, _, err = Dividir(1, 0)
	if !errors.Is(err, ErrDivisaoPorZero) {
		t.Errorf("Dividir(1, 0) deveria retornar ErrDivisaoPorZero, veio %v", err)
	}
}

func TestClassificar(t *testing.T) {
	casos := map[int]string{
		-7: "negativo",
		-2: "negativo",
		0:  "zero",
		4:  "par",
		9:  "ímpar",
	}
	for n, esperado := range casos {
		if got := Classificar(n); got != esperado {
			t.Errorf("Classificar(%d) = %q; esperado %q", n, got, esperado)
		}
	}
}

func TestSomaAte(t *testing.T) {
	casos := []struct{ n, soma int }{
		{-3, 0}, {0, 0}, {1, 1}, {5, 15}, {100, 5050},
	}
	for _, tc := range casos {
		if got := SomaAte(tc.n); got != tc.soma {
			t.Errorf("SomaAte(%d) = %d; esperado %d", tc.n, got, tc.soma)
		}
	}
}

func TestSaudacao(t *testing.T) {
	casos := []struct{ nome, esperado string }{
		{"Ana", "Olá, Ana!"},
		{"  Bruno  ", "Olá, Bruno!"},
		{"", "Olá, mundo!"},
		{"   ", "Olá, mundo!"},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			if got := Saudacao(tc.nome); got != tc.esperado {
				t.Errorf("Saudacao(%q) = %q; esperado %q", tc.nome, got, tc.esperado)
			}
		})
	}
}
