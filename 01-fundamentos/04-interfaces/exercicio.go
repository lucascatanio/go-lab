// Package formas: interfaces implícitas, fmt.Stringer e type switch.
//
// Rode: go test ./01-fundamentos/04-interfaces/ -v
package formas

// Forma é qualquer coisa com área e perímetro.
// Repare: Retangulo e Circulo NÃO declaram que implementam Forma.
// Basta ter os métodos certos (interfaces implícitas, "duck typing" checado em compilação).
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

// Garantia em tempo de compilação de que os tipos implementam a interface.
// Se faltar um método, o código nem compila. Idioma muito comum em Go.
var (
	_ Forma = Retangulo{}
	_ Forma = Circulo{}
)

func (r Retangulo) Area() float64 {
	// TODO
	return 0
}

func (r Retangulo) Perimetro() float64 {
	// TODO
	return 0
}

// String implementa fmt.Stringer (o "ToString()" do Go).
// Formato esperado: "Retângulo 2.0x3.5" (uma casa decimal). Dica: fmt.Sprintf("%.1f").
func (r Retangulo) String() string {
	// TODO
	return ""
}

func (c Circulo) Area() float64 {
	// TODO: use math.Pi
	return 0
}

func (c Circulo) Perimetro() float64 {
	// TODO
	return 0
}

// String: formato "Círculo r=1.5"
func (c Circulo) String() string {
	// TODO
	return ""
}

// AreaTotal soma a área de todas as formas.
func AreaTotal(formas []Forma) float64 {
	// TODO
	return 0
}

// MaiorForma retorna a forma de maior área. Para slice vazio, retorna (nil, false).
func MaiorForma(formas []Forma) (Forma, bool) {
	// TODO
	return nil, false
}

// Descrever usa um TYPE SWITCH para retornar:
//   - "retângulo" para Retangulo (e "quadrado" se Largura == Altura)
//   - "círculo"   para Circulo
//   - "desconhecida" para qualquer outro tipo
func Descrever(f Forma) string {
	// TODO: switch v := f.(type) { case Retangulo: ... }
	return ""
}
