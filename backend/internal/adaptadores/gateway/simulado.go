// Package gateway tem os adaptadores de provedor de pagamento (porta
// aplicacao.GatewayPagamento). Por enquanto só o Simulado, para desenvolver e
// testar sem escolher provedor; Mercado Pago, Stripe etc. entram aqui como
// outros arquivos, sem mudar o resto do VIEX (docs/adr/0008).
package gateway

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

// CabecalhoAssinatura leva o HMAC-SHA256 (hex) do corpo do webhook simulado.
const CabecalhoAssinatura = "x-viex-assinatura"

// Simulado finge ser um provedor. Cartão: tokens que começam com "tok_teste"
// passam e "tok_teste_recusado" é recusado. Pix: fica pendente até chegar o
// webhook. Nunca usar em produção.
type Simulado struct {
	segredo []byte
	mutex   sync.Mutex
	pagos   map[string]int64 // provedorID -> valor ainda estornável
}

// NovoSimulado recebe o segredo que assina os webhooks de teste.
func NovoSimulado(segredo string) *Simulado {
	return &Simulado{segredo: []byte(segredo), pagos: map[string]int64{}}
}

func (*Simulado) Provedor() string { return "simulado" }

func (simulado *Simulado) Cobrar(_ context.Context, pedido aplicacao.PedidoAoProvedor) (aplicacao.RespostaDoProvedor, error) {
	id := "sim_" + aleatorio()
	switch pedido.Metodo {
	case financeiro.Pix:
		simulado.guardar(id, pedido.Valor)
		return aplicacao.RespostaDoProvedor{ProvedorID: id, Status: financeiro.Pendente, PixCopiaECola: "PIX-SIMULADO-" + id}, nil
	case financeiro.Cartao:
		if !strings.HasPrefix(pedido.TokenCartao, "tok_teste") {
			return aplicacao.RespostaDoProvedor{}, aplicacao.ErrTokenInvalido
		}
		if pedido.TokenCartao == "tok_teste_recusado" {
			return aplicacao.RespostaDoProvedor{ProvedorID: id, Status: financeiro.Recusada, Motivo: "recusado pelo emissor (simulado)"}, nil
		}
		simulado.guardar(id, pedido.Valor)
		return aplicacao.RespostaDoProvedor{ProvedorID: id, Status: financeiro.Aprovada}, nil
	}
	return aplicacao.RespostaDoProvedor{}, aplicacao.ErrValorInvalido
}

func (simulado *Simulado) guardar(id string, valor int64) {
	simulado.mutex.Lock()
	defer simulado.mutex.Unlock()
	simulado.pagos[id] = valor
}

func (simulado *Simulado) Estornar(_ context.Context, provedorID string, valor int64) error {
	simulado.mutex.Lock()
	defer simulado.mutex.Unlock()
	if restante, ok := simulado.pagos[provedorID]; ok {
		if valor > restante {
			return financeiro.ErrEstornoInvalido
		}
		simulado.pagos[provedorID] = restante - valor
	}
	// Id desconhecido (a API reiniciou e o simulado esqueceu): aceita.
	return nil
}

func (*Simulado) CadastrarRecebedor(_ context.Context, dados aplicacao.DadosRecebedor) (string, financeiro.StatusRecebedor, error) {
	if dados.CPF == "" || dados.ChavePix == "" {
		return "", financeiro.RecebedorRecusado, aplicacao.ErrDadosRecebedor
	}
	return "rec_" + aleatorio(), financeiro.RecebedorAtivo, nil
}

// avisoSimulado é o formato do webhook de teste:
// {"tipo":"cobranca","id":"sim_...","status":"aprovada"}
// {"tipo":"cobranca","id":"sim_...","status":"estornada","totalEstornado":500}
// {"tipo":"recebedor","id":"rec_...","status":"ativo"}
type avisoSimulado struct {
	Tipo           string `json:"tipo"`
	ID             string `json:"id"`
	Status         string `json:"status"`
	TotalEstornado int64  `json:"totalEstornado"`
	Motivo         string `json:"motivo"`
}

func (simulado *Simulado) LerWebhook(cabecalhos map[string]string, corpo []byte) ([]aplicacao.AvisoDoProvedor, error) {
	recebida, err := hex.DecodeString(cabecalhos[CabecalhoAssinatura])
	if err != nil || !hmac.Equal(recebida, simulado.assinar(corpo)) {
		return nil, aplicacao.ErrWebhookInvalido
	}
	var aviso avisoSimulado
	if err := json.Unmarshal(corpo, &aviso); err != nil || aviso.ID == "" {
		return nil, aplicacao.ErrWebhookInvalido
	}
	if aviso.Tipo == "recebedor" {
		return []aplicacao.AvisoDoProvedor{{Recebedor: true, ProvedorID: aviso.ID, StatusRecebedor: financeiro.StatusRecebedor(aviso.Status)}}, nil
	}
	return []aplicacao.AvisoDoProvedor{{ProvedorID: aviso.ID, Status: financeiro.Status(aviso.Status), TotalEstornado: aviso.TotalEstornado, Motivo: aviso.Motivo}}, nil
}

// Assinatura devolve o valor do cabeçalho x-viex-assinatura para um corpo
// (para testes e para simular webhooks no desenvolvimento).
func (simulado *Simulado) Assinatura(corpo []byte) string {
	return hex.EncodeToString(simulado.assinar(corpo))
}

func (simulado *Simulado) assinar(corpo []byte) []byte {
	mac := hmac.New(sha256.New, simulado.segredo)
	mac.Write(corpo)
	return mac.Sum(nil)
}

func aleatorio() string {
	conteudo := make([]byte, 6)
	_, _ = rand.Read(conteudo)
	return hex.EncodeToString(conteudo)
}
