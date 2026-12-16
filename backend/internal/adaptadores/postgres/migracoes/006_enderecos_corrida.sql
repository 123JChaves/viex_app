-- Endereço em texto do embarque e do destino, como o passageiro escolheu
-- (vazio nas corridas antigas e enquanto o app não tem busca de endereço).
ALTER TABLE corridas
    ADD COLUMN endereco_origem  TEXT NOT NULL DEFAULT '',
    ADD COLUMN endereco_destino TEXT NOT NULL DEFAULT '';
CREATE INDEX corridas_empresa ON corridas (empresa_id, criada_em) WHERE empresa_id <> '';
