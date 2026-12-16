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

type Vinculos struct{ banco *Banco }

func (banco *Banco) Vinculos() *Vinculos { return &Vinculos{banco} }

const colunasVinculo = `id, empresa_id, passageiro_id, matricula, centro_custo, inicio, fim`

func lerVinculo(linha pgx.Row) (empresa.Vinculo, error) {
	var vinculo empresa.Vinculo
	var fim *time.Time
	err := linha.Scan(&vinculo.ID, &vinculo.EmpresaID, &vinculo.PassageiroID, &vinculo.Matricula, &vinculo.CentroCusto, &vinculo.Inicio, &fim)
	if fim != nil {
		vinculo.Fim = *fim
	}
	return vinculo, err
}

func (repositorio *Vinculos) Buscar(ctx context.Context, id string) (empresa.Vinculo, error) {
	vinculo, err := lerVinculo(repositorio.banco.em(ctx).QueryRow(ctx, `SELECT `+colunasVinculo+` FROM empresa_funcionarios WHERE id = $1`, id))
	if nenhum(err) {
		return vinculo, aplicacao.ErrNaoEncontrado
	}
	return vinculo, err
}

func (repositorio *Vinculos) Salvar(ctx context.Context, vinculo empresa.Vinculo) error {
	var fim *time.Time
	if !vinculo.Ativo() {
		fim = &vinculo.Fim
	}
	_, err := repositorio.banco.em(ctx).Exec(ctx, `INSERT INTO empresa_funcionarios (`+colunasVinculo+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET matricula = $4, centro_custo = $5, fim = $7`,
		vinculo.ID, vinculo.EmpresaID, vinculo.PassageiroID, vinculo.Matricula, vinculo.CentroCusto, vinculo.Inicio, fim)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "empresa_funcionarios_um_ativo" {
		return aplicacao.ErrJaVinculado
	}
	return err
}

func (repositorio *Vinculos) AtivoDoPassageiro(ctx context.Context, passageiroID string) (empresa.Vinculo, bool, error) {
	vinculo, err := lerVinculo(repositorio.banco.em(ctx).QueryRow(ctx, `SELECT `+colunasVinculo+` FROM empresa_funcionarios
		WHERE passageiro_id = $1 AND fim IS NULL`, passageiroID))
	if nenhum(err) {
		return empresa.Vinculo{}, false, nil
	}
	return vinculo, err == nil, err
}

func (repositorio *Vinculos) AtivosDaEmpresa(ctx context.Context, empresaID string) ([]empresa.Vinculo, error) {
	rows, err := repositorio.banco.em(ctx).Query(ctx, `SELECT `+colunasVinculo+` FROM empresa_funcionarios
		WHERE empresa_id = $1 AND fim IS NULL ORDER BY inicio`, empresaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []empresa.Vinculo{}
	for rows.Next() {
		vinculo, err := lerVinculo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, vinculo)
	}
	return out, rows.Err()
}
