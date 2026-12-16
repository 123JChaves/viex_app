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

func TestCicloCompleto(teste *testing.T) {
	corrida := nova()
	if corrida.Taxa != 300 {
		teste.Fatalf("taxa de 15%% deveria ser 300: %d", corrida.Taxa)
	}
	corrida.OfertarPara("m1")
	for _, passo := range []func() error{
		func() error { return corrida.Aceitar("m1") },
		func() error { return corrida.Iniciar("m1") },
		func() error { return corrida.Finalizar("m1") },
		func() error { return corrida.Avaliar(5) },
	} {
		if err := passo(); err != nil {
			teste.Fatal(err)
		}
	}
	if corrida.Status != Finalizada || corrida.Nota != 5 {
		teste.Fatalf("%+v", corrida)
	}
	if err := corrida.Avaliar(4); !errors.Is(err, ErrTransicaoInvalida) {
		teste.Fatal("só pode avaliar uma vez")
	}
}

func TestSoOMotoristaOfertadoAceita(teste *testing.T) {
	corrida := nova()
	corrida.OfertarPara("m1")
	if err := corrida.Aceitar("m2"); !errors.Is(err, ErrNaoOfertada) {
		teste.Fatalf("esperava ErrNaoOfertada, veio %v", err)
	}
}

func TestRejeicaoECancelamentoVoltamParaAFila(teste *testing.T) {
	corrida := nova()
	corrida.OfertarPara("m1")
	_ = corrida.Rejeitar("m1")
	corrida.OfertarPara("m2")
	_ = corrida.Aceitar("m2")
	if err := corrida.CancelarPeloMotorista("m2"); err != nil {
		teste.Fatal(err)
	}
	if corrida.Status != Procurando || !corrida.FoiRejeitadaPor("m1") || !corrida.FoiRejeitadaPor("m2") {
		teste.Fatalf("%+v", corrida)
	}
}

func TestPassageiroNaoCancelaCorridaEmAndamento(teste *testing.T) {
	corrida := nova()
	corrida.OfertarPara("m1")
	_ = corrida.Aceitar("m1")
	_ = corrida.Iniciar("m1")
	if err := corrida.CancelarPeloPassageiro(); !errors.Is(err, ErrTransicaoInvalida) {
		teste.Fatal("em andamento não pode cancelar")
	}
}

func TestNotaForaDaFaixa(teste *testing.T) {
	corrida := nova()
	if err := corrida.Avaliar(6); !errors.Is(err, ErrNotaInvalida) {
		teste.Fatal(err)
	}
}
