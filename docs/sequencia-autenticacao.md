# Sequência da autenticação

## Cadastro

```mermaid
sequenceDiagram
  actor U as Usuário
  participant A as api-service
  participant R as Redis
  participant P as PostgreSQL

  U->>A: POST /auth/register (e-mail, senha)
  A->>R: conta a tentativa do IP
  A->>A: valida e gera o hash bcrypt
  A->>P: INSERT em users
  alt e-mail já existe
    A-->>U: 409
  else criado
    A-->>U: 201 (id, e-mail)
  end
```

## Login e rota protegida

```mermaid
sequenceDiagram
  actor U as Usuário
  participant A as api-service
  participant R as Redis
  participant P as PostgreSQL

  U->>A: POST /auth/login
  A->>R: conta a tentativa do IP
  alt passou do limite
    A-->>U: 429
  else
    A->>P: busca o usuário pelo e-mail
    A->>A: compara a senha com o hash
    alt credenciais erradas
      A-->>U: 401 (mesma resposta para e-mail inexistente)
    else
      A-->>U: 200 (JWT válido por 1 hora)
    end
  end

  U->>A: GET /auth/me (Authorization: Bearer)
  A->>A: valida assinatura, emissor e validade
  alt token ausente ou inválido
    A-->>U: 401
  else
    A->>P: busca o usuário do token
    A-->>U: 200
  end
```
