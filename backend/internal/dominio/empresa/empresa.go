// Package empresa é a empresa cliente do VIEX: ela tem funcionários que
// andam pelo app e paga depois as corridas deles (forma "faturada").
package empresa

import (
	"errors"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/cnpj"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

var (
	ErrNomeVazio = errors.New("informe o nome da empresa")
	ErrInativa   = errors.New("esta empresa está desativada")
)

type Empresa struct {
	ID       string
	Nome     string
	CNPJ     string // 14 caracteres, sem pontuação
	Ativa    bool
	CriadaEm time.Time
}

// Nova cadastra uma empresa ativa, com nome e CNPJ conferidos.
func Nova(id, nome, documento string, agora time.Time) (Empresa, error) {
	nome, err := texto.Simples(nome, 120)
	if err != nil {
		return Empresa{}, err
	}
	if nome == "" {
		return Empresa{}, ErrNomeVazio
	}
	cnpjLimpo, err := cnpj.Normalizar(documento)
	if err != nil {
		return Empresa{}, err
	}
	return Empresa{ID: id, Nome: nome, CNPJ: cnpjLimpo, Ativa: true, CriadaEm: agora}, nil
}

func (empresa *Empresa) Desativar() { empresa.Ativa = false }
func (empresa *Empresa) Ativar()    { empresa.Ativa = true }
