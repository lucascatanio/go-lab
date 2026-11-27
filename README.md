# 🐹 go-lab

Laboratório pessoal de Go montado sob medida: dev **C#/.NET** profissional, começando Go do zero, com foco em **backend**, **fundamentos sólidos** e **filas, mensageria e cache** (RabbitMQ, Kafka, Redis, Postgres). Ritmo de **2 a 4 h por semana**.

> Seu perfil e as decisões por trás deste lab estão em [PERFIL.md](PERFIL.md). O cronograma semana a semana está em [ROADMAP.md](ROADMAP.md).

## Comece aqui

1. Instale o ambiente: [SETUP.md](SETUP.md) (15 min)
2. Rode o primeiro programa:
   ```powershell
   cd C:\Users\catanio\Projects\go-lab
   go run ./00-boas-vindas
   ```
3. Abra [01-fundamentos/01-basico](01-fundamentos/01-basico/README.md) e faça os testes passarem.
4. Deixe o [CSHARP-PARA-GO.md](CSHARP-PARA-GO.md) aberto ao lado. É o seu "dicionário".

## Como funciona

Cada exercício é uma pasta com:

| Arquivo | Papel |
|---|---|
| `README.md` | conceito, ponte com C#, tarefa e desafio extra |
| `exercicio.go` | código com `// TODO` para você implementar |
| `exercicio_test.go` | testes que definem "pronto" (não edite; leia!) |

O ciclo é sempre: **ler → rodar o teste (vermelho) → implementar → verde → desafio extra**.

```powershell
go test ./01-fundamentos/01-basico/ -v     # um exercício
go test ./01-fundamentos/...               # uma trilha inteira
```

Travou? As soluções de referência estão em [`_solucoes/`](_solucoes/README.md). O Go ignora pastas começadas com `_`, então elas não interferem nos testes. Tente pelo menos 20 minutos antes de abrir.

## Trilhas

| # | Trilha | Formato | Precisa de Docker? |
|---|---|---|---|
| 00 | [Boas-vindas](00-boas-vindas/README.md) | programa pronto | não |
| 01 | **Fundamentos**: [básico](01-fundamentos/01-basico/README.md) · [coleções](01-fundamentos/02-colecoes/README.md) · [structs](01-fundamentos/03-structs/README.md) · [interfaces](01-fundamentos/04-interfaces/README.md) · [erros](01-fundamentos/05-erros/README.md) · [generics](01-fundamentos/06-generics/README.md) · [concorrência](01-fundamentos/07-concorrencia/README.md) · [context](01-fundamentos/08-context/README.md) | exercícios com testes | não |
| 02 | **Backend**: [API REST](02-backend/01-api-tarefas/README.md) · [middlewares e slog](02-backend/02-middlewares/README.md) | exercícios com testes | não |
| 03 | **Dados e cache**: [Postgres](03-dados-e-cache/01-postgres/README.md) · [Redis](03-dados-e-cache/02-redis/README.md) | guiado, você escreve do zero | sim |
| 04 | **Mensageria**: [RabbitMQ](04-mensageria/01-rabbitmq/README.md) · [Kafka](04-mensageria/02-kafka/README.md) · [NATS (opcional)](04-mensageria/03-nats-opcional/README.md) | guiado | sim |
| 05 | [**Projeto final**: sistema de pedidos](05-projeto-final/README.md) | projeto em marcos | sim |
| 06 | [**Tendências de mercado**](06-tendencias/README.md) | leitura + mini-experimentos | não |

As trilhas 01 e 02 são autocorrigíveis. A partir da 03 o formato muda: o guia dá a especificação e os critérios de aceite, e você escreve o código, como num trabalho de verdade.

## Infra local

```powershell
docker compose up -d postgres redis          # trilha 03
docker compose up -d rabbitmq                # RabbitMQ (painel: http://localhost:15672, guest/guest)
docker compose up -d kafka kafka-ui          # Kafka (painel: http://localhost:8085)
docker compose --profile opcional up -d nats # NATS (opcional)
docker compose down                          # derruba tudo (os dados ficam nos volumes)
docker compose down -v                       # derruba e APAGA os dados
```

## Acompanhamento

Marque seu avanço em [PROGRESSO.md](PROGRESSO.md). Quando for subir para o GitHub, veja a seção "Git" do [SETUP.md](SETUP.md#5-git-e-github).
