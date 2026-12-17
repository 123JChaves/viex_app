package aplicacao

import (
	"context"
	"errors"

	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

// CasosPassageiro cuidam do saldo VIEX e dos cartões do passageiro.
type CasosPassageiro struct{ dependencias Dependencias }

// Recarga mostra quanto foi cobrado no cartão e quanto virou saldo.
type Recarga struct {
	Cobrado     int64
	CustoCartao int64
	Creditado   int64
	CobrancaID  string
	Saldo       int64
}

func (casos *CasosPassageiro) Consultar(ctx context.Context, id string) (passageiro.Passageiro, error) {
	return passageiroOuNovo(ctx, casos.dependencias.Passageiros, id)
}

// AdicionarCartao registra um cartão já tokenizado pelo componente do gateway.
func (casos *CasosPassageiro) AdicionarCartao(ctx context.Context, passageiroID, token, bandeira, final string) (cartao passageiro.Cartao, err error) {
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		passageiro, err := passageiroOuNovo(ctx, casos.dependencias.Passageiros, passageiroID)
		if err != nil {
			return err
		}
		if cartao, err = passageiro.AdicionarCartao(casos.dependencias.IDs.Novo(), token, bandeira, final); err != nil {
			return err
		}
		return casos.dependencias.Passageiros.Salvar(ctx, passageiro)
	})
	return cartao, err
}

// SimularRecarga mostra o custo do cartão antes de cobrar.
func (casos *CasosPassageiro) SimularRecarga(valor int64) Recarga {
	custo, liquido := casos.dependencias.Regras.CustoCartao.Calcular(valor)
	return Recarga{Cobrado: valor, CustoCartao: custo, Creditado: liquido}
}

// Recarregar cobra no cartão e põe no saldo o valor menos o custo do cartão.
// A cobrança fica fora da transação porque é uma chamada de rede; ela fica
// no registro financeiro (CasosPagamentos).
func (casos *CasosPassageiro) Recarregar(ctx context.Context, passageiroID, cartaoID string, valor int64) (Recarga, error) {
	recarga := casos.SimularRecarga(valor)
	if valor <= 0 || recarga.Creditado <= 0 {
		return Recarga{}, ErrValorInvalido
	}
	passageiroAtual, err := passageiroOuNovo(ctx, casos.dependencias.Passageiros, passageiroID)
	if err != nil {
		return Recarga{}, err
	}
	cartao, err := passageiroAtual.Cartao(cartaoID)
	if errors.Is(err, passageiro.ErrCartaoNaoEncontrado) {
		return Recarga{}, ErrNaoEncontrado
	}
	pagamentos := CasosPagamentos{casos.dependencias}
	cobranca, _, err := pagamentos.Cobrar(ctx, PedidoCobranca{
		Finalidade: financeiro.Recarga, Referencia: casos.dependencias.IDs.Novo(), PagadorID: passageiroID,
		Metodo: financeiro.Cartao, Valor: valor, TokenCartao: cartao.Token, Descricao: "Recarga de saldo VIEX",
	})
	if err != nil {
		return Recarga{}, err
	}
	recarga.CobrancaID = cobranca.ID
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		passageiro, err := passageiroOuNovo(ctx, casos.dependencias.Passageiros, passageiroID)
		if err != nil {
			return err
		}
		if err := passageiro.CreditarRecarga(recarga.Creditado, casos.dependencias.Relogio.Agora()); err != nil {
			return err
		}
		recarga.Saldo = passageiro.Carteira.Saldo
		return casos.dependencias.Passageiros.Salvar(ctx, passageiro)
	})
	return recarga, err
}

// EmpresaAtual diz se o passageiro está ligado a uma empresa agora e qual
// (só o nome: o app não precisa de mais). Quem muda isso é só o admin.
func (casos *CasosPassageiro) EmpresaAtual(ctx context.Context, passageiroID string) (nome string, ok bool, err error) {
	vinculo, ok, err := casos.dependencias.Vinculos.AtivoDoPassageiro(ctx, passageiroID)
	if err != nil || !ok {
		return "", false, err
	}
	empresa, err := casos.dependencias.Empresas.Buscar(ctx, vinculo.EmpresaID)
	if err != nil {
		return "", false, err
	}
	return empresa.Nome, true, nil
}
