package httpapi

import (
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

// DTOs: o formato JSON da API. O domínio não conhece JSON; a conversão
// acontece só aqui, então mudar a API não mexe nas regras e vice-versa.

type pontoDTO struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func (ponto pontoDTO) dominio() geo.Ponto { return geo.Ponto{Lat: ponto.Lat, Lng: ponto.Lng} }

func paraPonto(ponto geo.Ponto) pontoDTO { return pontoDTO{ponto.Lat, ponto.Lng} }

type corridaDTO struct {
	ID              string    `json:"id"`
	PassageiroID    string    `json:"passageiroId"`
	Categoria       string    `json:"categoria"`
	Origem          pontoDTO  `json:"origem"`
	Destino         pontoDTO  `json:"destino"`
	DistanciaM      int64     `json:"distanciaM"`
	DuracaoS        int64     `json:"duracaoS"`
	Preco           int64     `json:"preco"`
	Taxa            int64     `json:"taxa"`
	Faturada        bool      `json:"faturada"`
	EmpresaID       string    `json:"empresaId,omitempty"`
	EnderecoOrigem  string    `json:"enderecoOrigem,omitempty"`
	EnderecoDestino string    `json:"enderecoDestino,omitempty"`
	FormaPagamento  string    `json:"formaPagamento"`
	Status          string    `json:"status"`
	OfertadaA       string    `json:"ofertadaA,omitempty"`
	MotoristaID     string    `json:"motoristaId,omitempty"`
	Nota            int       `json:"nota,omitempty"`
	CriadaEm        time.Time `json:"criadaEm"`
}

func paraCorrida(corridaAtual corrida.Corrida) corridaDTO {
	return corridaDTO{
		ID: corridaAtual.ID, PassageiroID: corridaAtual.PassageiroID, Categoria: string(corridaAtual.Categoria),
		Origem: paraPonto(corridaAtual.Trajeto.Origem), Destino: paraPonto(corridaAtual.Trajeto.Destino),
		DistanciaM: corridaAtual.Trajeto.DistanciaM, DuracaoS: corridaAtual.Trajeto.DuracaoS,
		Preco: corridaAtual.Preco, Taxa: corridaAtual.Taxa, Faturada: corridaAtual.Pagamento == pagamento.Faturada, EmpresaID: corridaAtual.EmpresaID,
		EnderecoOrigem: corridaAtual.EnderecoOrigem, EnderecoDestino: corridaAtual.EnderecoDestino,
		FormaPagamento: string(corridaAtual.Pagamento), Status: string(corridaAtual.Status),
		OfertadaA: corridaAtual.OfertadaA, MotoristaID: corridaAtual.MotoristaID, Nota: corridaAtual.Nota, CriadaEm: corridaAtual.CriadaEm,
	}
}

func paraCorridas(lista []corrida.Corrida) []corridaDTO {
	out := make([]corridaDTO, len(lista))
	for indice, corrida := range lista {
		out[indice] = paraCorrida(corrida)
	}
	return out
}

type lancamentoDTO struct {
	Tipo      string    `json:"tipo"`
	Valor     int64     `json:"valor"`
	CorridaID string    `json:"corridaId,omitempty"`
	Em        time.Time `json:"em"`
}

type carteiraDTO struct {
	Saldo       int64           `json:"saldo"`
	Lancamentos []lancamentoDTO `json:"lancamentos"`
}

func paraCarteira(carteiraAtual carteira.Carteira) carteiraDTO {
	var out carteiraDTO
	out.Saldo = carteiraAtual.Saldo
	for _, lancamento := range carteiraAtual.Lancamentos {
		out.Lancamentos = append(out.Lancamentos, lancamentoDTO{string(lancamento.Tipo), lancamento.Valor, lancamento.CorridaID, lancamento.Em})
	}
	return out
}

type pontuacaoDTO struct {
	Pontos int `json:"pontos"`
}

type motoristaDTO struct {
	ID        string       `json:"id"`
	Nome      string       `json:"nome"`
	Categoria string       `json:"categoria"`
	Aprovado  bool         `json:"aprovado"`
	Online    bool         `json:"online"`
	Ocupado   bool         `json:"ocupado"`
	CriadoEm  time.Time    `json:"criadoEm"`
	ChavePix  string       `json:"chavePix,omitempty"`
	Carteira  carteiraDTO  `json:"carteira"`
	Pontuacao pontuacaoDTO `json:"pontuacao"`
}

// paraMotorista não inclui o extrato: ele tem rota própria.
func paraMotorista(motoristaAtual motorista.Motorista) motoristaDTO {
	return motoristaDTO{
		ID: motoristaAtual.ID, Nome: motoristaAtual.Nome, Categoria: string(motoristaAtual.Categoria), Aprovado: motoristaAtual.Aprovado,
		Online: motoristaAtual.Online, Ocupado: motoristaAtual.Ocupado, CriadoEm: motoristaAtual.CriadoEm, ChavePix: motoristaAtual.ChavePix,
		Carteira: carteiraDTO{Saldo: motoristaAtual.Carteira.Saldo}, Pontuacao: pontuacaoDTO{motoristaAtual.Pontuacao.Pontos},
	}
}

type metasDTO struct {
	Avaliacao         float64 `json:"avaliacao"`
	NumAvaliacoes     int     `json:"numAvaliacoes"`
	CorridasFaturadas int     `json:"corridasFaturadas"`
	Pontuacao         int     `json:"pontuacao"`
	Bloqueado         bool    `json:"bloqueado"`
	SaldoCreditos     int64   `json:"saldoCreditos"`
}

func paraMetas(metasDoMotorista motorista.Metas) metasDTO {
	return metasDTO{metasDoMotorista.Avaliacao, metasDoMotorista.NumAvaliacoes, metasDoMotorista.CorridasFaturadas, metasDoMotorista.Pontuacao, metasDoMotorista.Bloqueado, metasDoMotorista.SaldoCreditos}
}

type motoristaComMetasDTO struct {
	motoristaDTO
	Metas metasDTO `json:"metas"`
}

func paraMotoristasComMetas(lista []motorista.Motorista) []motoristaComMetasDTO {
	out := make([]motoristaComMetasDTO, len(lista))
	for indice, motorista := range lista {
		out[indice] = motoristaComMetasDTO{paraMotorista(motorista), paraMetas(motorista.Metas())}
	}
	return out
}

type cartaoDTO struct {
	ID       string `json:"id"`
	Bandeira string `json:"bandeira"`
	Final    string `json:"final"`
}

// paraCartao nunca inclui o token do gateway.
func paraCartao(cartao passageiro.Cartao) cartaoDTO {
	return cartaoDTO{cartao.ID, cartao.Bandeira, cartao.Final}
}

type passageiroDTO struct {
	ID string `json:"id"`
	// Papel: "particular" ou "funcionario" (este pode pedir corrida faturada).
	Papel    string      `json:"papel"`
	Empresa  string      `json:"empresa,omitempty"`
	Carteira carteiraDTO `json:"carteira"`
	Cartoes  []cartaoDTO `json:"cartoes"`
}

func paraPassageiro(passageiroAtual passageiro.Passageiro) passageiroDTO {
	out := passageiroDTO{ID: passageiroAtual.ID, Papel: "particular", Carteira: paraCarteira(passageiroAtual.Carteira), Cartoes: []cartaoDTO{}}
	for _, cartao := range passageiroAtual.Cartoes {
		out.Cartoes = append(out.Cartoes, paraCartao(cartao))
	}
	return out
}

type recargaDTO struct {
	Cobrado     int64  `json:"cobrado"`
	CustoCartao int64  `json:"custoCartao"`
	Creditado   int64  `json:"creditado"`
	CobrancaID  string `json:"cobrancaId,omitempty"`
	Saldo       int64  `json:"saldo"`
}

func paraRecarga(recarga aplicacao.Recarga) recargaDTO {
	return recargaDTO{recarga.Cobrado, recarga.CustoCartao, recarga.Creditado, recarga.CobrancaID, recarga.Saldo}
}

type estimativaDTO struct {
	Categoria  string `json:"categoria"`
	DistanciaM int64  `json:"distanciaM"`
	DuracaoS   int64  `json:"duracaoS"`
	Preco      int64  `json:"preco"`
}

func paraEstimativas(lista []aplicacao.Estimativa) []estimativaDTO {
	out := make([]estimativaDTO, len(lista))
	for indice, estimativa := range lista {
		out[indice] = estimativaDTO{string(estimativa.Categoria), estimativa.Trajeto.DistanciaM, estimativa.Trajeto.DuracaoS, estimativa.Preco}
	}
	return out
}

type resumoDTO struct {
	CorridasHoje        int   `json:"corridasHoje"`
	CorridasEmCurso     int   `json:"corridasEmCurso"`
	MotoristasOnline    int   `json:"motoristasOnline"`
	FaturamentoHoje     int64 `json:"faturamentoHoje"`
	TaxasHoje           int64 `json:"taxasHoje"`
	AprovacoesPendentes int   `json:"aprovacoesPendentes"`
}

func paraResumo(resumo aplicacao.Resumo) resumoDTO {
	return resumoDTO{resumo.CorridasHoje, resumo.CorridasEmCurso, resumo.MotoristasOnline, resumo.FaturamentoHoje, resumo.TaxasHoje, resumo.AprovacoesPendentes}
}

type categoriaDTO struct {
	Categoria string `json:"categoria"`
	Nome      string `json:"nome"`
	Veiculo   string `json:"veiculo"`
}

func paraCategoria(info categoria.Info) categoriaDTO {
	return categoriaDTO{string(info.Categoria), info.Nome, info.Veiculo}
}

// tarifaDTO: valores em centavos; taxaBP em pontos-base (1500 = 15%).
type tarifaDTO struct {
	Categoria    string `json:"categoria"`
	Bandeirada   int64  `json:"bandeirada"`
	PorKm        int64  `json:"porKm"`
	PorMinuto    int64  `json:"porMinuto"`
	TarifaMinima int64  `json:"tarifaMinima"`
	TaxaBP       int64  `json:"taxaBP"`
}
