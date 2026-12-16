package postgres

import (
	"context"
	"math"
	"sort"

	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

// Localizador guarda a posição dos motoristas online no banco, para não
// perder ninguém quando a API reinicia. Depois vai para o Redis GEO.
type Localizador struct{ banco *Banco }

func (banco *Banco) Localizador() *Localizador { return &Localizador{banco} }

func (localizador *Localizador) Atualizar(ctx context.Context, id string, ponto geo.Ponto) error {
	_, err := localizador.banco.em(ctx).Exec(ctx, `INSERT INTO posicoes (motorista_id, lat, lng) VALUES ($1, $2, $3)
		ON CONFLICT (motorista_id) DO UPDATE SET lat = $2, lng = $3, atualizada_em = now()`, id, ponto.Lat, ponto.Lng)
	return err
}

func (localizador *Localizador) Remover(ctx context.Context, id string) error {
	_, err := localizador.banco.em(ctx).Exec(ctx, `DELETE FROM posicoes WHERE motorista_id = $1`, id)
	return err
}

func (localizador *Localizador) Posicao(ctx context.Context, id string) (geo.Ponto, bool, error) {
	var ponto geo.Ponto
	err := localizador.banco.em(ctx).QueryRow(ctx, `SELECT lat, lng FROM posicoes WHERE motorista_id = $1`, id).Scan(&ponto.Lat, &ponto.Lng)
	if nenhum(err) {
		return geo.Ponto{}, false, nil
	}
	return ponto, err == nil, err
}

// MaisProximos filtra por um quadrado em volta da origem (usa o índice) e
// mede a distância exata com a mesma fórmula do domínio.
func (localizador *Localizador) MaisProximos(ctx context.Context, origem geo.Ponto, raioM float64) ([]string, error) {
	const metrosPorGrau = 111_320.0
	dLat := raioM / metrosPorGrau
	dLng := raioM / (metrosPorGrau * math.Max(math.Cos(origem.Lat*math.Pi/180), 0.01))
	rows, err := localizador.banco.em(ctx).Query(ctx, `SELECT motorista_id, lat, lng FROM posicoes
		WHERE lat BETWEEN $1 AND $2 AND lng BETWEEN $3 AND $4`,
		origem.Lat-dLat, origem.Lat+dLat, origem.Lng-dLng, origem.Lng+dLng)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type candidato struct {
		id     string
		metros float64
	}
	var perto []candidato
	for rows.Next() {
		var candidatoAtual candidato
		var ponto geo.Ponto
		if err := rows.Scan(&candidatoAtual.id, &ponto.Lat, &ponto.Lng); err != nil {
			return nil, err
		}
		if candidatoAtual.metros = geo.DistanciaM(origem, ponto); candidatoAtual.metros <= raioM {
			perto = append(perto, candidatoAtual)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(perto, func(indice, posicao int) bool { return perto[indice].metros < perto[posicao].metros })
	ids := make([]string, len(perto))
	for indice, candidato := range perto {
		ids[indice] = candidato.id
	}
	return ids, nil
}
