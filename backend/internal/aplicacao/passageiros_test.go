package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

func TestRecargaDescontaCustoDoCartao(t *testing.T) {
	c := novosCasos(t)
	r := recarregarPassageiro(t, c, "p1", 10000)
	if r.CustoCartao != 438 || r.Creditado != 9562 || r.Saldo != 9562 {
		t.Fatalf("recarga %+v", r)
	}
	p, _ := c.Passageiros.Consultar(ctx, "p1")
	if p.Carteira.Saldo != 9562 || len(p.Cartoes) != 1 || p.Cartoes[0].Final != "4242" {
		t.Fatalf("passageiro %+v", p)
	}
}

func TestCartaoInvalidoOuRecusadoNaoViraSaldo(t *testing.T) {
	c := novosCasos(t)
	if _, err := c.Passageiros.AdicionarCartao(ctx, "p1", "tok", "visa", "12"); !errors.Is(err, passageiro.ErrCartaoInvalido) {
		t.Fatal("final com menos de 4 dígitos deveria falhar")
	}
	recusado, err := c.Passageiros.AdicionarCartao(ctx, "p1", "tok_teste_recusado", "visa", "0002")
	exigir(t, err)
	if _, err := c.Passageiros.Recarregar(ctx, "p1", recusado.ID, 5000); !errors.Is(err, aplicacao.ErrCartaoRecusado) {
		t.Fatalf("cartão recusado: %v", err)
	}
	if _, err := c.Passageiros.Recarregar(ctx, "p1", "nao-existe", 5000); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		t.Fatalf("cartão inexistente: %v", err)
	}
	if saldo := saldoDoPassageiro(t, c, "p1"); saldo != 0 {
		t.Fatal("saldo não pode mudar sem cobrança aprovada")
	}
}
