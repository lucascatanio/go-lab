package formas

import (
	"fmt"
	"math"
)

type Forma interface {
	Area() float64
	Perimetro() float64
}

type Retangulo struct {
	Largura, Altura float64
}

type Circulo struct {
	Raio float64
}

var (
	_ Forma = Retangulo{}
	_ Forma = Circulo{}
)

func (r Retangulo) Area() float64      { return r.Largura * r.Altura }
func (r Retangulo) Perimetro() float64 { return 2 * (r.Largura + r.Altura) }
func (r Retangulo) String() string     { return fmt.Sprintf("Retângulo %.1fx%.1f", r.Largura, r.Altura) }

func (c Circulo) Area() float64      { return math.Pi * c.Raio * c.Raio }
func (c Circulo) Perimetro() float64 { return 2 * math.Pi * c.Raio }
func (c Circulo) String() string     { return fmt.Sprintf("Círculo r=%.1f", c.Raio) }

func AreaTotal(formas []Forma) float64 {
	total := 0.0
	for _, f := range formas {
		total += f.Area()
	}
	return total
}

func MaiorForma(formas []Forma) (Forma, bool) {
	if len(formas) == 0 {
		return nil, false
	}
	maior := formas[0]
	for _, f := range formas[1:] {
		if f.Area() > maior.Area() {
			maior = f
		}
	}
	return maior, true
}

func Descrever(f Forma) string {
	switch v := f.(type) {
	case Retangulo:
		if v.Largura == v.Altura {
			return "quadrado"
		}
		return "retângulo"
	case Circulo:
		return "círculo"
	default:
		return "desconhecida"
	}
}
