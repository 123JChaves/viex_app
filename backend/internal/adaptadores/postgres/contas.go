package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

type Contas struct{ banco *Banco }

func (banco *Banco) Contas() *Contas { return &Contas{banco} }

func (repositorio *Contas) BuscarPorTelefone(ctx context.Context, papel conta.Papel, telefone string) (conta.Conta, error) {
	contaAtual := conta.Conta{Papel: papel, Telefone: telefone}
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT id, nome, senha_hash, dono_id, criada_em FROM contas
		WHERE papel = $1 AND telefone = $2`, string(papel), telefone).
		Scan(&contaAtual.ID, &contaAtual.Nome, &contaAtual.SenhaHash, &contaAtual.DonoID, &contaAtual.CriadaEm)
	if nenhum(err) {
		return conta.Conta{}, aplicacao.ErrNaoEncontrado
	}
	return contaAtual, err
}

func (repositorio *Contas) Criar(ctx context.Context, contaAtual conta.Conta) error {
	_, err := repositorio.banco.em(ctx).Exec(ctx, `INSERT INTO contas (id, papel, telefone, nome, senha_hash, dono_id, criada_em)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, contaAtual.ID, string(contaAtual.Papel), contaAtual.Telefone, contaAtual.Nome, contaAtual.SenhaHash, contaAtual.DonoID, contaAtual.CriadaEm)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return aplicacao.ErrTelefoneEmUso
	}
	return err
}

func (repositorio *Contas) BuscarPorDono(ctx context.Context, papel conta.Papel, donoID string) (conta.Conta, error) {
	contaAtual := conta.Conta{Papel: papel, DonoID: donoID}
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT id, telefone, nome, senha_hash, criada_em FROM contas
		WHERE papel = $1 AND dono_id = $2`, string(papel), donoID).
		Scan(&contaAtual.ID, &contaAtual.Telefone, &contaAtual.Nome, &contaAtual.SenhaHash, &contaAtual.CriadaEm)
	if nenhum(err) {
		return conta.Conta{}, aplicacao.ErrNaoEncontrado
	}
	return contaAtual, err
}

func (repositorio *Contas) ExistePapel(ctx context.Context, papel conta.Papel) (bool, error) {
	var existe bool
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM contas WHERE papel = $1)`, string(papel)).Scan(&existe)
	return existe, err
}

func (repositorio *Contas) Salvar(ctx context.Context, contaAtual conta.Conta) error {
	_, err := repositorio.banco.em(ctx).Exec(ctx, `UPDATE contas SET nome = $2, senha_hash = $3 WHERE id = $1`, contaAtual.ID, contaAtual.Nome, contaAtual.SenhaHash)
	return err
}
