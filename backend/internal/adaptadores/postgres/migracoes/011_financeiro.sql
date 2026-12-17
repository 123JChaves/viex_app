-- Registro financeiro próprio do VIEX (docs/adr/0008): cada cobrança feita
-- num provedor de pagamento e cada motorista cadastrado como recebedor.
-- Nenhum dado de cartão fica aqui: só o id que o provedor devolve.
CREATE TABLE cobrancas (
	id            TEXT PRIMARY KEY,
	finalidade    TEXT NOT NULL,
	referencia    TEXT NOT NULL,
	pagador_id    TEXT NOT NULL,
	metodo        TEXT NOT NULL,
	valor         BIGINT NOT NULL CHECK (valor > 0),
	divisao       JSONB NOT NULL DEFAULT '[]',
	status        TEXT NOT NULL,
	provedor      TEXT NOT NULL,
	provedor_id   TEXT NOT NULL DEFAULT '',
	estornado     BIGINT NOT NULL DEFAULT 0,
	motivo        TEXT NOT NULL DEFAULT '',
	criada_em     TIMESTAMPTZ NOT NULL,
	atualizada_em TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX cobrancas_do_provedor ON cobrancas (provedor, provedor_id) WHERE provedor_id <> '';
CREATE INDEX cobrancas_referencia ON cobrancas (referencia);

CREATE TABLE recebedores (
	motorista_id  TEXT PRIMARY KEY,
	provedor      TEXT NOT NULL,
	provedor_id   TEXT NOT NULL,
	status        TEXT NOT NULL,
	atualizado_em TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX recebedores_do_provedor ON recebedores (provedor, provedor_id);
