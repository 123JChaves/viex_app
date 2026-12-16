package passageiro

import (
	"errors"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func TestCartaoGuardaSoTokenEFinal(t *testing.T) {
	p := Passageiro{ID: "p1"}
	if _, err := p.AdicionarCartao("k1", "tok", "visa", "12"); !errors.Is(err, ErrCartaoInvalido) {
		t.Fatal("final com menos de 4 dígitos deveria falhar")
	}
	c, err := p.AdicionarCartao("k1", "tok_teste", "visa", "4242")
	if err != nil {
		t.Fatal(err)
	}
	if achado, _ := p.Cartao(c.ID); achado.Token != "tok_teste" {
		t.Fatal("cartão deveria ser encontrado pelo id")
	}
}

func TestReservaEEstorno(t *testing.T) {
	p := Passageiro{ID: "p1"}
	if err := p.ReservarCorrida("c1", 1000, agora); err == nil {
		t.Fatal("sem saldo não reserva")
	}
	_ = p.CreditarRecarga(5000, agora)
	_ = p.ReservarCorrida("c1", 1000, agora)
	_ = p.EstornarCorrida("c1", 1000, agora)
	if p.Carteira.Saldo != 5000 {
		t.Fatalf("saldo %d", p.Carteira.Saldo)
	}
}
