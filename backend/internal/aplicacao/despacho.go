package aplicacao

import (
	"context"

	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
)

// despachar oferece a corrida ao motorista elegível mais próximo que ainda
// não a recusou. Sem ninguém por perto, a corrida fica sem motorista.
// Chamar dentro de uma transação.
func (dependencias Dependencias) despachar(ctx context.Context, corridaAtual *corrida.Corrida) error {
	ids, err := dependencias.Localizador.MaisProximos(ctx, corridaAtual.Trajeto.Origem, dependencias.Regras.RaioBuscaM)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if corridaAtual.FoiRejeitadaPor(id) {
			continue
		}
		motorista, err := dependencias.Motoristas.Buscar(ctx, id)
		if err != nil {
			continue // posição de um motorista que não existe mais
		}
		if motorista.PodeReceberCorrida(corridaAtual.Categoria, corridaAtual.Taxa) {
			corridaAtual.OfertarPara(motorista.ID, dependencias.Relogio.Agora())
			return nil
		}
	}
	corridaAtual.MarcarSemMotorista()
	return nil
}
