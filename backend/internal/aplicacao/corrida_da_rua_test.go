package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func pedidoDaRua(motoristaID string, paradas int) aplicacao.PedidoDaRua {
	pedido := aplicacao.PedidoDaRua{
		MotoristaID: motoristaID, Origem: centro, Destino: destino, Passageiros: 3, Pagamento: pagamento.Dinheiro,
		EnderecoOrigem: "Praça São José", EnderecoDestino: "Rodoviária",
	}
	for indice := 0; indice < paradas; indice++ {
		pedido.Paradas = append(pedido.Paradas, corrida.Parada{Ponto: geo.Ponto{Lat: centro.Lat - 0.003*float64(indice+1), Lng: centro.Lng}, Endereco: "Parada"})
	}
	return pedido
}

func TestMotoristaAbreCorridaNaRuaEFinaliza(teste *testing.T) {
	casos := novosCasos(teste)
	motoristaID := motoristaOnline(teste, casos, "Davi", categoria.Comum, centro, 5000)
	semParadas, err := casos.Corridas.AbrirNaRua(ctx, pedidoDaRua(motoristaID, 0))
	exigir(teste, err)
	if !semParadas.DaRua || semParadas.Status != corrida.EmAndamento || semParadas.Passageiros != 3 || semParadas.Preco <= 0 {
		teste.Fatalf("corrida da rua: %+v", semParadas)
	}
	if _, err := casos.Corridas.AbrirNaRua(ctx, pedidoDaRua(motoristaID, 0)); !errors.Is(err, motorista.ErrOcupado) {
		teste.Fatalf("com uma corrida aberta não pode abrir outra, veio %v", err)
	}
	emCurso, ok, err := casos.Corridas.DoMotorista(ctx, motoristaID)
	exigir(teste, err)
	if !ok || emCurso.ID != semParadas.ID {
		teste.Fatalf("o app do motorista deveria ver a corrida aberta: %+v", emCurso)
	}
	finalizada, err := casos.Corridas.Finalizar(ctx, semParadas.ID, motoristaID)
	exigir(teste, err)
	if finalizada.Status != corrida.Finalizada || saldoDoMotorista(teste, casos, motoristaID) != 5000-semParadas.Taxa {
		teste.Fatalf("ao finalizar sai a taxa dos créditos: %+v saldo %d", finalizada, saldoDoMotorista(teste, casos, motoristaID))
	}

	// Com 3 paradas a rota passa por elas e fica mais longa.
	comParadas, err := casos.Corridas.AbrirNaRua(ctx, pedidoDaRua(motoristaID, 3))
	exigir(teste, err)
	salva, err := casos.Corridas.Consultar(ctx, comParadas.ID)
	exigir(teste, err)
	if len(salva.Paradas) != 3 || salva.Trajeto.DistanciaM <= semParadas.Trajeto.DistanciaM || !salva.DaRua || salva.Passageiros != 3 {
		teste.Fatalf("paradas não ficaram na corrida: %+v", salva)
	}
}

func TestCorridaNaRuaRecusaPedidoErrado(teste *testing.T) {
	casos := novosCasos(teste)
	motoristaID := motoristaOnline(teste, casos, "Eva", categoria.Comum, centro, 5000)
	pedido := pedidoDaRua(motoristaID, 4)
	if _, err := casos.Corridas.AbrirNaRua(ctx, pedido); !errors.Is(err, corrida.ErrParadas) {
		teste.Fatalf("4 paradas: %v", err)
	}
	pedido = pedidoDaRua(motoristaID, 0)
	pedido.Passageiros = 5
	if _, err := casos.Corridas.AbrirNaRua(ctx, pedido); !errors.Is(err, corrida.ErrLotacao) {
		teste.Fatalf("5 passageiros: %v", err)
	}
	pedido.Passageiros, pedido.Pagamento = 1, pagamento.Saldo
	if _, err := casos.Corridas.AbrirNaRua(ctx, pedido); !errors.Is(err, corrida.ErrPagamentoDaRua) {
		teste.Fatalf("saldo: %v", err)
	}
	semCreditos := motoristaOnline(teste, casos, "Fabi", categoria.Comum, centro, 0)
	if _, err := casos.Corridas.AbrirNaRua(ctx, pedidoDaRua(semCreditos, 0)); !errors.Is(err, motorista.ErrSemCreditos) {
		teste.Fatalf("sem créditos: %v", err)
	}
	exigir(teste, casos.Motoristas.DefinirOnline(ctx, motoristaID, false, centro))
	if _, err := casos.Corridas.AbrirNaRua(ctx, pedidoDaRua(motoristaID, 0)); !errors.Is(err, motorista.ErrOffline) {
		teste.Fatalf("offline: %v", err)
	}
}
