# Setup

Você já tem **VS Code** e **Git**. Falta o Go e, mais adiante, o Docker.

## 1. Go

### Windows (PowerShell)

```powershell
winget install --id GoLang.Go -e
```

Feche e abra o terminal (para recarregar o PATH) e confira:

```powershell
go version     # esperado: go1.27.x ou mais novo
go env GOPATH  # normalmente C:\Users\catanio\go
```

Sem winget? Baixe o instalador `.msi` em <https://go.dev/dl/>.

### Linux (quando migrar)

```bash
# Ubuntu/Debian: o pacote da distro costuma ser antigo. Prefira o tarball oficial:
wget https://go.dev/dl/go1.27.0.linux-amd64.tar.gz      # confira a versão mais recente em go.dev/dl
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.27.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc && source ~/.bashrc
go version
```

> O `go.mod` do lab declara `go 1.24.0` como mínimo, então qualquer Go recente funciona. Se quiser usar recursos novos (como os métodos genéricos do 1.27), rode `go get go@1.27` na raiz.

## 2. VS Code

1. Instale a extensão **Go** (ID `golang.go`, mantida pelo time do Go no Google). Ao abrir a pasta `go-lab`, o VS Code já sugere, porque está em `.vscode/extensions.json`.
2. `Ctrl+Shift+P` → **Go: Install/Update Tools** → marque tudo → OK. Isso instala o `gopls` (language server), o `dlv` (debugger) e outros.
3. Pronto: formatação ao salvar, imports automáticos, e links **run test | debug test** acima de cada função de teste.

Atalhos úteis:

| Ação | Atalho |
|---|---|
| Ir para definição (inclusive da stdlib) | `F12` |
| Ver implementações de uma interface | `Ctrl+F12` |
| Renomear símbolo | `F2` |
| Rodar o teste sob o cursor | clique em `run test` acima da função |
| Debugar | `F5` (ou `debug test`) |

## 3. Docker

Só é necessário a partir da **trilha 03** (semana 13). Até lá, pode ignorar.

**Windows:** o Docker Desktop precisa do WSL2.

```powershell
wsl --install                                   # se ainda não tiver WSL2 (pede reinício)
winget install --id Docker.DockerDesktop -e
```

**Linux:** instale o Docker Engine + plugin compose pelo guia oficial da sua distro (<https://docs.docker.com/engine/install/>).

Teste:

```powershell
cd C:\Users\catanio\Projects\go-lab
docker compose up -d postgres redis
docker compose ps        # os dois devem aparecer como "healthy"
docker compose down
```

> 💡 Como você normalmente estuda no Linux, uma boa estratégia é fazer as fases 1 e 2 no Windows (só precisam do Go) e migrar para o Linux na fase 3, onde Docker e `go test -race` funcionam sem atrito.

## 4. Estrutura de pastas

```
C:\Users\catanio\Projects\go-lab\
├── go.mod                ← o "csproj/sln" do lab: um único módulo
├── docker-compose.yml    ← Postgres, Redis, RabbitMQ, Kafka, NATS
├── 00-boas-vindas\
├── 01-fundamentos\       ← 8 exercícios com testes
├── 02-backend\           ← 2 exercícios com testes
├── 03-dados-e-cache\     ← guias (Postgres, Redis)
├── 04-mensageria\        ← guias (RabbitMQ, Kafka, NATS)
├── 05-projeto-final\
├── 06-tendencias\
└── _solucoes\            ← ignorada pelo go test
```

## 5. Git e GitHub

```powershell
cd C:\Users\catanio\Projects\go-lab
git init
git add .
git commit -m "go-lab: estrutura inicial"
```

Quando for publicar, o caminho do módulo no `go.mod` deve bater com o repositório. Está como `github.com/catanio/go-lab`. Se o seu usuário do GitHub for outro:

```powershell
go mod edit -module github.com/SEU_USUARIO/go-lab
# e troque o import em 02-backend/01-api-tarefas/cmd/servidor/main.go
```

Depois, crie o repositório vazio no GitHub e:

```powershell
git remote add origin https://github.com/SEU_USUARIO/go-lab.git
git branch -M main
git push -u origin main
```

> Quer deixar as soluções fora do repositório público? Adicione `_solucoes/` ao `.gitignore` antes do primeiro commit.
