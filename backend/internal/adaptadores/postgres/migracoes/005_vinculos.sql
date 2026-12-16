-- A ligação do passageiro com a empresa sai do cadastro pessoal e vai para
-- uma tabela própria, com histórico. Assim os dados da empresa (matrícula,
-- centro de custo) ficam separados dos dados pessoais (LGPD).
CREATE TABLE empresa_funcionarios (
    id            TEXT PRIMARY KEY,
    empresa_id    TEXT        NOT NULL REFERENCES empresas (id),
    passageiro_id TEXT        NOT NULL REFERENCES passageiros (id) ON DELETE CASCADE,
    matricula     TEXT        NOT NULL DEFAULT '',
    centro_custo  TEXT        NOT NULL DEFAULT '',
    inicio        TIMESTAMPTZ NOT NULL,
    fim           TIMESTAMPTZ,
    CHECK (fim IS NULL OR fim >= inicio)
);
-- Um passageiro tem no máximo um vínculo ativo por vez.
CREATE UNIQUE INDEX empresa_funcionarios_um_ativo ON empresa_funcionarios (passageiro_id) WHERE fim IS NULL;
CREATE INDEX empresa_funcionarios_empresa ON empresa_funcionarios (empresa_id) WHERE fim IS NULL;

-- Quem já era funcionário pela versão anterior vira um vínculo ativo.
INSERT INTO empresa_funcionarios (id, empresa_id, passageiro_id, inicio)
SELECT 'v' || md5(id), empresa_id, id, now() FROM passageiros WHERE papel = 'funcionario' AND empresa_id IS NOT NULL;

ALTER TABLE passageiros
    DROP CONSTRAINT passageiro_funcionario_tem_empresa,
    DROP COLUMN papel,
    DROP COLUMN empresa_id;
