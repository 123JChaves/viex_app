package aplicacao_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/adaptadores/gateway"
	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

// avisar manda ao caso de uso um webhook assinado como o gateway simulado faria.
func avisar(teste *testing.T, casos aplicacao.Casos, corpo string) error {
	teste.Helper()
	assinatura := gateway.NovoSimulado(segredoWebhook).Assinatura([]byte(corpo))
	return casos.Pagamentos.ProcessarWebhook(ctx, "simulado", map[string]string{gateway.CabecalhoAssinatura: assinatura}, []byte(corpo))
}

func tiposDosEventos(eventos []financeiro.Evento) []financeiro.TipoEvento {
	tipos := []financeiro.TipoEvento{}
	for _, evento := range eventos {
		tipos = append(tipos, evento.Tipo)
	}
	return tipos
}

func TestPixConfirmadoPeloWebhookViraUmEventoSo(teste *testing.T) {
	casos, eventos := novosCasosComEventos(teste)
	cobranca, copiaECola, err := casos.Pagamentos.Cobrar(ctx, aplicacao.PedidoCobranca{
		Finalidade: financeiro.Corrida, Referencia: "corrida-1", PagadorID: "p1", Metodo: financeiro.Pix, Valor: 2500,
	})
	exigir(teste, err)
	if cobranca.Status != financeiro.Pendente || copiaECola == "" {
		teste.Fatalf("Pix deveria ficar pendente com copia e cola: %+v %q", cobranca, copiaECola)
	}
	corpo := fmt.Sprintf(`{"tipo":"cobranca","id":%q,"status":"aprovada"}`, cobranca.ProvedorID)
	exigir(teste, avisar(teste, casos, corpo))
	exigir(teste, avisar(teste, casos, corpo)) // provedor reenviou: nada muda
	lista, err := casos.Pagamentos.CobrancasDe(ctx, "corrida-1")
	exigir(teste, err)
	if len(lista) != 1 || lista[0].Status != financeiro.Aprovada {
		teste.Fatalf("cobrança deveria estar aprovada: %+v", lista)
	}
	tipos := tiposDosEventos(eventos.Publicados())
	if len(tipos) != 1 || tipos[0] != financeiro.PagamentoConfirmado {
		teste.Fatalf("esperava um único pagamento.confirmado, veio %v", tipos)
	}
	if evento := eventos.Publicados()[0]; evento.Referencia != "corrida-1" || evento.Valor != 2500 {
		teste.Fatalf("evento sem os dados da cobrança: %+v", evento)
	}
}

func TestWebhookComAssinaturaErradaEhRecusado(teste *testing.T) {
	casos := novosCasos(teste)
	err := casos.Pagamentos.ProcessarWebhook(ctx, "simulado", map[string]string{gateway.CabecalhoAssinatura: "00"}, []byte(`{"tipo":"cobranca","id":"x","status":"aprovada"}`))
	if !errors.Is(err, aplicacao.ErrWebhookInvalido) {
		teste.Fatalf("esperava ErrWebhookInvalido, veio %v", err)
	}
	if err := avisar(teste, casos, `{"tipo":"cobranca","id":"desconhecida","status":"aprovada"}`); err != nil {
		teste.Fatalf("aviso de cobrança desconhecida deve ser ignorado: %v", err)
	}
	if err := casos.Pagamentos.ProcessarWebhook(ctx, "outro", nil, nil); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		teste.Fatalf("provedor desconhecido deveria dar ErrNaoEncontrado, veio %v", err)
	}
}

