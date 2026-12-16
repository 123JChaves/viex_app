// Package gateway implementa a cobrança de cartão. O gateway real (Mercado
// Pago, Pagar.me, Asaas ou Stripe) ainda será escolhido; até lá existe o
// Simulado, só para desenvolvimento.
package gateway

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

// Simulado aprova tokens que começam com "tok_teste" e recusa
// "tok_teste_recusado". Nunca usar em produção.
type Simulado struct{}

func (Simulado) Cobrar(_ context.Context, token string, _ int64, _ string) (string, error) {
	if !strings.HasPrefix(token, "tok_teste") {
		return "", aplicacao.ErrTokenInvalido
	}
	if token == "tok_teste_recusado" {
		return "", aplicacao.ErrCartaoRecusado
	}
	conteudo := make([]byte, 6)
	_, _ = rand.Read(conteudo)
	return "sim_" + hex.EncodeToString(conteudo), nil
}
