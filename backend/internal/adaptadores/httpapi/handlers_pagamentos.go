package httpapi

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

// limiteWebhook é o maior aviso aceito de um provedor de pagamento.
const limiteWebhook = 1 << 20

// webhookDePagamento recebe o aviso do provedor. A rota é pública: quem
// garante a origem é a assinatura, conferida pelo adaptador do provedor.
func (servidor *Servidor) webhookDePagamento(resposta http.ResponseWriter, requisicao *http.Request) {
	corpo, err := io.ReadAll(http.MaxBytesReader(resposta, requisicao.Body, limiteWebhook))
	if err != nil {
		responder(resposta, http.StatusRequestEntityTooLarge, map[string]string{"erro": "aviso grande demais"})
		return
	}
	cabecalhos := map[string]string{}
	for nome, valores := range requisicao.Header {
		if len(valores) > 0 {
			cabecalhos[strings.ToLower(nome)] = valores[0]
		}
	}
	if err := servidor.casos.Pagamentos.ProcessarWebhook(requisicao.Context(), requisicao.PathValue("provedor"), cabecalhos, corpo); err != nil {
		responderErro(resposta, err)
		return
	}
	resposta.WriteHeader(http.StatusNoContent)
}

type cobrancaDTO struct {
	ID         string     `json:"id"`
	Finalidade string     `json:"finalidade"`
	Referencia string     `json:"referencia"`
	PagadorID  string     `json:"pagadorId"`
	Metodo     string     `json:"metodo"`
	Valor      int64      `json:"valor"`
	Divisao    []parteDTO `json:"divisao"`
	Status     string     `json:"status"`
	Provedor   string     `json:"provedor"`
	Estornado  int64      `json:"estornado"`
	Motivo     string     `json:"motivo,omitempty"`
	CriadaEm   time.Time  `json:"criadaEm"`
	Atualizada time.Time  `json:"atualizadaEm"`
}

type parteDTO struct {
	RecebedorID string `json:"recebedorId"`
	Valor       int64  `json:"valor"`
}

func paraCobranca(cobranca financeiro.Cobranca) cobrancaDTO {
	divisao := []parteDTO{}
	for _, parte := range cobranca.Divisao {
		divisao = append(divisao, parteDTO{parte.RecebedorID, parte.Valor})
	}
	return cobrancaDTO{
		ID: cobranca.ID, Finalidade: string(cobranca.Finalidade), Referencia: cobranca.Referencia, PagadorID: cobranca.PagadorID,
		Metodo: string(cobranca.Metodo), Valor: cobranca.Valor, Divisao: divisao, Status: string(cobranca.Status),
		Provedor: cobranca.Provedor, Estornado: cobranca.Estornado, Motivo: cobranca.Motivo, CriadaEm: cobranca.CriadaEm, Atualizada: cobranca.Atualizada,
	}
}

func (servidor *Servidor) cobrancas(resposta http.ResponseWriter, requisicao *http.Request) {
	referencia := requisicao.URL.Query().Get("referencia")
	if referencia == "" {
		responder(resposta, http.StatusBadRequest, map[string]string{"erro": "informe ?referencia= (id da recarga ou da corrida)"})
		return
	}
	lista, err := servidor.casos.Pagamentos.CobrancasDe(requisicao.Context(), referencia)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	saida := []cobrancaDTO{}
	for _, cobranca := range lista {
		saida = append(saida, paraCobranca(cobranca))
	}
	responder(resposta, http.StatusOK, saida)
}

func (servidor *Servidor) cobranca(resposta http.ResponseWriter, requisicao *http.Request) {
	cobranca, err := servidor.casos.Pagamentos.Cobranca(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraCobranca(cobranca))
}

func (servidor *Servidor) estornarCobranca(resposta http.ResponseWriter, requisicao *http.Request) {
	var corpo struct {
		Valor int64 `json:"valor"`
	}
	if !lerJSON(resposta, requisicao, &corpo) {
		return
	}
	cobranca, err := servidor.casos.Pagamentos.Estornar(requisicao.Context(), requisicao.PathValue("id"), corpo.Valor)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, paraCobranca(cobranca))
}

func (servidor *Servidor) cadastrarRecebedor(resposta http.ResponseWriter, requisicao *http.Request) {
	recebedor, err := servidor.casos.Pagamentos.CadastrarRecebedor(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusOK, map[string]any{
		"motoristaId": recebedor.MotoristaID, "provedor": recebedor.Provedor, "status": string(recebedor.Status), "atualizadoEm": recebedor.Atualizado,
	})
}
