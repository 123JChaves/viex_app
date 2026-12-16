package passageiro

import (
	"errors"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func TestCartaoGuardaSoTokenEFinal(teste *testing.T) {
	passageiro := Passageiro{ID: "p1"}
	if _, err := passageiro.AdicionarCartao("k1", "tok", "visa", "12"); !errors.Is(err, ErrCartaoInvalido) {
		teste.Fatal("final com menos de 4 dígitos deveria falhar")
	}
	cartao, err := passageiro.AdicionarCartao("k1", "tok_teste", "visa", "4242")
	if err != nil {
		teste.Fatal(err)
	}
	if achado, _ := passageiro.Cartao(cartao.ID); achado.Token != "tok_teste" {
		teste.Fatal("cartão deveria ser encontrado pelo id")
	}
}

func TestReservaEEstorno(teste *testing.T) {
	passageiro := Passageiro{ID: "p1"}
	if err := passageiro.ReservarCorrida("c1", 1000, agora); err == nil {
		teste.Fatal("sem saldo não reserva")
	}
	_ = passageiro.CreditarRecarga(5000, agora)
	_ = passageiro.ReservarCorrida("c1", 1000, agora)
	_ = passageiro.EstornarCorrida("c1", 1000, agora)
	if passageiro.Carteira.Saldo != 5000 {
		teste.Fatalf("saldo %d", passageiro.Carteira.Saldo)
	}
}
