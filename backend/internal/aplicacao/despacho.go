package aplicacao

import (
	"context"

	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
)

// despachar oferece a corrida ao motorista elegível mais próximo que ainda
// não a recusou. Sem ninguém por perto, a corrida fica sem motorista.
// Chamar dentro de uma transação.
func (d Dependencias) despachar(ctx context.Context, c *corrida.Corrida) error {
	ids, err := d.Localizador.MaisProximos(ctx, c.Trajeto.Origem, d.Regras.RaioBuscaM)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if c.FoiRejeitadaPor(id) {
			continue
		}
		m, err := d.Motoristas.Buscar(ctx, id)
		if err != nil {
			continue // posição de um motorista que não existe mais
		}
		if m.PodeReceberCorrida(c.Categoria, c.Taxa) {
			c.OfertarPara(m.ID)
			return nil
		}
	}
	c.MarcarSemMotorista()
	return nil
}
