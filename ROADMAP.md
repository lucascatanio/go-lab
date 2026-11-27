# Roadmap (2 a 4 h por semana)

Cerca de **24 semanas**. Se uma semana render mais, adiante; se render menos, não tem problema. O ritmo constante vale mais que a velocidade.

## Fase 1 · Fundamentos (semanas 1 a 9)

| Semana | Módulo | Entrega |
|---|---|---|
| 1 | [SETUP](SETUP.md) + [00-boas-vindas](00-boas-vindas/README.md) + [01-basico](01-fundamentos/01-basico/README.md) | Go instalado, primeiro teste verde |
| 2 | [02-colecoes](01-fundamentos/02-colecoes/README.md) | slices, maps, a pegadinha do compartilhamento |
| 3 | [03-structs](01-fundamentos/03-structs/README.md) | métodos, ponteiros, embedding |
| 4 | [04-interfaces](01-fundamentos/04-interfaces/README.md) | ⭐ o conceito mais importante |
| 5 | [05-erros](01-fundamentos/05-erros/README.md) | errors.Is/As/Join, defer, recover |
| 6 | [06-generics](01-fundamentos/06-generics/README.md) | constraints, tipos genéricos |
| 7–8 | [07-concorrencia](01-fundamentos/07-concorrencia/README.md) | ⭐ worker pool, fan-in, mutex |
| 9 | [08-context](01-fundamentos/08-context/README.md) | timeouts, cancelamento, select |

## Fase 2 · Backend com a stdlib (semanas 10 a 12)

| Semana | Módulo | Entrega |
|---|---|---|
| 10–11 | [01-api-tarefas](02-backend/01-api-tarefas/README.md) | CRUD com net/http + testes httptest |
| 12 | [02-middlewares](02-backend/02-middlewares/README.md) | slog, request ID, recover |

## Fase 3 · Dados e cache (semanas 13 a 15) · requer Docker

| Semana | Módulo | Entrega |
|---|---|---|
| 13–14 | [01-postgres](03-dados-e-cache/01-postgres/README.md) | repositório pgx, migrações com goose |
| 15 | [02-redis](03-dados-e-cache/02-redis/README.md) | cache-aside, rate limit, lock distribuído |

## Fase 4 · Mensageria (semanas 16 a 19)

| Semana | Módulo | Entrega |
|---|---|---|
| 16–17 | [01-rabbitmq](04-mensageria/01-rabbitmq/README.md) | work queue, ack, retry, DLQ |
| 18–19 | [02-kafka](04-mensageria/02-kafka/README.md) | producer, consumer group, partições |
| extra | [03-nats-opcional](04-mensageria/03-nats-opcional/README.md) | pub/sub e JetStream |

## Fase 5 · Projeto final (semanas 20 a 24)

[Sistema de pedidos](05-projeto-final/README.md): API + Postgres + outbox + Kafka/RabbitMQ + worker + cache Redis + observabilidade + Docker. É o projeto que vai para o seu GitHub como portfólio.

## Em paralelo, sem pressa

[06-tendencias](06-tendencias/README.md): leia um tópico a cada duas semanas, mais ou menos. Vários viram "desafios extras" dos módulos.

## Dicas para quem tem pouco tempo

- **Sessões curtas funcionam.** Um teste verde em 40 minutos é uma boa sessão.
- **Termine cada sessão com um commit.** `git commit -m "05-erros: ValidarUsuario"`. Na próxima vez você sabe exatamente onde parou.
- **Pule desafios extras sem culpa** na primeira passada; volte a eles depois.
- **Leia o código da stdlib.** No VS Code, `F12` em `http.HandleFunc` leva ao fonte. A stdlib do Go é bem legível e é ótimo material de estudo.
