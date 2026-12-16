package httpapi

import (
	"context"
	"net/http"

	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

const limiteCorridasAdmin = 50

func (s *Servidor) resumo(w http.ResponseWriter, r *http.Request) {
	res, err := s.casos.Admin.Resumo(r.Context())
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraResumo(res))
}

func (s *Servidor) listarMotoristas(w http.ResponseWriter, r *http.Request) {
	lista, err := s.casos.Admin.ListarMotoristas(r.Context())
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraMotoristasComMetas(lista))
}

func (s *Servidor) listarCorridas(w http.ResponseWriter, r *http.Request) {
	lista, err := s.casos.Admin.ListarCorridas(r.Context(), limiteCorridasAdmin)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusOK, paraCorridas(lista))
}

type acaoAdmin func(ctx context.Context, motoristaID string) (motorista.Motorista, error)

func (s *Servidor) acaoDoAdmin(acao acaoAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m, err := acao(r.Context(), r.PathValue("id"))
		if err != nil {
			responderErro(w, err)
			return
		}
		responder(w, http.StatusOK, paraMotorista(m))
	}
}

func (s *Servidor) tarifas(w http.ResponseWriter, _ *http.Request) {
	lista := s.casos.Admin.Tarifas()
	out := make([]tarifaDTO, 0, len(lista))
	for _, t := range lista {
		out = append(out, tarifaDTO{string(t.Categoria), t.Tabela.Bandeirada, t.Tabela.PorKm, t.Tabela.PorMinuto, t.Tabela.TarifaMinima, t.TaxaBP})
	}
	responder(w, http.StatusOK, out)
}
