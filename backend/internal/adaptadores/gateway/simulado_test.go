package gateway

import (
	"context"
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

func TestSimulado(teste *testing.T) {
	simulado := NovoSimulado("segredo")
	ctx := context.Background()
	cartao := func(token string) (aplicacao.RespostaDoProvedor, error) {
		return simulado.Cobrar(ctx, aplicacao.PedidoAoProvedor{Metodo: financeiro.Cartao, Valor: 100, TokenCartao: token})
	}
	if resposta, err := cartao("tok_teste_1"); err != nil || resposta.Status != financeiro.Aprovada {
		teste.Fatal(resposta, err)
	}
	if resposta, err := cartao("tok_teste_recusado"); err != nil || resposta.Status != financeiro.Recusada {
		teste.Fatal(resposta, err)
	}
	if _, err := cartao("4111111111111111"); !errors.Is(err, aplicacao.ErrTokenInvalido) {
		teste.Fatal(err)
	}
	pix, err := simulado.Cobrar(ctx, aplicacao.PedidoAoProvedor{Metodo: financeiro.Pix, Valor: 100})
	if err != nil || pix.Status != financeiro.Pendente || pix.PixCopiaECola == "" {
		teste.Fatal(pix, err)
	}
}

func TestWebhookSimuladoConfereAssinatura(teste *testing.T) {
	simulado := NovoSimulado("segredo")
	corpo := []byte(`{"tipo":"cobranca","id":"sim_1","status":"aprovada"}`)
	if _, err := simulado.LerWebhook(map[string]string{CabecalhoAssinatura: "00"}, corpo); !errors.Is(err, aplicacao.ErrWebhookInvalido) {
		teste.Fatal("assinatura errada deveria ser recusada")
	}
	avisos, err := simulado.LerWebhook(map[string]string{CabecalhoAssinatura: simulado.Assinatura(corpo)}, corpo)
	if err != nil || len(avisos) != 1 || avisos[0].ProvedorID != "sim_1" || avisos[0].Status != financeiro.Aprovada {
		teste.Fatal(avisos, err)
	}
}
