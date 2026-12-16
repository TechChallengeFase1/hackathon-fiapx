# RFC-001: Arquitetura de processamento de vídeos orientada a eventos

- **Data:** 15/12/2026
- **Status:** Aberta para comentários

## Resumo

Reconstruir o FIAP X como três serviços que se comunicam por fila, para processar vários vídeos em paralelo sem perder pedidos em picos.

## Problema

O projeto base é um único programa em Go que processa o vídeo dentro da própria requisição. Na análise dele:

- uploads no mesmo segundo colidem: um dos dois falhou em 5 de 6 rodadas;
- o vídeo que falha fica esquecido em `uploads/`;
- não há login, e os ZIPs abrem para qualquer pessoa;
- não há banco, fila nem separação por usuário.

O hackathon exige processamento simultâneo, nenhuma requisição perdida, acesso por usuário e senha, listagem de status, aviso de erro, persistência, escalabilidade, testes e CI/CD. Os detalhes estão em [requisitos.md](../requisitos.md).

## Proposta técnica

| Parte | Responsabilidade |
|---|---|
| api-service | Autenticação (JWT), upload, status e download. Único que acessa o banco |
| processing-worker | Consome a fila, extrai 1 frame por segundo com ffmpeg e gera o ZIP. Várias réplicas |
| notification-service | Envia e-mail quando um processamento falha |

Fluxo:

```mermaid
sequenceDiagram
  actor U as Usuário
  participant A as api-service
  participant Q as RabbitMQ
  participant W as processing-worker
  participant N as notification-service
  U->>A: envia o vídeo
  A->>A: grava o vídeo, o job e a mensagem (outbox)
  A-->>U: job recebido
  A->>Q: video.uploaded
  Q->>W: entrega a um worker livre
  W->>Q: video.started
  Q->>A: status processando
  alt sucesso
    W->>Q: video.processed
    Q->>A: status concluído
  else tentativas esgotadas
    W->>Q: video.failed
    Q->>A: status erro
    A->>Q: notification.requested
    Q->>N: pede o aviso
    N-->>U: e-mail de erro
  end
```

- **Sem perder pedidos:** filas duráveis, mensagens persistentes, publisher confirms, ack manual, retentativas e DLQ, com outbox na api-service.
- **Código:** Go, Clean Architecture em cada serviço, mono-repo.
- **Dados:** PostgreSQL, Redis como cache de status e MinIO ou S3 para os arquivos.
- **Execução:** Docker Compose no desenvolvimento, Kubernetes com HPA no worker na entrega e pipeline no GitHub Actions.

A visão estrutural está em [c4.md](../c4.md) e o domínio em [arquitetura-v4.md](../arquitetura-v4.md).

## Impacto esperado

**Ganhos**
- O upload responde sem esperar o processamento.
- O worker escala sozinho, conforme a carga.
- Uma queda do worker não perde o pedido, que volta para a fila.

**Riscos**
- Mensagem entregue mais de uma vez: os consumidores precisam ser idempotentes.
- Status com pequeno atraso, por ser atualizado por eventos.
- Mais peças para operar do que no projeto base.

**Restrições**
- Prazo de 10 dias.
- Dados pessoais sob a LGPD: coletar o mínimo e guardar a senha só com hash.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Manter o programa único e processar na requisição | Não atende picos nem escala o processamento separado |
| Kafka | Mais complexo do que o necessário para uma fila de tarefas |
| Java com Spring Boot | Exige reescrever a lógica que já existe em Go. Segue como opção se o grupo dominar mais Java |
| Um repositório por serviço | Mais pipelines e links para manter no prazo |
| Disco local para os arquivos | As réplicas não enxergam o disco umas das outras |

## Pontos em aberto

- Go ou Java?
- Qual o tamanho máximo do vídeo?
- Quantas tentativas antes de marcar erro? Vídeo corrompido deve falhar direto?
- Qual provedor de e-mail?
- Por quanto tempo guardar vídeos e ZIPs?

## Decisões relacionadas

Se a RFC for aprovada, os ADRs abaixo passam de "proposto" para "aceito":
[linguagem](../adr/001-linguagem.md), [mensageria](../adr/002-mensageria.md), [banco de dados](../adr/003-banco-de-dados.md), [armazenamento](../adr/004-armazenamento.md), [deploy](../adr/005-deploy.md) e [repositório](../adr/006-repositorio.md).
