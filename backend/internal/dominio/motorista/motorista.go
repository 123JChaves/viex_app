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
func Novo(id, nome string, categoriaAtual categoria.Categoria, agora time.Time) (Motorista, error) {
	nome, err := texto.Nome(nome)
	if err != nil {
		return Motorista{}, err
	}
	if nome == "" {
		return Motorista{}, ErrNomeVazio
	}
	return Motorista{ID: id, Nome: nome, Categoria: categoriaAtual, CriadoEm: agora, Pontuacao: pontuacao.Nova()}, nil
}

func (motorista *Motorista) Aprovar() { motorista.Aprovado = true }

// Suspender tira a aprovação e o motorista sai do ar.
func (motorista *Motorista) Suspender() {
	motorista.Aprovado = false
	motorista.Online = false
}

// FicarOnline só é possível para quem está aprovado e não bloqueado.
func (motorista *Motorista) FicarOnline() error {
	if !motorista.Aprovado {
		return ErrNaoAprovado
	}
	if motorista.Pontuacao.Bloqueado() {
		return ErrBloqueado
	}
	motorista.Online = true
	return nil
}

func (motorista *Motorista) FicarOffline() { motorista.Online = false }

// PodeReceberCorrida reúne as condições para receber uma oferta. A categoria
// do motorista precisa atender a da corrida (premium também faz executivo e comum). Sem crédito
// para a taxa, o motorista não recebe corrida, seja qual for a forma de pagamento.
func (motorista Motorista) PodeReceberCorrida(categoriaAtual categoria.Categoria, taxa int64) bool {
	return motorista.Online && !motorista.Ocupado && motorista.Categoria.Atende(categoriaAtual) &&
		!motorista.Pontuacao.Bloqueado() && motorista.Carteira.Cobre(taxa)
}

// AceitarCorrida soma pontos e ocupa o motorista.
func (motorista *Motorista) AceitarCorrida() {
	motorista.Pontuacao.Aplicar(pontuacao.Aceitou)
	motorista.Ocupado = true
}

// RejeitarCorrida tira pontos; abaixo de 70 o motorista sai do ar.
func (motorista *Motorista) RejeitarCorrida() {
	motorista.Pontuacao.Aplicar(pontuacao.Rejeitou)
	motorista.sairDoArSeBloqueado()
}

// CancelarCorridaAceita tira 10 pontos e libera o motorista.
func (motorista *Motorista) CancelarCorridaAceita() {
	motorista.Pontuacao.Aplicar(pontuacao.CancelouAposAceitar)
	motorista.Ocupado = false
	motorista.sairDoArSeBloqueado()
}

// Liberar é usado quando o passageiro cancela a corrida.
func (motorista *Motorista) Liberar() { motorista.Ocupado = false }

// LiquidarCorrida movimenta os créditos ao fim da corrida:
//   - Pago na hora (Pix, dinheiro ou maquininha): o motorista já recebeu,
//     então a taxa sai dos créditos.
//   - Saldo VIEX ou faturada: o valor entra em créditos, já sem a taxa.
func (motorista *Motorista) LiquidarCorrida(corridaID string, forma pagamento.Forma, preco, taxa int64, agora time.Time) error {
	var err error
	switch forma {
	case pagamento.Faturada:
		err = motorista.Carteira.Creditar(carteira.CorridaFaturada, corridaID, preco-taxa, agora)
		if err == nil {
			motorista.CorridasFaturadas++
		}
	case pagamento.Saldo:
		err = motorista.Carteira.Creditar(carteira.CorridaPagaSaldo, corridaID, preco-taxa, agora)
	default:
		err = motorista.Carteira.Debitar(carteira.TaxaCorrida, corridaID, taxa, agora)
	}
	if err != nil {
		return err
	}
	motorista.Ocupado = false
	return nil
}

func (motorista *Motorista) ReceberAvaliacao(nota int) {
	motorista.SomaNotas += nota
	motorista.NumAvaliacoes++
}

func (motorista *Motorista) RecarregarCreditos(valor int64, agora time.Time) error {
	return motorista.Carteira.Creditar(carteira.Recarga, "", valor, agora)
}

// DefinirChavePix aceita CPF, telefone, e-mail ou chave aleatória (até 77
// caracteres, o maior tamanho de chave Pix), sem caracteres estranhos.
func (motorista *Motorista) DefinirChavePix(chave string) error {
	chaveLimpa, err := texto.Simples(chave, 77)
	if err != nil || chaveLimpa == "" {
		return ErrChavePixInvalida
	}
	motorista.ChavePix = chaveLimpa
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

func (motorista Motorista) Metas() Metas {
	var media float64
	if motorista.NumAvaliacoes > 0 {
		media = float64(motorista.SomaNotas) / float64(motorista.NumAvaliacoes)
	}
	return Metas{
		Avaliacao:         media,
		NumAvaliacoes:     motorista.NumAvaliacoes,
		CorridasFaturadas: motorista.CorridasFaturadas,
		Pontuacao:         motorista.Pontuacao.Pontos,
		Bloqueado:         motorista.Pontuacao.Bloqueado(),
		SaldoCreditos:     motorista.Carteira.Saldo,
	}
}

// Copia devolve um motorista independente (para repositórios e leituras).
func (motorista Motorista) Copia() Motorista {
	motorista.Carteira = motorista.Carteira.Copia()
	return motorista
}

func (motorista *Motorista) sairDoArSeBloqueado() {
	if motorista.Pontuacao.Bloqueado() {
		motorista.Online = false
	}
}
