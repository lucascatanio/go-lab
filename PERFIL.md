# Perfil e objetivos

Resumo da entrevista que guiou a montagem deste lab (novembro de 2026).

## Quem é você

| | |
|---|---|
| Experiência | Desenvolvedor profissional |
| Linguagem principal | C# / .NET |
| Go | Nunca usou |
| Ambiente | Estuda normalmente no **Linux**; o lab começa no **Windows** e depois vai para o GitHub |
| Já instalado no Windows | VS Code, Git |
| Falta instalar | Go, Docker Desktop (só a partir da trilha 03) |
| Tempo | **2 a 4 h por semana** |
| Formato preferido | **Misto**: exercícios curtos com testes + um projeto final |

## Objetivos

1. **Backend / APIs**: construir serviços HTTP idiomáticos em Go.
2. **Fundamentos sólidos**: dominar a linguagem de verdade (interfaces, erros, concorrência, context), e não só "escrever C# com sintaxe de Go".
3. **Filas, mensageria e cache**: RabbitMQ, Kafka, Redis e Postgres na prática.
4. **Tendências de mercado**: saber o que o mercado usa com Go hoje.

## Decisões de design do lab (e por quê)

- **Ponte com C# em todo exercício.** Você já sabe programar. O atrito real é desaprender hábitos (exceções, herança, async/await, DI container), então cada README tem uma tabela "C# → Go".
- **Biblioteca padrão primeiro.** As trilhas 01 e 02 não usam nenhuma dependência externa. Quem entende `net/http`, `context` e `slog` aprende qualquer framework em uma tarde.
- **Testes como especificação.** O formato koans/katas dá feedback imediato e combina com sessões curtas de 1 a 2 h.
- **Módulos pequenos.** Cada exercício cabe em uma ou duas sessões. Com 2 a 4 h/semana, o roteiro completo leva cerca de **6 meses**.
- **Interface `Repositorio` desde a trilha 02.** A mesma API de tarefas vai ganhar Postgres, cache Redis e eventos em fila sem mudar os handlers. É o mesmo raciocínio de DI do .NET, feito do jeito Go.
- **Kafka + RabbitMQ, e NATS opcional.** Os dois primeiros são os que mais aparecem em vagas. NATS ficou como extra porque é muito usado no ecossistema Go (você perguntou o que é; está explicado no módulo).
- **Docker só quando necessário.** Até a trilha 02 nada de infra; daí em diante, um único `docker-compose.yml`. Como você estuda no Linux, as trilhas 03 a 05 rodam igual lá.
