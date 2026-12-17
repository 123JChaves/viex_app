package aplicacao

import (
	"context"
	"errors"

	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

// CasosPagamentos fala com o provedor de pagamento só pela porta
// GatewayPagamento e guarda tudo no registro financeiro do VIEX. Trocar de
// provedor é trocar o adaptador (docs/adr/0008).
type CasosPagamentos struct{ dependencias Dependencias }

// PedidoCobranca é o que um caso de uso (recarga, corrida) quer cobrar.
type PedidoCobranca struct {
	Finalidade  financeiro.Finalidade
	Referencia  string
	PagadorID   string
	Metodo      financeiro.Metodo
	Valor       int64
	TokenCartao string
	Descricao   string
	// Split: quanto vai para o motorista; o resto fica com o VIEX.
	MotoristaID    string
	ParteMotorista int64
}

// Cobrar registra a cobrança, pede ao provedor e guarda a resposta. Cartão
// recusado devolve ErrCartaoRecusado (e a cobrança fica registrada como recusada).
// No Pix a cobrança volta pendente, com o copia e cola; a confirmação chega pelo webhook.
func (casos *CasosPagamentos) Cobrar(ctx context.Context, pedido PedidoCobranca) (cobranca financeiro.Cobranca, pixCopiaECola string, err error) {
	dependencias := casos.dependencias
	agora := dependencias.Relogio.Agora()
	divisao, noProvedor, err := casos.divisao(ctx, pedido)
	if err != nil {
		return cobranca, "", err
	}
	cobranca, err = financeiro.Nova(dependencias.IDs.Novo(), pedido.Finalidade, pedido.Referencia, pedido.PagadorID, pedido.Metodo, pedido.Valor, divisao, agora)
	if err != nil {
		return cobranca, "", err
	}
	cobranca.Provedor = dependencias.Pagamentos.Provedor()
	if err := dependencias.Financeiro.SalvarCobranca(ctx, cobranca); err != nil {
		return cobranca, "", err
	}
	resposta, err := dependencias.Pagamentos.Cobrar(ctx, PedidoAoProvedor{
		CobrancaID: cobranca.ID, Metodo: pedido.Metodo, Valor: pedido.Valor, TokenCartao: pedido.TokenCartao, Descricao: pedido.Descricao, Divisao: noProvedor,
	})
	if err != nil {
		// Sem resposta do provedor a cobrança fica pendente; o webhook acerta depois.
		return cobranca, "", err
	}
	cobranca.ProvedorID = resposta.ProvedorID
	if err := casos.aplicar(ctx, &cobranca, resposta.Status, 0, resposta.Motivo); err != nil {
		return cobranca, "", err
	}
	if cobranca.Status == financeiro.Recusada {
		return cobranca, "", ErrCartaoRecusado
	}
	return cobranca, resposta.PixCopiaECola, nil
}

// divisao monta o split: a parte do motorista vai para a conta dele no provedor.
func (casos *CasosPagamentos) divisao(ctx context.Context, pedido PedidoCobranca) ([]financeiro.Parte, []ParteNoProvedor, error) {
	if pedido.MotoristaID == "" || pedido.ParteMotorista <= 0 {
		return nil, nil, nil
	}
	recebedor, ok, err := casos.dependencias.Financeiro.BuscarRecebedor(ctx, pedido.MotoristaID)
	if err != nil {
		return nil, nil, err
	}
	if !ok || recebedor.Status != financeiro.RecebedorAtivo || recebedor.Provedor != casos.dependencias.Pagamentos.Provedor() {
		return nil, nil, ErrRecebedorInativo
	}
	viex := pedido.Valor - pedido.ParteMotorista
	divisao := []financeiro.Parte{{RecebedorID: pedido.MotoristaID, Valor: pedido.ParteMotorista}}
	noProvedor := []ParteNoProvedor{{ContaNoProvedor: recebedor.ProvedorID, Valor: pedido.ParteMotorista}}
	if viex > 0 {
		divisao = append(divisao, financeiro.Parte{RecebedorID: financeiro.RecebedorVIEX, Valor: viex})
	}
	return divisao, noProvedor, nil
}

// aplicar muda o status, salva e publica o evento (só quando algo mudou).
func (casos *CasosPagamentos) aplicar(ctx context.Context, cobranca *financeiro.Cobranca, status financeiro.Status, totalEstornado int64, motivo string) error {
	agora := casos.dependencias.Relogio.Agora()
	var mudou bool
	var err error
	var evento financeiro.TipoEvento
	valor := cobranca.Valor
	switch status {
	case financeiro.Aprovada:
		mudou, err = cobranca.Confirmar(agora)
		evento = financeiro.PagamentoConfirmado
	case financeiro.Recusada:
		mudou, err = cobranca.Recusar(motivo, agora)
		evento = financeiro.PagamentoRecusado
	case financeiro.Estornada, financeiro.EstornadaParcial:
		antes := cobranca.Estornado
		mudou, err = cobranca.EstornoInformado(totalEstornado, agora)
		evento, valor = financeiro.PagamentoEstornado, cobranca.Estornado-antes
	case financeiro.Pendente:
		// Nada a fazer: segue esperando.
	}
	if err != nil {
		return err
	}
	if err := casos.dependencias.Financeiro.SalvarCobranca(ctx, *cobranca); err != nil {
		return err
	}
	if mudou {
		casos.publicar(ctx, financeiro.EventoDaCobranca(evento, *cobranca, valor, agora))
	}
	return nil
}

// publicar não derruba o pagamento se o Redis falhar: o registro já está no
// banco e o adaptador de eventos avisa no log.
func (casos *CasosPagamentos) publicar(ctx context.Context, evento financeiro.Evento) {
	if casos.dependencias.Eventos != nil {
		_ = casos.dependencias.Eventos.Publicar(ctx, evento)
	}
}

// Estornar devolve parte ou todo o valor pago (pedido do admin).
func (casos *CasosPagamentos) Estornar(ctx context.Context, cobrancaID string, valor int64) (cobranca financeiro.Cobranca, err error) {
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		cobranca, err = casos.estornar(ctx, cobrancaID, valor)
		return err
	})
	return cobranca, err
}

