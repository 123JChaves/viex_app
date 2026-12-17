package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

const limiteCorpo = 1 << 16

func responder(resposta http.ResponseWriter, status int, valor any) {
	resposta.Header().Set("Content-Type", "application/json; charset=utf-8")
	resposta.WriteHeader(status)
	_ = json.NewEncoder(resposta).Encode(valor)
}

// responderErro traduz erros do domínio e da aplicação em status HTTP.
func responderErro(resposta http.ResponseWriter, err error) {
	status := statusDoErro(err)
	if status >= http.StatusInternalServerError {
		// Falha de um serviço de fora (mapas, por exemplo): o detalhe vai para
		// o log da API (npm run api:logs); o app recebe só a mensagem curta.
		slog.Warn("falha atendendo o pedido", "status", status, "erro", err.Error())
		if errors.Is(err, aplicacao.ErrMapaIndisponivel) {
			err = aplicacao.ErrMapaIndisponivel
		}
	}
	responder(resposta, status, map[string]string{"erro": err.Error()})
}

func statusDoErro(err error) int {
	switch {
	case errors.Is(err, aplicacao.ErrSemAcesso), errors.Is(err, aplicacao.ErrLoginInvalido), errors.Is(err, aplicacao.ErrWebhookInvalido):
		return http.StatusUnauthorized
	case errors.Is(err, aplicacao.ErrProibido), errors.Is(err, aplicacao.ErrJaTemAdmin):
		return http.StatusForbidden
	case errors.Is(err, aplicacao.ErrTelefoneEmUso), errors.Is(err, aplicacao.ErrCPFEmUso), errors.Is(err, aplicacao.ErrCNPJEmUso),
		errors.Is(err, aplicacao.ErrJaVinculado), errors.Is(err, empresa.ErrInativa), errors.Is(err, empresa.ErrVinculoEncerrado):
		return http.StatusConflict
	case errors.Is(err, aplicacao.ErrNaoEncontrado):
		return http.StatusNotFound
	case errors.Is(err, aplicacao.ErrMapaIndisponivel):
		return http.StatusServiceUnavailable
	case errors.Is(err, corrida.ErrTransicaoInvalida), errors.Is(err, corrida.ErrNaoOfertada),
		errors.Is(err, corrida.ErrDinheiroNaoPermitido),
		errors.Is(err, aplicacao.ErrSemPix), errors.Is(err, aplicacao.ErrSemChavePix),
		errors.Is(err, aplicacao.ErrSemMotorista),
		errors.Is(err, aplicacao.ErrCPFDeOutroMotorista), errors.Is(err, motorista.ErrCadastroIncompleto),
		errors.Is(err, aplicacao.ErrRecebedorInativo), errors.Is(err, aplicacao.ErrDadosRecebedor),
		errors.Is(err, financeiro.ErrTransicao),
		errors.Is(err, motorista.ErrOffline), errors.Is(err, motorista.ErrOcupado),
		errors.Is(err, corrida.ErrPendenciaIndisponivel), errors.Is(err, motorista.ErrCategoria):
		return http.StatusConflict
	case errors.Is(err, aplicacao.ErrSemFoto):
		return http.StatusNotFound
	case errors.Is(err, aplicacao.ErrFotoInvalida):
		return http.StatusUnsupportedMediaType
	case errors.Is(err, aplicacao.ErrCartaoRecusado), errors.Is(err, carteira.ErrSaldoInsuficiente), errors.Is(err, motorista.ErrSemCreditos):
		return http.StatusPaymentRequired
	case errors.Is(err, motorista.ErrBloqueado), errors.Is(err, motorista.ErrNaoAprovado), errors.Is(err, empresa.ErrSemVinculo):
		return http.StatusForbidden
	}
	return http.StatusBadRequest
}

// lerJSON decodifica o corpo; em caso de erro já responde 400.
// Recusa corpo maior que 64 KB, campos que a rota não conhece e qualquer
// coisa depois do JSON.
func lerJSON(resposta http.ResponseWriter, requisicao *http.Request, valor any) bool {
	requisicao.Body = http.MaxBytesReader(resposta, requisicao.Body, limiteCorpo)
	dec := json.NewDecoder(requisicao.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(valor); err != nil || dec.More() {
		responder(resposta, http.StatusBadRequest, map[string]string{"erro": "JSON inválido"})
		return false
	}
	return true
}

// centavosDaQuery lê ?valor= em centavos; ausente vale 0.
// pontoDaQuery lê ?lat=&lng= (os dois obrigatórios).
func pontoDaQuery(requisicao *http.Request) (geo.Ponto, error) {
	consulta := requisicao.URL.Query()
	lat, errLat := strconv.ParseFloat(consulta.Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(consulta.Get("lng"), 64)
	if errLat != nil || errLng != nil {
		return geo.Ponto{}, errors.New("informe lat e lng do ponto")
	}
	return geo.Ponto{Lat: lat, Lng: lng}, nil
}

func centavosDaQuery(requisicao *http.Request) (int64, error) {
	valor := requisicao.URL.Query().Get("valor")
	if valor == "" {
		return 0, nil
	}
	quantidade, err := strconv.ParseInt(valor, 10, 64)
	if err != nil || quantidade < 0 {
		return 0, errors.New("valor deve ser um número inteiro de centavos")
	}
	return quantidade, nil
}
