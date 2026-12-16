package httpapi

import (
	"net/http"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

type sugestaoDTO struct {
	ID         string `json:"id"`
	Principal  string `json:"principal"`
	Secundario string `json:"secundario"`
}

type enderecoDTO struct {
	Texto string   `json:"texto"`
	Ponto pontoDTO `json:"ponto"`
}

func paraEndereco(endereco aplicacao.Endereco) enderecoDTO {
	return enderecoDTO{endereco.Texto, paraPonto(endereco.Ponto)}
}

// sugestoesDeEndereco: GET /v1/enderecos/sugestoes?texto=&lat=&lng=&sessao=
// lat e lng são de onde o passageiro está (as sugestões vêm de perto).
func (servidor *Servidor) sugestoesDeEndereco(resposta http.ResponseWriter, requisicao *http.Request) {
	perto, err := pontoDaQuery(requisicao)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	consulta := requisicao.URL.Query()
	lista, err := servidor.casos.Mapa.SugerirEnderecos(requisicao.Context(), consulta.Get("texto"), perto, consulta.Get("sessao"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	out := make([]sugestaoDTO, 0, len(lista))
	for _, sugestao := range lista {
		out = append(out, sugestaoDTO{sugestao.ID, sugestao.Principal, sugestao.Secundario})
	}
	responder(resposta, http.StatusOK, out)
}

// detalheDoEndereco: GET /v1/enderecos/detalhe?id=&sessao=
func (servidor *Servidor) detalheDoEndereco(resposta http.ResponseWriter, requisicao *http.Request) {
	consulta := requisicao.URL.Query()
	endereco, err := servidor.casos.Mapa.DetalharEndereco(requisicao.Context(), consulta.Get("id"), consulta.Get("sessao"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraEndereco(endereco))
}

// posicaoDoMotorista: GET /v1/corridas/{id}/motorista/posicao (204 sem posição).
func (servidor *Servidor) posicaoDoMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	ponto, ok, err := servidor.casos.Corridas.PosicaoDoMotorista(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	if !ok {
		resposta.WriteHeader(http.StatusNoContent)
		return
	}
	responder(resposta, http.StatusOK, paraPonto(ponto))
}

// enderecoDoPonto: GET /v1/enderecos/do-ponto?lat=&lng=
func (servidor *Servidor) enderecoDoPonto(resposta http.ResponseWriter, requisicao *http.Request) {
	ponto, err := pontoDaQuery(requisicao)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	endereco, err := servidor.casos.Mapa.EnderecoDoPonto(requisicao.Context(), ponto)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraEndereco(endereco))
}