func (casos *CasosPagamentos) estornar(ctx context.Context, cobrancaID string, valor int64) (financeiro.Cobranca, error) {
	dependencias := casos.dependencias
	cobranca, err := dependencias.Financeiro.BuscarCobranca(ctx, cobrancaID)
	if err != nil {
		return cobranca, err
	}
	// Confere no domínio antes de chamar o provedor.
	teste := cobranca
	if err := teste.Estornar(valor, dependencias.Relogio.Agora()); err != nil {
		return cobranca, err
	}
	if err := dependencias.Pagamentos.Estornar(ctx, cobranca.ProvedorID, valor); err != nil {
		return cobranca, err
	}
	err = casos.aplicar(ctx, &cobranca, financeiro.Estornada, cobranca.Estornado+valor, "")
	return cobranca, err
}

// CadastrarRecebedor cadastra o motorista no provedor para receber o split.
func (casos *CasosPagamentos) CadastrarRecebedor(ctx context.Context, motoristaID string) (financeiro.Recebedor, error) {
	dependencias := casos.dependencias
	motoristaAtual, err := dependencias.Motoristas.Buscar(ctx, motoristaID)
	if err != nil {
		return financeiro.Recebedor{}, err
	}
	if motoristaAtual.Cadastro.CPF == "" || motoristaAtual.ChavePix == "" {
		return financeiro.Recebedor{}, ErrDadosRecebedor
	}
	provedorID, status, err := dependencias.Pagamentos.CadastrarRecebedor(ctx, DadosRecebedor{
		MotoristaID: motoristaID, Nome: motoristaAtual.Nome, CPF: motoristaAtual.Cadastro.CPF, ChavePix: motoristaAtual.ChavePix,
	})
	if err != nil {
		return financeiro.Recebedor{}, err
	}
	recebedor := financeiro.Recebedor{MotoristaID: motoristaID, Provedor: dependencias.Pagamentos.Provedor(), ProvedorID: provedorID, Status: financeiro.RecebedorPendente}
	return recebedor, casos.mudarRecebedor(ctx, &recebedor, status)
}

func (casos *CasosPagamentos) mudarRecebedor(ctx context.Context, recebedor *financeiro.Recebedor, status financeiro.StatusRecebedor) error {
	agora := casos.dependencias.Relogio.Agora()
	mudou := recebedor.Status != status
	recebedor.Status, recebedor.Atualizado = status, agora
	if err := casos.dependencias.Financeiro.SalvarRecebedor(ctx, *recebedor); err != nil {
		return err
	}
	if mudou && status != financeiro.RecebedorPendente {
		tipo := financeiro.RecebedorAtivado
		if status == financeiro.RecebedorRecusado {
			tipo = financeiro.RecebedorRecusou
		}
		casos.publicar(ctx, financeiro.Evento{Tipo: tipo, MotoristaID: recebedor.MotoristaID, Em: agora})
	}
	return nil
}

// ProcessarWebhook recebe o aviso do provedor, confere a assinatura e aplica
// no registro. Avisos repetidos ou de coisas que o VIEX não conhece são ignorados.
func (casos *CasosPagamentos) ProcessarWebhook(ctx context.Context, provedor string, cabecalhos map[string]string, corpo []byte) error {
	dependencias := casos.dependencias
	if provedor != dependencias.Pagamentos.Provedor() {
		return ErrNaoEncontrado
	}
	avisos, err := dependencias.Pagamentos.LerWebhook(cabecalhos, corpo)
	if err != nil {
		return err
	}
	// Numa transação: dois avisos da mesma cobrança não se atropelam.
	return dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		return casos.aplicarAvisos(ctx, provedor, avisos)
	})
}

func (casos *CasosPagamentos) aplicarAvisos(ctx context.Context, provedor string, avisos []AvisoDoProvedor) error {
	dependencias := casos.dependencias
	for _, aviso := range avisos {
		if aviso.Recebedor {
			recebedor, err := dependencias.Financeiro.RecebedorDoProvedor(ctx, provedor, aviso.ProvedorID)
			if errors.Is(err, ErrNaoEncontrado) {
				continue
			}
			if err != nil {
				return err
			}
			if err := casos.mudarRecebedor(ctx, &recebedor, aviso.StatusRecebedor); err != nil {
				return err
			}
			continue
		}
		cobranca, err := dependencias.Financeiro.CobrancaDoProvedor(ctx, provedor, aviso.ProvedorID)
		if errors.Is(err, ErrNaoEncontrado) {
			continue
		}
		if err != nil {
			return err
		}
		if err := casos.aplicar(ctx, &cobranca, aviso.Status, aviso.TotalEstornado, aviso.Motivo); err != nil && !errors.Is(err, financeiro.ErrTransicao) {
			return err
		}
	}
	return nil
}

// Cobranca devolve uma cobrança do registro financeiro (para o admin).
func (casos *CasosPagamentos) Cobranca(ctx context.Context, id string) (financeiro.Cobranca, error) {
	return casos.dependencias.Financeiro.BuscarCobranca(ctx, id)
}

// CobrancasDe lista as cobranças de uma corrida ou recarga (para o admin).
func (casos *CasosPagamentos) CobrancasDe(ctx context.Context, referencia string) ([]financeiro.Cobranca, error) {
	return casos.dependencias.Financeiro.CobrancasDe(ctx, referencia)
}
