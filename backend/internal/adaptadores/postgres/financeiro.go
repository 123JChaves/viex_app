package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

// Financeiro é o registro financeiro do VIEX: cobranças e recebedores.
type Financeiro struct{ banco *Banco }

func (banco *Banco) Financeiro() *Financeiro { return &Financeiro{banco} }

const colunasCobranca = `id, finalidade, referencia, pagador_id, metodo, valor, divisao, status, provedor, provedor_id, estornado, motivo, criada_em, atualizada_em`

func lerCobranca(linha pgx.Row) (financeiro.Cobranca, error) {
	var cobranca financeiro.Cobranca
	var divisao []byte
	err := linha.Scan(&cobranca.ID, &cobranca.Finalidade, &cobranca.Referencia, &cobranca.PagadorID, &cobranca.Metodo, &cobranca.Valor,
		&divisao, &cobranca.Status, &cobranca.Provedor, &cobranca.ProvedorID, &cobranca.Estornado, &cobranca.Motivo, &cobranca.CriadaEm, &cobranca.Atualizada)
	if err != nil {
		return cobranca, err
	}
	if len(divisao) > 0 {
		err = json.Unmarshal(divisao, &cobranca.Divisao)
	}
	if len(cobranca.Divisao) == 0 {
		cobranca.Divisao = nil
	}
	return cobranca, err
}

func (repositorio *Financeiro) SalvarCobranca(ctx context.Context, cobranca financeiro.Cobranca) error {
	divisao := cobranca.Divisao
	if divisao == nil {
		divisao = []financeiro.Parte{}
	}
	dados, err := json.Marshal(divisao)
	if err != nil {
		return err
	}
	_, err = repositorio.banco.em(ctx).Exec(ctx, `INSERT INTO cobrancas (`+colunasCobranca+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (id) DO UPDATE SET status = $8, provedor_id = $10, estornado = $11, motivo = $12, atualizada_em = $14`,
		cobranca.ID, cobranca.Finalidade, cobranca.Referencia, cobranca.PagadorID, cobranca.Metodo, cobranca.Valor, dados,
		cobranca.Status, cobranca.Provedor, cobranca.ProvedorID, cobranca.Estornado, cobranca.Motivo, cobranca.CriadaEm, cobranca.Atualizada)
	return err
}

func (repositorio *Financeiro) BuscarCobranca(ctx context.Context, id string) (financeiro.Cobranca, error) {
	return repositorio.umaCobranca(ctx, `WHERE id = $1`, id)
}

func (repositorio *Financeiro) CobrancaDoProvedor(ctx context.Context, provedor, provedorID string) (financeiro.Cobranca, error) {
	if provedorID == "" {
		return financeiro.Cobranca{}, aplicacao.ErrNaoEncontrado
	}
	return repositorio.umaCobranca(ctx, `WHERE provedor = $1 AND provedor_id = $2`, provedor, provedorID)
}

func (repositorio *Financeiro) umaCobranca(ctx context.Context, filtro string, args ...any) (financeiro.Cobranca, error) {
	cobranca, err := lerCobranca(repositorio.banco.em(ctx).QueryRow(ctx, `SELECT `+colunasCobranca+` FROM cobrancas `+filtro, args...))
	if nenhum(err) {
		return cobranca, aplicacao.ErrNaoEncontrado
	}
	return cobranca, err
}

func (repositorio *Financeiro) CobrancasDe(ctx context.Context, referencia string) ([]financeiro.Cobranca, error) {
	rows, err := repositorio.banco.em(ctx).Query(ctx, `SELECT `+colunasCobranca+` FROM cobrancas WHERE referencia = $1 ORDER BY criada_em`, referencia)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cobrancas := []financeiro.Cobranca{}
	for rows.Next() {
		cobranca, err := lerCobranca(rows)
		if err != nil {
			return nil, err
		}
		cobrancas = append(cobrancas, cobranca)
	}
	return cobrancas, rows.Err()
}

const colunasRecebedor = `motorista_id, provedor, provedor_id, status, atualizado_em`

func lerRecebedor(linha pgx.Row) (financeiro.Recebedor, error) {
	var recebedor financeiro.Recebedor
	err := linha.Scan(&recebedor.MotoristaID, &recebedor.Provedor, &recebedor.ProvedorID, &recebedor.Status, &recebedor.Atualizado)
	return recebedor, err
}

func (repositorio *Financeiro) SalvarRecebedor(ctx context.Context, recebedor financeiro.Recebedor) error {
	_, err := repositorio.banco.em(ctx).Exec(ctx, `INSERT INTO recebedores (`+colunasRecebedor+`) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (motorista_id) DO UPDATE SET provedor = $2, provedor_id = $3, status = $4, atualizado_em = $5`,
		recebedor.MotoristaID, recebedor.Provedor, recebedor.ProvedorID, recebedor.Status, recebedor.Atualizado)
	return err
}

func (repositorio *Financeiro) BuscarRecebedor(ctx context.Context, motoristaID string) (financeiro.Recebedor, bool, error) {
	recebedor, err := lerRecebedor(repositorio.banco.em(ctx).QueryRow(ctx, `SELECT `+colunasRecebedor+` FROM recebedores WHERE motorista_id = $1`, motoristaID))
	if nenhum(err) {
		return financeiro.Recebedor{}, false, nil
	}
	return recebedor, err == nil, err
}

func (repositorio *Financeiro) RecebedorDoProvedor(ctx context.Context, provedor, provedorID string) (financeiro.Recebedor, error) {
	recebedor, err := lerRecebedor(repositorio.banco.em(ctx).QueryRow(ctx, `SELECT `+colunasRecebedor+` FROM recebedores WHERE provedor = $1 AND provedor_id = $2`, provedor, provedorID))
	if nenhum(err) {
		return recebedor, aplicacao.ErrNaoEncontrado
	}
	return recebedor, err
}