func TestSplitExigeMotoristaCadastradoComoRecebedor(teste *testing.T) {
	casos, eventos := novosCasosComEventos(teste)
	motoristaID := motoristaOnline(teste, casos, "Rui", categoria.Comum, centro, 0)
	pedido := aplicacao.PedidoCobranca{
		Finalidade: financeiro.Corrida, Referencia: "corrida-2", PagadorID: "p1", Metodo: financeiro.Cartao,
		TokenCartao: "tok_teste_1", Valor: 3000, MotoristaID: motoristaID, ParteMotorista: 2400,
	}
	if _, _, err := casos.Pagamentos.Cobrar(ctx, pedido); !errors.Is(err, aplicacao.ErrRecebedorInativo) {
		teste.Fatalf("sem recebedor deveria dar ErrRecebedorInativo, veio %v", err)
	}
	if _, err := casos.Pagamentos.CadastrarRecebedor(ctx, motoristaID); !errors.Is(err, aplicacao.ErrDadosRecebedor) {
		teste.Fatalf("sem chave Pix deveria dar ErrDadosRecebedor, veio %v", err)
	}
	_, err := casos.Motoristas.DefinirChavePix(ctx, motoristaID, "rui@exemplo.com")
	exigir(teste, err)
	recebedor, err := casos.Pagamentos.CadastrarRecebedor(ctx, motoristaID)
	exigir(teste, err)
	if recebedor.Status != financeiro.RecebedorAtivo || recebedor.ProvedorID == "" {
		teste.Fatalf("recebedor deveria estar ativo: %+v", recebedor)
	}
	cobranca, _, err := casos.Pagamentos.Cobrar(ctx, pedido)
	exigir(teste, err)
	if cobranca.Status != financeiro.Aprovada || len(cobranca.Divisao) != 2 ||
		cobranca.Divisao[0] != (financeiro.Parte{RecebedorID: motoristaID, Valor: 2400}) ||
		cobranca.Divisao[1] != (financeiro.Parte{RecebedorID: financeiro.RecebedorVIEX, Valor: 600}) {
		teste.Fatalf("split errado: %+v", cobranca)
	}
	tipos := tiposDosEventos(eventos.Publicados())
	if len(tipos) != 2 || tipos[0] != financeiro.RecebedorAtivado || tipos[1] != financeiro.PagamentoConfirmado {
		teste.Fatalf("eventos inesperados: %v", tipos)
	}
	// O provedor avisa que bloqueou a conta do motorista.
	exigir(teste, avisar(teste, casos, fmt.Sprintf(`{"tipo":"recebedor","id":%q,"status":"recusado"}`, recebedor.ProvedorID)))
	if _, _, err := casos.Pagamentos.Cobrar(ctx, pedido); !errors.Is(err, aplicacao.ErrRecebedorInativo) {
		teste.Fatalf("recebedor recusado não pode receber split, veio %v", err)
	}
}

func TestEstornoParcialDepoisTotal(teste *testing.T) {
	casos, eventos := novosCasosComEventos(teste)
	cobranca, _, err := casos.Pagamentos.Cobrar(ctx, aplicacao.PedidoCobranca{
		Finalidade: financeiro.Recarga, Referencia: "recarga-1", PagadorID: "p1", Metodo: financeiro.Cartao, TokenCartao: "tok_teste_1", Valor: 5000,
	})
	exigir(teste, err)
	cobranca, err = casos.Pagamentos.Estornar(ctx, cobranca.ID, 2000)
	exigir(teste, err)
	if cobranca.Status != financeiro.EstornadaParcial || cobranca.Estornado != 2000 {
		teste.Fatalf("estorno parcial errado: %+v", cobranca)
	}
	if _, err := casos.Pagamentos.Estornar(ctx, cobranca.ID, 3001); !errors.Is(err, financeiro.ErrEstornoInvalido) {
		teste.Fatalf("estornar mais que o pago deveria falhar, veio %v", err)
	}
	cobranca, err = casos.Pagamentos.Estornar(ctx, cobranca.ID, 3000)
	exigir(teste, err)
	if cobranca.Status != financeiro.Estornada || cobranca.Estornado != 5000 {
		teste.Fatalf("estorno total errado: %+v", cobranca)
	}
	// O webhook do mesmo estorno chega depois: não repete o evento.
	exigir(teste, avisar(teste, casos, fmt.Sprintf(`{"tipo":"cobranca","id":%q,"status":"estornada","totalEstornado":5000}`, cobranca.ProvedorID)))
	tipos := tiposDosEventos(eventos.Publicados())
	esperado := []financeiro.TipoEvento{financeiro.PagamentoConfirmado, financeiro.PagamentoEstornado, financeiro.PagamentoEstornado}
	if fmt.Sprint(tipos) != fmt.Sprint(esperado) {
		teste.Fatalf("eventos: esperava %v, veio %v", esperado, tipos)
	}
	if valor := eventos.Publicados()[2].Valor; valor != 3000 {
		teste.Fatalf("o segundo estorno deveria valer 3000, veio %d", valor)
	}
}

func TestRecargaRecusadaFicaNoRegistro(teste *testing.T) {
	casos := novosCasos(teste)
	passageiro := "p9"
	cartao, err := casos.Passageiros.AdicionarCartao(ctx, passageiro, "tok_teste_recusado", "visa", "0002")
	exigir(teste, err)
	if _, err := casos.Passageiros.Recarregar(ctx, passageiro, cartao.ID, 5000); !errors.Is(err, aplicacao.ErrCartaoRecusado) {
		teste.Fatalf("esperava ErrCartaoRecusado, veio %v", err)
	}
	if saldo := saldoDoPassageiro(teste, casos, passageiro); saldo != 0 {
		teste.Fatalf("recarga recusada não pode dar saldo, veio %d", saldo)
	}
}
