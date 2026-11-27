# Backend 01 · API REST de tarefas com net/http

⏱️ ~4h (duas semanas)

```powershell
go test ./02-backend/01-api-tarefas/ -v
go run ./02-backend/01-api-tarefas/cmd/servidor    # sobe em http://localhost:8080
```

## Objetivo

Construir uma API CRUD **só com a biblioteca padrão**. Desde o Go 1.22, o `http.ServeMux` entende método e parâmetros de rota. Para APIs simples, muita gente nem usa framework.

## Arquivos

| Arquivo | Estado |
|---|---|
| `tarefas.go` | ✅ pronto: modelo, interface `Repositorio`, repositório em memória, helpers JSON |
| `handlers.go` | ✏️ **você implementa** `NovoServidor` |
| `handlers_test.go` | os testes que definem o contrato da API |
| `cmd/servidor/main.go` | ✅ pronto: sobe o servidor com *graceful shutdown* |

## Conceitos

```go
mux := http.NewServeMux()

mux.HandleFunc("GET /tarefas/{id}", func(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")       // string: converta com strconv.Atoi
    ctx := r.Context()            // repasse ao repositório!
    ...
})

// Ler JSON do corpo
var entrada struct{ Titulo string `json:"titulo"` }
if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil { /* 400 */ }

// Responder
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated)   // ANTES de escrever o corpo
json.NewEncoder(w).Encode(tarefa)
```

**Pegadinha do JSON:** um slice `nil` vira `null`; um slice vazio `[]Tarefa{}` vira `[]`. Clientes esperam `[]`. O primeiro teste pega isso.

**Testes HTTP sem rede:** `httptest.NewRecorder()` + `handler.ServeHTTP(rec, req)` testam o handler em memória, em microssegundos. É o equivalente ao `WebApplicationFactory` do ASP.NET, só que bem mais simples.

## Ponte com ASP.NET Core

| ASP.NET Core | Go |
|---|---|
| `app.MapGet("/tarefas/{id}", ...)` (Minimal API) | `mux.HandleFunc("GET /tarefas/{id}", ...)` |
| `[FromRoute] int id` | `strconv.Atoi(r.PathValue("id"))` |
| `[FromBody] Dto dto` | `json.NewDecoder(r.Body).Decode(&dto)` |
| `Results.Created(...)` | `w.WriteHeader(201)` + encode |
| `IServiceCollection.AddScoped<IRepo, Repo>()` | passar `repo` como parâmetro de `NovoServidor` (injeção manual) |
| `IHostApplicationLifetime` / graceful shutdown | `signal.NotifyContext` + `srv.Shutdown(ctx)` (veja `main.go`) |
| Kestrel | `net/http` já é um servidor de produção |

## Frameworks: quando usar?

O mercado usa bastante **chi** (fiel à stdlib, só adiciona roteamento e middlewares), **Gin** e **Echo** (mais "baterias inclusas") e **Fiber** (API parecida com Express). Aprender primeiro a stdlib faz qualquer um deles ficar óbvio depois.

## Desafio extra

1. Adicione `GET /tarefas?concluida=true` para filtrar (`r.URL.Query().Get("concluida")`).
2. Limite o tamanho do corpo com `http.MaxBytesReader(w, r.Body, 1<<20)`.
3. Escreva um teste para um repositório que sempre falha (crie um `repoQuebrado` no teste) e garanta que a API responde 500.

➡️ Próximo: [02-middlewares](../02-middlewares/README.md)
