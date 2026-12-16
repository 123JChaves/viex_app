-- Contas de acesso: telefone e senha (só o hash), uma por telefone em cada papel.
CREATE TABLE contas (
    id         TEXT PRIMARY KEY,
    papel      TEXT NOT NULL CHECK (papel IN ('passageiro', 'motorista', 'admin')),
    telefone   TEXT NOT NULL,
    nome       TEXT NOT NULL,
    senha_hash TEXT NOT NULL,
    dono_id    TEXT NOT NULL DEFAULT '',
    criada_em  TIMESTAMPTZ NOT NULL,
    UNIQUE (papel, telefone)
);
