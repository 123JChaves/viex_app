package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

type Corridas struct{ b *Banco }

func (b *Banco) Corridas() *Corridas { return &Corridas{b} }

const colunasCorrida = `id, passageiro_id, categoria, origem_lat, origem_lng, destino_lat, destino_lng,
	distancia_m, duracao_s, preco, taxa, pagamento, status, ofertada_a, motorista_id, nota, criada_em, rejeitada_por, empresa_id,
	endereco_origem, endereco_destino`

func lerCorrida(r pgx.Row) (corrida.Corrida, error) {
	var c corrida.Corrida
	var cat, forma, status string
	t := &c.Trajeto
	err := r.Scan(&c.ID, &c.PassageiroID, &cat, &t.Origem.Lat, &t.Origem.Lng, &t.Destino.Lat, &t.Destino.Lng,
		&t.DistanciaM, &t.DuracaoS, &c.Preco, &c.Taxa, &forma, &status, &c.OfertadaA, &c.MotoristaID, &c.Nota,
		&c.CriadaEm, &c.RejeitadaPor, &c.EmpresaID, &c.EnderecoOrigem, &c.EnderecoDestino)
	c.Categoria, c.Pagamento, c.Status = categoria.Categoria(cat), pagamento.Forma(forma), corrida.Status(status)
	if len(c.RejeitadaPor) == 0 {
		c.RejeitadaPor = nil
	}
	return c, err
}

func (r *Corridas) lista(ctx context.Context, onde string, args ...any) ([]corrida.Corrida, error) {
	rows, err := r.b.em(ctx).Query(ctx, `SELECT `+colunasCorrida+` FROM corridas `+onde, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []corrida.Corrida{}
	for rows.Next() {
		c, err := lerCorrida(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Corridas) uma(ctx context.Context, onde string, args ...any) (corrida.Corrida, bool, error) {
	l, err := r.lista(ctx, onde+` LIMIT 1`, args...)
	if err != nil || len(l) == 0 {
		return corrida.Corrida{}, false, err
	}
	return l[0], true, nil
}

func (r *Corridas) Buscar(ctx context.Context, id string) (corrida.Corrida, error) {
	c, achou, err := r.uma(ctx, `WHERE id = $1`, id)
	if err == nil && !achou {
		err = aplicacao.ErrNaoEncontrado
	}
	return c, err
}

func (r *Corridas) Salvar(ctx context.Context, c corrida.Corrida) error {
	rejeitada := c.RejeitadaPor
	if rejeitada == nil {
		rejeitada = []string{}
	}
	t := c.Trajeto
	_, err := r.b.em(ctx).Exec(ctx, `INSERT INTO corridas (`+colunasCorrida+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		ON CONFLICT (id) DO UPDATE SET status = $13, ofertada_a = $14, motorista_id = $15, nota = $16,
			rejeitada_por = $18, preco = $10, taxa = $11, pagamento = $12`,
		c.ID, c.PassageiroID, string(c.Categoria), t.Origem.Lat, t.Origem.Lng, t.Destino.Lat, t.Destino.Lng,
		t.DistanciaM, t.DuracaoS, c.Preco, c.Taxa, string(c.Pagamento), string(c.Status), c.OfertadaA,
		c.MotoristaID, c.Nota, c.CriadaEm, rejeitada, c.EmpresaID, c.EnderecoOrigem, c.EnderecoDestino)
	return err
}

func (r *Corridas) OfertadaA(ctx context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return r.uma(ctx, `WHERE status = 'procurando' AND ofertada_a = $1`, motoristaID)
}

func (r *Corridas) EmCursoDoMotorista(ctx context.Context, motoristaID string) (corrida.Corrida, bool, error) {
	return r.uma(ctx, `WHERE motorista_id = $1 AND status IN ('aceita', 'em_andamento')`, motoristaID)
}

func (r *Corridas) Recentes(ctx context.Context, limite int) ([]corrida.Corrida, error) {
	if limite <= 0 {
		return r.lista(ctx, `ORDER BY criada_em DESC`)
	}
	return r.lista(ctx, `ORDER BY criada_em DESC LIMIT $1`, limite)
}

func (r *Corridas) CriadasDesde(ctx context.Context, inicio time.Time) ([]corrida.Corrida, error) {
	return r.lista(ctx, `WHERE criada_em >= $1 ORDER BY criada_em`, inicio)
}

func (r *Corridas) ContarEmCurso(ctx context.Context) (int, error) {
	var n int
	err := r.b.em(ctx).QueryRow(ctx, `SELECT count(*) FROM corridas WHERE status IN ('aceita', 'em_andamento')`).Scan(&n)
	return n, err
}

// DaEmpresa traz as corridas faturadas para a empresa no período [de, ate),
// só de um funcionário quando passageiroID não é vazio. Mais novas primeiro.
func (r *Corridas) DaEmpresa(ctx context.Context, empresaID string, de, ate time.Time, passageiroID string) ([]corrida.Corrida, error) {
	return r.lista(ctx, `WHERE empresa_id = $1 AND criada_em >= $2 AND criada_em < $3 AND ($4 = '' OR passageiro_id = $4)
		ORDER BY criada_em DESC`, empresaID, de, ate, passageiroID)
}
