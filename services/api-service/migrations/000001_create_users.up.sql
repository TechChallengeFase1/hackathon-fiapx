CREATE TABLE users (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email         VARCHAR(254) NOT NULL UNIQUE,
    password_hash VARCHAR(100) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON COLUMN users.email IS 'Login e envio do aviso de erro no processamento';
COMMENT ON COLUMN users.password_hash IS 'Hash bcrypt; a senha nunca é armazenada';
