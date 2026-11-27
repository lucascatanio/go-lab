# Mensageria 03 (opcional) · NATS e JetStream

⏱️ ~2h · 🐳 `docker compose --profile opcional up -d nats`

```powershell
go get github.com/nats-io/nats.go
```

## O que é?

Você perguntou, então aqui vai: **NATS** é um sistema de mensageria **escrito em Go**, open source (projeto da CNCF), conhecido por ser:

- **Leve:** um binário único de ~20 MB, sobe em milissegundos, roda até em Raspberry Pi
- **Rápido:** latência muito baixa; pub/sub "fire-and-forget" por padrão
- **Simples:** sem exchanges, partições ou zookeeper. Você publica num **subject** (`pedidos.criados`) e assina com curingas (`pedidos.*`, `pedidos.>`)

Sozinho, o NATS "core" é **at-most-once**: se ninguém estiver ouvindo, a mensagem some. Ótimo para telemetria, sinais e request/reply entre serviços.

**JetStream** é a camada de persistência embutida (é só ligar com `-js`). Com ela você ganha streams retidos em disco, consumidores duráveis, ack, replay e até **key-value store** e **object store**. Na prática, fica com características de Kafka e de RabbitMQ num servidor só.

## Por que é interessante para você

- É muito comum em projetos Go e cloud-native, e o código-fonte é uma ótima leitura de Go idiomático de alto desempenho
- Request/reply nativo (estilo RPC sobre mensageria) é trivial
- Bom contraponto para entender **trade-offs**: em uma entrevista, saber dizer *quando* usar NATS, RabbitMQ ou Kafka vale mais que saber a API de um deles

## Parte 1 · Core: pub/sub e request/reply

```go
nc, err := nats.Connect(nats.DefaultURL) // nats://127.0.0.1:4222
defer nc.Drain()

// assinante
_, _ = nc.Subscribe("tarefas.*", func(m *nats.Msg) {
    fmt.Println("recebi em", m.Subject, string(m.Data))
})

// publicador
_ = nc.Publish("tarefas.criadas", []byte(`{"id":1}`))

// request/reply
_, _ = nc.Subscribe("calc.dobro", func(m *nats.Msg) {
    n, _ := strconv.Atoi(string(m.Data))
    _ = m.Respond([]byte(strconv.Itoa(n * 2)))
})
resp, err := nc.Request("calc.dobro", []byte("21"), time.Second) // "42"
```

- [ ] Rode dois assinantes. Ambos recebem (fan-out)
- [ ] Agora use `nc.QueueSubscribe("tarefas.*", "workers", ...)` nos dois. Só um recebe cada mensagem (balanceamento)

## Parte 2 · JetStream

```go
import "github.com/nats-io/nats.go/jetstream"

js, _ := jetstream.New(nc)

_, _ = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
    Name:     "TAREFAS",
    Subjects: []string{"tarefas.>"},
})

_, _ = js.Publish(ctx, "tarefas.criadas", corpo)

cons, _ := js.CreateOrUpdateConsumer(ctx, "TAREFAS", jetstream.ConsumerConfig{
    Durable:   "notificador",
    AckPolicy: jetstream.AckExplicitPolicy,
})
cc, _ := cons.Consume(func(msg jetstream.Msg) {
    processar(msg.Data())
    _ = msg.Ack()
})
defer cc.Stop()
```

- [ ] Publique com o consumidor desligado, ligue depois e veja as mensagens chegarem (durabilidade)
- [ ] Use o **KV store** (`js.CreateKeyValue`) como um "Redis leve" para guardar configurações

## Comparação final (preencha você!)

| Critério | RabbitMQ | Kafka | NATS JetStream |
|---|---|---|---|
| Operação / footprint | | | |
| Modelo (fila / log) | | | |
| Releitura histórica | | | |
| Roteamento flexível | | | |
| Quando eu escolheria | | | |
