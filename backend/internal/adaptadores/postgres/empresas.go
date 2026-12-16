package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
)

type Empresas struct{ banco *Banco }

func (banco *Banco) Empresas() *Empresas { return &Empresas{banco} }

const colunasEmpresa = `id, nome, cnpj, ativa, criada_em`

func (repositorio *Empresas) Buscar(ctx context.Context, id string) (empresa.Empresa, error) {
	var empresaAtual empresa.Empresa
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT `+colunasEmpresa+` FROM empresas WHERE id = $1`, id).
		Scan(&empresaAtual.ID, &empresaAtual.Nome, &empresaAtual.CNPJ, &empresaAtual.Ativa, &empresaAtual.CriadaEm)
	if nenhum(err) {
		return empresaAtual, aplicacao.ErrNaoEncontrado
	}
	return empresaAtual, err
}

func (repositorio *Empresas) Salvar(ctx context.Context, empresaAtual empresa.Empresa) error {
	_, err := repositorio.banco.em(ctx).Exec(ctx, `INSERT INTO empresas (`+colunasEmpresa+`) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET nome = $2, ativa = $4`, empresaAtual.ID, empresaAtual.Nome, empresaAtual.CNPJ, empresaAtual.Ativa, empresaAtual.CriadaEm)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation no CNPJ
		return aplicacao.ErrCNPJEmUso
	}
	return err
}

func (repositorio *Empresas) Listar(ctx context.Context) ([]empresa.Empresa, error) {
	rows, err := repositorio.banco.em(ctx).Query(ctx, `SELECT `+colunasEmpresa+` FROM empresas ORDER BY nome`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []empresa.Empresa{}
	for rows.Next() {
		var empresaAtual empresa.Empresa
		if err := rows.Scan(&empresaAtual.ID, &empresaAtual.Nome, &empresaAtual.CNPJ, &empresaAtual.Ativa, &empresaAtual.CriadaEm); err != nil {
			return nil, err
		}
		out = append(out, empresaAtual)
	}
	return out, rows.Err()
}
