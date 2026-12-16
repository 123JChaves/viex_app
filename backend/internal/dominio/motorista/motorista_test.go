package motorista

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

var agora = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func aprovadoComCreditos(teste *testing.T, creditos int64) Motorista {
	teste.Helper()
	motorista, err := Novo("m1", "Ana", categoria.Comum, agora)
	if err != nil {
		teste.Fatal(err)
	}
	motorista.Aprovar()
	if creditos > 0 {
		_ = motorista.RecarregarCreditos(creditos, agora)
	}
	if err := motorista.FicarOnline(); err != nil {
		teste.Fatal(err)
	}
	return motorista
}

func TestCadastroComecaPendente(teste *testing.T) {
	motorista, _ := Novo("m1", "Ana", categoria.Comum, agora)
	if err := motorista.FicarOnline(); !errors.Is(err, ErrNaoAprovado) {
		teste.Fatalf("sem aprovação não fica online: %v", err)
	}
	if _, err := Novo("m2", "  ", categoria.Comum, agora); !errors.Is(err, ErrNomeVazio) {
		teste.Fatal("nome vazio deveria falhar")
	}
}

func TestSemCreditoNaoRecebeCorrida(teste *testing.T) {
	motorista := aprovadoComCreditos(teste, 0)
	if motorista.PodeReceberCorrida(categoria.Comum, 100) {
		teste.Fatal("sem crédito para a taxa não recebe corrida")
	}
	_ = motorista.RecarregarCreditos(100, agora)
	if !motorista.PodeReceberCorrida(categoria.Comum, 100) || motorista.PodeReceberCorrida(categoria.Premium, 100) {
		teste.Fatal("deveria receber só corridas da própria categoria")
	}
}

func TestRejeicoesBloqueiamETiramDoAr(teste *testing.T) {
	motorista := aprovadoComCreditos(teste, 1000)
	motorista.Pontuacao.Pontos = 70
	motorista.RejeitarCorrida()
	if motorista.Online || !motorista.Pontuacao.Bloqueado() {
		teste.Fatalf("abaixo de 70 deveria sair do ar: %+v", motorista)
	}
	if err := motorista.FicarOnline(); !errors.Is(err, ErrBloqueado) {
		teste.Fatalf("bloqueado não volta online: %v", err)
	}
}

func TestLiquidacaoPorFormaDePagamento(teste *testing.T) {
	casos := []struct {
		forma pagamento.Forma
		saldo int64
	}{
		{pagamento.PixMotorista, 1000 - 150},
		{pagamento.Dinheiro, 1000 - 150},
		{pagamento.Saldo, 1000 + 1000 - 150},
		{pagamento.Faturada, 1000 + 1000 - 150},
	}
	for _, caso := range casos {
		motorista := aprovadoComCreditos(teste, 1000)
		motorista.AceitarCorrida()
		if err := motorista.LiquidarCorrida("c1", caso.forma, 1000, 150, agora); err != nil {
			teste.Fatal(err)
		}
		if motorista.Carteira.Saldo != caso.saldo || motorista.Ocupado {
			teste.Fatalf("%s: saldo %d, ocupado %v", caso.forma, motorista.Carteira.Saldo, motorista.Ocupado)
		}
	}
}

func TestMetas(teste *testing.T) {
	motorista := aprovadoComCreditos(teste, 500)
	motorista.ReceberAvaliacao(5)
	motorista.ReceberAvaliacao(4)
	if got := motorista.Metas(); got.Avaliacao != 4.5 || got.NumAvaliacoes != 2 || got.SaldoCreditos != 500 {
		teste.Fatalf("metas %+v", got)
	}
}
