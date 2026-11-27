# 00 · Boas-vindas

Objetivo: confirmar que o Go está instalado e entender o ciclo básico `go run`, `go build` e `go test`.

## Faça

```powershell
# na raiz do go-lab
go run ./00-boas-vindas
go run ./00-boas-vindas Catanio
go build -o bin/ola.exe ./00-boas-vindas   # gera um executável único, sem runtime para instalar
./bin/ola.exe
```

> No Linux, troque `bin/ola.exe` por `bin/ola`.

## O que observar (vindo do .NET)

- **Não existe `.csproj`.** O `go.mod` na raiz define o módulo. Cada pasta é um *package*.
- **`package main` + `func main()`** é o ponto de entrada, como o `static void Main` ou o top-level statements.
- **O binário é estático.** `go build` gera um executável que roda sem SDK nem runtime instalado. É parecido com o `dotnet publish --self-contained -p:PublishSingleFile=true`, só que é o padrão e sai bem menor.
- **Compilação cruzada é trivial:**
  ```powershell
  $env:GOOS="linux"; $env:GOARCH="amd64"; go build -o bin/ola ./00-boas-vindas
  ```
  Você gera um binário Linux no Windows. Lembre de limpar as variáveis depois (`Remove-Item Env:GOOS, Env:GOARCH`).

## Comandos que você vai usar sempre

| Comando | Para quê |
|---|---|
| `go run ./pasta` | compila e executa |
| `go test ./pasta/ -v` | roda os testes de um exercício |
| `go test ./...` | roda tudo |
| `go vet ./...` | análise estática (pega bugs comuns) |
| `gofmt -w .` | formata (o VS Code faz ao salvar) |
| `go doc fmt.Printf` | documentação no terminal |
| `go mod tidy` | ajusta as dependências do `go.mod` |

Quando estiver confortável, siga para [01-fundamentos/01-basico](../01-fundamentos/01-basico/README.md).
