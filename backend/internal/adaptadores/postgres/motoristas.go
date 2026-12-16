package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

type Motoristas struct{ banco *Banco }

func (banco *Banco) Motoristas() *Motoristas { return &Motoristas{banco} }

const colunasMotorista = `id, nome, categoria, aprovado, online, ocupado, criado_em, chave_pix,
	saldo, pontos, soma_notas, num_avaliacoes, corridas_faturadas,
	cpf, placa, marca, modelo, cor, ano, cnh_numero, cnh_categoria, cnh_validade, cnh_ear, foto_cnh, foto_crlv, foto_perfil`

func lerMotorista(linha pgx.Row) (motorista.Motorista, error) {
	var motoristaAtual motorista.Motorista
	var cat string
	var validade *time.Time
	cadastro := &motoristaAtual.Cadastro
	err := linha.Scan(&motoristaAtual.ID, &motoristaAtual.Nome, &cat, &motoristaAtual.Aprovado, &motoristaAtual.Online, &motoristaAtual.Ocupado, &motoristaAtual.CriadoEm, &motoristaAtual.ChavePix,
		&motoristaAtual.Carteira.Saldo, &motoristaAtual.Pontuacao.Pontos, &motoristaAtual.SomaNotas, &motoristaAtual.NumAvaliacoes, &motoristaAtual.CorridasFaturadas,
		&cadastro.CPF, &cadastro.Veiculo.Placa, &cadastro.Veiculo.Marca, &cadastro.Veiculo.Modelo, &cadastro.Veiculo.Cor, &cadastro.Veiculo.Ano,
		&cadastro.CNH.Numero, &cadastro.CNH.Categoria, &validade, &cadastro.CNH.EAR, &cadastro.FotoCNH, &cadastro.FotoCRLV, &cadastro.FotoPerfil)
	motoristaAtual.Categoria = categoria.Categoria(cat)
	if validade != nil {
		cadastro.CNH.Validade = time.Date(validade.Year(), validade.Month(), validade.Day(), 0, 0, 0, 0, time.UTC)
	}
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
	cadastro := motoristaAtual.Cadastro
	var validade *time.Time // NULL enquanto a CNH não foi informada
	if !cadastro.CNH.Validade.IsZero() {
		validade = &cadastro.CNH.Validade
	}
	_, err := conexao.Exec(ctx, `INSERT INTO motoristas (`+colunasMotorista+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26)
		ON CONFLICT (id) DO UPDATE SET nome = $2, categoria = $3, aprovado = $4, online = $5, ocupado = $6,
			chave_pix = $8, saldo = $9, pontos = $10, soma_notas = $11, num_avaliacoes = $12, corridas_faturadas = $13,
			cpf = $14, placa = $15, marca = $16, modelo = $17, cor = $18, ano = $19,
			cnh_numero = $20, cnh_categoria = $21, cnh_validade = $22, cnh_ear = $23, foto_cnh = $24, foto_crlv = $25, foto_perfil = $26`,
		motoristaAtual.ID, motoristaAtual.Nome, string(motoristaAtual.Categoria), motoristaAtual.Aprovado, motoristaAtual.Online, motoristaAtual.Ocupado, motoristaAtual.CriadoEm, motoristaAtual.ChavePix,
		motoristaAtual.Carteira.Saldo, motoristaAtual.Pontuacao.Pontos, motoristaAtual.SomaNotas, motoristaAtual.NumAvaliacoes, motoristaAtual.CorridasFaturadas,
		cadastro.CPF, cadastro.Veiculo.Placa, cadastro.Veiculo.Marca, cadastro.Veiculo.Modelo, cadastro.Veiculo.Cor, cadastro.Veiculo.Ano,
		cadastro.CNH.Numero, cadastro.CNH.Categoria, validade, cadastro.CNH.EAR, cadastro.FotoCNH, cadastro.FotoCRLV, cadastro.FotoPerfil)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation no CPF
		return aplicacao.ErrCPFDeOutroMotorista
	}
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

func (repositorio *Motoristas) CPFEmUso(ctx context.Context, cpf, excetoID string) (bool, error) {
	if cpf == "" {
		return false, nil
	}
	var existe bool
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM motoristas WHERE cpf = $1 AND id <> $2)`, cpf, excetoID).Scan(&existe)
	return existe, err
}
