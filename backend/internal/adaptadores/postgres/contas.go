package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

type Contas struct{ b *Banco }

func (b *Banco) Contas() *Contas { return &Contas{b} }

func (r *Contas) BuscarPorTelefone(ctx context.Context, papel conta.Papel, telefone string) (conta.Conta, error) {
	c := conta.Conta{Papel: papel, Telefone: telefone}
	err := r.b.em(ctx).QueryRow(ctx, `SELECT id, nome, senha_hash, dono_id, criada_em FROM contas
		WHERE papel = $1 AND telefone = $2`, string(papel), telefone).
		Scan(&c.ID, &c.Nome, &c.SenhaHash, &c.DonoID, &c.CriadaEm)
	if nenhum(err) {
		return conta.Conta{}, aplicacao.ErrNaoEncontrado
	}
	return c, err
}

func (r *Contas) Criar(ctx context.Context, c conta.Conta) error {
	_, err := r.b.em(ctx).Exec(ctx, `INSERT INTO contas (id, papel, telefone, nome, senha_hash, dono_id, criada_em)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, c.ID, string(c.Papel), c.Telefone, c.Nome, c.SenhaHash, c.DonoID, c.CriadaEm)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return aplicacao.ErrTelefoneEmUso
	}
	return err
}

func (r *Contas) BuscarPorDono(ctx context.Context, papel conta.Papel, donoID string) (conta.Conta, error) {
	c := conta.Conta{Papel: papel, DonoID: donoID}
	err := r.b.em(ctx).QueryRow(ctx, `SELECT id, telefone, nome, senha_hash, criada_em FROM contas
		WHERE papel = $1 AND dono_id = $2`, string(papel), donoID).
		Scan(&c.ID, &c.Telefone, &c.Nome, &c.SenhaHash, &c.CriadaEm)
	if nenhum(err) {
		return conta.Conta{}, aplicacao.ErrNaoEncontrado
	}
	return c, err
}

func (r *Contas) ExistePapel(ctx context.Context, papel conta.Papel) (bool, error) {
	var existe bool
	err := r.b.em(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM contas WHERE papel = $1)`, string(papel)).Scan(&existe)
	return existe, err
}

func (r *Contas) Salvar(ctx context.Context, c conta.Conta) error {
	_, err := r.b.em(ctx).Exec(ctx, `UPDATE contas SET nome = $2, senha_hash = $3 WHERE id = $1`, c.ID, c.Nome, c.SenhaHash)
	return err
}
