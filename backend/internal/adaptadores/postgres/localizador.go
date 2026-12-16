package postgres

import (
	"context"
	"math"
	"sort"

	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

// Localizador guarda a posição dos motoristas online no banco, para não
// perder ninguém quando a API reinicia. Depois vai para o Redis GEO.
type Localizador struct{ b *Banco }

func (b *Banco) Localizador() *Localizador { return &Localizador{b} }

func (l *Localizador) Atualizar(ctx context.Context, id string, p geo.Ponto) error {
	_, err := l.b.em(ctx).Exec(ctx, `INSERT INTO posicoes (motorista_id, lat, lng) VALUES ($1, $2, $3)
		ON CONFLICT (motorista_id) DO UPDATE SET lat = $2, lng = $3, atualizada_em = now()`, id, p.Lat, p.Lng)
	return err
}

func (l *Localizador) Remover(ctx context.Context, id string) error {
	_, err := l.b.em(ctx).Exec(ctx, `DELETE FROM posicoes WHERE motorista_id = $1`, id)
	return err
}

// MaisProximos filtra por um quadrado em volta da origem (usa o índice) e
// mede a distância exata com a mesma fórmula do domínio.
func (l *Localizador) MaisProximos(ctx context.Context, origem geo.Ponto, raioM float64) ([]string, error) {
	const metrosPorGrau = 111_320.0
	dLat := raioM / metrosPorGrau
	dLng := raioM / (metrosPorGrau * math.Max(math.Cos(origem.Lat*math.Pi/180), 0.01))
	rows, err := l.b.em(ctx).Query(ctx, `SELECT motorista_id, lat, lng FROM posicoes
		WHERE lat BETWEEN $1 AND $2 AND lng BETWEEN $3 AND $4`,
		origem.Lat-dLat, origem.Lat+dLat, origem.Lng-dLng, origem.Lng+dLng)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type candidato struct {
		id string
		m  float64
	}
	var perto []candidato
	for rows.Next() {
		var c candidato
		var p geo.Ponto
		if err := rows.Scan(&c.id, &p.Lat, &p.Lng); err != nil {
			return nil, err
		}
		if c.m = geo.DistanciaM(origem, p); c.m <= raioM {
			perto = append(perto, c)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(perto, func(i, j int) bool { return perto[i].m < perto[j].m })
	ids := make([]string, len(perto))
	for i, c := range perto {
		ids[i] = c.id
	}
	return ids, nil
}
