// Package postgres implementa as portas de persistência do VIEX no
// PostgreSQL: repositórios, transações e o localizador de motoristas.
// As regras continuam no domínio; aqui só se lê e grava.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migracoes/*.sql
var migracoes embed.FS

// Banco é a conexão com o PostgreSQL (um pool).
type Banco struct{ pool *pgxpool.Pool }

// Abrir conecta, confere a conexão e aplica as migrações pendentes.
func Abrir(ctx context.Context, url string) (*Banco, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL inválida: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("não foi possível conectar no PostgreSQL: %w", err)
	}
	banco := &Banco{pool: pool}
	if err := banco.migrar(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return banco, nil
}

func (banco *Banco) Fechar() { banco.pool.Close() }

// executor é o que pool e transação têm em comum.
type executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type chaveTx struct{}

// em devolve a transação do caso de uso, se houver; senão, o pool.
func (banco *Banco) em(ctx context.Context) executor {
	if transacao, ok := ctx.Value(chaveTx{}).(pgx.Tx); ok {
		return transacao
	}
	return banco.pool
}

// migrar aplica, em ordem, os arquivos migracoes/NNN_nome.sql ainda não
// aplicados. Um trava (advisory lock) evita duas APIs migrando ao mesmo tempo.
func (banco *Banco) migrar(ctx context.Context) error {
	arquivos, err := fs.Glob(migracoes, "migracoes/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(arquivos)

	return pgx.BeginFunc(ctx, banco.pool, func(transacao pgx.Tx) error {
		if _, err := transacao.Exec(ctx, `SELECT pg_advisory_xact_lock(7231001)`); err != nil {
			return err
		}
		if _, err := transacao.Exec(ctx, `CREATE TABLE IF NOT EXISTS migracoes (
			versao INTEGER PRIMARY KEY, nome TEXT NOT NULL, aplicada_em TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		for _, arq := range arquivos {
			nome := strings.TrimPrefix(arq, "migracoes/")
			versao, err := strconv.Atoi(strings.SplitN(nome, "_", 2)[0])
			if err != nil {
				return fmt.Errorf("migração %s: o nome deve começar com o número", nome)
			}
			var existe bool
			if err := transacao.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM migracoes WHERE versao = $1)`, versao).Scan(&existe); err != nil {
				return err
			}
			if existe {
				continue
			}
			sql, err := migracoes.ReadFile(arq)
			if err != nil {
				return err
			}
			if _, err := transacao.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("migração %s: %w", nome, err)
			}
			if _, err := transacao.Exec(ctx, `INSERT INTO migracoes (versao, nome) VALUES ($1, $2)`, versao, nome); err != nil {
				return err
			}
		}
		return nil
	})
}

// Transacoes executa cada caso de uso numa transação. Por enquanto um de
// cada vez (trava global), como o adaptador em memória: simples e seguro
// para o piloto. Depois dá para trocar por travas por linha.
type Transacoes struct{ banco *Banco }

func (banco *Banco) Transacoes() *Transacoes { return &Transacoes{banco} }

func (transacoes *Transacoes) Executar(ctx context.Context, funcao func(ctx context.Context) error) error {
	if _, dentro := ctx.Value(chaveTx{}).(pgx.Tx); dentro {
		return funcao(ctx)
	}
	return pgx.BeginFunc(ctx, transacoes.banco.pool, func(transacao pgx.Tx) error {
		if _, err := transacao.Exec(ctx, `SELECT pg_advisory_xact_lock(7231002)`); err != nil {
			return err
		}
		return funcao(context.WithValue(ctx, chaveTx{}, transacao))
	})
}

// nenhum traduz "não achou" do pgx.
func nenhum(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// ApagarTudoParaTestes esvazia as tabelas. Só para testes automatizados.
func (banco *Banco) ApagarTudoParaTestes(ctx context.Context) error {
	_, err := banco.pool.Exec(ctx, `TRUNCATE motoristas, passageiros, cartoes, lancamentos, corridas, posicoes, contas, empresas, empresa_funcionarios, tarifas, cobrancas, recebedores`)
	return err
}
