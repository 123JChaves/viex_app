-- Cadastro completo do motorista: CPF, veículo, CNH e as fotos dos
-- documentos (só a chave do arquivo; a foto fica na pasta de arquivos).
ALTER TABLE motoristas
    ADD COLUMN cpf               TEXT    NOT NULL DEFAULT '',
    ADD COLUMN placa             TEXT    NOT NULL DEFAULT '',
    ADD COLUMN marca             TEXT    NOT NULL DEFAULT '',
    ADD COLUMN modelo            TEXT    NOT NULL DEFAULT '',
    ADD COLUMN cor               TEXT    NOT NULL DEFAULT '',
    ADD COLUMN ano               INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN cnh_numero        TEXT    NOT NULL DEFAULT '',
    ADD COLUMN cnh_categoria     TEXT    NOT NULL DEFAULT '',
    ADD COLUMN cnh_validade      DATE,
    ADD COLUMN cnh_ear           BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN foto_cnh          TEXT    NOT NULL DEFAULT '',
    ADD COLUMN foto_crlv         TEXT    NOT NULL DEFAULT '';

-- Um CPF por motorista.
CREATE UNIQUE INDEX motoristas_cpf ON motoristas (cpf) WHERE cpf <> '';
