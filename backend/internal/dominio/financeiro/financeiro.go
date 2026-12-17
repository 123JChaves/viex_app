// Package financeiro é o registro financeiro do próprio VIEX: cada cobrança,
// como ela foi dividida (split) e os motoristas cadastrados como recebedores.
// O provedor de pagamento (Mercado Pago, Stripe...) só executa; o histórico
// fica aqui, então trocar de provedor não apaga nada.
package financeiro

import (
	"errors"
	"time"
)

var (
	ErrValor           = errors.New("valor da cobrança inválido")
	ErrDivisao         = errors.New("a divisão da cobrança não fecha com o valor")
	ErrTransicao       = errors.New("a cobrança não pode mudar para esta situação")
	ErrEstornoInvalido = errors.New("valor de estorno inválido")
)

// Metodo é como o passageiro paga pelo provedor.
type Metodo string

const (
	Cartao Metodo = "cartao"
	Pix    Metodo = "pix"
)

// Finalidade diz o que está sendo pago.
type Finalidade string

const (
	Recarga Finalidade = "recarga" // saldo do passageiro
	Corrida Finalidade = "corrida"
)

// Status da cobrança no VIEX (não o do provedor, que é traduzido para este).
type Status string

const (
	Pendente         Status = "pendente"
	Aprovada         Status = "aprovada"
	Recusada         Status = "recusada"
	EstornadaParcial Status = "estornada_parcial"
	Estornada        Status = "estornada"
)

// RecebedorVIEX é a parte da divisão que fica com a empresa.
const RecebedorVIEX = "viex"

// Parte é um pedaço da divisão: o id do motorista (ou RecebedorVIEX) e o valor.
type Parte struct {
	RecebedorID string
	Valor       int64
}

type Cobranca struct {
	ID         string
	Finalidade Finalidade
	Referencia string // id da corrida ou da recarga
	PagadorID  string // passageiro
	Metodo     Metodo
	Valor      int64
	Divisao    []Parte // vazia = tudo para o VIEX
	Status     Status
	Provedor   string // quem executou (ex.: "falso", "mercadopago")
	ProvedorID string // id da cobrança no provedor
	Estornado  int64
	Motivo     string // por que foi recusada
	CriadaEm   time.Time
	Atualizada time.Time
}

// Nova cria a cobrança pendente. A divisão, se houver, tem de somar o valor.
func Nova(id string, finalidade Finalidade, referencia, pagadorID string, metodo Metodo, valor int64, divisao []Parte, agora time.Time) (Cobranca, error) {
	if valor <= 0 {
		return Cobranca{}, ErrValor
	}
	if len(divisao) > 0 {
		var soma int64
		for _, parte := range divisao {
			if parte.Valor <= 0 || parte.RecebedorID == "" {
				return Cobranca{}, ErrDivisao
			}
			soma += parte.Valor
		}
		if soma != valor {
			return Cobranca{}, ErrDivisao
		}
	}
	return Cobranca{
		ID: id, Finalidade: finalidade, Referencia: referencia, PagadorID: pagadorID, Metodo: metodo,
		Valor: valor, Divisao: divisao, Status: Pendente, CriadaEm: agora, Atualizada: agora,
	}, nil
}

// Confirmar marca como paga. Repetir (o webhook chega mais de uma vez) não muda
// nada e devolve mudou=false.
func (cobranca *Cobranca) Confirmar(agora time.Time) (mudou bool, err error) {
	switch cobranca.Status {
	case Aprovada, EstornadaParcial, Estornada:
		return false, nil
	case Pendente:
		cobranca.Status, cobranca.Atualizada = Aprovada, agora
		return true, nil
	}
	return false, ErrTransicao
}

// Recusar marca como não paga (cartão recusado, Pix vencido).
func (cobranca *Cobranca) Recusar(motivo string, agora time.Time) (mudou bool, err error) {
	switch cobranca.Status {
	case Recusada:
		return false, nil
	case Pendente:
		cobranca.Status, cobranca.Motivo, cobranca.Atualizada = Recusada, motivo, agora
		return true, nil
	}
	return false, ErrTransicao
}

// Estornar devolve parte ou todo o valor de uma cobrança paga.
func (cobranca *Cobranca) Estornar(valor int64, agora time.Time) error {
	if cobranca.Status != Aprovada && cobranca.Status != EstornadaParcial {
		return ErrTransicao
	}
	if valor <= 0 || valor > cobranca.Valor-cobranca.Estornado {
		return ErrEstornoInvalido
	}
	cobranca.Estornado += valor
	cobranca.Status, cobranca.Atualizada = EstornadaParcial, agora
	if cobranca.Estornado == cobranca.Valor {
		cobranca.Status = Estornada
	}
	return nil
}

// EstornoInformado aplica o total estornado que o provedor avisou (webhook).
// Só avança: um aviso velho, com total menor, não desfaz nada.
func (cobranca *Cobranca) EstornoInformado(total int64, agora time.Time) (mudou bool, err error) {
	if total <= cobranca.Estornado {
		return false, nil
	}
	return true, cobranca.Estornar(total-cobranca.Estornado, agora)
}

// StatusRecebedor é a situação do motorista como recebedor no provedor.
type StatusRecebedor string

const (
	RecebedorPendente StatusRecebedor = "pendente"
	RecebedorAtivo    StatusRecebedor = "ativo"
	RecebedorRecusado StatusRecebedor = "recusado"
)

// Recebedor liga o motorista à conta dele no provedor (para receber o split).
type Recebedor struct {
	MotoristaID string
	Provedor    string
	ProvedorID  string
	Status      StatusRecebedor
	Atualizado  time.Time
}

// TipoEvento nomeia os eventos internos publicados para o resto do sistema.
type TipoEvento string

const (
	PagamentoConfirmado TipoEvento = "pagamento.confirmado"
	PagamentoRecusado   TipoEvento = "pagamento.recusado"
	PagamentoEstornado  TipoEvento = "pagamento.estornado"
	RecebedorAtivado    TipoEvento = "recebedor.ativado"
	RecebedorRecusou    TipoEvento = "recebedor.recusado"
)

// Evento é o aviso interno, já sem nada do formato do provedor.
type Evento struct {
	Tipo        TipoEvento
	CobrancaID  string
	Finalidade  Finalidade
	Referencia  string
	Valor       int64
	MotoristaID string
	Em          time.Time
}

// EventoDaCobranca monta o evento de uma cobrança para o tipo dado.
func EventoDaCobranca(tipo TipoEvento, cobranca Cobranca, valor int64, agora time.Time) Evento {
	return Evento{Tipo: tipo, CobrancaID: cobranca.ID, Finalidade: cobranca.Finalidade, Referencia: cobranca.Referencia, Valor: valor, Em: agora}
}
