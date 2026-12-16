package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

type Passageiros struct{ banco *Banco }

func (banco *Banco) Passageiros() *Passageiros { return &Passageiros{banco} }

func (repositorio *Passageiros) Buscar(ctx context.Context, id string) (passageiro.Passageiro, error) {
	conexao := repositorio.banco.em(ctx)
	passageiroAtual := passageiro.Passageiro{ID: id}
	err := conexao.QueryRow(ctx, `SELECT saldo, COALESCE(cpf, '') FROM passageiros WHERE id = $1`, id).
		Scan(&passageiroAtual.Carteira.Saldo, &passageiroAtual.CPF)
	if nenhum(err) {
		return passageiroAtual, aplicacao.ErrNaoEncontrado
	}
	if err != nil {
		return passageiroAtual, err
	}
	rows, err := conexao.Query(ctx, `SELECT id, bandeira, final, token FROM cartoes WHERE passageiro_id = $1 ORDER BY ordem`, id)
	if err != nil {
		return passageiroAtual, err
	}
	for rows.Next() {
		var cartao passageiro.Cartao
		if err := rows.Scan(&cartao.ID, &cartao.Bandeira, &cartao.Final, &cartao.Token); err != nil {
			rows.Close()
			return passageiroAtual, err
		}
		passageiroAtual.Cartoes = append(passageiroAtual.Cartoes, cartao)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return passageiroAtual, err
	}
	extratos, err := lerLancamentos(ctx, conexao, donoPassageiro, []string{id})
	passageiroAtual.Carteira.Lancamentos = extratos[id]
	return passageiroAtual, err
}

func (repositorio *Passageiros) Salvar(ctx context.Context, passageiroAtual passageiro.Passageiro) error {
	conexao := repositorio.banco.em(ctx)
	// O CPF só é gravado no cadastro; depois não muda por aqui.
	_, err := conexao.Exec(ctx, `INSERT INTO passageiros (id, saldo, cpf) VALUES ($1, $2, NULLIF($3, ''))
		ON CONFLICT (id) DO UPDATE SET saldo = $2`, passageiroAtual.ID, passageiroAtual.Carteira.Saldo, passageiroAtual.CPF)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "passageiros_cpf_unico" {
		return aplicacao.ErrCPFEmUso
	}
	if err != nil {
		return err
	}
	for indice, cartao := range passageiroAtual.Cartoes {
		if _, err := conexao.Exec(ctx, `INSERT INTO cartoes (id, passageiro_id, ordem, bandeira, final, token)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO UPDATE SET ordem = $3, bandeira = $4, final = $5, token = $6`,
			cartao.ID, passageiroAtual.ID, indice, cartao.Bandeira, cartao.Final, cartao.Token); err != nil {
			return err
		}
	}
	return gravarLancamentos(ctx, conexao, donoPassageiro, passageiroAtual.ID, passageiroAtual.Carteira.Lancamentos)
}

// BuscarPorCPF acha o passageiro pelo CPF (só os 11 dígitos).
func (repositorio *Passageiros) BuscarPorCPF(ctx context.Context, cpf string) (passageiro.Passageiro, error) {
	var id string
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT id FROM passageiros WHERE cpf = $1`, cpf).Scan(&id)
	if nenhum(err) {
		return passageiro.Passageiro{}, aplicacao.ErrNaoEncontrado
	}
	if err != nil {
		return passageiro.Passageiro{}, err
	}
	return repositorio.Buscar(ctx, id)
}
