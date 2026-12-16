// Package motorista é a entidade Motorista e as regras que ela garante:
// aprovação, ficar online, receber corrida, pontuação e carteira de créditos.
package motorista

import (
	"errors"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pontuacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

var (
	ErrNaoAprovado = errors.New("motorista ainda não aprovado pela administração")
	ErrBloqueado   = errors.New("motorista bloqueado: pontuação abaixo de 70")
	ErrNomeVazio   = errors.New("informe o nome do motorista")

	ErrChavePixInvalida = errors.New("chave Pix inválida")
)

type Motorista struct {
	ID        string
	Nome      string
	Categoria categoria.Categoria
	Aprovado  bool
	Online    bool
	Ocupado   bool
	CriadoEm  time.Time
	ChavePix  string
	Carteira  carteira.Carteira
	Pontuacao pontuacao.Pontuacao

	SomaNotas         int
	NumAvaliacoes     int
	CorridasFaturadas int
}

// Novo cadastra um motorista. Todo cadastro começa pendente de aprovação.
func Novo(id, nome string, c categoria.Categoria, agora time.Time) (Motorista, error) {
	nome, err := texto.Nome(nome)
	if err != nil {
		return Motorista{}, err
	}
	if nome == "" {
		return Motorista{}, ErrNomeVazio
	}
	return Motorista{ID: id, Nome: nome, Categoria: c, CriadoEm: agora, Pontuacao: pontuacao.Nova()}, nil
}

func (m *Motorista) Aprovar() { m.Aprovado = true }

// Suspender tira a aprovação e o motorista sai do ar.
func (m *Motorista) Suspender() {
	m.Aprovado = false
	m.Online = false
}

// FicarOnline só é possível para quem está aprovado e não bloqueado.
func (m *Motorista) FicarOnline() error {
	if !m.Aprovado {
		return ErrNaoAprovado
	}
	if m.Pontuacao.Bloqueado() {
		return ErrBloqueado
	}
	m.Online = true
	return nil
}

func (m *Motorista) FicarOffline() { m.Online = false }

// PodeReceberCorrida reúne as condições para receber uma oferta. Sem crédito
// para a taxa, o motorista não recebe corrida, seja qual for a forma de pagamento.
func (m Motorista) PodeReceberCorrida(c categoria.Categoria, taxa int64) bool {
	return m.Online && !m.Ocupado && m.Categoria == c &&
		!m.Pontuacao.Bloqueado() && m.Carteira.Cobre(taxa)
}

// AceitarCorrida soma pontos e ocupa o motorista.
func (m *Motorista) AceitarCorrida() {
	m.Pontuacao.Aplicar(pontuacao.Aceitou)
	m.Ocupado = true
}

// RejeitarCorrida tira pontos; abaixo de 70 o motorista sai do ar.
func (m *Motorista) RejeitarCorrida() {
	m.Pontuacao.Aplicar(pontuacao.Rejeitou)
	m.sairDoArSeBloqueado()
}

// CancelarCorridaAceita tira 10 pontos e libera o motorista.
func (m *Motorista) CancelarCorridaAceita() {
	m.Pontuacao.Aplicar(pontuacao.CancelouAposAceitar)
	m.Ocupado = false
	m.sairDoArSeBloqueado()
}

// Liberar é usado quando o passageiro cancela a corrida.
func (m *Motorista) Liberar() { m.Ocupado = false }

// LiquidarCorrida movimenta os créditos ao fim da corrida:
//   - Pago na hora (Pix, dinheiro ou maquininha): o motorista já recebeu,
//     então a taxa sai dos créditos.
//   - Saldo VIEX ou faturada: o valor entra em créditos, já sem a taxa.
func (m *Motorista) LiquidarCorrida(corridaID string, forma pagamento.Forma, preco, taxa int64, agora time.Time) error {
	var err error
	switch forma {
	case pagamento.Faturada:
		err = m.Carteira.Creditar(carteira.CorridaFaturada, corridaID, preco-taxa, agora)
		if err == nil {
			m.CorridasFaturadas++
		}
	case pagamento.Saldo:
		err = m.Carteira.Creditar(carteira.CorridaPagaSaldo, corridaID, preco-taxa, agora)
	default:
		err = m.Carteira.Debitar(carteira.TaxaCorrida, corridaID, taxa, agora)
	}
	if err != nil {
		return err
	}
	m.Ocupado = false
	return nil
}

func (m *Motorista) ReceberAvaliacao(nota int) {
	m.SomaNotas += nota
	m.NumAvaliacoes++
}

func (m *Motorista) RecarregarCreditos(valor int64, agora time.Time) error {
	return m.Carteira.Creditar(carteira.Recarga, "", valor, agora)
}

// DefinirChavePix aceita CPF, telefone, e-mail ou chave aleatória (até 77
// caracteres, o maior tamanho de chave Pix), sem caracteres estranhos.
func (m *Motorista) DefinirChavePix(chave string) error {
	c, err := texto.Simples(chave, 77)
	if err != nil || c == "" {
		return ErrChavePixInvalida
	}
	m.ChavePix = c
	return nil
}

// Metas é o que a tela "Carteira e metas" mostra.
type Metas struct {
	Avaliacao         float64
	NumAvaliacoes     int
	CorridasFaturadas int
	Pontuacao         int
	Bloqueado         bool
	SaldoCreditos     int64
}

func (m Motorista) Metas() Metas {
	var media float64
	if m.NumAvaliacoes > 0 {
		media = float64(m.SomaNotas) / float64(m.NumAvaliacoes)
	}
	return Metas{
		Avaliacao:         media,
		NumAvaliacoes:     m.NumAvaliacoes,
		CorridasFaturadas: m.CorridasFaturadas,
		Pontuacao:         m.Pontuacao.Pontos,
		Bloqueado:         m.Pontuacao.Bloqueado(),
		SaldoCreditos:     m.Carteira.Saldo,
	}
}

// Copia devolve um motorista independente (para repositórios e leituras).
func (m Motorista) Copia() Motorista {
	m.Carteira = m.Carteira.Copia()
	return m
}

func (m *Motorista) sairDoArSeBloqueado() {
	if m.Pontuacao.Bloqueado() {
		m.Online = false
	}
}
