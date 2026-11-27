# 05 · Erros, defer e panic

⏱️ ~2h

```powershell
go test ./01-fundamentos/05-erros/ -v
```

## Conceitos

**Erro é um valor**, não uma exceção. Você vai escrever muito isto:

```go
arq, err := os.Open("dados.txt")
if err != nil {
    return fmt.Errorf("abrir dados: %w", err) // embrulha com contexto e devolve
}
defer arq.Close() // roda quando a função retornar (como um finally / using)
```

No início parece verboso. A vantagem: todo ponto de falha fica visível no código, e não existe exceção "voando" por 10 camadas.

**Três formas de erro:**

```go
// 1. Sentinel: valor fixo, comparado com errors.Is
var ErrNaoEncontrado = errors.New("não encontrado")

// 2. Tipo customizado: carrega dados, extraído com errors.As
type ErroValidacao struct{ Campo string }
func (e *ErroValidacao) Error() string { return "campo inválido: " + e.Campo }

// 3. Embrulhado com contexto: %w preserva o erro original na cadeia
return fmt.Errorf("buscar pedido %d: %w", id, ErrNaoEncontrado)
```

**Verificando:**

```go
if errors.Is(err, ErrNaoEncontrado) { /* 404 */ }

var ev *ErroValidacao
if errors.As(err, &ev) { /* 400, usa ev.Campo */ }
```

**`errors.Join`** combina vários erros em um só (útil em validação).

**`panic`/`recover`** existem, mas são para bugs e situações irrecuperáveis (índice fora do slice, map nil), **não para fluxo de negócio**. Servidores HTTP usam `recover` num middleware para não derrubar o processo. Você vai implementar isso em 02-backend.

## Ponte com C#

| C# | Go |
|---|---|
| `throw new NotFoundException()` | `return ErrNaoEncontrado` |
| `catch (NotFoundException)` | `if errors.Is(err, ErrNaoEncontrado)` |
| `catch (ValidationException ex)` | `var ev *ErroValidacao; errors.As(err, &ev)` |
| `new Exception("msg", inner)` | `fmt.Errorf("msg: %w", inner)` |
| `AggregateException` | `errors.Join(...)` |
| `finally` / `using` | `defer` |
| `ex.StackTrace` | não existe por padrão; o contexto vem das mensagens embrulhadas |

## Desafio extra

Use `defer` para medir quanto tempo uma função demora:

```go
func medir(nome string) func() {
    inicio := time.Now()
    return func() { fmt.Println(nome, time.Since(inicio)) }
}

func Lenta() {
    defer medir("Lenta")()   // repare nos () no final. Por quê?
    time.Sleep(100 * time.Millisecond)
}
```

➡️ Próximo: [06-generics](../06-generics/README.md)
