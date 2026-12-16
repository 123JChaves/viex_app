package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
)

type Empresas struct{ b *Banco }

func (b *Banco) Empresas() *Empresas { return &Empresas{b} }

const colunasEmpresa = `id, nome, cnpj, ativa, criada_em`

func (r *Empresas) Buscar(ctx context.Context, id string) (empresa.Empresa, error) {
	var e empresa.Empresa
	err := r.b.em(ctx).QueryRow(ctx, `SELECT `+colunasEmpresa+` FROM empresas WHERE id = $1`, id).
		Scan(&e.ID, &e.Nome, &e.CNPJ, &e.Ativa, &e.CriadaEm)
	if nenhum(err) {
		return e, aplicacao.ErrNaoEncontrado
	}
	return e, err
}

func (r *Empresas) Salvar(ctx context.Context, e empresa.Empresa) error {
	_, err := r.b.em(ctx).Exec(ctx, `INSERT INTO empresas (`+colunasEmpresa+`) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET nome = $2, ativa = $4`, e.ID, e.Nome, e.CNPJ, e.Ativa, e.CriadaEm)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation no CNPJ
		return aplicacao.ErrCNPJEmUso
	}
	return err
}

func (r *Empresas) Listar(ctx context.Context) ([]empresa.Empresa, error) {
	rows, err := r.b.em(ctx).Query(ctx, `SELECT `+colunasEmpresa+` FROM empresas ORDER BY nome`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []empresa.Empresa{}
	for rows.Next() {
		var e empresa.Empresa
		if err := rows.Scan(&e.ID, &e.Nome, &e.CNPJ, &e.Ativa, &e.CriadaEm); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
