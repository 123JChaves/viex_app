package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
)

const limiteCorpo = 1 << 16

func responder(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// responderErro traduz erros do domínio e da aplicação em status HTTP.
func responderErro(w http.ResponseWriter, err error) {
	responder(w, statusDoErro(err), map[string]string{"erro": err.Error()})
}

func statusDoErro(err error) int {
	switch {
	case errors.Is(err, aplicacao.ErrSemAcesso), errors.Is(err, aplicacao.ErrLoginInvalido):
		return http.StatusUnauthorized
	case errors.Is(err, aplicacao.ErrProibido), errors.Is(err, aplicacao.ErrJaTemAdmin):
		return http.StatusForbidden
	case errors.Is(err, aplicacao.ErrTelefoneEmUso), errors.Is(err, aplicacao.ErrCPFEmUso), errors.Is(err, aplicacao.ErrCNPJEmUso),
		errors.Is(err, aplicacao.ErrJaVinculado), errors.Is(err, empresa.ErrInativa), errors.Is(err, empresa.ErrVinculoEncerrado):
		return http.StatusConflict
	case errors.Is(err, aplicacao.ErrNaoEncontrado):
		return http.StatusNotFound
	case errors.Is(err, corrida.ErrTransicaoInvalida), errors.Is(err, corrida.ErrNaoOfertada),
		errors.Is(err, aplicacao.ErrSemPix), errors.Is(err, aplicacao.ErrSemChavePix),
		errors.Is(err, aplicacao.ErrSemMotorista):
		return http.StatusConflict
	case errors.Is(err, aplicacao.ErrCartaoRecusado), errors.Is(err, carteira.ErrSaldoInsuficiente):
		return http.StatusPaymentRequired
	case errors.Is(err, motorista.ErrBloqueado), errors.Is(err, motorista.ErrNaoAprovado), errors.Is(err, empresa.ErrSemVinculo):
		return http.StatusForbidden
	}
	return http.StatusBadRequest
}

// lerJSON decodifica o corpo; em caso de erro já responde 400.
// Recusa corpo maior que 64 KB, campos que a rota não conhece e qualquer
// coisa depois do JSON.
func lerJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limiteCorpo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		responder(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido"})
		return false
	}
	return true
}

// centavosDaQuery lê ?valor= em centavos; ausente vale 0.
func centavosDaQuery(r *http.Request) (int64, error) {
	v := r.URL.Query().Get("valor")
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, errors.New("valor deve ser um número inteiro de centavos")
	}
	return n, nil
}
