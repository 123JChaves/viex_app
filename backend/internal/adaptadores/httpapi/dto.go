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
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/veiculo"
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
	ID              string      `json:"id"`
	PassageiroID    string      `json:"passageiroId"`
	Categoria       string      `json:"categoria"`
	Origem          pontoDTO    `json:"origem"`
	Destino         pontoDTO    `json:"destino"`
	DistanciaM      int64       `json:"distanciaM"`
	DuracaoS        int64       `json:"duracaoS"`
	Polilinha       string      `json:"polilinha,omitempty"`
	Preco           int64       `json:"preco"`
	Taxa            int64       `json:"taxa"`
	Faturada        bool        `json:"faturada"`
	EmpresaID       string      `json:"empresaId,omitempty"`
	EnderecoOrigem  string      `json:"enderecoOrigem,omitempty"`
	EnderecoDestino string      `json:"enderecoDestino,omitempty"`
	FormaPagamento  string      `json:"formaPagamento"`
	Status          string      `json:"status"`
	OfertadaA       string      `json:"ofertadaA,omitempty"`
	MotoristaID     string      `json:"motoristaId,omitempty"`
	Nota            int         `json:"nota,omitempty"`
	CriadaEm        time.Time   `json:"criadaEm"`
	Paradas         []paradaDTO `json:"paradas"`
	Passageiros     int         `json:"passageiros,omitempty"`
	DaRua           bool        `json:"daRua,omitempty"`
}

type paradaDTO struct {
	Ponto    pontoDTO `json:"ponto"`
	Endereco string   `json:"endereco,omitempty"`
}

func paraParadas(paradas []corrida.Parada) []paradaDTO {
	out := make([]paradaDTO, 0, len(paradas))
	for _, parada := range paradas {
		out = append(out, paradaDTO{paraPonto(parada.Ponto), parada.Endereco})
	}
	return out
}

