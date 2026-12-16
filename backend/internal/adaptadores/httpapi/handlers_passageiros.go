package httpapi

import "net/http"

func (servidor *Servidor) passageiro(resposta http.ResponseWriter, requisicao *http.Request) {
	passageiroAtual, err := servidor.casos.Passageiros.Consultar(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	empresa, funcionario, err := servidor.casos.Passageiros.EmpresaAtual(requisicao.Context(), passageiroAtual.ID)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	out := paraPassageiro(passageiroAtual)
	if funcionario {
		out.Papel, out.Empresa = "funcionario", empresa
	}
	responder(resposta, http.StatusOK, out)
}

func (servidor *Servidor) adicionarCartao(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		Token    string `json:"token"`
		Bandeira string `json:"bandeira"`
		Final    string `json:"final"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	cartao, err := servidor.casos.Passageiros.AdicionarCartao(requisicao.Context(), requisicao.PathValue("id"), entrada.Token, entrada.Bandeira, entrada.Final)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusCreated, paraCartao(cartao))
}

func (servidor *Servidor) recarregarSaldo(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct {
		CartaoID string `json:"cartaoId"`
		Valor    int64  `json:"valor"`
	}
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	rec, err := servidor.casos.Passageiros.Recarregar(requisicao.Context(), requisicao.PathValue("id"), entrada.CartaoID, entrada.Valor)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraRecarga(rec))
}

func (servidor *Servidor) simularRecarga(resposta http.ResponseWriter, requisicao *http.Request) {
	valor, err := centavosDaQuery(requisicao)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraRecarga(servidor.casos.Passageiros.SimularRecarga(valor)))
}
