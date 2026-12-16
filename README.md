# FIAP X

Sistema que recebe um vídeo e devolve os frames em um ZIP. Hackathon da Fase 5 da Pós-Tech FIAP 15SOAT.

> Estado atual: cadastro e login prontos (Etapa 3). O envio de vídeos entra nas próximas etapas.

## Tecnologias

Go 1.27 · PostgreSQL 17 · Redis 7 · RabbitMQ 4 · MinIO · Docker Compose · GitHub Actions

## Arquitetura

```mermaid
flowchart LR
  u["Usuário"] -->|HTTPS| api["api-service"]
  api --> pg[("PostgreSQL")]
  api --> rd[("Redis")]
  api --> st[("MinIO")]
  api <--> mq[["RabbitMQ"]]
  mq <--> w["processing-worker"]
  w --> st
  mq --> n["notification-service"]
  n -->|SMTP| m["E-mail"]
```

É a arquitetura alvo. Detalhes no [modelo C4](docs/c4.md), na [RFC-001](docs/rfc/001-arquitetura-fiapx.md) e nos [ADRs](docs/README.md).

## Executar localmente

Precisa apenas do Docker. Não é necessário ter Go instalado.

```sh
docker compose up -d --build
```

Ou use os scripts, que também esperam os healthchecks:

| Ação | PowerShell | Linux e macOS |
|---|---|---|
| Subir | `./scripts/up.ps1` | `sh scripts/up.sh` |
| Derrubar | `./scripts/down.ps1` | `sh scripts/down.sh` |
| Testar | `./scripts/test.ps1` | `sh scripts/test.sh` |

Para mudar senhas ou portas, copie `.env.example` para `.env`.

| Serviço | Endereço |
|---|---|
| api-service | http://localhost:8081/health |
| processing-worker | http://localhost:8082/health |
| notification-service | http://localhost:8083/health |
| RabbitMQ (painel) | http://localhost:15672 |
| MinIO (console) | http://localhost:9001 |
| PostgreSQL | localhost:5433 |
| Redis | localhost:6379 |

Usuário padrão local: `fiapx`. A senha padrão está no `docker-compose.yml` e vale só para desenvolvimento.

## API

Com o ambiente no ar, o Swagger fica em http://localhost:8081/docs/.

| Rota | O que faz |
|---|---|
| `POST /auth/register` | Cadastra com e-mail e senha |
| `POST /auth/login` | Devolve o token JWT, válido por 1 hora |
| `GET /auth/me` | Dados do usuário autenticado (exige `Authorization: Bearer`) |

Mais em [segurança e LGPD](docs/seguranca-e-lgpd.md) e no [diagrama de sequência](docs/sequencia-autenticacao.md).

## Estrutura

```
services/<serviço>/cmd         ponto de entrada
services/<serviço>/internal    domain, usecase, adapter e infra (Clean Architecture)
internal/platform              código comum: inicialização, configuração e servidor HTTP
docs                           requisitos, C4, RFC, ADRs e Event Storming
```

## Contribuir

Veja o [CONTRIBUTING.md](CONTRIBUTING.md).
