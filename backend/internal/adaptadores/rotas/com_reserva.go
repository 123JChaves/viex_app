package rotas

import (
	"context"
	"log/slog"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

// ComReserva usa a rota principal (Google) e, se ela falhar, a reserva
// (linha reta): uma falha do serviço de mapas não impede pedir corrida.
type ComReserva struct {
	Principal aplicacao.Rotas
	Reserva   aplicacao.Rotas
	Log       *slog.Logger
}

func (rotas ComReserva) Calcular(ctx context.Context, origem, destino geo.Ponto) (corrida.Trajeto, error) {
	trajeto, err := rotas.Principal.Calcular(ctx, origem, destino)
	if err == nil {
		return trajeto, nil
	}
	if rotas.Log != nil {
		rotas.Log.Warn("rota do Google falhou; usando linha reta", "erro", err)
	}
	return rotas.Reserva.Calcular(ctx, origem, destino)
}
