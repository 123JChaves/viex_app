package httpapi

import (
	"context"
	"net/http"

	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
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

func (servidor *Servidor) tarifas(resposta http.ResponseWriter, requisicao *http.Request) {
	lista, err := servidor.casos.Admin.Tarifas(requisicao.Context())
	if err != nil {
		responderErro(resposta, err)
		return
	}
	out := make([]tarifaDTO, 0, len(lista))
	for _, emUso := range lista {
		out = append(out, paraTarifa(emUso))
	}
	responder(resposta, http.StatusOK, out)
}

// definirTarifa grava a tabela de /v1/admin/tarifas/{chave} (comum,
// executivo, premium ou empresas).
func (servidor *Servidor) definirTarifa(resposta http.ResponseWriter, requisicao *http.Request) {
	chave, err := tarifa.ParseChave(requisicao.PathValue("chave"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	var entrada tabelaDTO
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	emUso, err := servidor.casos.Admin.DefinirTarifa(requisicao.Context(), chave, entrada.dominio())
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraTarifa(emUso))
}

// fotoDoMotorista devolve a imagem da CNH ou do CRLV para o admin conferir.
func (servidor *Servidor) fotoDoMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	foto, err := motorista.ParseFoto(requisicao.PathValue("foto"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	servidor.responderFoto(resposta, requisicao, foto)
}

// fotoDePerfil devolve a foto do rosto para o próprio motorista (e o admin).
func (servidor *Servidor) fotoDePerfil(resposta http.ResponseWriter, requisicao *http.Request) {
	servidor.responderFoto(resposta, requisicao, motorista.FotoPerfil)
}

func (servidor *Servidor) responderFoto(resposta http.ResponseWriter, requisicao *http.Request, foto motorista.Foto) {
	dados, tipo, err := servidor.casos.Admin.FotoDoMotorista(requisicao.Context(), requisicao.PathValue("id"), foto)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	cabecalho := resposta.Header()
	cabecalho.Set("Content-Type", tipo)
	cabecalho.Set("Cache-Control", "no-store")
	cabecalho.Set("X-Content-Type-Options", "nosniff")
	resposta.WriteHeader(http.StatusOK)
	_, _ = resposta.Write(dados)
}
