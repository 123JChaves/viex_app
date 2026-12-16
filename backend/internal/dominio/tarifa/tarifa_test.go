package tarifa

import (
	"errors"
	"testing"
)

func TestEstimarPorKmEMinuto(teste *testing.T) {
	tabela := Tabela{Modo: KmEMinuto, Bandeirada: 400, PorKm: 200, PorMinuto: 30, TarifaMinima: 900}
	if obtido := Estimar(tabela, 5000, 600); obtido != 400+1000+300 {
		teste.Fatalf("obtido %d", obtido)
	}
	if obtido := Estimar(tabela, 500, 60); obtido != 900 {
		teste.Fatalf("tarifa mínima não aplicada: %d", obtido)
	}
}

func TestTarifaMinimaAteUmaDistancia(teste *testing.T) {
	tabela := Tabela{Modo: KmEMinuto, Bandeirada: 400, PorKm: 200, PorMinuto: 30, TarifaMinima: 1500, MinimaAteMetros: 4000}
	if obtido := Estimar(tabela, 4000, 1200); obtido != 1500 {
		teste.Fatalf("até 4 km paga a mínima, mesmo com muitos minutos: %d", obtido)
	}
	if obtido := Estimar(tabela, 6000, 600); obtido != 400+1200+300 {
		teste.Fatalf("depois de 4 km calcula normal: %d", obtido)
	}
}

func TestEstimarPorFaixas(teste *testing.T) {
	tabela := Tabela{Modo: Faixas, Faixas: []Faixa{{9000, 1500}, {15000, 2500}, {0, 4000}}}
	casos := map[int64]int64{1000: 1500, 9000: 1500, 9001: 2500, 15000: 2500, 15001: 4000, 80000: 4000}
	for metros, esperado := range casos {
		if obtido := Estimar(tabela, metros, 99999); obtido != esperado {
			teste.Errorf("%d m: obtido %d, esperado %d", metros, obtido, esperado)
		}
	}
	exigirValida(teste, tabela, nil)
}

func TestValidar(teste *testing.T) {
	exigirValida(teste, Provisorias[Empresas], nil)
	exigirValida(teste, Tabela{Modo: "outro", PorKm: 1}, ErrModoInvalido)
	exigirValida(teste, Tabela{Modo: KmEMinuto}, ErrPrecoKmMinutos)
	exigirValida(teste, Tabela{Modo: KmEMinuto, PorKm: -1}, ErrValorDaTarifa)
	exigirValida(teste, Tabela{Modo: Faixas}, ErrFaixasVazias)
	exigirValida(teste, Tabela{Modo: Faixas, Faixas: []Faixa{{9000, 1500}, {5000, 2000}, {0, 3000}}}, ErrFaixasOrdem)
	exigirValida(teste, Tabela{Modo: Faixas, Faixas: []Faixa{{9000, 1500}, {15000, 2000}}}, ErrUltimaFaixa)
	exigirValida(teste, Tabela{Modo: Faixas, Faixas: []Faixa{{9000, 0}, {0, 2000}}}, ErrFaixaSemPreco)
	if _, err := ParseChave("empresas"); err != nil {
		teste.Fatal(err)
	}
	if _, err := ParseChave("luxo"); err == nil {
		teste.Fatal("chave desconhecida deveria falhar")
	}
}

func exigirValida(teste *testing.T, tabela Tabela, esperado error) {
	teste.Helper()
	if err := tabela.Validar(); !errors.Is(err, esperado) {
		teste.Fatalf("%+v: obtido %v, esperado %v", tabela, err, esperado)
	}
}
