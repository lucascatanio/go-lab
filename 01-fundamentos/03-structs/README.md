# 03 · Structs, métodos e ponteiros

⏱️ ~2h

```powershell
go test ./01-fundamentos/03-structs/ -v
```

## Conceitos

Go **não tem classes**. Tem `struct` (dados) + métodos (funções com *receiver*).

```go
type Ponto struct {
    X, Y int
}

// receiver por valor: recebe uma CÓPIA
func (p Ponto) Distancia() float64 { ... }

// receiver por ponteiro: altera o original
func (p *Ponto) Mover(dx, dy int) { p.X += dx; p.Y += dy }
```

**Regra prática:** se o método altera o struct, ou o struct é grande, use ponteiro. Se um método do tipo usa ponteiro, use ponteiro em todos (consistência).

**Structs são tipos-valor** (como `struct` no C#, não como `class`). `b := a` copia tudo. Para compartilhar, use `*T`.

**Construtores** são convenção: `func NovaConta(...) *Conta`. Não existe `new Conta()` com lógica.

**Embedding** substitui herança: os campos e métodos do tipo embutido são "promovidos".

```go
type Animal struct{ Nome string }
func (a Animal) Falar() string { return a.Nome + " faz barulho" }

type Cachorro struct {
    Animal        // embedding: Cachorro "tem um" Animal, com métodos promovidos
    Raca string
}

c := Cachorro{Animal: Animal{Nome: "Rex"}}
c.Falar() // funciona
```

⚠️ Não é polimorfismo de herança: um `Cachorro` **não é** um `Animal` para o compilador. Polimorfismo em Go vem das **interfaces** (próximo exercício).

## Ponte com C#

| C# | Go |
|---|---|
| `class Conta { private decimal saldo; }` | `type Conta struct { saldo float64 }` (minúscula = privado ao **package**, não ao tipo) |
| `public decimal Saldo => saldo;` | `func (c *Conta) Saldo() float64` (Go não tem properties) |
| `new Conta("Ana")` | `NovaConta("Ana")` |
| `class Poupanca : Conta` | `type Poupanca struct { *Conta }` |
| `this` | o receiver, nomeado por você (`c`, `p`) |

> 💡 **Dinheiro de verdade:** `float64` aqui é só didático. Em produção, use centavos em `int64` ou uma lib decimal (ex.: `shopspring/decimal`). No C# você teria `decimal` nativo; em Go, não.

## Desafio extra

Adicione um método `Extrato() []string` que registre cada operação. Onde você guardaria o histórico?

➡️ Próximo: [04-interfaces](../04-interfaces/README.md)
