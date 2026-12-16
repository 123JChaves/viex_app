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
	mu       sync.RWMutex
	posicoes map[string]geo.Ponto
}

func NovoLocalizador() *Localizador { return &Localizador{posicoes: map[string]geo.Ponto{}} }

func (l *Localizador) Atualizar(_ context.Context, id string, p geo.Ponto) error {
	l.mu.Lock()
	l.posicoes[id] = p
	l.mu.Unlock()
	return nil
}

func (l *Localizador) Remover(_ context.Context, id string) error {
	l.mu.Lock()
	delete(l.posicoes, id)
	l.mu.Unlock()
	return nil
}

func (l *Localizador) MaisProximos(_ context.Context, origem geo.Ponto, raioM float64) ([]string, error) {
	type candidato struct {
		id string
		m  float64
	}
	l.mu.RLock()
	var perto []candidato
	for id, p := range l.posicoes {
		if d := geo.DistanciaM(origem, p); d <= raioM {
			perto = append(perto, candidato{id, d})
		}
	}
	l.mu.RUnlock()
	sort.Slice(perto, func(i, j int) bool { return perto[i].m < perto[j].m })
	ids := make([]string, len(perto))
	for i, c := range perto {
		ids[i] = c.id
	}
	return ids, nil
}
