package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

type Passageiros struct{ b *Banco }

func (b *Banco) Passageiros() *Passageiros { return &Passageiros{b} }

func (r *Passageiros) Buscar(ctx context.Context, id string) (passageiro.Passageiro, error) {
	db := r.b.em(ctx)
	p := passageiro.Passageiro{ID: id}
	var papel string
	err := db.QueryRow(ctx, `SELECT saldo, COALESCE(cpf, ''), papel, COALESCE(empresa_id, '') FROM passageiros WHERE id = $1`, id).
		Scan(&p.Carteira.Saldo, &p.CPF, &papel, &p.EmpresaID)
	p.Papel = passageiro.Papel(papel)
	if nenhum(err) {
		return p, aplicacao.ErrNaoEncontrado
	}
	if err != nil {
		return p, err
	}
	rows, err := db.Query(ctx, `SELECT id, bandeira, final, token FROM cartoes WHERE passageiro_id = $1 ORDER BY ordem`, id)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var c passageiro.Cartao
		if err := rows.Scan(&c.ID, &c.Bandeira, &c.Final, &c.Token); err != nil {
			rows.Close()
			return p, err
		}
		p.Cartoes = append(p.Cartoes, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return p, err
	}
	extratos, err := lerLancamentos(ctx, db, donoPassageiro, []string{id})
	p.Carteira.Lancamentos = extratos[id]
	return p, err
}

func (r *Passageiros) Salvar(ctx context.Context, p passageiro.Passageiro) error {
	db := r.b.em(ctx)
	// O CPF só é gravado no cadastro; depois não muda por aqui.
	papel := p.Papel
	if papel == "" {
		papel = passageiro.Particular
	}
	_, err := db.Exec(ctx, `INSERT INTO passageiros (id, saldo, cpf, papel, empresa_id) VALUES ($1, $2, NULLIF($3, ''), $4, NULLIF($5, ''))
		ON CONFLICT (id) DO UPDATE SET saldo = $2, papel = $4, empresa_id = NULLIF($5, '')`, p.ID, p.Carteira.Saldo, p.CPF, string(papel), p.EmpresaID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "passageiros_cpf_unico" {
		return aplicacao.ErrCPFEmUso
	}
	if err != nil {
		return err
	}
	for i, c := range p.Cartoes {
		if _, err := db.Exec(ctx, `INSERT INTO cartoes (id, passageiro_id, ordem, bandeira, final, token)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO UPDATE SET ordem = $3, bandeira = $4, final = $5, token = $6`,
			c.ID, p.ID, i, c.Bandeira, c.Final, c.Token); err != nil {
			return err
		}
	}
	return gravarLancamentos(ctx, db, donoPassageiro, p.ID, p.Carteira.Lancamentos)
}

// BuscarPorCPF acha o passageiro pelo CPF (só os 11 dígitos).
func (r *Passageiros) BuscarPorCPF(ctx context.Context, cpf string) (passageiro.Passageiro, error) {
	var id string
	err := r.b.em(ctx).QueryRow(ctx, `SELECT id FROM passageiros WHERE cpf = $1`, cpf).Scan(&id)
	if nenhum(err) {
		return passageiro.Passageiro{}, aplicacao.ErrNaoEncontrado
	}
	if err != nil {
		return passageiro.Passageiro{}, err
	}
	return r.Buscar(ctx, id)
}

// DaEmpresa lista os funcionários da empresa, sem cartões nem extrato.
func (r *Passageiros) DaEmpresa(ctx context.Context, empresaID string) ([]passageiro.Passageiro, error) {
	rows, err := r.b.em(ctx).Query(ctx, `SELECT id, COALESCE(cpf, '') FROM passageiros
		WHERE empresa_id = $1 AND papel = 'funcionario'`, empresaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []passageiro.Passageiro{}
	for rows.Next() {
		p := passageiro.Passageiro{Papel: passageiro.Funcionario, EmpresaID: empresaID}
		if err := rows.Scan(&p.ID, &p.CPF); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
