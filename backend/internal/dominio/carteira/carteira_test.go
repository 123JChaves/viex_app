package carteira

import (
	"errors"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func TestEntradasESaidasFormamOExtrato(t *testing.T) {
	var c Carteira
	_ = c.Creditar(Recarga, "", 5000, agora)
	_ = c.Debitar(TaxaCorrida, "c1", 300, agora)
	_ = c.Creditar(CorridaFaturada, "c2", 2000, agora)

	if c.Saldo != 6700 {
		t.Fatalf("saldo %d", c.Saldo)
	}
	if len(c.Lancamentos) != 3 || c.Lancamentos[1].Valor != -300 {
		t.Fatalf("extrato errado: %+v", c.Lancamentos)
	}
}

func TestSaidaMaiorQueOSaldoNaoAlteraNada(t *testing.T) {
	c := Carteira{Saldo: 100}
	if err := c.Debitar(TaxaCorrida, "c1", 300, agora); !errors.Is(err, ErrSaldoInsuficiente) {
		t.Fatalf("esperava saldo insuficiente, veio %v", err)
	}
	if c.Saldo != 100 || c.Cobre(300) {
		t.Fatal("saldo não pode mudar quando falha")
	}
}

func TestValorZeroEhInvalido(t *testing.T) {
	var c Carteira
	if err := c.Creditar(Recarga, "", 0, agora); !errors.Is(err, ErrValorInvalido) {
		t.Fatal("valor zero deveria falhar")
	}
}

func TestCopiaNaoCompartilhaOExtrato(t *testing.T) {
	var c Carteira
	_ = c.Creditar(Recarga, "", 100, agora)
	copia := c.Copia()
	_ = copia.Creditar(Recarga, "", 100, agora)
	if len(c.Lancamentos) != 1 {
		t.Fatal("a cópia alterou o original")
	}
}
