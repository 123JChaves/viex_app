package memoria

import (
	"context"
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

var ctx = context.Background()

func TestLocalizadorOrdenaPorDistancia(teste *testing.T) {
	localizador := NovoLocalizador()
	centro := geo.Ponto{Lat: -24.0456, Lng: -52.3787} // Campo Mourão
	_ = localizador.Atualizar(ctx, "longe", geo.Ponto{Lat: -24.0600, Lng: -52.3787})
	_ = localizador.Atualizar(ctx, "perto", geo.Ponto{Lat: -24.0460, Lng: -52.3790})
	_ = localizador.Atualizar(ctx, "fora", geo.Ponto{Lat: -24.9555, Lng: -53.4552}) // Cascavel
	got, _ := localizador.MaisProximos(ctx, centro, 5000)
	if len(got) != 2 || got[0] != "perto" || got[1] != "longe" {
		teste.Fatalf("ordem errada: %v", got)
	}
}

func TestRepositorioDevolveCopias(teste *testing.T) {
	repositorio := NovosPassageiros()
	if _, err := repositorio.Buscar(ctx, "p1"); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		teste.Fatal("inexistente deveria dar ErrNaoEncontrado")
	}
	passageiroAtual := passageiro.Passageiro{ID: "p1"}
	_, _ = passageiroAtual.AdicionarCartao("k1", "tok", "visa", "4242")
	_ = repositorio.Salvar(ctx, passageiroAtual)
	passageiroAtual.Cartoes[0].Final = "0000" // mexer no original não pode mudar o salvo
	salvo, _ := repositorio.Buscar(ctx, "p1")
	if salvo.Cartoes[0].Final != "4242" {
		teste.Fatal("repositório deveria guardar uma cópia")
	}
}
