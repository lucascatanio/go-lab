# C# → Go: dicionário de bolso

## Linguagem

| C# | Go | Observação |
|---|---|---|
| `namespace X` | `package x` | um package por pasta |
| `using System.Text;` | `import "strings"` | import não usado é **erro de compilação** |
| `public` / `private` / `internal` | `Maiuscula` / `minuscula` | a visibilidade é por **package**, não por classe |
| `var x = 10;` | `x := 10` | |
| `int? x = null;` | `var x *int` ou `(valor, ok)` | não há `Nullable<T>` |
| `string.Empty`, `0`, `false` | zero values: `""`, `0`, `false`, `nil` | toda variável nasce inicializada |
| `class` | `struct` + métodos | sem classes, sem herança |
| `: BaseClass` | embedding (`struct { Base }`) | composição |
| `: IInterface` | nada (implícito) | basta ter os métodos |
| `enum Cor { Azul, Verde }` | `type Cor int` + `const ( Azul Cor = iota; Verde )` | |
| `object` | `any` | |
| `T Metodo<T>() where T : ...` | `func Metodo[T constraint]() T` | |
| `public int Idade { get; set; }` | campo exportado `Idade int` | sem properties |
| `override ToString()` | `func (t T) String() string` | interface `fmt.Stringer` |
| `static` | funções/variáveis de package | |
| extension methods | não existem | escreva uma função |
| sobrecarga de métodos | não existe | nomes diferentes ou variádicos |
| `operator +` | não existe | |
| `?.` / `??` | não existem | `if x != nil { }` |
| `switch` com `break` | `switch` sem `break` | `fallthrough` explícito se precisar |
| `foreach (var x in lista)` | `for _, x := range lista` | |
| `while (cond)` | `for cond` | |
| `$"Olá {nome}"` | `fmt.Sprintf("Olá %s", nome)` | |
| `record Pessoa(string Nome)` | `type Pessoa struct{ Nome string }` | structs já são comparáveis com `==` |

## Erros

| C# | Go |
|---|---|
| `throw new X()` | `return fmt.Errorf("contexto: %w", err)` |
| `try { } catch (X ex) { }` | `if err != nil { }` + `errors.Is` / `errors.As` |
| `finally` / `using` | `defer` |
| `AggregateException` | `errors.Join` |
| exceção para bug fatal | `panic` (raro) |

## Assíncrono e concorrência

| C# | Go |
|---|---|
| `async Task<T> F()` | `func F() T` (comum, bloqueante) |
| `await F()` | `F()` |
| `Task.Run(...)` | `go f()` |
| `Task.WhenAll` | `sync.WaitGroup` / `errgroup.Group` |
| `Task.WhenAny` | `select` |
| `CancellationToken` | `context.Context` |
| `Channel<T>` | `chan T` |
| `lock` | `sync.Mutex` |
| `SemaphoreSlim(4)` | `make(chan struct{}, 4)` ou `errgroup.SetLimit(4)` |
| `ConcurrentDictionary` | `sync.Map` ou `map` + `sync.RWMutex` |

## Ecossistema

| .NET | Go |
|---|---|
| `dotnet new` / `.csproj` / `.sln` | `go mod init` / `go.mod` / `go.work` |
| NuGet | módulos Go (`go get`), direto de repositórios git |
| `dotnet build` / `run` / `test` | `go build` / `run` / `test` |
| `dotnet format` | `gofmt` (sem discussão de estilo, todo mundo usa) |
| Roslyn analyzers | `go vet`, `staticcheck`, `golangci-lint` |
| xUnit / NUnit | `testing` (stdlib) + table-driven tests |
| Moq | interfaces pequenas + fakes escritos à mão (ou `gomock`) |
| FluentAssertions | `testify/assert` (popular, mas opcional) |
| BenchmarkDotNet | `func BenchmarkX(b *testing.B)` (stdlib) |
| ASP.NET Core | `net/http` (stdlib) · chi · Gin · Echo |
| Minimal APIs | `mux.HandleFunc("GET /x/{id}", ...)` |
| DI container | injeção manual via construtores (ou `wire`/`fx` em projetos grandes) |
| `IOptions<T>` / appsettings.json | struct de config + variáveis de ambiente (`envconfig`, `koanf`) |
| `ILogger` / Serilog | `log/slog` |
| EF Core | `pgx` / `database/sql` + **sqlc**; ORM: GORM, ent, bun |
| Dapper | `sqlx` ou `pgx` puro |
| MassTransit | sem equivalente dominante: `amqp091-go` / `franz-go` direto, ou Watermill |
| Polly | `cenkalti/backoff`, `sony/gobreaker`, ou à mão com `context` |
| Swashbuckle | `swaggo/swag`, ou design-first com `oapi-codegen` |
| gRPC (Grpc.AspNetCore) | `google.golang.org/grpc` ou ConnectRPC |
| OpenTelemetry .NET | `go.opentelemetry.io/otel` |
| Hangfire | `riverqueue/river` (jobs em Postgres), `asynq` (Redis) |

## Mentalidade

- **Simplicidade > abstração.** Em Go, código "chato" e explícito é elogio.
- **Pacotes pequenos e coesos**, nomeados pelo que fornecem (`pedido`, `pagamento`), não por camada técnica genérica (`utils`, `helpers`, `services`).
- **Aceite interfaces, retorne structs.**
- **Faça o zero value ser útil** (`var p Pilha[int]` já funciona; `var mu sync.Mutex` já funciona).
- **Erros são parte do fluxo normal.** Não os esconda.
