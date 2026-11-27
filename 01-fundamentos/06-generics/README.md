# 06 · Generics

⏱️ ~2h

```powershell
go test ./01-fundamentos/06-generics/ -v
```

## Conceitos

Generics chegaram no Go 1.18. A sintaxe usa colchetes:

```go
func Primeiro[T any](s []T) (T, bool) {
    var zero T
    if len(s) == 0 {
        return zero, false
    }
    return s[0], true
}

type Caixa[T any] struct { valor T }
func (c *Caixa[T]) Pegar() T { return c.valor }
```

**Constraints** são interfaces que restringem o tipo:

| Constraint | Aceita |
|---|---|
| `any` | qualquer tipo |
| `comparable` | tipos que suportam `==` (podem ser chave de map) |
| `cmp.Ordered` | tipos que suportam `<` (`int`, `float64`, `string`…) |
| `interface{ ~int \| ~float64 }` | union: `int`, `float64` **e tipos derivados** deles (`~`) |

**Novidade do Go 1.27: métodos genéricos.** Antes, só funções e tipos podiam ter parâmetros de tipo; agora um método pode declarar os seus próprios. Interfaces ainda não podem ter métodos genéricos. Este exercício usa o estilo clássico (funções), que funciona em qualquer versão.

## Ponte com C#

| C# | Go |
|---|---|
| `T Max<T>(IEnumerable<T> s) where T : IComparable<T>` | `func Max[T cmp.Ordered](s []T) T` |
| `class Stack<T>` | `type Pilha[T any] struct` |
| `where T : struct` / `class` | não existe; use constraints de tipo |
| `default(T)` | `var zero T` |
| LINQ `Select/Where/Aggregate/GroupBy` | não vem pronto; você escreve (este exercício) ou usa `slices`/`maps` |

> 💡 **Quando NÃO usar generics:** a comunidade Go é conservadora. Se uma interface resolve, prefira interface. Generics brilham em estruturas de dados (pilha, cache, fila) e em utilitários de coleção. Um `Repositorio[T]` genérico "estilo EF" costuma ser considerado sobre-engenharia em Go.

## Desafio extra

Implemente `type Cache[K comparable, V any]` com `Set(k, v)`, `Get(k) (V, bool)` e expiração por TTL. Você vai reencontrá-lo, com concorrência, no próximo exercício.

➡️ Próximo: [07-concorrencia](../07-concorrencia/README.md)
