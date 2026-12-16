package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
)

type Vinculos struct{ b *Banco }

func (b *Banco) Vinculos() *Vinculos { return &Vinculos{b} }

const colunasVinculo = `id, empresa_id, passageiro_id, matricula, centro_custo, inicio, fim`

func lerVinculo(r pgx.Row) (empresa.Vinculo, error) {
	var v empresa.Vinculo
	var fim *time.Time
	err := r.Scan(&v.ID, &v.EmpresaID, &v.PassageiroID, &v.Matricula, &v.CentroCusto, &v.Inicio, &fim)
	if fim != nil {
		v.Fim = *fim
	}
	return v, err
}

func (r *Vinculos) Buscar(ctx context.Context, id string) (empresa.Vinculo, error) {
	v, err := lerVinculo(r.b.em(ctx).QueryRow(ctx, `SELECT `+colunasVinculo+` FROM empresa_funcionarios WHERE id = $1`, id))
	if nenhum(err) {
		return v, aplicacao.ErrNaoEncontrado
	}
	return v, err
}

func (r *Vinculos) Salvar(ctx context.Context, v empresa.Vinculo) error {
	var fim *time.Time
	if !v.Ativo() {
		fim = &v.Fim
	}
	_, err := r.b.em(ctx).Exec(ctx, `INSERT INTO empresa_funcionarios (`+colunasVinculo+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET matricula = $4, centro_custo = $5, fim = $7`,
		v.ID, v.EmpresaID, v.PassageiroID, v.Matricula, v.CentroCusto, v.Inicio, fim)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "empresa_funcionarios_um_ativo" {
		return aplicacao.ErrJaVinculado
	}
	return err
}

func (r *Vinculos) AtivoDoPassageiro(ctx context.Context, passageiroID string) (empresa.Vinculo, bool, error) {
	v, err := lerVinculo(r.b.em(ctx).QueryRow(ctx, `SELECT `+colunasVinculo+` FROM empresa_funcionarios
		WHERE passageiro_id = $1 AND fim IS NULL`, passageiroID))
	if nenhum(err) {
		return empresa.Vinculo{}, false, nil
	}
	return v, err == nil, err
}

func (r *Vinculos) AtivosDaEmpresa(ctx context.Context, empresaID string) ([]empresa.Vinculo, error) {
	rows, err := r.b.em(ctx).Query(ctx, `SELECT `+colunasVinculo+` FROM empresa_funcionarios
		WHERE empresa_id = $1 AND fim IS NULL ORDER BY inicio`, empresaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []empresa.Vinculo{}
	for rows.Next() {
		v, err := lerVinculo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
