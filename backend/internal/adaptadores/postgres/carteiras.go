package postgres

import (
	"context"

	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
)

const (
	donoMotorista  = "motorista"
	donoPassageiro = "passageiro"
)

// gravarLancamentos acrescenta os lançamentos novos. O extrato só cresce,
// então basta gravar os que vêm depois dos já guardados.
func gravarLancamentos(ctx context.Context, db executor, donoTipo, donoID string, lancs []carteira.Lancamento) error {
	var guardados int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM lancamentos WHERE dono_tipo = $1 AND dono_id = $2`, donoTipo, donoID).Scan(&guardados); err != nil {
		return err
	}
	for i := guardados; i < len(lancs); i++ {
		l := lancs[i]
		if _, err := db.Exec(ctx, `INSERT INTO lancamentos (dono_tipo, dono_id, seq, tipo, valor, corrida_id, em)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, donoTipo, donoID, i, string(l.Tipo), l.Valor, l.CorridaID, l.Em); err != nil {
			return err
		}
	}
	return nil
}

// lerLancamentos devolve o extrato de vários donos de uma vez, por id.
func lerLancamentos(ctx context.Context, db executor, donoTipo string, ids []string) (map[string][]carteira.Lancamento, error) {
	rows, err := db.Query(ctx, `SELECT dono_id, tipo, valor, corrida_id, em FROM lancamentos
		WHERE dono_tipo = $1 AND dono_id = ANY($2) ORDER BY dono_id, seq`, donoTipo, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]carteira.Lancamento{}
	for rows.Next() {
		var id, tipo string
		var l carteira.Lancamento
		if err := rows.Scan(&id, &tipo, &l.Valor, &l.CorridaID, &l.Em); err != nil {
			return nil, err
		}
		l.Tipo = carteira.TipoLancamento(tipo)
		out[id] = append(out[id], l)
	}
	return out, rows.Err()
}
