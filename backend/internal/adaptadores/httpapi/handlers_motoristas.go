package httpapi

import (
	"net/http"
)

func (servidor *Servidor) motorista(resposta http.ResponseWriter, requisicao *http.Request) {
	motoristaAtual, err := servidor.casos.Motoristas.Consultar(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraMotorista(motoristaAtual))
}

func (servidor *Servidor) metas(resposta http.ResponseWriter, requisicao *http.Request) {
	metasDoMotorista, err := servidor.casos.Motoristas.Metas(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraMetas(metasDoMotorista))
}

func (servidor *Servidor) carteiraDoMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	carteira, err := servidor.casos.Motoristas.Carteira(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraCarteira(carteira))
}

func (servidor *Servidor) recarregarCreditos(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Valor int64 `json:"valor"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	carteira, err := servidor.casos.Motoristas.RecarregarCreditos(requisicao.Context(), requisicao.PathValue("id"), entrada.Valor)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraCarteira(carteira))
}

func (servidor *Servidor) definirOnline(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Online  bool     `json:"online"`
		Posicao pontoDTO `json:"posicao"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	if err := servidor.casos.Motoristas.DefinirOnline(requisicao.Context(), requisicao.PathValue("id"), entrada.Online, entrada.Posicao.dominio()); err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, map[string]bool{"online": entrada.Online})
}

func (servidor *Servidor) atualizarLocalizacao(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada pontoDTO
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	if err := servidor.casos.Motoristas.AtualizarLocalizacao(requisicao.Context(), requisicao.PathValue("id"), entrada.dominio()); err != nil {
		responderErro(resposta, err)
		return
	}
	resposta.WriteHeader(http.StatusNoContent)
}

// corridaDoMotorista devolve a corrida em curso ou a oferta pendente, e 204
// quando não há nenhuma. Depois isto vira push por WebSocket.
func (servidor *Servidor) corridaDoMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	corrida, ok, err := servidor.casos.Corridas.DoMotorista(requisicao.Context(), requisicao.PathValue("id"))
	switch {
	case err != nil:
		responderErro(resposta, err)
	case !ok:
		resposta.WriteHeader(http.StatusNoContent)
	default:
		responder(resposta, http.StatusOK, paraCorrida(corrida))
	}
}

func (servidor *Servidor) definirChavePix(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Chave string `json:"chave"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	motorista, err := servidor.casos.Motoristas.DefinirChavePix(requisicao.Context(), requisicao.PathValue("id"), entrada.Chave)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, map[string]string{"chavePix": motorista.ChavePix})
}
