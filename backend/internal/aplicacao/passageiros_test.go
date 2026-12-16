package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

func TestRecargaDescontaCustoDoCartao(teste *testing.T) {
	casos := novosCasos(teste)
	recarga := recarregarPassageiro(teste, casos, "p1", 10000)
	if recarga.CustoCartao != 438 || recarga.Creditado != 9562 || recarga.Saldo != 9562 {
		teste.Fatalf("recarga %+v", recarga)
	}
	passageiro, _ := casos.Passageiros.Consultar(ctx, "p1")
	if passageiro.Carteira.Saldo != 9562 || len(passageiro.Cartoes) != 1 || passageiro.Cartoes[0].Final != "4242" {
		teste.Fatalf("passageiro %+v", passageiro)
	}
}

func TestCartaoInvalidoOuRecusadoNaoViraSaldo(teste *testing.T) {
	casos := novosCasos(teste)
	if _, err := casos.Passageiros.AdicionarCartao(ctx, "p1", "tok", "visa", "12"); !errors.Is(err, passageiro.ErrCartaoInvalido) {
		teste.Fatal("final com menos de 4 dígitos deveria falhar")
	}
	recusado, err := casos.Passageiros.AdicionarCartao(ctx, "p1", "tok_teste_recusado", "visa", "0002")
	exigir(teste, err)
	if _, err := casos.Passageiros.Recarregar(ctx, "p1", recusado.ID, 5000); !errors.Is(err, aplicacao.ErrCartaoRecusado) {
		teste.Fatalf("cartão recusado: %v", err)
	}
	if _, err := casos.Passageiros.Recarregar(ctx, "p1", "nao-existe", 5000); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		teste.Fatalf("cartão inexistente: %v", err)
	}
	if saldo := saldoDoPassageiro(teste, casos, "p1"); saldo != 0 {
		teste.Fatal("saldo não pode mudar sem cobrança aprovada")
	}
}
