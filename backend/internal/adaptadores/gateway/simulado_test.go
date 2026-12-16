package gateway

import (
	"context"
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

func TestSimulado(teste *testing.T) {
	var simulado Simulado
	ctx := context.Background()
	if _, err := simulado.Cobrar(ctx, "tok_teste_1", 100, ""); err != nil {
		teste.Fatal(err)
	}
	if _, err := simulado.Cobrar(ctx, "tok_teste_recusado", 100, ""); !errors.Is(err, aplicacao.ErrCartaoRecusado) {
		teste.Fatal(err)
	}
	if _, err := simulado.Cobrar(ctx, "4111111111111111", 100, ""); !errors.Is(err, aplicacao.ErrTokenInvalido) {
		teste.Fatal(err)
	}
}
