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

func (servidor *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	// Públicas
	mux.HandleFunc("GET /health", func(resposta http.ResponseWriter, _ *http.Request) {
		responder(resposta, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/categorias", servidor.categorias)
	mux.HandleFunc("POST /v1/corridas/estimativa", servidor.estimar)
	mux.HandleFunc("GET /v1/recarga/simular", servidor.simularRecarga)

	// Cadastro e login
	mux.HandleFunc("POST /v1/acesso/passageiro", servidor.cadastrarPassageiro)
	mux.HandleFunc("POST /v1/acesso/motorista", servidor.cadastrarMotorista)
	mux.HandleFunc("POST /v1/acesso/entrar", servidor.entrar)
	mux.HandleFunc("POST /v1/acesso/admin", servidor.cadastrarAdmin)
	mux.HandleFunc("GET /v1/acesso/eu", servidor.exigir(servidor.eu, papelPassageiro, papelMotorista, papelAdmin))

	// Corridas
	mux.HandleFunc("POST /v1/corridas", servidor.exigir(servidor.solicitar, papelPassageiro))
	mux.HandleFunc("GET /v1/enderecos/sugestoes", servidor.exigir(servidor.sugestoesDeEndereco, papelPassageiro, papelMotorista))
	mux.HandleFunc("GET /v1/enderecos/detalhe", servidor.exigir(servidor.detalheDoEndereco, papelPassageiro, papelMotorista))
	mux.HandleFunc("GET /v1/enderecos/do-ponto", servidor.exigir(servidor.enderecoDoPonto, papelPassageiro, papelMotorista))
	mux.HandleFunc("GET /v1/corridas/{id}", servidor.daCorrida(servidor.corrida, papelPassageiro, papelMotorista, papelAdmin))
	mux.HandleFunc("POST /v1/corridas/{id}/aceitar", servidor.exigir(servidor.acaoDoMotorista(servidor.casos.Corridas.Aceitar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/rejeitar", servidor.exigir(servidor.acaoDoMotorista(servidor.casos.Corridas.Rejeitar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/cancelar-motorista", servidor.exigir(servidor.acaoDoMotorista(servidor.casos.Corridas.CancelarPeloMotorista), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/iniciar", servidor.exigir(servidor.acaoDoMotorista(servidor.casos.Corridas.Iniciar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/assumir", servidor.exigir(servidor.acaoDoMotorista(servidor.casos.Corridas.AssumirPendente), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/finalizar", servidor.exigir(servidor.acaoDoMotorista(servidor.casos.Corridas.Finalizar), papelMotorista))
	mux.HandleFunc("POST /v1/corridas/{id}/cancelar", servidor.daCorrida(servidor.cancelarPeloPassageiro, papelPassageiro))
	mux.HandleFunc("POST /v1/corridas/{id}/pagar-em-dinheiro", servidor.daCorrida(servidor.pagarEmDinheiro, papelPassageiro))
	mux.HandleFunc("POST /v1/corridas/{id}/avaliar", servidor.daCorrida(servidor.avaliar, papelPassageiro))
	mux.HandleFunc("GET /v1/corridas/{id}/motorista/posicao", servidor.daCorrida(servidor.posicaoDoMotorista, papelPassageiro, papelAdmin))
	mux.HandleFunc("GET /v1/corridas/{id}/pix", servidor.daCorrida(servidor.pixDaCorrida, papelPassageiro, papelMotorista))

	// Motoristas: cada um só vê e mexe nos próprios dados
	mux.HandleFunc("GET /v1/motoristas/{id}", servidor.doDono(servidor.motorista, papelMotorista, true))
	mux.HandleFunc("GET /v1/motoristas/{id}/metas", servidor.doDono(servidor.metas, papelMotorista, false))
	mux.HandleFunc("GET /v1/motoristas/{id}/corrida", servidor.doDono(servidor.corridaDoMotorista, papelMotorista, false))
	mux.HandleFunc("GET /v1/motoristas/{id}/pendencias", servidor.doDono(servidor.pendenciasDoMotorista, papelMotorista, false))
	mux.HandleFunc("POST /v1/motoristas/{id}/corridas", servidor.doDono(servidor.abrirNaRua, papelMotorista, false))
	mux.HandleFunc("GET /v1/motoristas/{id}/carteira", servidor.doDono(servidor.carteiraDoMotorista, papelMotorista, true))
	mux.HandleFunc("POST /v1/motoristas/{id}/carteira/recarga", servidor.doDono(servidor.recarregarCreditos, papelMotorista, false))
	mux.HandleFunc("POST /v1/motoristas/{id}/online", servidor.doDono(servidor.definirOnline, papelMotorista, false))
	mux.HandleFunc("POST /v1/motoristas/{id}/localizacao", servidor.doDono(servidor.atualizarLocalizacao, papelMotorista, false))
	mux.HandleFunc("POST /v1/motoristas/{id}/pix", servidor.doDono(servidor.definirChavePix, papelMotorista, false))
	mux.HandleFunc("PUT /v1/motoristas/{id}/cadastro", servidor.doDono(servidor.atualizarCadastro, papelMotorista, false))
	mux.HandleFunc("GET /v1/motoristas/{id}/foto-perfil", servidor.doDono(servidor.fotoDePerfil, papelMotorista, true))
	mux.HandleFunc("PUT /v1/motoristas/{id}/documentos/{foto}", servidor.doDono(servidor.enviarFoto, papelMotorista, false))

	// Passageiros
	mux.HandleFunc("GET /v1/passageiros/{id}", servidor.doDono(servidor.passageiro, papelPassageiro, true))
	mux.HandleFunc("POST /v1/passageiros/{id}/cartoes", servidor.doDono(servidor.adicionarCartao, papelPassageiro, false))
	mux.HandleFunc("POST /v1/passageiros/{id}/recarga", servidor.doDono(servidor.recarregarSaldo, papelPassageiro, false))

	// Administração
	mux.HandleFunc("GET /v1/admin/resumo", servidor.exigir(servidor.resumo, papelAdmin))
	mux.HandleFunc("GET /v1/admin/motoristas", servidor.exigir(servidor.listarMotoristas, papelAdmin))
	mux.HandleFunc("POST /v1/admin/motoristas/{id}/aprovar", servidor.exigir(servidor.acaoDoAdmin(servidor.casos.Admin.Aprovar), papelAdmin))
	mux.HandleFunc("GET /v1/admin/motoristas/{id}/documentos/{foto}", servidor.exigir(servidor.fotoDoMotorista, papelAdmin))
	mux.HandleFunc("POST /v1/admin/motoristas/{id}/suspender", servidor.exigir(servidor.acaoDoAdmin(servidor.casos.Admin.Suspender), papelAdmin))
	mux.HandleFunc("GET /v1/admin/corridas", servidor.exigir(servidor.listarCorridas, papelAdmin))
	mux.HandleFunc("GET /v1/admin/tarifas", servidor.exigir(servidor.tarifas, papelAdmin))
	mux.HandleFunc("PUT /v1/admin/tarifas/{chave}", servidor.exigir(servidor.definirTarifa, papelAdmin))
	mux.HandleFunc("GET /v1/admin/cobrancas", servidor.exigir(servidor.cobrancas, papelAdmin))
	mux.HandleFunc("GET /v1/admin/cobrancas/{id}", servidor.exigir(servidor.cobranca, papelAdmin))
	mux.HandleFunc("POST /v1/admin/cobrancas/{id}/estornar", servidor.exigir(servidor.estornarCobranca, papelAdmin))
	mux.HandleFunc("POST /v1/admin/motoristas/{id}/recebedor", servidor.exigir(servidor.cadastrarRecebedor, papelAdmin))

	// Avisos do provedor de pagamento (sem login: vale a assinatura).
	mux.HandleFunc("POST /v1/pagamentos/webhook/{provedor}", servidor.webhookDePagamento)

	// Empresas clientes e os funcionários delas
	mux.HandleFunc("GET /v1/admin/empresas", servidor.exigir(servidor.listarEmpresas, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas", servidor.exigir(servidor.cadastrarEmpresa, papelAdmin))
	mux.HandleFunc("GET /v1/admin/empresas/corridas", servidor.exigir(servidor.resumoEmpresas, papelAdmin))
	mux.HandleFunc("GET /v1/admin/empresas/{id}/corridas", servidor.exigir(servidor.relatorioDaEmpresa, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/ativar", servidor.exigir(servidor.acaoNaEmpresa(servidor.casos.Admin.AtivarEmpresa), papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/desativar", servidor.exigir(servidor.acaoNaEmpresa(servidor.casos.Admin.DesativarEmpresa), papelAdmin))
	mux.HandleFunc("GET /v1/admin/empresas/{id}/funcionarios", servidor.exigir(servidor.listarFuncionarios, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/funcionarios", servidor.exigir(servidor.cadastrarFuncionario, papelAdmin))
	mux.HandleFunc("POST /v1/admin/empresas/{id}/funcionarios/vincular", servidor.exigir(servidor.vincularFuncionario, papelAdmin))
	mux.HandleFunc("POST /v1/admin/vinculos/{id}/encerrar", servidor.exigir(servidor.desligarFuncionario, papelAdmin))
	return cabecalhosSeguranca(cors(mux))
}

// cabecalhosSeguranca diz ao navegador para nunca executar nem embutir o que
// a API devolve: ela só fala JSON. Mesmo que um texto com <script> chegasse
// numa resposta, o navegador não rodaria.
func cabecalhosSeguranca(api http.Handler) http.Handler {
	return http.HandlerFunc(func(resposta http.ResponseWriter, requisicao *http.Request) {
		cabecalho := resposta.Header()
		cabecalho.Set("X-Content-Type-Options", "nosniff")
		cabecalho.Set("X-Frame-Options", "DENY")
		cabecalho.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		cabecalho.Set("Referrer-Policy", "no-referrer")
		cabecalho.Set("Cache-Control", "no-store")
		api.ServeHTTP(resposta, requisicao)
	})
}

// cors libera os apps em modo web durante o desenvolvimento.
func cors(api http.Handler) http.Handler {
	return http.HandlerFunc(func(resposta http.ResponseWriter, requisicao *http.Request) {
		resposta.Header().Set("Access-Control-Allow-Origin", "*")
		resposta.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, ngrok-skip-browser-warning")
		resposta.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		if requisicao.Method == http.MethodOptions {
			resposta.WriteHeader(http.StatusNoContent)
			return
		}
		api.ServeHTTP(resposta, requisicao)
	})
}
