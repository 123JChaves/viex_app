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
	"github.com/123JChaves/viex_app/backend/internal/dominio/cpf"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

// Papel diz como o passageiro usa o VIEX. O funcionário está sempre ligado
// a uma empresa cliente e pode pedir corridas faturadas para ela.
type Papel string

const (
	Particular  Papel = "particular"
	Funcionario Papel = "funcionario"
)

var (
	ErrSemEmpresa          = errors.New("funcionário precisa estar ligado a uma empresa")
	ErrNaoFuncionario      = errors.New("só funcionário de empresa cliente pode pedir corrida faturada")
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
	ID string
	// CPF só com os 11 dígitos. Obrigatório no cadastro novo; é único entre
	// os passageiros e nunca sai pela API (LGPD).
	CPF      string
	Carteira carteira.Carteira
	Cartoes  []Cartao
}

// Novo cadastra um passageiro com CPF válido.
func Novo(id, documento string) (Passageiro, error) {
	cpfLimpo, err := cpf.Normalizar(documento)
	if err != nil {
		return Passageiro{}, err
	}
	return Passageiro{ID: id, CPF: cpfLimpo}, nil
}

func (passageiro *Passageiro) AdicionarCartao(id, token, bandeira, final string) (Cartao, error) {
	token, errT := texto.Simples(token, 255)
	bandeira, errB := texto.Simples(bandeira, 30)
	if errT != nil || errB != nil || token == "" || bandeira == "" || !quatroDigitos(final) {
		return Cartao{}, ErrCartaoInvalido
	}
	cartao := Cartao{ID: id, Bandeira: bandeira, Final: final, Token: token}
	passageiro.Cartoes = append(passageiro.Cartoes, cartao)
	return cartao, nil
}

func (passageiro Passageiro) Cartao(id string) (Cartao, error) {
	for _, cartao := range passageiro.Cartoes {
		if cartao.ID == id {
			return cartao, nil
		}
	}
	return Cartao{}, ErrCartaoNaoEncontrado
}

// CreditarRecarga põe no saldo o valor que sobrou depois do custo do cartão.
func (passageiro *Passageiro) CreditarRecarga(liquido int64, agora time.Time) error {
	return passageiro.Carteira.Creditar(carteira.RecargaCartao, "", liquido, agora)
}

// ReservarCorrida separa o preço da corrida paga com saldo.
func (passageiro *Passageiro) ReservarCorrida(corridaID string, preco int64, agora time.Time) error {
	return passageiro.Carteira.Debitar(carteira.ReservaCorrida, corridaID, preco, agora)
}

// EstornarCorrida devolve a reserva de uma corrida cancelada.
func (passageiro *Passageiro) EstornarCorrida(corridaID string, preco int64, agora time.Time) error {
	return passageiro.Carteira.Creditar(carteira.Estorno, corridaID, preco, agora)
}

func (passageiro Passageiro) Copia() Passageiro {
	passageiro.Carteira = passageiro.Carteira.Copia()
	passageiro.Cartoes = append([]Cartao(nil), passageiro.Cartoes...)
	return passageiro
}

func quatroDigitos(texto string) bool {
	return len(texto) == 4 && strings.Trim(texto, "0123456789") == ""
}
