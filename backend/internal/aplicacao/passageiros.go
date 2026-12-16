package aplicacao

import (
	"context"
	"errors"

	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

// CasosPassageiro cuidam do saldo VIEX e dos cartões do passageiro.
type CasosPassageiro struct{ d Dependencias }

// Recarga mostra quanto foi cobrado no cartão e quanto virou saldo.
type Recarga struct {
	Cobrado     int64
	CustoCartao int64
	Creditado   int64
	CobrancaID  string
	Saldo       int64
}

func (uc *CasosPassageiro) Consultar(ctx context.Context, id string) (passageiro.Passageiro, error) {
	return passageiroOuNovo(ctx, uc.d.Passageiros, id)
}

// AdicionarCartao registra um cartão já tokenizado pelo componente do gateway.
func (uc *CasosPassageiro) AdicionarCartao(ctx context.Context, passageiroID, token, bandeira, final string) (c passageiro.Cartao, err error) {
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		p, err := passageiroOuNovo(ctx, uc.d.Passageiros, passageiroID)
		if err != nil {
			return err
		}
		if c, err = p.AdicionarCartao(uc.d.IDs.Novo(), token, bandeira, final); err != nil {
			return err
		}
		return uc.d.Passageiros.Salvar(ctx, p)
	})
	return c, err
}

// SimularRecarga mostra o custo do cartão antes de cobrar.
func (uc *CasosPassageiro) SimularRecarga(valor int64) Recarga {
	custo, liquido := uc.d.Regras.CustoCartao.Calcular(valor)
	return Recarga{Cobrado: valor, CustoCartao: custo, Creditado: liquido}
}

// Recarregar cobra no cartão e põe no saldo o valor menos o custo do cartão.
// A cobrança fica fora da transação porque é uma chamada de rede.
func (uc *CasosPassageiro) Recarregar(ctx context.Context, passageiroID, cartaoID string, valor int64) (Recarga, error) {
	r := uc.SimularRecarga(valor)
	if valor <= 0 || r.Creditado <= 0 {
		return Recarga{}, ErrValorInvalido
	}
	p, err := passageiroOuNovo(ctx, uc.d.Passageiros, passageiroID)
	if err != nil {
		return Recarga{}, err
	}
	cartao, err := p.Cartao(cartaoID)
	if errors.Is(err, passageiro.ErrCartaoNaoEncontrado) {
		return Recarga{}, ErrNaoEncontrado
	}
	if r.CobrancaID, err = uc.d.Gateway.Cobrar(ctx, cartao.Token, valor, "Recarga de saldo VIEX"); err != nil {
		return Recarga{}, err
	}
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		p, err := passageiroOuNovo(ctx, uc.d.Passageiros, passageiroID)
		if err != nil {
			return err
		}
		if err := p.CreditarRecarga(r.Creditado, uc.d.Relogio.Agora()); err != nil {
			return err
		}
		r.Saldo = p.Carteira.Saldo
		return uc.d.Passageiros.Salvar(ctx, p)
	})
	return r, err
}

// EmpresaAtual diz se o passageiro está ligado a uma empresa agora e qual
// (só o nome: o app não precisa de mais). Quem muda isso é só o admin.
func (uc *CasosPassageiro) EmpresaAtual(ctx context.Context, passageiroID string) (nome string, ok bool, err error) {
	v, ok, err := uc.d.Vinculos.AtivoDoPassageiro(ctx, passageiroID)
	if err != nil || !ok {
		return "", false, err
	}
	e, err := uc.d.Empresas.Buscar(ctx, v.EmpresaID)
	if err != nil {
		return "", false, err
	}
	return e.Nome, true, nil
}
