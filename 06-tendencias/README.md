# Tendências: Go no mercado (final de 2026)

Leia um tópico a cada duas semanas, mais ou menos. Cada um tem um **mini-experimento** de 30 a 60 minutos. Esta é uma curadoria do que mais aparece em vagas, projetos open source e nas notas de versão. Não é ranking científico; confira as fontes e forme sua opinião.

## 1. A linguagem está evoluindo (Go 1.26 e 1.27)

O Go muda devagar e de propósito, mas os dois últimos releases foram densos:

- **Go 1.27 (agosto de 2026):** **métodos genéricos** (métodos com parâmetros de tipo próprios), o pacote **`encoding/json/v2`** (mais rígido e mais rápido; o `encoding/json` clássico passou a usar a implementação nova por baixo), um pacote **`uuid`** na stdlib, e o profile **`goroutineleak`** estável.
- **Go 1.26 (fevereiro de 2026):** novo garbage collector, e o **`go fix`** reescrito como ferramenta de "modernização" que atualiza o código para os idiomas novos automaticamente.
- **`testing/synctest`:** testar código com tempo e concorrência de forma determinística, sem `time.Sleep`.

🧪 **Experimento:** rode `go fix -diff ./...` no lab depois de terminar a fase 1 e veja o que ele sugere. Depois reescreva o teste `TestBuscarComTimeoutEstoura` (exercício 08) com `synctest.Test`.

## 2. Observabilidade com OpenTelemetry

Virou o padrão de fato para traces, métricas e logs, independente de fornecedor. O SDK Go é maduro, e o *OpenTelemetry Collector* é escrito em Go. Em entrevistas para backend, "como você rastreia uma requisição por 3 serviços?" é pergunta comum.

🧪 Marco M6 do projeto final.

## 3. APIs: gRPC, ConnectRPC e geração de código

- **gRPC** domina a comunicação interna entre serviços em empresas que usam Go.
- **ConnectRPC** (da Buf) é compatível com gRPC, mas também fala HTTP/JSON simples e funciona no navegador. Ganhou bastante espaço.
- **Design-first:** escrever o contrato (OpenAPI ou `.proto`) e gerar o servidor (`oapi-codegen`, `buf generate`).

🧪 Reescreva a API de tarefas como serviço Connect e chame com `curl` em JSON.

## 4. SQL tipado em vez de ORM

O ecossistema Go prefere **SQL explícito**. **`sqlc`** (SQL → código Go tipado) é provavelmente a escolha mais recomendada hoje para Postgres. Ainda existem ORMs (GORM, ent, bun), mas a tendência é "SQL + codegen". Bom contraste com o EF Core que você conhece.

🧪 Desafio 1 do módulo [Postgres](../03-dados-e-cache/01-postgres/README.md).

## 5. Filas em Postgres e workflows duráveis

- **`riverqueue/river`:** fila de jobs **dentro do Postgres**, transacional com seus dados. Resolve parte do problema da outbox sem broker extra. Para muitos sistemas, "Postgres + River" substitui RabbitMQ.
- **Temporal:** orquestração de workflows duráveis (sagas, retries longos). O servidor é escrito em Go, e o SDK Go é de primeira linha.

🧪 Reimplemente o worker de pagamento do projeto final com River e compare a complexidade.

## 6. Cloud native e plataforma

Kubernetes, Docker, Terraform, Prometheus, etcd, containerd, Istio, ArgoCD: a base do cloud native é escrita em Go. Vagas de **platform engineering / SRE** pedem Go para escrever operadores Kubernetes (`controller-runtime`, `kubebuilder`), CLIs (`cobra`) e ferramentas internas.

🧪 Crie uma CLI com `cobra` que lista as tarefas da sua API (`golab tarefas listar`).

## 7. Go na infraestrutura de IA

O treino de modelos é dominado por Python, mas a **infraestrutura em volta** usa muito Go: gateways de LLM, servidores de inferência (o Ollama é escrito em Go), bancos vetoriais, agentes e servidores **MCP** (Model Context Protocol, que tem SDK oficial em Go). Os motivos são concorrência barata, binário único e baixa latência.

🧪 Escreva um servidor MCP mínimo em Go que expõe a ferramenta "listar tarefas" da sua API.

## 8. Segurança da cadeia de suprimentos

- `govulncheck`: verifica se seu código **chama** funções com CVE conhecido (e não só se a dependência está no `go.mod`)
- Builds reprodutíveis, SBOM, e criptografia pós-quântica entrando na stdlib (o Go 1.27 adicionou `crypto/mldsa`)

🧪 `go install golang.org/x/vuln/cmd/govulncheck@latest` e rode no projeto final.

## Onde acompanhar

- Blog oficial: <https://go.dev/blog>
- Notas de cada versão: <https://go.dev/doc/devel/release>
- Newsletter *Golang Weekly*
- *Go Developer Survey* (anual, publicado no blog oficial)
- Comunidade BR: grupo Golang Brasil no Telegram, meetups e a GopherCon Brasil
