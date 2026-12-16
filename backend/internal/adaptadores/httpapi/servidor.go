// Package httpapi é o adaptador REST/JSON dos casos de uso para os apps.
//
// Todas as rotas, menos as públicas (saúde, categorias, estimativa, simular
// recarga, cadastro e login), exigem o token de acesso no cabeçalho
// "Authorization: Bearer <token>", com o papel certo.
package httpapi

import (
	"net/http"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

type Servidor struct {
	casos      aplicacao.Casos
	tentativas *limiteTentativas
}

func NovoServidor(casos aplicacao.Casos) *Servidor {
	return &Servidor{casos: casos, tentativas: novoLimite()}
}

const (
	papelPassageiro = conta.Passageiro
	papelMotorista  = conta.Motorista
	papelAdmin      = conta.Admin
)

func (s *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	// Públicas
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { responder(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /v1/categorias", s.categorias)
	mux.HandleFunc("POST /v1/corridas/estimativa", s.estimar)
	mux.HandleFunc("GET /v1/recarga/simular", s.simularRecarga)

	// Cadastro e login
	mux.HandleFunc("POST /v1/acesso/passageiro", s.cadastrarPassageiro)
	mux.HandleFunc("POST /v1/acesso/motorista", s.cadastrarMotorista)
	mux.HandleFunc("POST /v1/acesso/entrar", s.entrar)
	mux.HandleFunc("POST /v1/acesso/admin", s.cadastrarAdmin)
	mux.HandleFunc("GET /v1/acesso/eu", s.exigir(s.eu, papelPassageiro, papelMotorista, papelAdmin))

	// Corridas
	mux.HandleFunc("POST /v1/corridas", s.exigir(s.solicitar, papelPassageiro))
	mux.HandleFunc("GET /v1/corridas/{id}", s.daCorrida(s.corrida, papelPassageiro, papelMotorista, papelAdmin))
	mux.HandleFunc("POST /v1/corridas/{id}/aceitar", s.exigir(s.acaoDoMotorista(s.casos.Corridas.Aceitar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/rejeitar", s.exigir(s.acaoDoMotorista(s.casos.Corridas.Rejeitar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/cancelar-motorista", s.exigir(s.acaoDoMotorista(s.casos.Corridas.CancelarPeloMotorista), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/iniciar", s.exigir(s.acaoDoMotorista(s.casos.Corridas.Iniciar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/finalizar", s.exigir(s.acaoDoMotorista(s.casos.Corridas.Finalizar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/cancelar", s.daCorrida(s.cancelarPeloPassageiro, papelPassageiro))
	mux.HandleFunc("POST /v1/corridas/{id}/avaliar", s.daCorrida(s.avaliar, papelPassageiro))
	mux.HandleFunc("GET /v1/corridas/{id}/pix", s.daCorrida(s.pixDaCorrida, papelPassageiro, papelMotorista))

	// Motoristas: cada um só vê e mexe nos próprios dados
	mux.HandleFunc("GET /v1/motoristas/{id}", s.doDono(s.motorista, papelMotorista, true))
	mux.HandleFunc("GET /v1/motoristas/{id}/metas", s.doDono(s.metas, papelMotorista, false))
	mux.HandleFunc("GET /v1/motoristas/{id}/corrida", s.doDono(s.corridaDoMotorista, papelMotorista, false))
	mux.HandleFunc("GET /v1/motoristas/{id}/carteira", s.doDono(s.carteiraDoMotorista, papelMotorista, true))
	mux.HandleFunc("POST /v1/motoristas/{id}/carteira/recarga", s.doDono(s.recarregarCreditos, papelMotorista, false))
	mux.HandleFunc("POST /v1/motoristas/{id}/online", s.doDono(s.definirOnline, papelMotorista, false))
	mux.HandleFunc("POST /v1/motoristas/{id}/localizacao", s.doDono(s.atualizarLocalizacao, papelMotorista, false))
	mux.HandleFunc("POST /v1/motoristas/{id}/pix", s.doDono(s.definirChavePix, papelMotorista, false))

	// Passageiros
	mux.HandleFunc("GET /v1/passageiros/{id}", s.doDono(s.passageiro, papelPassageiro, true))
	mux.HandleFunc("POST /v1/passageiros/{id}/cartoes", s.doDono(s.adicionarCartao, papelPassageiro, false))
	mux.HandleFunc("POST /v1/passageiros/{id}/recarga", s.doDono(s.recarregarSaldo, papelPassageiro, false))

	// Administração
	mux.HandleFunc("GET /v1/admin/resumo", s.exigir(s.resumo, papelAdmin))
	mux.HandleFunc("GET /v1/admin/motoristas", s.exigir(s.listarMotoristas, papelAdmin))
	mux.HandleFunc("POST /v1/admin/motoristas/{id}/aprovar", s.exigir(s.acaoDoAdmin(s.casos.Admin.Aprovar), papelAdmin))
	mux.HandleFunc("POST /v1/admin/motoristas/{id}/suspender", s.exigir(s.acaoDoAdmin(s.casos.Admin.Suspender), papelAdmin))
	mux.HandleFunc("GET /v1/admin/corridas", s.exigir(s.listarCorridas, papelAdmin))
	mux.HandleFunc("GET /v1/admin/tarifas", s.exigir(s.tarifas, papelAdmin))

	// Empresas clientes e os funcionários delas
	mux.HandleFunc("GET /v1/admin/empresas", s.exigir(s.listarEmpresas, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas", s.exigir(s.cadastrarEmpresa, papelAdmin))
	mux.HandleFunc("GET /v1/admin/empresas/corridas", s.exigir(s.resumoEmpresas, papelAdmin))
	mux.HandleFunc("GET /v1/admin/empresas/{id}/corridas", s.exigir(s.relatorioDaEmpresa, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/ativar", s.exigir(s.acaoNaEmpresa(s.casos.Admin.AtivarEmpresa), papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/desativar", s.exigir(s.acaoNaEmpresa(s.casos.Admin.DesativarEmpresa), papelAdmin))
	mux.HandleFunc("GET /v1/admin/empresas/{id}/funcionarios", s.exigir(s.listarFuncionarios, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/funcionarios", s.exigir(s.cadastrarFuncionario, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/funcionarios/vincular", s.exigir(s.vincularFuncionario, papelAdmin))
	mux.HandleFunc("POST /v1/admin/vinculos/{id}/encerrar", s.exigir(s.desligarFuncionario, papelAdmin))
	return cabecalhosSeguranca(cors(mux))
}

// cabecalhosSeguranca diz ao navegador para nunca executar nem embutir o que
// a API devolve: ela só fala JSON. Mesmo que um texto com <script> chegasse
// numa resposta, o navegador não rodaria.
func cabecalhosSeguranca(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := w.Header()
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

// cors libera os apps em modo web durante o desenvolvimento.
func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, ngrok-skip-browser-warning")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}
