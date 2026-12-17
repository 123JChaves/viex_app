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
	corrida.OfertarPara("m1", time.Time{})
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
	corrida.OfertarPara("m1", time.Time{})
	if err := corrida.Aceitar("m2"); !errors.Is(err, ErrNaoOfertada) {
		teste.Fatalf("esperava ErrNaoOfertada, veio %v", err)
	}
}

func TestRejeicaoECancelamentoVoltamParaAFila(teste *testing.T) {
	corrida := nova()
	corrida.OfertarPara("m1", time.Time{})
	_ = corrida.Rejeitar("m1")
	corrida.OfertarPara("m2", time.Time{})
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
	corrida.OfertarPara("m1", time.Time{})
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

func TestCorridaDaRua(teste *testing.T) {
	agora := time.Now()
	paradas := []Parada{{Endereco: "Rua A"}, {Endereco: "Rua B"}, {Endereco: "Rua C"}}
	corrida, err := NovaDaRua("c9", "m1", categoria.Comum, Trajeto{}, paradas, 4, 2000, 300, pagamento.Dinheiro, agora)
	if err != nil || corrida.Status != EmAndamento || !corrida.DaRua || corrida.MotoristaID != "m1" || len(corrida.Paradas) != 3 {
		teste.Fatalf("corrida da rua: %+v %v", corrida, err)
	}
	if err := corrida.Finalizar("m1"); err != nil {
		teste.Fatal(err)
	}
	casos := []struct {
		paradas     []Parada
		passageiros int
		forma       pagamento.Forma
		erro        error
	}{
		{append(paradas, Parada{}), 1, pagamento.Dinheiro, ErrParadas},
		{nil, 0, pagamento.Dinheiro, ErrLotacao},
		{nil, 5, pagamento.Dinheiro, ErrLotacao},
		{nil, 1, pagamento.Saldo, ErrPagamentoDaRua},
	}
	for _, caso := range casos {
		if _, err := NovaDaRua("c", "m1", categoria.Comum, Trajeto{}, caso.paradas, caso.passageiros, 2000, 300, caso.forma, agora); !errors.Is(err, caso.erro) {
			teste.Fatalf("esperava %v, veio %v", caso.erro, err)
		}
	}
}

func TestJuntarTrechos(teste *testing.T) {
	trechos := []Trajeto{
		{DistanciaM: 1000, DuracaoS: 100, Polilinha: "_p~iF~ps|U_ulLnnqC"},
		{DistanciaM: 500, DuracaoS: 50, Polilinha: "_flwFn`faV_mqNvxq`@"},
	}
	total := JuntarTrechos(trechos)
	if total.DistanciaM != 1500 || total.DuracaoS != 150 || total.Polilinha != "_p~iF~ps|U_ulLnnqC_mqNvxq`@" {
		teste.Fatalf("juntar: %+v", total)
	}
	trechos[1].Polilinha = ""
	if JuntarTrechos(trechos).Polilinha != "" {
		teste.Fatal("sem desenho em um trecho, o total fica sem desenho")
	}
}

func TestPendencias(teste *testing.T) {
	inicio := time.Date(2026, 12, 17, 20, 0, 0, 0, time.UTC)
	corrida := Nova("c1", "p1", categoria.Comum, Trajeto{}, 2000, 300, pagamento.PixMotorista, inicio)
	corrida.OfertarPara("m1", inicio)
	if corrida.OfertaVencida(inicio.Add(20*time.Second), 20*time.Second) {
		teste.Fatal("no prazo a oferta não vence")
	}
	if !corrida.OfertaVencida(inicio.Add(21*time.Second), 20*time.Second) {
		teste.Fatal("depois do prazo a oferta vence")
	}
	if err := corrida.DeixarPassar("m1"); err != nil {
		teste.Fatal(err)
	}
	corrida.OfertarPara("m2", inicio.Add(21*time.Second))
	validade := 5 * time.Minute
	if !corrida.PendenteDe("m1", inicio.Add(time.Minute), validade) || corrida.PendenteDe("m2", inicio.Add(time.Minute), validade) {
		teste.Fatal("pendente só para quem deixou passar")
	}
	if err := corrida.AssumirPendente("m1", inicio.Add(6*time.Minute), validade); !errors.Is(err, ErrPendenciaIndisponivel) {
		teste.Fatalf("depois de 5 min a pendência some: %v", err)
	}
	if err := corrida.AssumirPendente("m1", inicio.Add(4*time.Minute), validade); err != nil {
		teste.Fatal(err)
	}
	if corrida.Status != Aceita || corrida.MotoristaID != "m1" || corrida.OfertadaA != "" {
		teste.Fatalf("assumida: %+v", corrida)
	}
	if err := corrida.Aceitar("m2"); err == nil {
		teste.Fatal("o outro motorista não pode mais aceitar")
	}
	if err := corrida.AssumirPendente("m1", inicio.Add(4*time.Minute), validade); !errors.Is(err, ErrPendenciaIndisponivel) {
		teste.Fatal("já assumida não está mais pendente")
	}
}
