// Package carteira é o extrato de créditos de motoristas e o saldo VIEX de
// passageiros. Todos os valores são em centavos; nenhuma operação deixa o
// saldo negativo.
package carteira

import (
	"errors"
	"time"
)

var (
	ErrValorInvalido     = errors.New("valor deve ser maior que zero")
	ErrSaldoInsuficiente = errors.New("saldo insuficiente")
)

type TipoLancamento string

const (
	// Carteira do motorista
	Recarga          TipoLancamento = "recarga"
	TaxaCorrida      TipoLancamento = "taxa_corrida"
	CorridaFaturada  TipoLancamento = "corrida_faturada"
	CorridaPagaSaldo TipoLancamento = "corrida_paga_saldo"
	Bonificacao      TipoLancamento = "bonificacao"

	// Carteira do passageiro
	RecargaCartao  TipoLancamento = "recarga_cartao"
	ReservaCorrida TipoLancamento = "reserva_corrida"
	Estorno        TipoLancamento = "estorno"
)

// Lancamento é uma linha do extrato: valor positivo entra, negativo sai.
type Lancamento struct {
	Tipo      TipoLancamento
	Valor     int64
	CorridaID string
	Em        time.Time
}

type Carteira struct {
	Saldo       int64
	Lancamentos []Lancamento
}

// Creditar lança uma entrada.
func (carteira *Carteira) Creditar(tipo TipoLancamento, corridaID string, valor int64, em time.Time) error {
	if valor <= 0 {
		return ErrValorInvalido
	}
	carteira.lancar(Lancamento{Tipo: tipo, Valor: valor, CorridaID: corridaID, Em: em})
	return nil
}

// Debitar lança uma saída, desde que o saldo cubra.
func (carteira *Carteira) Debitar(tipo TipoLancamento, corridaID string, valor int64, em time.Time) error {
	if valor <= 0 {
		return ErrValorInvalido
	}
	if !carteira.Cobre(valor) {
		return ErrSaldoInsuficiente
	}
	carteira.lancar(Lancamento{Tipo: tipo, Valor: -valor, CorridaID: corridaID, Em: em})
	return nil
}

// Cobre diz se o saldo paga o valor informado.
func (carteira Carteira) Cobre(valor int64) bool { return carteira.Saldo >= valor }

// Copia devolve uma carteira independente (o extrato não é compartilhado).
func (carteira Carteira) Copia() Carteira {
	carteira.Lancamentos = append([]Lancamento(nil), carteira.Lancamentos...)
	return carteira
}

func (carteira *Carteira) lancar(lancamento Lancamento) {
	carteira.Saldo += lancamento.Valor
	carteira.Lancamentos = append(carteira.Lancamentos, lancamento)
}
