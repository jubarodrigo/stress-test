# Stress Test CLI

CLI em Go para realizar testes de carga em serviços web. A ferramenta envia requisições HTTP concorrentes para uma URL informada e gera um relatório detalhado ao final da execução.

## Requisitos

- Go 1.22+
- Docker (opcional, para execução via container)

## Parâmetros

| Parâmetro       | Descrição                              |
|-----------------|----------------------------------------|
| `--url`         | URL do serviço a ser testado           |
| `--requests`    | Número total de requisições            |
| `--concurrency` | Número de chamadas simultâneas         |

## Execução local

```bash
go run ./cmd/stress-test --url=http://example.com --requests=100 --concurrency=10
```

Ou compile e execute o binário:

```bash
go build -o stress-test ./cmd/stress-test
./stress-test --url=http://example.com --requests=100 --concurrency=10
```

## Execução via Docker

### Build da imagem

```bash
docker build -t stress-test .
```

### Executar o teste

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Relatório

Ao final da execução, o CLI exibe no console:

- Tempo total gasto na execução
- Quantidade total de requests realizados
- Quantidade de requests com status HTTP 200
- Distribuição de outros códigos de status HTTP (404, 500, etc.)

Exemplo de saída:

```
Tempo total: 2.345s
Total de requests: 1000
Requests com status 200: 980
Outros status HTTP:
  404: 15
  500: 5
```

## Testes

```bash
go test ./...
```

## Estrutura do projeto

```
.
├── cmd/stress-test/     # Entry point da aplicação
├── internal/
│   ├── cli/             # Parsing e validação de flags
│   ├── loadtest/        # Engine de execução do teste de carga
│   └── report/          # Geração do relatório
├── Dockerfile
└── README.md
```
