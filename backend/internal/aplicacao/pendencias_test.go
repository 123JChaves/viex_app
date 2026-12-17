package aplicacao_test

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func TestOfertaSemRespostaVaiParaPendenciasEPodeSerAssumida(teste *testing.T) {
	relogio := &relogioMovel{time.Now().UTC().Truncate(time.Millisecond)}
	casos, _ := novosCasosNoRelogio(teste, relogio)
	perto := motoristaOnline(teste, casos, "Perto", categoria.Comum, centro, 10000)
	longe := motoristaOnline(teste, casos, "Longe", categoria.Comum, geo.Ponto{Lat: -24.0500, Lng: -52.3800}, 10000)
	pedida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	if pedida.OfertadaA != perto {
		teste.Fatal("deveria ofertar ao mais perto primeiro")
	}

	// Ainda no prazo: a oferta continua com ele e não há pendência.
	relogio.instante = relogio.instante.Add(10 * time.Second)
	if oferta, ok, err := casos.Corridas.DoMotorista(ctx, perto); err != nil || !ok || oferta.ID != pedida.ID {
		teste.Fatalf("oferta no prazo: %v %v %+v", err, ok, oferta)
	}
	// Passou do prazo: some da tela dele, vai para o próximo e fica pendente.
	relogio.instante = relogio.instante.Add(15 * time.Second)
	if _, ok, err := casos.Corridas.DoMotorista(ctx, perto); err != nil || ok {
		teste.Fatalf("oferta vencida não deveria aparecer: %v %v", err, ok)
	}
	if oferta, ok, _ := casos.Corridas.DoMotorista(ctx, longe); !ok || oferta.ID != pedida.ID {
		teste.Fatal("deveria seguir para o próximo")
	}
	pendentes, err := casos.Corridas.Pendencias(ctx, perto)
	exigir(teste, err)
	if len(pendentes) != 1 || pendentes[0].ID != pedida.ID {
		teste.Fatalf("pendências: %+v", pendentes)
	}
	if metas, _ := casos.Motoristas.Metas(ctx, perto); metas.Pontuacao != 100 {
		teste.Fatalf("deixar passar não tira pontos: %+v", metas)
	}

	// Assume das pendências: fica com ele e sai da oferta do outro.
	assumida, err := casos.Corridas.AssumirPendente(ctx, pedida.ID, perto)
	exigir(teste, err)
	if assumida.Status != corrida.Aceita || assumida.MotoristaID != perto {
		teste.Fatalf("assumida: %+v", assumida)
	}
	if _, ok, _ := casos.Corridas.DoMotorista(ctx, longe); ok {
		teste.Fatal("o outro não deveria ver mais a oferta")
	}
	if _, err := casos.Corridas.Aceitar(ctx, pedida.ID, longe); err == nil {
		teste.Fatal("o outro não pode mais aceitar")
	}
}

func TestPendenciaValeCincoMinutos(teste *testing.T) {
	relogio := &relogioMovel{time.Now().UTC().Truncate(time.Millisecond)}
	casos, _ := novosCasosNoRelogio(teste, relogio)
	perto := motoristaOnline(teste, casos, "Perto", categoria.Comum, centro, 10000)
	pedida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	_, err := casos.Corridas.Rejeitar(ctx, pedida.ID, perto)
	exigir(teste, err)
	if pendentes, _ := casos.Corridas.Pendencias(ctx, perto); len(pendentes) != 1 {
		teste.Fatalf("recusada e sem motorista deveria ficar pendente: %+v", pendentes)
	}
	relogio.instante = relogio.instante.Add(5*time.Minute + time.Second)
	if pendentes, _ := casos.Corridas.Pendencias(ctx, perto); len(pendentes) != 0 {
		teste.Fatalf("depois de 5 min some: %+v", pendentes)
	}
	if _, err := casos.Corridas.AssumirPendente(ctx, pedida.ID, perto); !errors.Is(err, corrida.ErrPendenciaIndisponivel) {
		teste.Fatalf("vencida não pode ser assumida: %v", err)
	}
}
