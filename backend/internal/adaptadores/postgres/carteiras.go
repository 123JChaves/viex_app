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
func gravarLancamentos(ctx context.Context, conexao executor, donoTipo, donoID string, lancs []carteira.Lancamento) error {
	var guardados int
	if err := conexao.QueryRow(ctx, `SELECT count(*) FROM lancamentos WHERE dono_tipo = $1 AND dono_id = $2`, donoTipo, donoID).Scan(&guardados); err != nil {
		return err
	}
	for indice := guardados; indice < len(lancs); indice++ {
		lancamento := lancs[indice]
		if _, err := conexao.Exec(ctx, `INSERT INTO lancamentos (dono_tipo, dono_id, seq, tipo, valor, corrida_id, em)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, donoTipo, donoID, indice, string(lancamento.Tipo), lancamento.Valor, lancamento.CorridaID, lancamento.Em); err != nil {
			return err
		}
	}
	return nil
}

// lerLancamentos devolve o extrato de vários donos de uma vez, por id.
func lerLancamentos(ctx context.Context, conexao executor, donoTipo string, ids []string) (map[string][]carteira.Lancamento, error) {
	rows, err := conexao.Query(ctx, `SELECT dono_id, tipo, valor, corrida_id, em FROM lancamentos
		WHERE dono_tipo = $1 AND dono_id = ANY($2) ORDER BY dono_id, seq`, donoTipo, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]carteira.Lancamento{}
	for rows.Next() {
		var id, tipo string
		var lancamento carteira.Lancamento
		if err := rows.Scan(&id, &tipo, &lancamento.Valor, &lancamento.CorridaID, &lancamento.Em); err != nil {
			return nil, err
		}
		lancamento.Tipo = carteira.TipoLancamento(tipo)
		out[id] = append(out[id], lancamento)
	}
	return out, rows.Err()
}
