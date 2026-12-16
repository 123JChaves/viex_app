package gateway

import (
	"context"
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

func TestSimulado(t *testing.T) {
	var g Simulado
	ctx := context.Background()
	if _, err := g.Cobrar(ctx, "tok_teste_1", 100, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Cobrar(ctx, "tok_teste_recusado", 100, ""); !errors.Is(err, aplicacao.ErrCartaoRecusado) {
		t.Fatal(err)
	}
	if _, err := g.Cobrar(ctx, "4111111111111111", 100, ""); !errors.Is(err, aplicacao.ErrTokenInvalido) {
		t.Fatal(err)
	}
}
