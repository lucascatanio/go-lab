# 08 · context.Context e select

⏱️ ~2h · Fecha a trilha de fundamentos. Tudo no backend Go passa um `ctx` adiante.

```powershell
go test ./01-fundamentos/08-context/ -v
```

## Conceitos

**`context.Context`** carrega três coisas através das chamadas: **cancelamento**, **prazo (deadline)** e valores do escopo da requisição (request ID, usuário).

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel() // SEMPRE chame cancel para liberar recursos

linhas, err := db.Query(ctx, "SELECT ...")  // drivers respeitam o ctx
req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
```

Convenção: `ctx` é **sempre o primeiro parâmetro** e nunca fica guardado dentro de struct.

**`select`** espera em vários channels e executa o primeiro que ficar pronto:

```go
select {
case msg := <-mensagens:
    processar(msg)
case <-ctx.Done():
    return ctx.Err()             // context.Canceled ou context.DeadlineExceeded
case <-time.After(time.Second):
    fmt.Println("nada em 1s")
}
```

**Em um servidor HTTP**, `r.Context()` é cancelado quando o cliente desconecta. Se você repassar esse ctx ao banco, a query é abortada sozinha. Economia de recursos de graça.

## Ponte com C#

| C# | Go |
|---|---|
| `CancellationToken ct` | `ctx context.Context` |
| `new CancellationTokenSource(TimeSpan.FromSeconds(2))` | `context.WithTimeout(ctx, 2*time.Second)` |
| `cts.Cancel()` | `cancel()` |
| `ct.ThrowIfCancellationRequested()` | `if err := ctx.Err(); err != nil { return err }` |
| `OperationCanceledException` | `context.Canceled` / `context.DeadlineExceeded` |
| `await Task.WhenAny(t1, t2)` | `select` em dois channels |
| `HttpContext.RequestAborted` | `r.Context()` |
| `AsyncLocal<T>` / `HttpContext.Items` | `context.WithValue` (use com parcimônia) |

## ✅ Checkpoint da trilha 1

Rode tudo:

```powershell
go test ./01-fundamentos/...
```

Se tudo estiver verde, você já sabe o essencial da linguagem. Atualize o [PROGRESSO.md](../../PROGRESSO.md) e siga para o backend.

➡️ Próximo: [02-backend/01-api-tarefas](../../02-backend/01-api-tarefas/README.md)
