# ADR-003 Banco de dados

**Status:** aceito em 16/12/2026

## Contexto
Usuários e jobs precisam ser persistidos e a listagem de status é consultada com frequência.

## Decisão
**PostgreSQL** para os dados e **Redis** como cache de status. Só a api-service acessa o banco; o worker informa o andamento por eventos.

## Consequências
Os serviços não ficam acoplados pelo esquema do banco. O status pode demorar um instante para refletir o processamento.
