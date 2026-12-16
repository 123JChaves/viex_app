package postgres

import (
	"context"
	"encoding/json"

	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

type Tarifas struct{ banco *Banco }

func (banco *Banco) Tarifas() *Tarifas { return &Tarifas{banco} }

// faixaGravada é o formato de cada faixa na coluna JSONB.
type faixaGravada struct {
	AteMetros int64 `json:"ateMetros"`
	Preco     int64 `json:"preco"`
}

func (repositorio *Tarifas) Buscar(ctx context.Context, chave tarifa.Chave) (tarifa.Tabela, bool, error) {
	var (
		tabela tarifa.Tabela
		modo   string
		faixas []byte
	)
	err := repositorio.banco.em(ctx).QueryRow(ctx, `SELECT modo, bandeirada, por_km, por_minuto, tarifa_minima, minima_ate_metros, faixas
		FROM tarifas WHERE chave = $1`, string(chave)).
		Scan(&modo, &tabela.Bandeirada, &tabela.PorKm, &tabela.PorMinuto, &tabela.TarifaMinima, &tabela.MinimaAteMetros, &faixas)
	if nenhum(err) {
		return tarifa.Tabela{}, false, nil
	}
	if err != nil {
		return tarifa.Tabela{}, false, err
	}
	tabela.Modo = tarifa.Modo(modo)
	var gravadas []faixaGravada
	if err := json.Unmarshal(faixas, &gravadas); err != nil {
		return tarifa.Tabela{}, false, err
	}
	for _, faixa := range gravadas {
		tabela.Faixas = append(tabela.Faixas, tarifa.Faixa{AteMetros: faixa.AteMetros, Preco: faixa.Preco})
	}
	return tabela, true, nil
}

func (repositorio *Tarifas) Salvar(ctx context.Context, chave tarifa.Chave, tabela tarifa.Tabela) error {
	gravadas := make([]faixaGravada, 0, len(tabela.Faixas))
	for _, faixa := range tabela.Faixas {
		gravadas = append(gravadas, faixaGravada{faixa.AteMetros, faixa.Preco})
	}
	faixas, err := json.Marshal(gravadas)
	if err != nil {
		return err
	}
	_, err = repositorio.banco.em(ctx).Exec(ctx, `INSERT INTO tarifas
		(chave, modo, bandeirada, por_km, por_minuto, tarifa_minima, minima_ate_metros, faixas, atualizada_em)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
		ON CONFLICT (chave) DO UPDATE SET modo = $2, bandeirada = $3, por_km = $4, por_minuto = $5,
			tarifa_minima = $6, minima_ate_metros = $7, faixas = $8, atualizada_em = now()`,
		string(chave), string(tabela.Modo), tabela.Bandeirada, tabela.PorKm, tabela.PorMinuto,
		tabela.TarifaMinima, tabela.MinimaAteMetros, faixas)
	return err
}
