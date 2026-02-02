# desafio-stress-test

CLI em Go para executar stress test HTTP com concorrência e relatório de resultados.

## Funcionalidades

- Executa requisições HTTP GET para a URL especificada
- Distribui requests entre workers conforme nível de concorrência
- Gera relatório com:
  - Tempo total de execução
  - Total de requests realizados
  - Quantidade de requests com HTTP 200
  - Distribuição de todos os códigos de status HTTP

## Requisitos

- Go `1.25.6` (conforme `go.mod`)
- Docker (opcional, para execução via container)

## Como rodar

### 1) Baixar dependências

```bash
go mod tidy
```

### 2) Ver ajuda/uso

```bash
go run . --help
```

### 3) Executar stress test

```bash
go run . --url=https://httpbin.org/status/200 --requests=100 --concurrency=10
```

Saída esperada:

```
Iniciando stress test...
- URL: https://httpbin.org/status/200
- Requests: 100
- Concurrency: 10

========== RELATÓRIO DO STRESS TEST ==========
Tempo total:            2.5s
Total de requests:      100
Requests com HTTP 200:  100

Distribuição de status HTTP:
  200 (OK): 100
===============================================
```

## Flags (comando raiz, sem subcomandos)

| Flag            | Obrigatória | Descrição                                         |
| --------------- | ----------- | ------------------------------------------------- |
| `--url`         | Sim         | URL alvo do stress test (deve conter scheme/host) |
| `--requests`    | Sim         | Total de requisições (deve ser `> 0`)             |
| `--concurrency` | Sim         | Nível de concorrência (`> 0` e `<= --requests`)   |

## Validações

O CLI valida os parâmetros antes de executar:

- `--url` ausente ou inválida → erro claro
- `--requests <= 0` → erro claro
- `--concurrency <= 0` → erro claro
- `--concurrency > --requests` → erro claro

## Build do binário

```bash
go build -o stress-test .
```

Depois:

```bash
./stress-test --url=https://example.com --requests=50 --concurrency=5
```

## Execução via Docker

### Build da imagem

```bash
docker build -t stress-test .
```

### Executar

```bash
docker run stress-test --url=https://httpbin.org/status/200 --requests=1000 --concurrency=10
```

Exemplo com diferentes status HTTP:

```bash
docker run stress-test --url=https://httpbin.org/status/500 --requests=50 --concurrency=5
```

## Estrutura do projeto

```
.
├── main.go                     # Entrypoint do binário
├── cmd/
│   ├── root.go                 # Comando raiz + flags + validação
│   └── execute.go              # Wrapper Execute()
├── internal/
│   ├── config/
│   │   └── config.go           # Struct de configuração
│   ├── runner/
│   │   └── runner.go           # Motor de execução (worker pool)
│   └── report/
│       └── report.go           # Formatação do relatório
├── Dockerfile                  # Build multi-stage para imagem mínima
├── go.mod
└── go.sum
```

## Tecnologias

- Go
- Cobra CLI
- Docker (Alpine)
