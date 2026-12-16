package aplicacao_test

import (
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

func TestTarifasDoPainelValemParaNovasCorridas(teste *testing.T) {
	casos := novosCasos(teste)
	lista, err := casos.Admin.Tarifas(ctx)
	exigir(teste, err)
	if len(lista) != 4 || !lista[0].Provisoria || lista[3].Chave != tarifa.Empresas {
		teste.Fatalf("sem nada gravado valem as provisórias: %+v", lista)
	}

	faixas := tarifa.Tabela{Modo: tarifa.Faixas, PorKm: 999, Faixas: []tarifa.Faixa{{AteMetros: 9000, Preco: 1500}, {AteMetros: 15000, Preco: 2500}, {Preco: 4000}}}
	gravada, err := casos.Admin.DefinirTarifa(ctx, tarifa.Chave(categoria.Comum), faixas)
	exigir(teste, err)
	if gravada.Tabela.PorKm != 0 {
		teste.Fatal("no modo faixas os valores de km e minuto são zerados")
	}
	_, err = casos.Admin.DefinirTarifa(ctx, tarifa.Empresas, tarifa.Tabela{Modo: tarifa.KmEMinuto, Bandeirada: 700, PorKm: 300, TarifaMinima: 2000, MinimaAteMetros: 5000})
	exigir(teste, err)

	lista, err = casos.Admin.Tarifas(ctx)
	exigir(teste, err)
	if lista[0].Provisoria || lista[0].Tabela.Modo != tarifa.Faixas || len(lista[0].Tabela.Faixas) != 3 || lista[0].Tabela.Faixas[2].Preco != 4000 {
		teste.Fatalf("tarifa gravada não voltou igual: %+v", lista[0])
	}

	motoristaOnline(teste, casos, "Ana", categoria.Comum, centro, 10000)
	if corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.Dinheiro); corrida.Preco != 1500 {
		teste.Fatalf("corrida curta na faixa até 9 km deveria custar 1500: %d", corrida.Preco)
	}
	estimativas, err := casos.Corridas.Estimar(ctx, centro, destino, pagamento.Faturada)
	exigir(teste, err)
	if estimativas[0].Preco != 2000 {
		teste.Fatalf("empresa até 5 km paga a mínima: %d", estimativas[0].Preco)
	}
}