func paraCorrida(corridaAtual corrida.Corrida) corridaDTO {
	return corridaDTO{
		ID: corridaAtual.ID, PassageiroID: corridaAtual.PassageiroID, Categoria: string(corridaAtual.Categoria),
		Origem: paraPonto(corridaAtual.Trajeto.Origem), Destino: paraPonto(corridaAtual.Trajeto.Destino),
		DistanciaM: corridaAtual.Trajeto.DistanciaM, DuracaoS: corridaAtual.Trajeto.DuracaoS, Polilinha: corridaAtual.Trajeto.Polilinha,
		Preco: corridaAtual.Preco, Taxa: corridaAtual.Taxa, Faturada: corridaAtual.Pagamento == pagamento.Faturada, EmpresaID: corridaAtual.EmpresaID,
		EnderecoOrigem: corridaAtual.EnderecoOrigem, EnderecoDestino: corridaAtual.EnderecoDestino,
		FormaPagamento: string(corridaAtual.Pagamento), Status: string(corridaAtual.Status),
		OfertadaA: corridaAtual.OfertadaA, MotoristaID: corridaAtual.MotoristaID, Nota: corridaAtual.Nota, CriadaEm: corridaAtual.CriadaEm,
		Paradas: paraParadas(corridaAtual.Paradas), Passageiros: corridaAtual.Passageiros, DaRua: corridaAtual.DaRua,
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
	Cadastro  cadastroDTO  `json:"cadastro"`
	// Pendencias: o que falta para a VIEX poder aprovar (vazio = completo).
	Pendencias []string `json:"pendencias"`
}

// cadastroDTO só sai para o próprio motorista e para o admin (rotas doDono e
// /admin), que precisam dos números completos para conferir com as fotos.
type cadastroDTO struct {
	CPF           string `json:"cpf"`
	Placa         string `json:"placa"`
	Marca         string `json:"marca"`
	Modelo        string `json:"modelo"`
	Cor           string `json:"cor"`
	Ano           int    `json:"ano,omitempty"`
	CNHNumero     string `json:"cnhNumero"`
	CNHCategoria  string `json:"cnhCategoria"`
	CNHValidade   string `json:"cnhValidade,omitempty"`
	CNHEAR        bool   `json:"cnhEar"`
	TemFotoCNH    bool   `json:"temFotoCnh"`
	TemFotoCRLV   bool   `json:"temFotoCrlv"`
	TemFotoPerfil bool   `json:"temFotoPerfil"`
}

func paraCadastro(cadastro motorista.Cadastro) cadastroDTO {
	out := cadastroDTO{
		CPF: cadastro.CPF, Placa: veiculo.PlacaFormatada(cadastro.Veiculo.Placa), Marca: cadastro.Veiculo.Marca,
		Modelo: cadastro.Veiculo.Modelo, Cor: cadastro.Veiculo.Cor, Ano: cadastro.Veiculo.Ano,
		CNHNumero: cadastro.CNH.Numero, CNHCategoria: cadastro.CNH.Categoria, CNHEAR: cadastro.CNH.EAR,
		TemFotoCNH: cadastro.FotoCNH != "", TemFotoCRLV: cadastro.FotoCRLV != "", TemFotoPerfil: cadastro.FotoPerfil != "",
	}
	if !cadastro.CNH.Validade.IsZero() {
		out.CNHValidade = cadastro.CNH.Validade.Format(time.DateOnly)
	}
	return out
}

// paraMotorista não inclui o extrato: ele tem rota própria.
func paraMotorista(motoristaAtual motorista.Motorista) motoristaDTO {
	pendencias := motoristaAtual.Pendencias()
	if pendencias == nil {
		pendencias = []string{}
	}
	return motoristaDTO{
		ID: motoristaAtual.ID, Nome: motoristaAtual.Nome, Categoria: string(motoristaAtual.Categoria), Aprovado: motoristaAtual.Aprovado,
		Online: motoristaAtual.Online, Ocupado: motoristaAtual.Ocupado, CriadoEm: motoristaAtual.CriadoEm, ChavePix: motoristaAtual.ChavePix,
		Carteira: carteiraDTO{Saldo: motoristaAtual.Carteira.Saldo}, Pontuacao: pontuacaoDTO{motoristaAtual.Pontuacao.Pontos},
		Cadastro: paraCadastro(motoristaAtual.Cadastro), Pendencias: pendencias,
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
	Polilinha  string `json:"polilinha,omitempty"`
	Preco      int64  `json:"preco"`
}

func paraEstimativas(lista []aplicacao.Estimativa) []estimativaDTO {
	out := make([]estimativaDTO, len(lista))
	for indice, estimativa := range lista {
		out[indice] = estimativaDTO{string(estimativa.Categoria), estimativa.Trajeto.DistanciaM, estimativa.Trajeto.DuracaoS, estimativa.Trajeto.Polilinha, estimativa.Preco}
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

// faixaDTO: preço fixo até ateMetros (0 = acima da faixa anterior).
type faixaDTO struct {
	AteMetros int64 `json:"ateMetros"`
	Preco     int64 `json:"preco"`
}

// tabelaDTO é o que o painel envia para gravar uma tarifa. Valores em centavos.
type tabelaDTO struct {
	Modo            string     `json:"modo"`
	Bandeirada      int64      `json:"bandeirada"`
	PorKm           int64      `json:"porKm"`
	PorMinuto       int64      `json:"porMinuto"`
	TarifaMinima    int64      `json:"tarifaMinima"`
	MinimaAteMetros int64      `json:"minimaAteMetros"`
	Faixas          []faixaDTO `json:"faixas"`
}

func (entrada tabelaDTO) dominio() tarifa.Tabela {
	tabela := tarifa.Tabela{
		Modo: tarifa.Modo(entrada.Modo), Bandeirada: entrada.Bandeirada, PorKm: entrada.PorKm, PorMinuto: entrada.PorMinuto,
		TarifaMinima: entrada.TarifaMinima, MinimaAteMetros: entrada.MinimaAteMetros,
	}
	for _, faixa := range entrada.Faixas {
		tabela.Faixas = append(tabela.Faixas, tarifa.Faixa{AteMetros: faixa.AteMetros, Preco: faixa.Preco})
	}
	return tabela
}

// tarifaDTO: a tabela em uso; taxaBP em pontos-base (1500 = 15%).
type tarifaDTO struct {
	Chave string `json:"chave"`
	tabelaDTO
	TaxaBP     int64 `json:"taxaBP"`
	Provisoria bool  `json:"provisoria"`
}

func paraTarifa(emUso aplicacao.TarifaEmUso) tarifaDTO {
	tabela := tabelaDTO{
		Modo: string(emUso.Tabela.Modo), Bandeirada: emUso.Tabela.Bandeirada, PorKm: emUso.Tabela.PorKm, PorMinuto: emUso.Tabela.PorMinuto,
		TarifaMinima: emUso.Tabela.TarifaMinima, MinimaAteMetros: emUso.Tabela.MinimaAteMetros, Faixas: []faixaDTO{},
	}
	for _, faixa := range emUso.Tabela.Faixas {
		tabela.Faixas = append(tabela.Faixas, faixaDTO{faixa.AteMetros, faixa.Preco})
	}
	return tarifaDTO{Chave: string(emUso.Chave), tabelaDTO: tabela, TaxaBP: emUso.TaxaBP, Provisoria: emUso.Provisoria}
}
