// Package tarifa calcula o preço de uma corrida.
//
// Cada tabela (uma por categoria e uma para empresas) é definida no painel do
// admin. Os valores de Provisorias só valem enquanto o painel não grava outros.
package tarifa

import (
	"errors"
	"fmt"
	"math"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
)

// Chave identifica uma tabela: uma das categorias ou "empresas".
type Chave string

// Empresas é a tabela das corridas faturadas (a empresa paga).
const Empresas Chave = "empresas"

// Chaves lista as tabelas na ordem em que aparecem no painel.
var Chaves = []Chave{Chave(categoria.Comum), Chave(categoria.Executivo), Chave(categoria.Premium), Empresas}

// ParseChave valida o texto recebido da API.
func ParseChave(texto string) (Chave, error) {
	for _, chave := range Chaves {
		if string(chave) == texto {
			return chave, nil
		}
	}
	return "", fmt.Errorf("tarifa inválida: %q", texto)
}

// Modo diz como o preço é calculado.
type Modo string

const (
	// KmEMinuto: bandeirada + km rodado + minuto, com tarifa mínima.
	KmEMinuto Modo = "km_minuto"
	// Faixas: preço fixo por faixa de distância, sem contar minutos.
	Faixas Modo = "faixas"
)

// Faixa é um preço fixo até uma distância. AteMetros 0 quer dizer "acima da
// faixa anterior" e só vale na última.
type Faixa struct {
	AteMetros int64
	Preco     int64
}

// Tabela guarda os parâmetros de preço, em centavos.
type Tabela struct {
	Modo         Modo
	Bandeirada   int64
	PorKm        int64
	PorMinuto    int64
	TarifaMinima int64
	// MinimaAteMetros: corridas até essa distância pagam a tarifa mínima.
	MinimaAteMetros int64
	Faixas          []Faixa
}

const (
	maiorValor  = 1_000_000 // R$ 10.000,00
	maiorFaixas = 10
	maiorMetros = 1_000_000 // 1.000 km
)

var (
	ErrModoInvalido   = errors.New("modo de tarifa inválido: use km_minuto ou faixas")
	ErrValorDaTarifa  = errors.New("valores da tarifa devem ficar entre 0 e R$ 10.000,00")
	ErrFaixasVazias   = errors.New("informe de 1 a 10 faixas de distância")
	ErrFaixasOrdem    = errors.New("as faixas devem ir da menor para a maior distância, e só a última fica sem limite")
	ErrFaixaSemPreco  = errors.New("cada faixa precisa de um preço maior que zero")
	ErrUltimaFaixa    = errors.New("a última faixa precisa ficar sem limite (acima de)")
	ErrPrecoKmMinutos = errors.New("informe ao menos bandeirada, valor por km, por minuto ou tarifa mínima")
)

// Validar confere a tabela antes de gravar.
func (tabela Tabela) Validar() error {
	for _, valor := range []int64{tabela.Bandeirada, tabela.PorKm, tabela.PorMinuto, tabela.TarifaMinima} {
		if valor < 0 || valor > maiorValor {
			return ErrValorDaTarifa
		}
	}
	if tabela.MinimaAteMetros < 0 || tabela.MinimaAteMetros > maiorMetros {
		return ErrValorDaTarifa
	}
	switch tabela.Modo {
	case KmEMinuto:
		if tabela.Bandeirada+tabela.PorKm+tabela.PorMinuto+tabela.TarifaMinima == 0 {
			return ErrPrecoKmMinutos
		}
		return nil
	case Faixas:
		return validarFaixas(tabela.Faixas)
	}
	return ErrModoInvalido
}

func validarFaixas(faixas []Faixa) error {
	if len(faixas) == 0 || len(faixas) > maiorFaixas {
		return ErrFaixasVazias
	}
	var anterior int64
	for indice, faixa := range faixas {
		if faixa.Preco <= 0 || faixa.Preco > maiorValor {
			return ErrFaixaSemPreco
		}
		ultima := indice == len(faixas)-1
		if ultima {
			if faixa.AteMetros != 0 {
				return ErrUltimaFaixa
			}
			continue
		}
		if faixa.AteMetros <= anterior || faixa.AteMetros > maiorMetros {
			return ErrFaixasOrdem
		}
		anterior = faixa.AteMetros
	}
	return nil
}

// Provisorias são apenas para desenvolvimento.
var Provisorias = map[Chave]Tabela{
	Chave(categoria.Comum):     {Modo: KmEMinuto, Bandeirada: 400, PorKm: 180, PorMinuto: 30, TarifaMinima: 900},
	Chave(categoria.Executivo): {Modo: KmEMinuto, Bandeirada: 600, PorKm: 250, PorMinuto: 40, TarifaMinima: 1400},
	Chave(categoria.Premium):   {Modo: KmEMinuto, Bandeirada: 900, PorKm: 350, PorMinuto: 55, TarifaMinima: 2200},
	Empresas:                   {Modo: KmEMinuto, Bandeirada: 600, PorKm: 250, PorMinuto: 40, TarifaMinima: 1400},
}

// Estimar devolve o preço em centavos para a distância (metros) e duração (segundos).
func Estimar(tabela Tabela, metros, segundos int64) int64 {
	if tabela.Modo == Faixas {
		return precoDaFaixa(tabela.Faixas, metros)
	}
	if metros <= tabela.MinimaAteMetros {
		return tabela.TarifaMinima
	}
	km := float64(metros) / 1000
	minutos := float64(segundos) / 60
	valor := float64(tabela.Bandeirada) + km*float64(tabela.PorKm) + minutos*float64(tabela.PorMinuto)
	preco := int64(math.Round(valor))
	if preco < tabela.TarifaMinima {
		return tabela.TarifaMinima
	}
	return preco
}

// precoDaFaixa usa a primeira faixa que cobre a distância.
func precoDaFaixa(faixas []Faixa, metros int64) int64 {
	for _, faixa := range faixas {
		if faixa.AteMetros == 0 || metros <= faixa.AteMetros {
			return faixa.Preco
		}
	}
	if len(faixas) > 0 {
		return faixas[len(faixas)-1].Preco
	}
	return 0
}
