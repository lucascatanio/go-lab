# Mensageria 01 · RabbitMQ

⏱️ ~4h (duas semanas) · 🐳 `docker compose up -d rabbitmq` · painel em <http://localhost:15672> (guest/guest)

```powershell
go get github.com/rabbitmq/amqp091-go
```

## Conceitos em 1 minuto

```
Produtor ──► Exchange ──(routing key / binding)──► Fila ──► Consumidor
```

- **Exchange** recebe e roteia: `direct` (chave exata), `topic` (curingas `tarefa.*`), `fanout` (todas as filas).
- **Fila** guarda até alguém consumir. **Ack** confirma o processamento; sem ack, a mensagem volta.
- **Prefetch (QoS)** limita quantas mensagens sem ack um consumidor segura, e é o que equilibra a carga entre workers.
- **DLX (dead-letter exchange)** recebe mensagens rejeitadas ou expiradas: é a sua DLQ.

É o modelo "fila de trabalho": cada mensagem vai para **um** consumidor e some depois do ack. Isso é o oposto do Kafka (próximo módulo).

## Parte 1 · Produtor e consumidor

Crie `04-mensageria/01-rabbitmq/cmd/produtor/main.go` e `cmd/consumidor/main.go`.

```go
import amqp "github.com/rabbitmq/amqp091-go"

conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
if err != nil { ... }
defer conn.Close()

ch, err := conn.Channel()           // "channel" AMQP: sessão leve sobre a conexão
defer ch.Close()

q, err := ch.QueueDeclare(
    "tarefas.criadas", // nome
    true,              // durable: sobrevive a restart do broker
    false,             // auto-delete
    false,             // exclusive
    false,             // no-wait
    nil,               // args
)
```

**Produtor:**

```go
corpo, _ := json.Marshal(evento)
err = ch.PublishWithContext(ctx, "", q.Name, false, false, amqp.Publishing{
    ContentType:  "application/json",
    DeliveryMode: amqp.Persistent,   // grava em disco
    MessageId:    evento.ID,         // útil para idempotência
    Body:         corpo,
})
```

**Consumidor:**

```go
_ = ch.Qos(10, 0, false)                                       // prefetch 10
msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil) // autoAck=false!

for d := range msgs {
    if err := processar(d.Body); err != nil {
        _ = d.Nack(false, false)  // requeue=false → vai para a DLX (parte 2)
        continue
    }
    _ = d.Ack(false)
}
```

- [ ] Publique 20 mensagens e rode **dois** consumidores em terminais separados. Veja a divisão do trabalho.
- [ ] Mate um consumidor no meio (Ctrl+C) com mensagens sem ack. Para onde elas vão?
- [ ] Use o **worker pool** da trilha 01 (exercício 07) para processar em paralelo dentro de um consumidor.

## Parte 2 · Retry e DLQ

```go
// DLX + DLQ
_ = ch.ExchangeDeclare("tarefas.dlx", "fanout", true, false, false, false, nil)
_, _ = ch.QueueDeclare("tarefas.criadas.dlq", true, false, false, false, nil)
_ = ch.QueueBind("tarefas.criadas.dlq", "", "tarefas.dlx", false, nil)

// Fila principal apontando para a DLX
_, _ = ch.QueueDeclare("tarefas.criadas", true, false, false, false, amqp.Table{
    "x-dead-letter-exchange": "tarefas.dlx",
    "x-queue-type":           "quorum", // filas quorum: o padrão recomendado para durabilidade no RabbitMQ 4
})
```

> ⚠️ Se a fila `tarefas.criadas` já existir (da parte 1) com outros argumentos, a declaração falha com `PRECONDITION_FAILED`. Apague a fila pelo painel antes.

- [ ] Faça `processar` falhar aleatoriamente em 30% das vezes e veja as mensagens caírem na DLQ
- [ ] Implemente **retry com limite**: filas quorum contam as entregas (`x-delivery-count` no header). Tente de novo até 3 vezes (`Nack` com `requeue=true`) e mande para a DLQ depois disso
- [ ] **Desafio:** retry com *atraso* usando uma fila de espera com `x-message-ttl` cuja DLX aponta de volta para a fila principal

## Parte 3 · Integração com a API

- [ ] Quando `POST /tarefas` criar uma tarefa, publique `{"tipo":"tarefa.criada","id":1,"titulo":"..."}`
- [ ] Um worker consome e "envia um e-mail" (um log basta)
- [ ] **Pergunta para o projeto final:** se o Postgres gravar e o RabbitMQ estiver fora do ar, o evento se perde. Como resolver? (Resposta: *outbox pattern*.)

## Ponte com .NET

| .NET | Go |
|---|---|
| `RabbitMQ.Client` | `amqp091-go` (cliente oficial mantido pela equipe do RabbitMQ) |
| MassTransit / NServiceBus | não há equivalente dominante; você escreve a "cola" (é ótimo para aprender) ou usa **Watermill** |
| `IConsumer<T>` | uma função `func(ctx, Evento) error` + o laço `for d := range msgs` |
| `BackgroundService` | uma goroutine no `main` + `signal.NotifyContext` para parar |

## Cuidados de produção

- **Reconexão:** `amqp091-go` não reconecta sozinho. Observe `conn.NotifyClose(...)` e recrie conexão e channel.
- **Publisher confirms:** `ch.Confirm(false)` + `PublishWithDeferredConfirmWithContext` para ter certeza de que o broker recebeu.
- **Um channel por goroutine.** Channels AMQP não são seguros para uso concorrente.

➡️ Próximo: [02-kafka](../02-kafka/README.md)
