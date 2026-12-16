# Segurança e LGPD

## Dados pessoais coletados

| Dado | Finalidade | Como é guardado |
|---|---|---|
| E-mail | Login e aviso de erro no processamento | Texto, único |
| Senha | Autenticação | Somente o hash bcrypt |

Nada além disso é pedido no cadastro. O tempo de retenção e a exclusão de conta ainda precisam ser decididos.

## Proteções (OWASP Top 10)

| Risco | Proteção |
|---|---|
| Injeção | Consultas sempre com parâmetros |
| Falha de autenticação | Limite de 10 chamadas por minuto por IP e rota; mesma resposta para e-mail inexistente e senha errada |
| Falha criptográfica | bcrypt para senhas; JWT HS256 com validade de 1 hora |
| Controle de acesso | Middleware JWT; o usuário vem do token, nunca de parâmetro |
| Exposição de detalhes | Erros internos viram `erro interno`; logs sem corpo e sem cabeçalhos |
| Configuração | Segredos por variável de ambiente; container sem root |

## Limitações conhecidas

- O cadastro responde 409 para e-mail existente, o que permite descobrir quem tem conta.
- Sem o Redis, o limite de tentativas é ignorado para o login continuar funcionando.
- Não há logout: o token vale até expirar.
- Sem TLS no ambiente local. Em produção ele fica no Ingress (Etapa 9).
