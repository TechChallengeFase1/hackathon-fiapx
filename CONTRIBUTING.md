# Como contribuir

## Fluxo de branches

Usamos o GitHub Flow: a `main` está sempre funcionando e toda mudança entra por Pull Request.

1. Crie a branch a partir da `main` atualizada: `feature/etapa-3-autenticacao`, `fix/...` ou `docs/...`.
2. Faça commits pequenos, com a mensagem em português.
3. Abra o Pull Request usando o modelo e ligue a issue com `Closes #número`.
4. Faça o merge com **Squash and merge** e apague a branch.

## Proteção da `main`

- Push direto, force push e exclusão são recusados, também para administradores.
- O merge exige 1 aprovação de outra pessoa do grupo.
- As checagens `Build e testes` e `Ambiente Docker Compose` precisam passar.
- Comentários abertos no Pull Request precisam ser resolvidos.
