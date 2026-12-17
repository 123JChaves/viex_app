-- Corrida aberta pelo motorista (bandeira), com o passageiro no carro:
-- paradas no caminho (até 3), quantos passageiros (até 4) e a marca da rua.
ALTER TABLE corridas
    ADD COLUMN paradas     JSONB   NOT NULL DEFAULT '[]',
    ADD COLUMN passageiros INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN da_rua      BOOLEAN NOT NULL DEFAULT false;
