# 04 · Interfaces

⏱️ ~2h · Este é o conceito mais importante para quem vem de C#.

```powershell
go test ./01-fundamentos/04-interfaces/ -v
```

## Conceitos

**Interfaces são implícitas.** Um tipo satisfaz uma interface simplesmente por ter os métodos. Não existe `: IForma`.

```go
type Forma interface {
    Area() float64
}

type Quadrado struct{ Lado float64 }
func (q Quadrado) Area() float64 { return q.Lado * q.Lado }

var f Forma = Quadrado{2} // ok: Quadrado tem Area()
```

Consequência prática: **quem consome define a interface**, não quem implementa. Seu código de negócio declara `type Repositorio interface { Buscar(id int) ... }` com só os métodos de que precisa, e qualquer implementação (Postgres, memória, mock) serve. Você vai usar isso em 02-backend e na trilha de dados.

**Interfaces pequenas** são o idioma. As mais famosas da stdlib têm um método:

```go
type Stringer interface { String() string }        // fmt usa isso para imprimir
type Reader   interface { Read(p []byte) (int, error) }
type Writer   interface { Write(p []byte) (int, error) }
type error    interface { Error() string }          // sim, error é uma interface
```

**Type assertion e type switch** para descobrir o tipo concreto:

```go
q, ok := f.(Quadrado)      // ok=false se não for Quadrado

switch v := f.(type) {
case Quadrado:  fmt.Println("lado", v.Lado)
case nil:       fmt.Println("nil")
default:        fmt.Println("outro")
}
```

**`any`** é apelido de `interface{}` (aceita qualquer coisa), equivalente a `object`. Use com moderação; prefira generics (exercício 06).

## Ponte com C#

| C# | Go |
|---|---|
| `class Q : IForma` | nada: basta ter os métodos |
| `override ToString()` | `func (q Q) String() string` |
| `if (f is Quadrado q)` | `q, ok := f.(Quadrado)` |
| `switch (f) { case Quadrado q: }` | `switch v := f.(type) { case Quadrado: }` |
| `object` | `any` |
| Interfaces grandes tipo `IRepository<T>` com 15 métodos | Interfaces de 1 a 3 métodos, definidas por quem usa |

> 💡 *"Accept interfaces, return structs."* Funções recebem interfaces (flexível para quem chama) e retornam tipos concretos.

## Desafio extra

Crie uma interface `Escalavel` com `Escalar(fator float64)`. Faça `Retangulo` implementá-la. Você vai precisar de receiver ponteiro. O que acontece com `var _ Forma = Retangulo{}` se você mudar *todos* os métodos para ponteiro? Por quê?

➡️ Próximo: [05-erros](../05-erros/README.md)
