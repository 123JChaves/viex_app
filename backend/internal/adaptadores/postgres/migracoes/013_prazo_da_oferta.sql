-- Quando a oferta atual chegou ao motorista: sem resposta no prazo, a
-- chamada vai para as pendências dele e segue para o próximo.
ALTER TABLE corridas ADD COLUMN ofertada_em TIMESTAMPTZ;
