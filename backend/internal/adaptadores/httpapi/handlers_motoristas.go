package httpapi

import (
	"net/http"
)

func (s *Servidor) motorista(w http.ResponseWriter, r *http.Request) {
	m, err := s.casos.Motoristas.Consultar(r.Context(), r.PathValue("id"))
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraMotorista(m))
}

func (s *Servidor) metas(w http.ResponseWriter, r *http.Request) {
	m, err := s.casos.Motoristas.Metas(r.Context(), r.PathValue("id"))
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraMetas(m))
}

func (s *Servidor) carteiraDoMotorista(w http.ResponseWriter, r *http.Request) {
	c, err := s.casos.Motoristas.Carteira(r.Context(), r.PathValue("id"))
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraCarteira(c))
}

func (s *Servidor) recarregarCreditos(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Valor int64 `json:"valor"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	c, err := s.casos.Motoristas.RecarregarCreditos(r.Context(), r.PathValue("id"), in.Valor)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraCarteira(c))
}

func (s *Servidor) definirOnline(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Online  bool     `json:"online"`
		Posicao pontoDTO `json:"posicao"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	if err := s.casos.Motoristas.DefinirOnline(r.Context(), r.PathValue("id"), in.Online, in.Posicao.dominio()); err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, map[string]bool{"online": in.Online})
}

func (s *Servidor) atualizarLocalizacao(w http.ResponseWriter, r *http.Request) {
	var in pontoDTO
	if !lerJSON(w, r, &in) {
		return
	}
	if err := s.casos.Motoristas.AtualizarLocalizacao(r.Context(), r.PathValue("id"), in.dominio()); err != nil {
		responderErro(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// corridaDoMotorista devolve a corrida em curso ou a oferta pendente, e 204
// quando não há nenhuma. Depois isto vira push por WebSocket.
func (s *Servidor) corridaDoMotorista(w http.ResponseWriter, r *http.Request) {
	c, ok, err := s.casos.Corridas.DoMotorista(r.Context(), r.PathValue("id"))
	switch {
	case err != nil:
		responderErro(w, err)
	case !ok:
		w.WriteHeader(http.StatusNoContent)
	default:
		responder(w, http.StatusOK, paraCorrida(c))
	}
}

func (s *Servidor) definirChavePix(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Chave string `json:"chave"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	m, err := s.casos.Motoristas.DefinirChavePix(r.Context(), r.PathValue("id"), in.Chave)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, map[string]string{"chavePix": m.ChavePix})
}
