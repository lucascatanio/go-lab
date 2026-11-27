# Projeto final · Sistema de pedidos

⏱️ ~5 semanas · 🐳 todos os serviços · 🎯 vai para o seu GitHub como portfólio

Um sistema pequeno, mas com os problemas reais que aparecem em entrevistas e no dia a dia: consistência entre banco e fila, idempotência, cache, observabilidade e desligamento gracioso.

## Arquitetura

```
                 ┌──────────────┐
  HTTP ────────► │  api-pedidos │──── cache ────► Redis
                 └──────┬───────┘
                        │ 1 transação: INSERT pedido + INSERT outbox
                        ▼
                    Postgres
                        │
                 ┌──────┴───────┐
                 │   relay      │  lê a outbox e publica
                 └──────┬───────┘
                        ▼
                 Kafka: "pedidos.eventos"
                 ┌──────┴────────────────┐
                 ▼                       ▼
        ┌────────────────┐      ┌─────────────────┐
        │ worker-estoque │      │ worker-pagamento│──► RabbitMQ "pagamentos" (retry + DLQ)
        └────────────────┘      └─────────────────┘
```

## Estrutura sugerida

Este é um **módulo Go separado** (tem o próprio `go.mod`), como um repositório real:

```
05-projeto-final/
├── go.mod                     ← go mod init github.com/catanio/pedidos
├── cmd/
│   ├── api/main.go
│   ├── relay/main.go
│   └── worker/main.go         ← flag -tipo=estoque|pagamento
├── internal/                  ← o compilador impede import de fora do módulo
│   ├── pedido/                ← domínio: Pedido, Item, regras, erros, interface Repositorio
│   ├── postgres/              ← implementação do repositório + outbox
│   ├── cache/                 ← decorator Redis
│   ├── eventos/               ← tipos de evento + publicador Kafka
│   ├── pagamento/             ← consumidor RabbitMQ
│   └── httpapi/               ← handlers + middlewares (reaproveite a trilha 02!)
├── migrations/
├── Dockerfile
└── README.md                  ← documente para quem for ver seu GitHub
```

> 💡 `internal/` é o equivalente do `internal` do C#, mas aplicado a pastas: só o código dentro do mesmo módulo pode importar.

## Marcos

### M1 · API de pedidos + Postgres (1 semana)
- [ ] `POST /pedidos` `{cliente_id, itens:[{produto_id, quantidade, preco_centavos}]}` → 201
- [ ] `GET /pedidos/{id}` e `GET /clientes/{id}/pedidos`
- [ ] Valores em **centavos (`int64`)**, nunca `float64`
- [ ] Validação com `errors.Join` e erro de domínio → status HTTP (400/404/409)
- [ ] Testes de handler (httptest) e de repositório (integração)

### M2 · Outbox pattern (1 semana)
O problema: gravar no banco **e** publicar na fila não é atômico. Se um dos dois falhar, o sistema fica inconsistente.

- [ ] Tabela `outbox(id uuid, tipo text, payload jsonb, criado_em, publicado_em null)`
- [ ] Na **mesma transação** do pedido, insira o evento `pedido.criado` na outbox
- [ ] `relay`: a cada 500 ms, `SELECT ... WHERE publicado_em IS NULL ORDER BY criado_em LIMIT 100 FOR UPDATE SKIP LOCKED`, publica no Kafka e marca como publicado
- [ ] Rode **dois** relays ao mesmo tempo e prove que não há duplicação (é para isso que serve o `SKIP LOCKED`)

### M3 · Kafka (meia semana)
- [ ] Tópico `pedidos.eventos`, chave = `pedido_id` (ordem por pedido)
- [ ] `worker-estoque` (grupo `estoque`) consome `pedido.criado` e reserva o estoque
- [ ] Consumidor **idempotente** (tabela `eventos_processados`)

### M4 · RabbitMQ para pagamentos (meia semana)
- [ ] `worker-pagamento` consome do Kafka e publica um **comando** `cobrar` no RabbitMQ
- [ ] Consumidor de pagamento com gateway falso que falha 30% das vezes → retry ×3 → DLQ
- [ ] Ao aprovar: evento `pedido.pago` (via outbox!)
- [ ] Anote no README do projeto **por que** usar Kafka para eventos e RabbitMQ para comandos

### M5 · Cache e idempotência na API (meia semana)
- [ ] Cache-aside em `GET /pedidos/{id}` com invalidação em mudança de status
- [ ] Header `Idempotency-Key` no `POST /pedidos`: a mesma chave em 24 h devolve a mesma resposta (Redis `SET NX`)
- [ ] Rate limit por cliente

### M6 · Observabilidade (1 semana)
- [ ] `slog` em JSON com `request_id` e `pedido_id` em todas as linhas
- [ ] **OpenTelemetry**: traces da API → Kafka → worker (propague o contexto nos headers da mensagem)
- [ ] Adicione Jaeger (ou Grafana LGTM) ao `docker-compose.yml` e veja o trace ponta a ponta
- [ ] `/healthz` (vivo) e `/readyz` (Postgres, Redis e Kafka acessíveis)
- [ ] `net/http/pprof` atrás de uma porta interna

### M7 · Entrega (meia semana)
- [ ] `Dockerfile` multi-stage com imagem final `gcr.io/distroless/static` (o binário Go fica com ~15 MB)
- [ ] Serviços da aplicação no compose, `docker compose up` sobe tudo
- [ ] **GitHub Actions:** `go vet`, `staticcheck`, `go test -race`, build da imagem
- [ ] README com diagrama, como rodar e as decisões de arquitetura

## Dockerfile de referência

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/api /api
USER nonroot
ENTRYPOINT ["/api"]
```

## Perguntas para responder no README do projeto

Treino de entrevista:
1. O que acontece se o relay publicar no Kafka e cair antes de marcar `publicado_em`?
2. Como garantir que dois eventos do mesmo pedido sejam processados em ordem?
3. Por que não usar uma transação distribuída (2PC) entre Postgres e Kafka?
4. Como você faria o rollback de um pedido se o pagamento for para a DLQ? (pesquise *saga* / *compensação*)
