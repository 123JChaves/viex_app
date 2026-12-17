package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/adaptadores/gateway"
)

func TestPagamentosPeloPainelEWebhook(teste *testing.T) {
	api := novoHandler(teste)
	adm := entrar(teste, api, "admin", telAdmin, senhaAdmin).Token
	passageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Lia", "telefone": "44955554444", "cpf": "52998224725", "senha": "abcdef"})
	var cartao map[string]string
	chamar(teste, api, passageiro.Token, "POST", "/v1/passageiros/"+passageiro.ID+"/cartoes", map[string]string{"token": "tok_teste_1", "bandeira": "visa", "final": "4242"}, &cartao)
	var rec recargaDTO
	if codigo := chamar(teste, api, passageiro.Token, "POST", "/v1/passageiros/"+passageiro.ID+"/recarga", map[string]any{"cartaoId": cartao["id"], "valor": 5000}, &rec); codigo != 200 || rec.CobrancaID == "" {
		teste.Fatalf("recarga: %d %+v", codigo, rec)
	}

	// O registro financeiro guarda a cobrança; só o admin vê e estorna.
	var cobranca cobrancaDTO
	if codigo := chamar(teste, api, adm, "GET", "/v1/admin/cobrancas/"+rec.CobrancaID, nil, &cobranca); codigo != 200 || cobranca.Status != "aprovada" || cobranca.Valor != 5000 {
		teste.Fatalf("cobrança: %d %+v", codigo, cobranca)
	}
	if codigo := chamar(teste, api, passageiro.Token, "GET", "/v1/admin/cobrancas/"+rec.CobrancaID, nil, nil); codigo != 403 {
		teste.Fatalf("passageiro não pode ver o registro financeiro, deu %d", codigo)
	}
	var lista []cobrancaDTO
	if codigo := chamar(teste, api, adm, "GET", "/v1/admin/cobrancas?referencia="+cobranca.Referencia, nil, &lista); codigo != 200 || len(lista) != 1 {
		teste.Fatalf("lista por referência: %d %+v", codigo, lista)
	}
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/cobrancas/"+rec.CobrancaID+"/estornar", map[string]int64{"valor": 1000}, &cobranca); codigo != 200 || cobranca.Status != "estornada_parcial" || cobranca.Estornado != 1000 {
		teste.Fatalf("estorno: %d %+v", codigo, cobranca)
	}
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/cobrancas/"+rec.CobrancaID+"/estornar", map[string]int64{"valor": 9000}, nil); codigo != 400 {
		teste.Fatalf("estorno maior que o pago deveria dar 400, deu %d", codigo)
	}

	// Webhook: sem assinatura certa, 401; com ela, 204.
	corpo := `{"tipo":"cobranca","id":"desconhecida","status":"aprovada"}`
	avisar := func(assinatura string) int {
		req := httptest.NewRequest("POST", "/v1/pagamentos/webhook/simulado", strings.NewReader(corpo))
		req.Header.Set("X-Viex-Assinatura", assinatura)
		resposta := httptest.NewRecorder()
		api.ServeHTTP(resposta, req)
		return resposta.Code
	}
	if codigo := avisar("abc"); codigo != 401 {
		teste.Fatalf("assinatura errada deveria dar 401, deu %d", codigo)
	}
	if codigo := avisar(gateway.NovoSimulado(segredoWebhook).Assinatura([]byte(corpo))); codigo != 204 {
		teste.Fatalf("webhook assinado deveria dar 204, deu %d", codigo)
	}

	// Recebedor: sem chave Pix o motorista não pode ser cadastrado no provedor.
	motorista := cadastrar(teste, api, "motorista", map[string]string{"nome": "Bia", "telefone": "44944443333", "senha": "abcdef", "categoria": "comum"})
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/motoristas/"+motorista.ID+"/recebedor", nil, nil); codigo != 409 {
		teste.Fatalf("recebedor sem dados deveria dar 409, deu %d", codigo)
	}
}
