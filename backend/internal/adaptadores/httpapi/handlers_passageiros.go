package httpapi

import "net/http"

func (s *Servidor) passageiro(w http.ResponseWriter, r *http.Request) {
	p, err := s.casos.Passageiros.Consultar(r.Context(), r.PathValue("id"))
	if err != nil {
		responderErro(w, err)
		return
	}
	empresa, funcionario, err := s.casos.Passageiros.EmpresaAtual(r.Context(), p.ID)
	if err != nil {
		responderErro(w, err)
		return
	}
	out := paraPassageiro(p)
	if funcionario {
		out.Papel, out.Empresa = "funcionario", empresa
	}
	responder(w, http.StatusOK, out)
}

func (s *Servidor) adicionarCartao(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string `json:"token"`
		Bandeira string `json:"bandeira"`
		Final    string `json:"final"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	c, err := s.casos.Passageiros.AdicionarCartao(r.Context(), r.PathValue("id"), in.Token, in.Bandeira, in.Final)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusCreated, paraCartao(c))
}

func (s *Servidor) recarregarSaldo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CartaoID string `json:"cartaoId"`
		Valor    int64  `json:"valor"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	rec, err := s.casos.Passageiros.Recarregar(r.Context(), r.PathValue("id"), in.CartaoID, in.Valor)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraRecarga(rec))
}

func (s *Servidor) simularRecarga(w http.ResponseWriter, r *http.Request) {
	valor, err := centavosDaQuery(r)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraRecarga(s.casos.Passageiros.SimularRecarga(valor)))
}
