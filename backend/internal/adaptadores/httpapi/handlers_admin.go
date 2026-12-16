package httpapi

import (
	"context"
	"net/http"

	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

const limiteCorridasAdmin = 50

func (servidor *Servidor) resumo(resposta http.ResponseWriter, requisicao *http.Request) {
	res, err := servidor.casos.Admin.Resumo(requisicao.Context())
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraResumo(res))
}

func (servidor *Servidor) listarMotoristas(resposta http.ResponseWriter, requisicao *http.Request) {
	lista, err := servidor.casos.Admin.ListarMotoristas(requisicao.Context())
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraMotoristasComMetas(lista))
}

func (servidor *Servidor) listarCorridas(resposta http.ResponseWriter, requisicao *http.Request) {
	lista, err := servidor.casos.Admin.ListarCorridas(requisicao.Context(), limiteCorridasAdmin)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraCorridas(lista))
}

type acaoAdmin func(ctx context.Context, motoristaID string) (motorista.Motorista, error)

func (servidor *Servidor) acaoDoAdmin(acao acaoAdmin) http.HandlerFunc {
	return func(resposta http.ResponseWriter, requisicao *http.Request) {
		motorista, err := acao(requisicao.Context(), requisicao.PathValue("id"))
		if err != nil {
			responderErro(resposta, err)
			return
		}
		responder(resposta, http.StatusOK, paraMotorista(motorista))
	}
}

func (servidor *Servidor) tarifas(resposta http.ResponseWriter, _ *http.Request) {
	lista := servidor.casos.Admin.Tarifas()
	out := make([]tarifaDTO, 0, len(lista))
	for _, tarifaCategoria := range lista {
		out = append(out, tarifaDTO{string(tarifaCategoria.Categoria), tarifaCategoria.Tabela.Bandeirada, tarifaCategoria.Tabela.PorKm, tarifaCategoria.Tabela.PorMinuto, tarifaCategoria.Tabela.TarifaMinima, tarifaCategoria.TaxaBP})
	}
	responder(resposta, http.StatusOK, out)
}
