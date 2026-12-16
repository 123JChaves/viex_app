-- Empresas clientes e o papel do passageiro (particular ou funcionário).
CREATE TABLE empresas (
    id        TEXT PRIMARY KEY,
    nome      TEXT        NOT NULL,
    cnpj      TEXT        NOT NULL UNIQUE CHECK (cnpj ~ '^[0-9A-Z]{12}[0-9]{2}$'),
    ativa     BOOLEAN     NOT NULL DEFAULT TRUE,
    criada_em TIMESTAMPTZ NOT NULL
);

-- O funcionário sempre tem empresa; o particular nunca tem.
ALTER TABLE passageiros
    ADD COLUMN papel      TEXT NOT NULL DEFAULT 'particular' CHECK (papel IN ('particular', 'funcionario')),
    ADD COLUMN empresa_id TEXT REFERENCES empresas (id),
    ADD CONSTRAINT passageiro_funcionario_tem_empresa
        CHECK ((papel = 'funcionario') = (empresa_id IS NOT NULL));
CREATE INDEX passageiros_empresa ON passageiros (empresa_id) WHERE empresa_id IS NOT NULL;

-- Nas corridas faturadas, a empresa que paga.
ALTER TABLE corridas ADD COLUMN empresa_id TEXT NOT NULL DEFAULT '';
