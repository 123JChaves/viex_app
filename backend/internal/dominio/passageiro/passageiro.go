// Package passageiro é a entidade Passageiro: saldo VIEX e cartões.
//
// O número do cartão nunca passa pelo VIEX: o app usa o componente do gateway
// para gerar um token, e aqui só ficam o token, a bandeira e os 4 últimos dígitos.
package passageiro

import (
	"errors"
	"strings"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
)

var (
	ErrCartaoInvalido      = errors.New("cartão inválido: informe o token do gateway, a bandeira e os 4 últimos dígitos")
	ErrCartaoNaoEncontrado = errors.New("cartão não encontrado")
)

type Cartao struct {
	ID       string
	Bandeira string
	Final    string
	Token    string // token do gateway; nunca é exposto pela API
}

type Passageiro struct {
	ID       string
	Carteira carteira.Carteira
	Cartoes  []Cartao
}

func Novo(id string) Passageiro { return Passageiro{ID: id} }

func (p *Passageiro) AdicionarCartao(id, token, bandeira, final string) (Cartao, error) {
	if token == "" || bandeira == "" || !quatroDigitos(final) {
		return Cartao{}, ErrCartaoInvalido
	}
	c := Cartao{ID: id, Bandeira: bandeira, Final: final, Token: token}
	p.Cartoes = append(p.Cartoes, c)
	return c, nil
}

func (p Passageiro) Cartao(id string) (Cartao, error) {
	for _, c := range p.Cartoes {
		if c.ID == id {
			return c, nil
		}
	}
	return Cartao{}, ErrCartaoNaoEncontrado
}

// CreditarRecarga põe no saldo o valor que sobrou depois do custo do cartão.
func (p *Passageiro) CreditarRecarga(liquido int64, agora time.Time) error {
	return p.Carteira.Creditar(carteira.RecargaCartao, "", liquido, agora)
}

// ReservarCorrida separa o preço da corrida paga com saldo.
func (p *Passageiro) ReservarCorrida(corridaID string, preco int64, agora time.Time) error {
	return p.Carteira.Debitar(carteira.ReservaCorrida, corridaID, preco, agora)
}

// EstornarCorrida devolve a reserva de uma corrida cancelada.
func (p *Passageiro) EstornarCorrida(corridaID string, preco int64, agora time.Time) error {
	return p.Carteira.Creditar(carteira.Estorno, corridaID, preco, agora)
}

func (p Passageiro) Copia() Passageiro {
	p.Carteira = p.Carteira.Copia()
	p.Cartoes = append([]Cartao(nil), p.Cartoes...)
	return p
}

func quatroDigitos(s string) bool {
	return len(s) == 4 && strings.Trim(s, "0123456789") == ""
}
