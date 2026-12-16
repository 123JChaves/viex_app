// Package pontuacao implementa a pontuação de aceitação do motorista.
//
// Regras: o sistema vai de 0 a 100 pontos. Cada corrida aceita soma 2,
// cada corrida rejeitada tira 2 e cada corrida cancelada depois de aceita
// tira 10. Abaixo de 70 pontos o app do motorista fica bloqueado.
package pontuacao

const (
	Maximo             = 100
	Minimo             = 0
	LimiteBloqueio     = 70
	PontosAceita       = 2
	PontosRejeitada    = -2
	PontosCancelamento = -10
)

// Evento é o que muda a pontuação.
type Evento string

const (
	Aceitou             Evento = "aceitou"
	Rejeitou            Evento = "rejeitou"
	CancelouAposAceitar Evento = "cancelou_apos_aceitar"
)

func delta(evento Evento) int {
	switch evento {
	case Aceitou:
		return PontosAceita
	case Rejeitou:
		return PontosRejeitada
	case CancelouAposAceitar:
		return PontosCancelamento
	}
	return 0
}

// Pontuacao é o placar atual de um motorista. Começa em 100.
type Pontuacao struct {
	Pontos int
}

func Nova() Pontuacao { return Pontuacao{Pontos: Maximo} }

// Aplicar registra um evento, mantendo os pontos entre 0 e 100.
func (pontuacao *Pontuacao) Aplicar(evento Evento) {
	pontuacao.Pontos += delta(evento)
	if pontuacao.Pontos > Maximo {
		pontuacao.Pontos = Maximo
	}
	if pontuacao.Pontos < Minimo {
		pontuacao.Pontos = Minimo
	}
}

// Bloqueado indica se o motorista não pode receber corridas.
func (pontuacao Pontuacao) Bloqueado() bool { return pontuacao.Pontos < LimiteBloqueio }
