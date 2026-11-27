# Progresso

Marque com `[x]` conforme avança. Anote dúvidas e descobertas. Isso vira material de revisão.

## Fase 1 · Fundamentos
- [ ] Setup concluído (`go version` funciona)
- [ ] 00 · boas-vindas
- [ ] 01 · básico
- [ ] 02 · coleções
- [ ] 03 · structs
- [ ] 04 · interfaces
- [ ] 05 · erros
- [ ] 06 · generics
- [ ] 07 · concorrência (com `-race` no Linux)
- [ ] 08 · context
- [ ] ✅ `go test ./01-fundamentos/...` todo verde

## Fase 2 · Backend
- [ ] API de tarefas
- [ ] Middlewares
- [ ] Middlewares plugados no `main.go` da API

## Fase 3 · Dados e cache
- [ ] Docker funcionando (`docker compose up -d postgres redis`)
- [ ] Repositório Postgres + migrações
- [ ] Cache Redis (cache-aside)
- [ ] Rate limiter com Redis

## Fase 4 · Mensageria
- [ ] RabbitMQ: produtor e consumidor
- [ ] RabbitMQ: retry + DLQ
- [ ] Kafka: produtor e consumer group
- [ ] Kafka: commit manual / at-least-once
- [ ] (opcional) NATS + JetStream

## Fase 5 · Projeto final
- [ ] M1 · API de pedidos + Postgres
- [ ] M2 · Outbox
- [ ] M3 · Publicação em Kafka
- [ ] M4 · Worker de pagamento (RabbitMQ)
- [ ] M5 · Cache e idempotência
- [ ] M6 · Observabilidade
- [ ] M7 · Dockerfile + CI no GitHub Actions
- [ ] 🚀 Publicado no GitHub

## Anotações

<!-- Ex.: "slices compartilham o array! usar slices.Clone quando precisar de cópia" -->
