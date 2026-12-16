// Package tarifa calcula o preço estimado de uma corrida.
//
// Os valores padrão são provisórios: as tarifas reais de Campo Mourão
// ainda serão definidas e devem vir do painel administrativo.
package tarifa

import (
	"math"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
)

// Tabela guarda os parâmetros de preço de uma categoria, em centavos.
type Tabela struct {
	Bandeirada   int64
	PorKm        int64
	PorMinuto    int64
	TarifaMinima int64
}

// Provisorias são apenas para desenvolvimento.
var Provisorias = map[categoria.Categoria]Tabela{
	categoria.Comum:     {Bandeirada: 400, PorKm: 180, PorMinuto: 30, TarifaMinima: 900},
	categoria.Executivo: {Bandeirada: 600, PorKm: 250, PorMinuto: 40, TarifaMinima: 1400},
	categoria.Premium:   {Bandeirada: 900, PorKm: 350, PorMinuto: 55, TarifaMinima: 2200},
}

// Estimar devolve o preço em centavos para a distância (metros) e duração (segundos).
func Estimar(tabela Tabela, metros, segundos int64) int64 {
	km := float64(metros) / 1000
	min := float64(segundos) / 60
	valor := float64(tabela.Bandeirada) + km*float64(tabela.PorKm) + min*float64(tabela.PorMinuto)
	preco := int64(math.Round(valor))
	if preco < tabela.TarifaMinima {
		return tabela.TarifaMinima
	}
	return preco
}
