-- Estrutura inicial do VIEX. Valores em centavos; datas com fuso.

CREATE TABLE motoristas (
    id                 TEXT PRIMARY KEY,
    nome               TEXT        NOT NULL,
    categoria          TEXT        NOT NULL,
    aprovado           BOOLEAN     NOT NULL DEFAULT FALSE,
    online             BOOLEAN     NOT NULL DEFAULT FALSE,
    ocupado            BOOLEAN     NOT NULL DEFAULT FALSE,
    criado_em          TIMESTAMPTZ NOT NULL,
    chave_pix          TEXT        NOT NULL DEFAULT '',
    saldo              BIGINT      NOT NULL DEFAULT 0,
    pontos             INTEGER     NOT NULL,
    soma_notas         INTEGER     NOT NULL DEFAULT 0,
    num_avaliacoes     INTEGER     NOT NULL DEFAULT 0,
    corridas_faturadas INTEGER     NOT NULL DEFAULT 0
);

CREATE TABLE passageiros (
    id    TEXT PRIMARY KEY,
    saldo BIGINT NOT NULL DEFAULT 0
);

-- Só o token do gateway, a bandeira e os 4 últimos dígitos. Nunca o número.
CREATE TABLE cartoes (
    id            TEXT PRIMARY KEY,
    passageiro_id TEXT    NOT NULL REFERENCES passageiros (id) ON DELETE CASCADE,
    ordem         INTEGER NOT NULL,
    bandeira      TEXT    NOT NULL,
    final         TEXT    NOT NULL,
    token         TEXT    NOT NULL
);
CREATE INDEX cartoes_passageiro ON cartoes (passageiro_id, ordem);

-- Extrato das carteiras (motoristas e passageiros). Só cresce.
CREATE TABLE lancamentos (
    dono_tipo  TEXT        NOT NULL CHECK (dono_tipo IN ('motorista', 'passageiro')),
    dono_id    TEXT        NOT NULL,
    seq        INTEGER     NOT NULL,
    tipo       TEXT        NOT NULL,
    valor      BIGINT      NOT NULL,
    corrida_id TEXT        NOT NULL DEFAULT '',
    em         TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (dono_tipo, dono_id, seq)
);

CREATE TABLE corridas (
    id            TEXT PRIMARY KEY,
    passageiro_id TEXT             NOT NULL,
    categoria     TEXT             NOT NULL,
    origem_lat    DOUBLE PRECISION NOT NULL,
    origem_lng    DOUBLE PRECISION NOT NULL,
    destino_lat   DOUBLE PRECISION NOT NULL,
    destino_lng   DOUBLE PRECISION NOT NULL,
    distancia_m   BIGINT           NOT NULL,
    duracao_s     BIGINT           NOT NULL,
    preco         BIGINT           NOT NULL,
    taxa          BIGINT           NOT NULL,
    pagamento     TEXT             NOT NULL,
    status        TEXT             NOT NULL,
    ofertada_a    TEXT             NOT NULL DEFAULT '',
    motorista_id  TEXT             NOT NULL DEFAULT '',
    nota          INTEGER          NOT NULL DEFAULT 0,
    criada_em     TIMESTAMPTZ      NOT NULL,
    rejeitada_por TEXT[]           NOT NULL DEFAULT '{}'
);
CREATE INDEX corridas_criada_em ON corridas (criada_em DESC);
CREATE INDEX corridas_ofertada ON corridas (ofertada_a) WHERE status = 'procurando';
CREATE INDEX corridas_motorista ON corridas (motorista_id) WHERE status IN ('aceita', 'em_andamento');

-- Posição dos motoristas online (depois vai para o Redis GEO).
CREATE TABLE posicoes (
    motorista_id  TEXT PRIMARY KEY,
    lat           DOUBLE PRECISION NOT NULL,
    lng           DOUBLE PRECISION NOT NULL,
    atualizada_em TIMESTAMPTZ      NOT NULL DEFAULT now()
);
CREATE INDEX posicoes_lat_lng ON posicoes (lat, lng);
