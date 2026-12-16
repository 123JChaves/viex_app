package motorista

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

var agora = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func aprovadoComCreditos(t *testing.T, creditos int64) Motorista {
	t.Helper()
	m, err := Novo("m1", "Ana", categoria.Comum, agora)
	if err != nil {
		t.Fatal(err)
	}
	m.Aprovar()
	if creditos > 0 {
		_ = m.RecarregarCreditos(creditos, agora)
	}
	if err := m.FicarOnline(); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCadastroComecaPendente(t *testing.T) {
	m, _ := Novo("m1", "Ana", categoria.Comum, agora)
	if err := m.FicarOnline(); !errors.Is(err, ErrNaoAprovado) {
		t.Fatalf("sem aprovação não fica online: %v", err)
	}
	if _, err := Novo("m2", "  ", categoria.Comum, agora); !errors.Is(err, ErrNomeVazio) {
		t.Fatal("nome vazio deveria falhar")
	}
}

func TestSemCreditoNaoRecebeCorrida(t *testing.T) {
	m := aprovadoComCreditos(t, 0)
	if m.PodeReceberCorrida(categoria.Comum, 100) {
		t.Fatal("sem crédito para a taxa não recebe corrida")
	}
	_ = m.RecarregarCreditos(100, agora)
	if !m.PodeReceberCorrida(categoria.Comum, 100) || m.PodeReceberCorrida(categoria.Premium, 100) {
		t.Fatal("deveria receber só corridas da própria categoria")
	}
}

func TestRejeicoesBloqueiamETiramDoAr(t *testing.T) {
	m := aprovadoComCreditos(t, 1000)
	m.Pontuacao.Pontos = 70
	m.RejeitarCorrida()
	if m.Online || !m.Pontuacao.Bloqueado() {
		t.Fatalf("abaixo de 70 deveria sair do ar: %+v", m)
	}
	if err := m.FicarOnline(); !errors.Is(err, ErrBloqueado) {
		t.Fatalf("bloqueado não volta online: %v", err)
	}
}

func TestLiquidacaoPorFormaDePagamento(t *testing.T) {
	casos := []struct {
		forma pagamento.Forma
		saldo int64
	}{
		{pagamento.PixMotorista, 1000 - 150},
		{pagamento.Dinheiro, 1000 - 150},
		{pagamento.Saldo, 1000 + 1000 - 150},
		{pagamento.Faturada, 1000 + 1000 - 150},
	}
	for _, c := range casos {
		m := aprovadoComCreditos(t, 1000)
		m.AceitarCorrida()
		if err := m.LiquidarCorrida("c1", c.forma, 1000, 150, agora); err != nil {
			t.Fatal(err)
		}
		if m.Carteira.Saldo != c.saldo || m.Ocupado {
			t.Fatalf("%s: saldo %d, ocupado %v", c.forma, m.Carteira.Saldo, m.Ocupado)
		}
	}
}

func TestMetas(t *testing.T) {
	m := aprovadoComCreditos(t, 500)
	m.ReceberAvaliacao(5)
	m.ReceberAvaliacao(4)
	if got := m.Metas(); got.Avaliacao != 4.5 || got.NumAvaliacoes != 2 || got.SaldoCreditos != 500 {
		t.Fatalf("metas %+v", got)
	}
}
