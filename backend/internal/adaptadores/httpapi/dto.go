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

func (p pontoDTO) dominio() geo.Ponto { return geo.Ponto{Lat: p.Lat, Lng: p.Lng} }

func paraPonto(p geo.Ponto) pontoDTO { return pontoDTO{p.Lat, p.Lng} }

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

func paraCorrida(c corrida.Corrida) corridaDTO {
	return corridaDTO{
		ID: c.ID, PassageiroID: c.PassageiroID, Categoria: string(c.Categoria),
		Origem: paraPonto(c.Trajeto.Origem), Destino: paraPonto(c.Trajeto.Destino),
		DistanciaM: c.Trajeto.DistanciaM, DuracaoS: c.Trajeto.DuracaoS,
		Preco: c.Preco, Taxa: c.Taxa, Faturada: c.Pagamento == pagamento.Faturada, EmpresaID: c.EmpresaID,
		EnderecoOrigem: c.EnderecoOrigem, EnderecoDestino: c.EnderecoDestino,
		FormaPagamento: string(c.Pagamento), Status: string(c.Status),
		OfertadaA: c.OfertadaA, MotoristaID: c.MotoristaID, Nota: c.Nota, CriadaEm: c.CriadaEm,
	}
}

func paraCorridas(lista []corrida.Corrida) []corridaDTO {
	out := make([]corridaDTO, len(lista))
	for i, c := range lista {
		out[i] = paraCorrida(c)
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

func paraCarteira(c carteira.Carteira) carteiraDTO {
	var out carteiraDTO
	out.Saldo = c.Saldo
	for _, l := range c.Lancamentos {
		out.Lancamentos = append(out.Lancamentos, lancamentoDTO{string(l.Tipo), l.Valor, l.CorridaID, l.Em})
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
func paraMotorista(m motorista.Motorista) motoristaDTO {
	return motoristaDTO{
		ID: m.ID, Nome: m.Nome, Categoria: string(m.Categoria), Aprovado: m.Aprovado,
		Online: m.Online, Ocupado: m.Ocupado, CriadoEm: m.CriadoEm, ChavePix: m.ChavePix,
		Carteira: carteiraDTO{Saldo: m.Carteira.Saldo}, Pontuacao: pontuacaoDTO{m.Pontuacao.Pontos},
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

func paraMetas(m motorista.Metas) metasDTO {
	return metasDTO{m.Avaliacao, m.NumAvaliacoes, m.CorridasFaturadas, m.Pontuacao, m.Bloqueado, m.SaldoCreditos}
}

type motoristaComMetasDTO struct {
	motoristaDTO
	Metas metasDTO `json:"metas"`
}

func paraMotoristasComMetas(lista []motorista.Motorista) []motoristaComMetasDTO {
	out := make([]motoristaComMetasDTO, len(lista))
	for i, m := range lista {
		out[i] = motoristaComMetasDTO{paraMotorista(m), paraMetas(m.Metas())}
	}
	return out
}

type cartaoDTO struct {
	ID       string `json:"id"`
	Bandeira string `json:"bandeira"`
	Final    string `json:"final"`
}

// paraCartao nunca inclui o token do gateway.
func paraCartao(c passageiro.Cartao) cartaoDTO { return cartaoDTO{c.ID, c.Bandeira, c.Final} }

type passageiroDTO struct {
	ID string `json:"id"`
	// Papel: "particular" ou "funcionario" (este pode pedir corrida faturada).
	Papel    string      `json:"papel"`
	Empresa  string      `json:"empresa,omitempty"`
	Carteira carteiraDTO `json:"carteira"`
	Cartoes  []cartaoDTO `json:"cartoes"`
}

func paraPassageiro(p passageiro.Passageiro) passageiroDTO {
	out := passageiroDTO{ID: p.ID, Papel: "particular", Carteira: paraCarteira(p.Carteira), Cartoes: []cartaoDTO{}}
	for _, c := range p.Cartoes {
		out.Cartoes = append(out.Cartoes, paraCartao(c))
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

func paraRecarga(r aplicacao.Recarga) recargaDTO {
	return recargaDTO{r.Cobrado, r.CustoCartao, r.Creditado, r.CobrancaID, r.Saldo}
}

type estimativaDTO struct {
	Categoria  string `json:"categoria"`
	DistanciaM int64  `json:"distanciaM"`
	DuracaoS   int64  `json:"duracaoS"`
	Preco      int64  `json:"preco"`
}

func paraEstimativas(lista []aplicacao.Estimativa) []estimativaDTO {
	out := make([]estimativaDTO, len(lista))
	for i, e := range lista {
		out[i] = estimativaDTO{string(e.Categoria), e.Trajeto.DistanciaM, e.Trajeto.DuracaoS, e.Preco}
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

func paraResumo(r aplicacao.Resumo) resumoDTO {
	return resumoDTO{r.CorridasHoje, r.CorridasEmCurso, r.MotoristasOnline, r.FaturamentoHoje, r.TaxasHoje, r.AprovacoesPendentes}
}

type categoriaDTO struct {
	Categoria string `json:"categoria"`
	Nome      string `json:"nome"`
	Veiculo   string `json:"veiculo"`
}

func paraCategoria(i categoria.Info) categoriaDTO {
	return categoriaDTO{string(i.Categoria), i.Nome, i.Veiculo}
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
