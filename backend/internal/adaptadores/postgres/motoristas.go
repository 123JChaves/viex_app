package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

type Motoristas struct{ b *Banco }

func (b *Banco) Motoristas() *Motoristas { return &Motoristas{b} }

const colunasMotorista = `id, nome, categoria, aprovado, online, ocupado, criado_em, chave_pix,
	saldo, pontos, soma_notas, num_avaliacoes, corridas_faturadas`

func lerMotorista(r pgx.Row) (motorista.Motorista, error) {
	var m motorista.Motorista
	var cat string
	err := r.Scan(&m.ID, &m.Nome, &cat, &m.Aprovado, &m.Online, &m.Ocupado, &m.CriadoEm, &m.ChavePix,
		&m.Carteira.Saldo, &m.Pontuacao.Pontos, &m.SomaNotas, &m.NumAvaliacoes, &m.CorridasFaturadas)
	m.Categoria = categoria.Categoria(cat)
	return m, err
}

func (r *Motoristas) Buscar(ctx context.Context, id string) (motorista.Motorista, error) {
	db := r.b.em(ctx)
	m, err := lerMotorista(db.QueryRow(ctx, `SELECT `+colunasMotorista+` FROM motoristas WHERE id = $1`, id))
	if nenhum(err) {
		return m, aplicacao.ErrNaoEncontrado
	}
	if err != nil {
		return m, err
	}
	extratos, err := lerLancamentos(ctx, db, donoMotorista, []string{id})
	m.Carteira.Lancamentos = extratos[id]
	return m, err
}

func (r *Motoristas) Salvar(ctx context.Context, m motorista.Motorista) error {
	db := r.b.em(ctx)
	_, err := db.Exec(ctx, `INSERT INTO motoristas (`+colunasMotorista+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET nome = $2, categoria = $3, aprovado = $4, online = $5, ocupado = $6,
			chave_pix = $8, saldo = $9, pontos = $10, soma_notas = $11, num_avaliacoes = $12, corridas_faturadas = $13`,
		m.ID, m.Nome, string(m.Categoria), m.Aprovado, m.Online, m.Ocupado, m.CriadoEm, m.ChavePix,
		m.Carteira.Saldo, m.Pontuacao.Pontos, m.SomaNotas, m.NumAvaliacoes, m.CorridasFaturadas)
	if err != nil {
		return err
	}
	return gravarLancamentos(ctx, db, donoMotorista, m.ID, m.Carteira.Lancamentos)
}

func (r *Motoristas) Listar(ctx context.Context) ([]motorista.Motorista, error) {
	db := r.b.em(ctx)
	rows, err := db.Query(ctx, `SELECT `+colunasMotorista+` FROM motoristas ORDER BY criado_em, id`)
	if err != nil {
		return nil, err
	}
	out := []motorista.Motorista{}
	ids := []string{}
	for rows.Next() {
		m, err := lerMotorista(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, m)
		ids = append(ids, m.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	extratos, err := lerLancamentos(ctx, db, donoMotorista, ids)
	for i := range out {
		out[i].Carteira.Lancamentos = extratos[out[i].ID]
	}
	return out, err
}
