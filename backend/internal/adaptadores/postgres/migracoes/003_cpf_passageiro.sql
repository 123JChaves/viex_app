-- CPF do passageiro: só os 11 dígitos. Cadastros antigos ficam sem CPF (NULL);
-- os novos são obrigados a informar, e um CPF só pode estar em um passageiro.
ALTER TABLE passageiros ADD COLUMN cpf TEXT CHECK (cpf ~ '^[0-9]{11}$');
CREATE UNIQUE INDEX passageiros_cpf_unico ON passageiros (cpf) WHERE cpf IS NOT NULL;
