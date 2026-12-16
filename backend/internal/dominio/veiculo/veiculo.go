// Package veiculo valida o carro do motorista.
package veiculo

import (
	"errors"
	"strings"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

var (
	ErrPlaca        = errors.New("placa inválida: use o formato ABC1234 ou ABC1D23")
	ErrAno          = errors.New("ano do veículo inválido")
	ErrAnoPremium   = errors.New("na categoria Premium o veículo precisa ter até 5 anos de uso")
	ErrDadosVeiculo = errors.New("informe marca, modelo e cor do veículo")
)

// IdadeMaximaPremium: "alto padrão, até 5 anos de uso".
const IdadeMaximaPremium = 5

type Veiculo struct {
	Placa  string // só letras e números, maiúsculas (ABC1D23)
	Marca  string
	Modelo string
	Cor    string
	Ano    int
}

// Novo valida e normaliza os dados para a categoria do motorista.
func Novo(placa, marca, modelo, cor string, ano int, categoriaAtual categoria.Categoria, anoAtual int) (Veiculo, error) {
	placaLimpa, err := NormalizarPlaca(placa)
	if err != nil {
		return Veiculo{}, err
	}
	campos := []*string{&marca, &modelo, &cor}
	for _, campo := range campos {
		limpo, err := texto.Simples(*campo, 40)
		if err != nil || limpo == "" {
			return Veiculo{}, ErrDadosVeiculo
		}
		*campo = limpo
	}
	if ano < 1980 || ano > anoAtual+1 {
		return Veiculo{}, ErrAno
	}
	if categoriaAtual == categoria.Premium && anoAtual-ano > IdadeMaximaPremium {
		return Veiculo{}, ErrAnoPremium
	}
	return Veiculo{Placa: placaLimpa, Marca: marca, Modelo: modelo, Cor: cor, Ano: ano}, nil
}

// NormalizarPlaca aceita "abc-1234", "ABC 1D23" etc. e devolve "ABC1234".
// Vale o padrão antigo (3 letras + 4 números) e o Mercosul (ABC1D23).
func NormalizarPlaca(placa string) (string, error) {
	limpa := strings.ToUpper(strings.NewReplacer("-", "", " ", "", ".", "").Replace(strings.TrimSpace(placa)))
	if len(limpa) != 7 {
		return "", ErrPlaca
	}
	letra := func(caractere byte) bool { return caractere >= 'A' && caractere <= 'Z' }
	numero := func(caractere byte) bool { return caractere >= '0' && caractere <= '9' }
	if !letra(limpa[0]) || !letra(limpa[1]) || !letra(limpa[2]) || !numero(limpa[3]) ||
		!(letra(limpa[4]) || numero(limpa[4])) || !numero(limpa[5]) || !numero(limpa[6]) {
		return "", ErrPlaca
	}
	return limpa, nil
}

// PlacaFormatada mostra a placa como no carro: ABC-1234 ou ABC1D23.
func PlacaFormatada(placa string) string {
	if len(placa) == 7 && placa[4] >= '0' && placa[4] <= '9' {
		return placa[:3] + "-" + placa[3:]
	}
	return placa
}
