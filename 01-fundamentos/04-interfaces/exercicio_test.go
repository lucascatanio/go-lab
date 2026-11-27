package formas

import (
	"fmt"
	"math"
	"testing"
)

func quase(a, b float64) bool { return math.Abs(a-b) < 0.001 }

// triangulo é um tipo que só existe no teste: prova que qualquer tipo pode satisfazer Forma.
type triangulo struct{ a, b, c float64 }

func (t triangulo) Area() float64      { return 6 }
func (t triangulo) Perimetro() float64 { return t.a + t.b + t.c }

func TestRetangulo(t *testing.T) {
	r := Retangulo{Largura: 2, Altura: 3.5}
	if !quase(r.Area(), 7) {
		t.Errorf("Area = %v; esperado 7", r.Area())
	}
	if !quase(r.Perimetro(), 11) {
		t.Errorf("Perimetro = %v; esperado 11", r.Perimetro())
	}
	if s := fmt.Sprint(r); s != "Retângulo 2.0x3.5" {
		t.Errorf("fmt.Sprint(r) = %q; esperado %q (implemente String())", s, "Retângulo 2.0x3.5")
	}
}

func TestCirculo(t *testing.T) {
	c := Circulo{Raio: 1.5}
	if !quase(c.Area(), math.Pi*2.25) {
		t.Errorf("Area = %v; esperado %v", c.Area(), math.Pi*2.25)
	}
	if !quase(c.Perimetro(), 3*math.Pi) {
		t.Errorf("Perimetro = %v; esperado %v", c.Perimetro(), 3*math.Pi)
	}
	if s := fmt.Sprint(c); s != "Círculo r=1.5" {
		t.Errorf("fmt.Sprint(c) = %q; esperado %q", s, "Círculo r=1.5")
	}
}

func TestAreaTotalEMaior(t *testing.T) {
	formas := []Forma{
		Retangulo{Largura: 2, Altura: 2}, // 4
		Circulo{Raio: 2},                 // ~12.566
		triangulo{a: 3, b: 4, c: 5},      // 6
	}
	esperado := 4 + math.Pi*4 + 6
	if got := AreaTotal(formas); !quase(got, esperado) {
		t.Errorf("AreaTotal = %v; esperado %v", got, esperado)
	}

	maior, ok := MaiorForma(formas)
	if !ok || maior != (Circulo{Raio: 2}) {
		t.Errorf("MaiorForma = (%v, %v); esperado (Círculo r=2.0, true)", maior, ok)
	}

	if f, ok := MaiorForma(nil); f != nil || ok {
		t.Errorf("MaiorForma(nil) = (%v, %v); esperado (nil, false)", f, ok)
	}
}

func TestDescrever(t *testing.T) {
	casos := []struct {
		f        Forma
		esperado string
	}{
		{Retangulo{Largura: 2, Altura: 3}, "retângulo"},
		{Retangulo{Largura: 3, Altura: 3}, "quadrado"},
		{Circulo{Raio: 1}, "círculo"},
		{triangulo{3, 4, 5}, "desconhecida"},
	}
	for _, tc := range casos {
		if got := Descrever(tc.f); got != tc.esperado {
			t.Errorf("Descrever(%T) = %q; esperado %q", tc.f, got, tc.esperado)
		}
	}
}
