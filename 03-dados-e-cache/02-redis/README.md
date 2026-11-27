# Dados 02 · Redis: cache, rate limit e lock distribuído

⏱️ ~2h · 🐳 `docker compose up -d postgres redis`

```powershell
go get github.com/redis/go-redis/v9
```

## Parte 1 · Cache-aside com o padrão Decorator

Crie `03-dados-e-cache/02-redis/cache.go` com um tipo que **envolve** qualquer `tarefas.Repositorio`:

```go
type RepositorioComCache struct {
    tarefas.Repositorio            // embedding: todos os métodos são repassados por padrão
    rdb *redis.Client
    ttl time.Duration
}

var _ tarefas.Repositorio = (*RepositorioComCache)(nil)

// Sobrescreva só o que importa:
func (c *RepositorioComCache) Buscar(ctx context.Context, id int) (tarefas.Tarefa, error) {
    chave := fmt.Sprintf("tarefa:%d", id)

    if b, err := c.rdb.Get(ctx, chave).Bytes(); err == nil {
        var t tarefas.Tarefa
        if json.Unmarshal(b, &t) == nil {
            return t, nil                         // HIT
        }
    } else if !errors.Is(err, redis.Nil) {
        // Redis fora do ar? Registre e siga para o banco. Cache nunca derruba a aplicação.
    }

    t, err := c.Repositorio.Buscar(ctx, id)       // MISS → fonte de verdade
    if err != nil {
        return t, err
    }
    if b, err := json.Marshal(t); err == nil {
        _ = c.rdb.Set(ctx, chave, b, c.ttl).Err()
    }
    return t, nil
}
```

**Sua tarefa:**
- [ ] Invalide o cache (`rdb.Del`) em `Concluir` e `Remover`
- [ ] Componha no `main`: `tarefas.NovoServidor(cache.Novo(pgrepo.Novo(pool), rdb, 5*time.Minute))`
- [ ] Prove que funciona: no `redis-cli` (`docker compose exec redis redis-cli`), rode `MONITOR` e faça dois GETs seguidos
- [ ] Teste: use um repositório fake que conta chamadas e verifique que o segundo `Buscar` não chega nele

> 💡 Repare que este é o padrão **Decorator** sem nenhum framework. Em .NET você usaria Scrutor ou registraria um decorator no container de DI. Em Go: uma struct e embedding.

## Parte 2 · Rate limiter (janela fixa)

Middleware que limita cada IP a N requisições por minuto:

```go
func LimitarTaxa(rdb *redis.Client, limite int64, janela time.Duration) func(http.Handler) http.Handler
```

Algoritmo:
1. `chave := "rl:" + ip + ":" + strconv.FormatInt(time.Now().Unix()/int64(janela.Seconds()), 10)`
2. `n, err := rdb.Incr(ctx, chave).Result()`
3. Se `n == 1` → `rdb.Expire(ctx, chave, janela)`
4. Se `n > limite` → `429 Too Many Requests` com o header `Retry-After`

- [ ] Implemente e teste com um loop de requisições
- [ ] **Desafio:** isso tem uma corrida entre `INCR` e `EXPIRE`. Resolva com `rdb.TxPipelined` ou um script Lua (`redis.NewScript`)

## Parte 3 · Lock distribuído

Garantir que só uma instância rode um job por vez:

```go
token := novoTokenAleatorio()
ok, err := rdb.SetNX(ctx, "lock:relatorio", token, 30*time.Second).Result()
if !ok {
    return // outra instância está com o lock
}
defer liberar(ctx, rdb, "lock:relatorio", token)
```

- [ ] Implemente `liberar` só apagando a chave **se o valor ainda for o seu token** (script Lua com `GET` + `DEL`). Por que não basta um `DEL`?
- [ ] Rode dois processos ao mesmo tempo e veja só um pegar o lock

## Ponte com .NET

| .NET | Go |
|---|---|
| `IDistributedCache` + StackExchange.Redis | `go-redis/v9` direto |
| `AddStackExchangeRedisCache` | `redis.NewClient(&redis.Options{Addr: "localhost:6379"})` |
| `AspNetCoreRateLimit` / `RateLimiter` middleware | seu middleware (ou `go-redis/redis_rate`) |
| RedLock.net | lock com `SET NX PX` (parte 3) |

## Para saber mais

- **Valkey** é o fork open source do Redis mantido pela Linux Foundation desde 2024, e vários provedores de nuvem migraram para ele. O protocolo é compatível, e o mesmo cliente `go-redis` funciona.
- Para cache **em memória** no próprio processo (L1), veja `ristretto` ou `otter`. Combinado com Redis (L2), forma um cache em dois níveis.

➡️ Próximo: [04-mensageria/01-rabbitmq](../../04-mensageria/01-rabbitmq/README.md)
