# Mensageria 02 · Kafka

⏱️ ~4h (duas semanas) · 🐳 `docker compose up -d kafka kafka-ui` · painel em <http://localhost:8085>

```powershell
go get github.com/twmb/franz-go/pkg/kgo github.com/twmb/franz-go/pkg/kadm
```

## Kafka ≠ RabbitMQ

| | RabbitMQ | Kafka |
|---|---|---|
| Modelo | fila: a mensagem some após o ack | **log**: a mensagem fica retida por tempo/tamanho |
| Leitura | cada mensagem vai para um consumidor | cada **consumer group** lê tudo; dentro do grupo, cada **partição** tem um dono |
| Releitura | não | sim: volte o offset e reprocesse |
| Ordem | por fila | **por partição** (mesma chave → mesma partição → em ordem) |
| Bom para | tarefas, comandos, roteamento flexível | eventos, streaming, integração entre serviços, auditoria |

```
Tópico "pedidos" (3 partições)
 P0: [e0][e3][e6]...   ← consumidor A do grupo "faturamento"
 P1: [e1][e4][e7]...   ← consumidor B do grupo "faturamento"
 P2: [e2][e5][e8]...   ← consumidor B do grupo "faturamento"
                         (o grupo "notificacao" lê as 3 de forma independente)
```

## Qual biblioteca?

| Lib | Notas |
|---|---|
| **`twmb/franz-go`** ✅ | Go puro, completa, rápida, muito bem mantida. **Usada neste lab.** |
| `segmentio/kafka-go` | API simples, popular, mas evolui mais devagar |
| `confluentinc/confluent-kafka-go` | wrapper da librdkafka (C): exige cgo, chato no Windows |
| `IBM/sarama` | a mais antiga; API verbosa |

## Parte 1 · Criar tópico e produzir

```go
cl, err := kgo.NewClient(kgo.SeedBrokers("localhost:9092"))
if err != nil { ... }
defer cl.Close()

adm := kadm.NewClient(cl)
_, _ = adm.CreateTopics(ctx, 3, 1, nil, "tarefas") // 3 partições, réplica 1

rec := &kgo.Record{
    Topic: "tarefas",
    Key:   []byte(strconv.Itoa(tarefa.ID)), // mesma chave → mesma partição → ordem garantida
    Value: corpo,
}
if err := cl.ProduceSync(ctx, rec).FirstErr(); err != nil { ... }
```

- [ ] Produza 30 eventos com 5 chaves diferentes. No kafka-ui, veja como se distribuem nas partições

## Parte 2 · Consumer group

```go
cl, err := kgo.NewClient(
    kgo.SeedBrokers("localhost:9092"),
    kgo.ConsumerGroup("notificacao"),
    kgo.ConsumeTopics("tarefas"),
    kgo.DisableAutoCommit(), // vamos commitar só depois de processar (at-least-once)
)

for {
    fetches := cl.PollFetches(ctx)
    if fetches.IsClientClosed() || ctx.Err() != nil {
        return
    }
    fetches.EachError(func(t string, p int32, err error) { log.Error("fetch", "erro", err) })
    fetches.EachRecord(func(r *kgo.Record) {
        processar(r) // idempotente!
    })
    if err := cl.CommitUncommittedOffsets(ctx); err != nil { ... }
}
```

- [ ] Rode 1 consumidor e depois 3 do mesmo grupo. Observe o *rebalance* nos logs
- [ ] Rode 4 consumidores para 3 partições. O que o quarto faz?
- [ ] Crie um segundo grupo (`auditoria`) e confirme que ele recebe **todos** os eventos de novo
- [ ] Reprocesse desde o início: novo grupo com `kgo.ConsumeResetOffset(kgo.NewOffset().AtStart())`

## Parte 3 · Entrega e idempotência

Com commit depois do processamento, uma queda entre "processar" e "commitar" faz o evento ser **reprocessado**. Isso é *at-least-once*, o padrão da indústria. Consequência: **o consumidor precisa ser idempotente.**

- [ ] Guarde os IDs de evento processados (tabela `eventos_processados` com PK no ID, ou `SET NX` no Redis) e ignore repetidos
- [ ] Simule: mate o consumidor com `kill -9` / Gerenciador de Tarefas no meio do lote e confirme que nada foi duplicado no efeito final

## Parte 4 · Desligamento gracioso

- [ ] Use `signal.NotifyContext` e, ao receber Ctrl+C, termine o lote atual, faça commit e chame `cl.Close()`

## Ponte com .NET

| .NET | Go |
|---|---|
| `Confluent.Kafka` `IProducer` / `IConsumer` | `kgo.Client` (um tipo faz as duas coisas) |
| `consumer.Consume()` em loop num `BackgroundService` | `PollFetches` num laço numa goroutine |
| `EnableAutoCommit = false` + `Commit()` | `kgo.DisableAutoCommit()` + `CommitUncommittedOffsets` |
| `Confluent.SchemaRegistry` | `franz-go/pkg/sr` |

## Desafios extras

1. **Transações / exactly-once** do franz-go (`kgo.TransactionalID`, `GroupTransactSession`)
2. **Schema:** troque JSON por **Protobuf** e registre o schema (o painel kafka-ui ajuda a visualizar)
3. **Lag:** use `kadm` para calcular o *consumer lag* de cada grupo, a métrica nº 1 para monitorar consumidores

➡️ Opcional: [03-nats-opcional](../03-nats-opcional/README.md) · ou siga para o [projeto final](../../05-projeto-final/README.md)
