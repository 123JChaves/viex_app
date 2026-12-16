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

func TestLocalizadorOrdenaPorDistancia(t *testing.T) {
	l := NovoLocalizador()
	centro := geo.Ponto{Lat: -24.0456, Lng: -52.3787} // Campo Mourão
	_ = l.Atualizar(ctx, "longe", geo.Ponto{Lat: -24.0600, Lng: -52.3787})
	_ = l.Atualizar(ctx, "perto", geo.Ponto{Lat: -24.0460, Lng: -52.3790})
	_ = l.Atualizar(ctx, "fora", geo.Ponto{Lat: -24.9555, Lng: -53.4552}) // Cascavel
	got, _ := l.MaisProximos(ctx, centro, 5000)
	if len(got) != 2 || got[0] != "perto" || got[1] != "longe" {
		t.Fatalf("ordem errada: %v", got)
	}
}

func TestRepositorioDevolveCopias(t *testing.T) {
	r := NovosPassageiros()
	if _, err := r.Buscar(ctx, "p1"); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		t.Fatal("inexistente deveria dar ErrNaoEncontrado")
	}
	p := passageiro.Passageiro{ID: "p1"}
	_, _ = p.AdicionarCartao("k1", "tok", "visa", "4242")
	_ = r.Salvar(ctx, p)
	p.Cartoes[0].Final = "0000" // mexer no original não pode mudar o salvo
	salvo, _ := r.Buscar(ctx, "p1")
	if salvo.Cartoes[0].Final != "4242" {
		t.Fatal("repositório deveria guardar uma cópia")
	}
}
