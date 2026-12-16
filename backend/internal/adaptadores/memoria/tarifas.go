package memoria

import (
	"context"
	"slices"

	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

// Tarifas guarda as tabelas de preço gravadas pelo painel.
type Tarifas struct{ tabela *tabela[tarifa.Tabela] }

func NovasTarifas() *Tarifas { return &Tarifas{novaTabela(copiarTarifa)} }

func copiarTarifa(tabela tarifa.Tabela) tarifa.Tabela {
	tabela.Faixas = slices.Clone(tabela.Faixas)
	return tabela
}

func (repositorio *Tarifas) Buscar(_ context.Context, chave tarifa.Chave) (tarifa.Tabela, bool, error) {
	tabela, err := repositorio.tabela.buscar(string(chave))
	return tabela, err == nil, nil
}

func (repositorio *Tarifas) Salvar(_ context.Context, chave tarifa.Chave, tabela tarifa.Tabela) error {
	repositorio.tabela.salvar(string(chave), tabela)
	return nil
}
