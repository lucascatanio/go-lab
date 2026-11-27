# Dados 01 · Postgres com pgx

⏱️ ~4h (duas semanas) · 🐳 `docker compose up -d postgres`

A partir daqui o formato muda: **você escreve o código do zero** a partir da especificação. Não há `exercicio.go` com TODOs.

## Objetivo

Criar uma implementação de `tarefas.Repositorio` (da [API de tarefas](../../02-backend/01-api-tarefas/tarefas.go)) usando Postgres, e trocar o repositório em memória por ela **sem alterar nenhum handler**.

## Ferramentas

| Ferramenta | Para quê | Equivalente .NET |
|---|---|---|
| [`jackc/pgx/v5`](https://github.com/jackc/pgx) | driver Postgres + pool de conexões | Npgsql |
| [`pressly/goose`](https://github.com/pressly/goose) | migrações SQL versionadas | EF Migrations / FluentMigrator |
| [`sqlc`](https://sqlc.dev) (desafio) | gera código Go tipado a partir de SQL | "Dapper com codegen" |

```powershell
go get github.com/jackc/pgx/v5
go install github.com/pressly/goose/v3/cmd/goose@latest
```

## Passo a passo

### 1. Migração

Crie `03-dados-e-cache/01-postgres/migrations/00001_criar_tarefas.sql`:

```sql
-- +goose Up
CREATE TABLE tarefas (
    id         SERIAL PRIMARY KEY,
    titulo     TEXT        NOT NULL,
    concluida  BOOLEAN     NOT NULL DEFAULT false,
    criada_em  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE tarefas;
```

```powershell
$env:DATABASE_URL = "postgres://lab:lab@localhost:5432/lab?sslmode=disable"
goose -dir 03-dados-e-cache/01-postgres/migrations postgres $env:DATABASE_URL up
goose -dir 03-dados-e-cache/01-postgres/migrations postgres $env:DATABASE_URL status
```

### 2. Repositório

Crie `03-dados-e-cache/01-postgres/repo.go` com `package pgrepo`:

```go
package pgrepo

import (
    "context"
    "errors"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    tarefas "github.com/catanio/go-lab/02-backend/01-api-tarefas"
)

type Repositorio struct {
    pool *pgxpool.Pool
}

var _ tarefas.Repositorio = (*Repositorio)(nil) // o compilador cobra os métodos que faltam

func Novo(pool *pgxpool.Pool) *Repositorio { return &Repositorio{pool: pool} }

func (r *Repositorio) Buscar(ctx context.Context, id int) (tarefas.Tarefa, error) {
    var t tarefas.Tarefa
    err := r.pool.QueryRow(ctx,
        `SELECT id, titulo, concluida FROM tarefas WHERE id = $1`, id,
    ).Scan(&t.ID, &t.Titulo, &t.Concluida)
    if errors.Is(err, pgx.ErrNoRows) {
        return tarefas.Tarefa{}, tarefas.ErrNaoEncontrada // traduz o erro do driver para o domínio
    }
    return t, err
}

// TODO: Listar, Criar, Concluir, Remover
```

Dicas:
- **Criar:** `INSERT ... RETURNING id, titulo, concluida` + `.Scan(...)`.
- **Listar:** `rows, err := r.pool.Query(...)` e depois `pgx.CollectRows(rows, pgx.RowToStructByName[tarefas.Tarefa])`. Ele casa as colunas com os campos pelo nome, sem diferenciar maiúsculas. Selecione exatamente `id, titulo, concluida`: coluna sem campo correspondente dá erro.
- **Concluir:** `UPDATE ... SET concluida = true WHERE id = $1 RETURNING ...`. Sem linha retornada → `ErrNaoEncontrada`.
- **Remover:** `tag, err := r.pool.Exec(...)`. Se `tag.RowsAffected() == 0` → `ErrNaoEncontrada`.
- **Sempre** use `$1, $2` (parâmetros). Nunca concatene strings em SQL.

### 3. Main

Crie `03-dados-e-cache/01-postgres/cmd/servidor/main.go` copiando o `main.go` da API e trocando:

```go
pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
if err != nil { ... }
defer pool.Close()

handler := tarefas.NovoServidor(pgrepo.Novo(pool))
```

### 4. Teste de integração

Crie `repo_test.go` que **pula** quando não há banco, para o `go test ./...` continuar funcionando sem Docker:

```go
func novoRepoTeste(t *testing.T) *Repositorio {
    t.Helper()
    url := os.Getenv("DATABASE_URL")
    if url == "" {
        t.Skip("DATABASE_URL não definida; suba o postgres e rode as migrações")
    }
    pool, err := pgxpool.New(context.Background(), url)
    if err != nil {
        t.Fatal(err)
    }
    t.Cleanup(pool.Close)
    _, _ = pool.Exec(context.Background(), "TRUNCATE tarefas RESTART IDENTITY")
    return Novo(pool)
}
```

## Critérios de aceite

- [ ] `goose up` e `goose down` funcionam
- [ ] Os 5 métodos implementados, com `ErrNaoEncontrada` onde couber
- [ ] Testes de integração para cada método
- [ ] A API sobe com Postgres e passa no mesmo roteiro manual da trilha 02
- [ ] **Bônus de ouro:** rode os testes de `handlers_test.go` contra o repositório Postgres. Dica: extraia uma função `testarContrato(t, repo)` reutilizável

## Ponte com .NET

- `pgxpool.Pool` é o connection pool (como o `NpgsqlDataSource`). Crie **um** por processo e compartilhe.
- Não há `DbContext` nem change tracking: cada método roda seu SQL. Mais explícito, menos mágica.
- Transação: `tx, err := pool.Begin(ctx); defer tx.Rollback(ctx); ...; tx.Commit(ctx)`. O `Rollback` depois do `Commit` vira no-op, e é por isso que o `defer` é seguro. Você vai precisar disso no **outbox** do projeto final.

## Desafios extras

1. **sqlc:** escreva as queries em `queries.sql`, gere o código com `sqlc generate` e compare com o seu.
2. **Testcontainers:** troque o `t.Skip` por [`testcontainers-go`](https://golang.testcontainers.org/modules/postgres/), que sobe um Postgres descartável por teste.
3. **Paginação:** `GET /tarefas?limite=10&depois=42` com *keyset pagination* (`WHERE id > $1 ORDER BY id LIMIT $2`).

➡️ Próximo: [02-redis](../02-redis/README.md)
