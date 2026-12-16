package memoria

import (
	"context"
	"sort"
	"sync"

	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

// Localizador guarda a posição dos motoristas online. Em produção vira
// Redis GEO com a mesma interface.
type Localizador struct {
	trava    sync.RWMutex
	posicoes map[string]geo.Ponto
}

func NovoLocalizador() *Localizador { return &Localizador{posicoes: map[string]geo.Ponto{}} }

func (localizador *Localizador) Atualizar(_ context.Context, id string, ponto geo.Ponto) error {
	localizador.trava.Lock()
	localizador.posicoes[id] = ponto
	localizador.trava.Unlock()
	return nil
}

func (localizador *Localizador) Remover(_ context.Context, id string) error {
	localizador.trava.Lock()
	delete(localizador.posicoes, id)
	localizador.trava.Unlock()
	return nil
}

func (localizador *Localizador) Posicao(_ context.Context, id string) (geo.Ponto, bool, error) {
	localizador.trava.RLock()
	defer localizador.trava.RUnlock()
	ponto, ok := localizador.posicoes[id]
	return ponto, ok, nil
}

func (localizador *Localizador) MaisProximos(_ context.Context, origem geo.Ponto, raioM float64) ([]string, error) {
	type candidato struct {
		id     string
		metros float64
	}
	localizador.trava.RLock()
	var perto []candidato
	for id, ponto := range localizador.posicoes {
		if distancia := geo.DistanciaM(origem, ponto); distancia <= raioM {
			perto = append(perto, candidato{id, distancia})
		}
	}
	localizador.trava.RUnlock()
	sort.Slice(perto, func(indice, posicao int) bool { return perto[indice].metros < perto[posicao].metros })
	ids := make([]string, len(perto))
	for indice, candidato := range perto {
		ids[indice] = candidato.id
	}
	return ids, nil
}
