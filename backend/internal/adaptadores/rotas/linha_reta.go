// Package rotas estima distância e duração de um trajeto.
package rotas

import (
	"context"

	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

// LinhaReta estima a rota pela distância em linha reta vezes um fator de
// ruas, a uma velocidade média. Vale até a integração com uma API de mapas.
type LinhaReta struct {
	FatorRuas          float64
	VelocidadeMediaKmh float64
}

func Provisoria() LinhaReta { return LinhaReta{FatorRuas: 1.3, VelocidadeMediaKmh: 30} }

func (linhaReta LinhaReta) Calcular(_ context.Context, origem, destino geo.Ponto) (corrida.Trajeto, error) {
	metros := int64(geo.DistanciaM(origem, destino) * linhaReta.FatorRuas)
	metrosPorSegundo := linhaReta.VelocidadeMediaKmh * 1000 / 3600
	return corrida.Trajeto{
		Origem: origem, Destino: destino,
		DistanciaM: metros, DuracaoS: int64(float64(metros) / metrosPorSegundo),
	}, nil
}
