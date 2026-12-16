package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

type Motoristas struct{ banco *Banco }

func (banco *Banco) Motoristas() *Motoristas { return &Motoristas{banco} }

const colunasMotorista = `id, nome, categoria, aprovado, online, ocupado, criado_em, chave_pix,
	saldo, pontos, soma_notas, num_avaliacoes, corridas_faturadas`

func lerMotorista(linha pgx.Row) (motorista.Motorista, error) {
	var motoristaAtual motorista.Motorista
	var cat string
	err := linha.Scan(&motoristaAtual.ID, &motoristaAtual.Nome, &cat, &motoristaAtual.Aprovado, &motoristaAtual.Online, &motoristaAtual.Ocupado, &motoristaAtual.CriadoEm, &motoristaAtual.ChavePix,
		&motoristaAtual.Carteira.Saldo, &motoristaAtual.Pontuacao.Pontos, &motoristaAtual.SomaNotas, &motoristaAtual.NumAvaliacoes, &motoristaAtual.CorridasFaturadas)
	motoristaAtual.Categoria = categoria.Categoria(cat)
	return motoristaAtual, err
}

func (repositorio *Motoristas) Buscar(ctx context.Context, id string) (motorista.Motorista, error) {
	conexao := repositorio.banco.em(ctx)
	motoristaAtual, err := lerMotorista(conexao.QueryRow(ctx, `SELECT `+colunasMotorista+` FROM motoristas WHERE id = $1`, id))
	if nenhum(err) {
		return motoristaAtual, aplicacao.ErrNaoEncontrado
	}
	if err != nil {
		return motoristaAtual, err
	}
	extratos, err := lerLancamentos(ctx, conexao, donoMotorista, []string{id})
	motoristaAtual.Carteira.Lancamentos = extratos[id]
	return motoristaAtual, err
}

func (repositorio *Motoristas) Salvar(ctx context.Context, motoristaAtual motorista.Motorista) error {
	conexao := repositorio.banco.em(ctx)
	_, err := conexao.Exec(ctx, `INSERT INTO motoristas (`+colunasMotorista+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET nome = $2, categoria = $3, aprovado = $4, online = $5, ocupado = $6,
			chave_pix = $8, saldo = $9, pontos = $10, soma_notas = $11, num_avaliacoes = $12, corridas_faturadas = $13`,
		motoristaAtual.ID, motoristaAtual.Nome, string(motoristaAtual.Categoria), motoristaAtual.Aprovado, motoristaAtual.Online, motoristaAtual.Ocupado, motoristaAtual.CriadoEm, motoristaAtual.ChavePix,
		motoristaAtual.Carteira.Saldo, motoristaAtual.Pontuacao.Pontos, motoristaAtual.SomaNotas, motoristaAtual.NumAvaliacoes, motoristaAtual.CorridasFaturadas)
	if err != nil {
		return err
	}
	return gravarLancamentos(ctx, conexao, donoMotorista, motoristaAtual.ID, motoristaAtual.Carteira.Lancamentos)
}

func (repositorio *Motoristas) Listar(ctx context.Context) ([]motorista.Motorista, error) {
	conexao := repositorio.banco.em(ctx)
	rows, err := conexao.Query(ctx, `SELECT `+colunasMotorista+` FROM motoristas ORDER BY criado_em, id`)
	if err != nil {
		return nil, err
	}
	out := []motorista.Motorista{}
	ids := []string{}
	for rows.Next() {
		motorista, err := lerMotorista(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, motorista)
		ids = append(ids, motorista.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	extratos, err := lerLancamentos(ctx, conexao, donoMotorista, ids)
	for indice := range out {
		out[indice].Carteira.Lancamentos = extratos[out[indice].ID]
	}
	return out, err
}
