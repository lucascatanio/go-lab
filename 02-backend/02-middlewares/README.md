# Backend 02 · Middlewares, slog e request ID

⏱️ ~2h

```powershell
go test ./02-backend/02-middlewares/ -v
```

## Conceitos

Em Go, um middleware é só uma função que recebe um `http.Handler` e devolve outro:

```go
func Autenticar(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("Authorization") == "" {
            http.Error(w, "não autorizado", http.StatusUnauthorized)
            return                       // não chama next: interrompe a cadeia
        }
        next.ServeHTTP(w, r)             // segue para o próximo
    })
}
```

**`log/slog`** (Go 1.21+) é o logger estruturado da stdlib. Faz JSON pronto para Loki, Datadog, Elastic etc.

```go
log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
log.Info("pedido criado", "pedido_id", 42, "valor", 99.9)
// {"time":"...","level":"INFO","msg":"pedido criado","pedido_id":42,"valor":99.9}
```

**Valores no context** usam uma chave de **tipo privado** para não colidir com outros pacotes:

```go
type chaveUsuario struct{}
ctx = context.WithValue(ctx, chaveUsuario{}, "ana")
u, _ := ctx.Value(chaveUsuario{}).(string)
```

**Embedding para "decorar" interfaces:** para descobrir o status que o handler escreveu, crie um struct que embute `http.ResponseWriter` e sobrescreve só `WriteHeader`. Todos os outros métodos são promovidos automaticamente. É o padrão Decorator em 5 linhas.

## Ponte com ASP.NET Core

| ASP.NET Core | Go |
|---|---|
| `app.Use(async (ctx, next) => { ...; await next(); })` | `func(next http.Handler) http.Handler` |
| ordem de `app.UseX()` no `Program.cs` | ordem em `Encadear(h, A, B, C)` |
| `ILogger<T>` + Serilog | `*slog.Logger` |
| `HttpContext.TraceIdentifier` | request ID via context |
| `UseExceptionHandler` | middleware `Recuperar` |

## Desafio extra

1. Plugue `Encadear(..., RequestID, Logger(log), Recuperar)` no `main.go` da API de tarefas. Qual ordem faz sentido? O que acontece se `Recuperar` vier antes do `Logger`?
2. Crie um middleware `Timeout(d time.Duration)` usando `context.WithTimeout` (ou veja `http.TimeoutHandler`).

## ✅ Checkpoint da trilha 2

Você tem uma API testada, com logs estruturados e resiliente a panic. Próximo passo: trocar o repositório em memória por **Postgres** e adicionar **Redis**. A partir daqui você vai precisar do **Docker** (veja o [SETUP.md](../../SETUP.md#3-docker)).

➡️ Próximo: [03-dados-e-cache/01-postgres](../../03-dados-e-cache/01-postgres/README.md)
