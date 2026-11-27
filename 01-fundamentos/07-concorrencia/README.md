# 07 · Concorrência: goroutines e channels

⏱️ ~4h (duas semanas). É o motivo de muita gente escolher Go. Vale ir devagar.

```powershell
go test ./01-fundamentos/07-concorrencia/ -v
```

No Linux (ou WSL), rode também com o **detector de corrida**:

```bash
go test -race ./01-fundamentos/07-concorrencia/
```

> No Windows, `-race` exige um compilador C (gcc/MinGW) instalado. Por isso a sugestão de rodar no Linux.

## Conceitos

**Goroutine** é uma função rodando concorrentemente. Custa ~2 KB de stack. Você pode ter centenas de milhares.

```go
go processar(item)   // dispara e segue em frente
```

**Channel** é um cano tipado para goroutines conversarem:

```go
ch := make(chan int)      // sem buffer: envio bloqueia até alguém receber
buf := make(chan int, 10) // com buffer de 10

ch <- 42       // envia
v := <-ch      // recebe
v, ok := <-ch  // ok=false se o channel foi fechado
close(ch)      // só quem ENVIA fecha
for v := range ch { } // lê até fechar
```

**`sync.WaitGroup`** espera um grupo de goroutines terminar:

```go
var wg sync.WaitGroup
for _, item := range itens {
    wg.Add(1)
    go func() {
        defer wg.Done()
        processar(item)   // Go 1.22+: cada iteração tem sua própria variável `item`
    }()
}
wg.Wait()
```

**`sync.Mutex`** protege estado compartilhado. Lema do Go: *"Não comunique compartilhando memória; compartilhe memória comunicando."* Prefira channels para fluxo de dados; mutex para proteger um contador ou um map.

**Padrões que este exercício treina:**
- **Worker pool:** N goroutines consumindo de um channel de jobs. É a base de qualquer consumidor de fila (RabbitMQ, Kafka) que você vai escrever.
- **Fan-in:** vários produtores, um channel de saída.

## Ponte com C#

| C# | Go |
|---|---|
| `Task.Run(() => ...)` | `go func() { ... }()` |
| `await Task.WhenAll(tasks)` | `wg.Wait()` (ou `errgroup.Wait()`) |
| `Channel<T>` (System.Threading.Channels) | `chan T` (nativo da linguagem) |
| `lock (obj) { }` | `mu.Lock(); defer mu.Unlock()` |
| `Interlocked.Increment` | `atomic.Int64.Add(1)` |
| `ConcurrentDictionary` | `sync.Map` ou `map` + `sync.RWMutex` |
| `Parallel.ForEach(..., MaxDegreeOfParallelism=4)` | worker pool (este exercício) |
| `async`/`await` "colorindo" as funções | não existe: qualquer função pode rodar em goroutine |

> 💡 Em Go **não há async/await**. Código bloqueante é normal e barato, porque o runtime multiplexa goroutines em threads do SO. Uma chamada HTTP "síncrona" dentro de uma goroutine não trava nada.

## Armadilhas

- **Goroutine leak:** goroutine bloqueada para sempre num channel que ninguém lê. O Go 1.27 tornou estável o profile `goroutineleak` em `/debug/pprof/goroutineleak` para caçar isso.
- **Fechar channel duas vezes** ou **enviar em channel fechado** dá panic.
- **Map comum não é thread-safe.** Acesso concorrente pode derrubar o programa com `fatal error: concurrent map writes`.

## Desafio extra

Reescreva `ProcessarEmParalelo` usando `golang.org/x/sync/errgroup` com `g.SetLimit(workers)`. É como se faz em produção. Rode `go get golang.org/x/sync` na raiz.

➡️ Próximo: [08-context](../08-context/README.md)
