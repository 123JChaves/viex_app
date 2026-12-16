-- Tabelas de preço definidas no painel: uma por categoria (comum, executivo,
-- premium) e uma para as corridas faturadas (empresas). Valores em centavos.
-- Sem linha aqui, o backend usa a tabela provisória.
CREATE TABLE tarifas (
    chave              TEXT PRIMARY KEY CHECK (chave IN ('comum', 'executivo', 'premium', 'empresas')),
    modo               TEXT NOT NULL CHECK (modo IN ('km_minuto', 'faixas')),
    bandeirada         BIGINT NOT NULL DEFAULT 0,
    por_km             BIGINT NOT NULL DEFAULT 0,
    por_minuto         BIGINT NOT NULL DEFAULT 0,
    tarifa_minima      BIGINT NOT NULL DEFAULT 0,
    minima_ate_metros  BIGINT NOT NULL DEFAULT 0,
    -- No modo faixas: [{"ateMetros": 9000, "preco": 1500}, ..., {"ateMetros": 0, "preco": 4000}]
    faixas             JSONB NOT NULL DEFAULT '[]',
    atualizada_em      TIMESTAMPTZ NOT NULL DEFAULT now()
);
