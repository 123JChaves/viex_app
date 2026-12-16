package carteira

import (
	"errors"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func TestEntradasESaidasFormamOExtrato(teste *testing.T) {
	var carteira Carteira
	_ = carteira.Creditar(Recarga, "", 5000, agora)
	_ = carteira.Debitar(TaxaCorrida, "c1", 300, agora)
	_ = carteira.Creditar(CorridaFaturada, "c2", 2000, agora)

	if carteira.Saldo != 6700 {
		teste.Fatalf("saldo %d", carteira.Saldo)
	}
	if len(carteira.Lancamentos) != 3 || carteira.Lancamentos[1].Valor != -300 {
		teste.Fatalf("extrato errado: %+v", carteira.Lancamentos)
	}
}

func TestSaidaMaiorQueOSaldoNaoAlteraNada(teste *testing.T) {
	carteira := Carteira{Saldo: 100}
	if err := carteira.Debitar(TaxaCorrida, "c1", 300, agora); !errors.Is(err, ErrSaldoInsuficiente) {
		teste.Fatalf("esperava saldo insuficiente, veio %v", err)
	}
	if carteira.Saldo != 100 || carteira.Cobre(300) {
		teste.Fatal("saldo não pode mudar quando falha")
	}
}

func TestValorZeroEhInvalido(teste *testing.T) {
	var carteira Carteira
	if err := carteira.Creditar(Recarga, "", 0, agora); !errors.Is(err, ErrValorInvalido) {
		teste.Fatal("valor zero deveria falhar")
	}
}

func TestCopiaNaoCompartilhaOExtrato(teste *testing.T) {
	var carteira Carteira
	_ = carteira.Creditar(Recarga, "", 100, agora)
	copia := carteira.Copia()
	_ = copia.Creditar(Recarga, "", 100, agora)
	if len(carteira.Lancamentos) != 1 {
		teste.Fatal("a cópia alterou o original")
	}
}
