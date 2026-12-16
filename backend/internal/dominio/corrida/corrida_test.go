package corrida

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func nova() Corrida {
	return Nova("c1", "p1", categoria.Comum, Trajeto{}, 2000, TaxaVIEX(2000, 1500), pagamento.PixMotorista, time.Now())
}

func TestCicloCompleto(t *testing.T) {
	c := nova()
	if c.Taxa != 300 {
		t.Fatalf("taxa de 15%% deveria ser 300: %d", c.Taxa)
	}
	c.OfertarPara("m1")
	for _, passo := range []func() error{
		func() error { return c.Aceitar("m1") },
		func() error { return c.Iniciar("m1") },
		func() error { return c.Finalizar("m1") },
		func() error { return c.Avaliar(5) },
	} {
		if err := passo(); err != nil {
			t.Fatal(err)
		}
	}
	if c.Status != Finalizada || c.Nota != 5 {
		t.Fatalf("%+v", c)
	}
	if err := c.Avaliar(4); !errors.Is(err, ErrTransicaoInvalida) {
		t.Fatal("só pode avaliar uma vez")
	}
}

func TestSoOMotoristaOfertadoAceita(t *testing.T) {
	c := nova()
	c.OfertarPara("m1")
	if err := c.Aceitar("m2"); !errors.Is(err, ErrNaoOfertada) {
		t.Fatalf("esperava ErrNaoOfertada, veio %v", err)
	}
}

func TestRejeicaoECancelamentoVoltamParaAFila(t *testing.T) {
	c := nova()
	c.OfertarPara("m1")
	_ = c.Rejeitar("m1")
	c.OfertarPara("m2")
	_ = c.Aceitar("m2")
	if err := c.CancelarPeloMotorista("m2"); err != nil {
		t.Fatal(err)
	}
	if c.Status != Procurando || !c.FoiRejeitadaPor("m1") || !c.FoiRejeitadaPor("m2") {
		t.Fatalf("%+v", c)
	}
}

func TestPassageiroNaoCancelaCorridaEmAndamento(t *testing.T) {
	c := nova()
	c.OfertarPara("m1")
	_ = c.Aceitar("m1")
	_ = c.Iniciar("m1")
	if err := c.CancelarPeloPassageiro(); !errors.Is(err, ErrTransicaoInvalida) {
		t.Fatal("em andamento não pode cancelar")
	}
}

func TestNotaForaDaFaixa(t *testing.T) {
	c := nova()
	if err := c.Avaliar(6); !errors.Is(err, ErrNotaInvalida) {
		t.Fatal(err)
	}
}
