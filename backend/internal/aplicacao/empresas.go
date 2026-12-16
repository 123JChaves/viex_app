package aplicacao

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cpf"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

// Funcionario é o passageiro ligado a uma empresa, como o painel mostra.
type Funcionario struct {
	PassageiroID string
	Nome         string
	Telefone     string
	CPF          string
}

// CadastrarEmpresa cria uma empresa cliente (só o admin).
func (uc *CasosAdmin) CadastrarEmpresa(ctx context.Context, nome, documento string) (empresa.Empresa, error) {
	e, err := empresa.Nova(uc.d.IDs.Novo(), nome, documento, uc.d.Relogio.Agora())
	if err != nil {
		return empresa.Empresa{}, err
	}
	return e, uc.d.Empresas.Salvar(ctx, e)
}

// ListarEmpresas traz as empresas em ordem alfabética.
func (uc *CasosAdmin) ListarEmpresas(ctx context.Context) ([]empresa.Empresa, error) {
	lista, err := uc.d.Empresas.Listar(ctx)
	sort.Slice(lista, func(i, j int) bool { return strings.ToLower(lista[i].Nome) < strings.ToLower(lista[j].Nome) })
	return lista, err
}

// AtivarEmpresa e DesativarEmpresa: desativada, os funcionários não pedem
// mais corrida faturada (continuam podendo pagar de outro jeito).
func (uc *CasosAdmin) AtivarEmpresa(ctx context.Context, id string) (empresa.Empresa, error) {
	return uc.alterarEmpresa(ctx, id, (*empresa.Empresa).Ativar)
}

func (uc *CasosAdmin) DesativarEmpresa(ctx context.Context, id string) (empresa.Empresa, error) {
	return uc.alterarEmpresa(ctx, id, (*empresa.Empresa).Desativar)
}

func (uc *CasosAdmin) alterarEmpresa(ctx context.Context, id string, mudar func(*empresa.Empresa)) (e empresa.Empresa, err error) {
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if e, err = uc.d.Empresas.Buscar(ctx, id); err != nil {
			return err
		}
		mudar(&e)
		return uc.d.Empresas.Salvar(ctx, e)
	})
	return e, err
}

// CadastrarFuncionario cria a conta de passageiro já ligada à empresa. O
// funcionário entra no app com o telefone e a senha definidos aqui.
func (uc *CasosAdmin) CadastrarFuncionario(ctx context.Context, empresaID, nome, telefone, documento, senha string) (Funcionario, error) {
	if _, err := uc.empresaAtiva(ctx, empresaID); err != nil {
		return Funcionario{}, err
	}
	if _, err := passageiro.Novo("", documento); err != nil {
		return Funcionario{}, err
	}
	acesso := &CasosAcesso{uc.d}
	var f Funcionario
	_, err := acesso.cadastrar(ctx, conta.Passageiro, nome, telefone, senha, func(ctx context.Context, id string) error {
		p, err := passageiro.Novo(id, documento)
		if err != nil {
			return err
		}
		if err := p.VirarFuncionario(empresaID); err != nil {
			return err
		}
		f.PassageiroID, f.CPF = p.ID, p.CPF
		return uc.d.Passageiros.Salvar(ctx, p)
	})
	if err != nil {
		return Funcionario{}, err
	}
	return uc.funcionario(ctx, f.PassageiroID, f.CPF)
}

// VincularFuncionario liga à empresa um passageiro que já tem conta, pelo CPF.
func (uc *CasosAdmin) VincularFuncionario(ctx context.Context, empresaID, documento string) (Funcionario, error) {
	c, err := cpf.Normalizar(documento)
	if err != nil {
		return Funcionario{}, err
	}
	var p passageiro.Passageiro
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if _, err := uc.empresaAtiva(ctx, empresaID); err != nil {
			return err
		}
		if p, err = uc.d.Passageiros.BuscarPorCPF(ctx, c); err != nil {
			return err
		}
		if err := p.VirarFuncionario(empresaID); err != nil {
			return err
		}
		return uc.d.Passageiros.Salvar(ctx, p)
	})
	if err != nil {
		return Funcionario{}, err
	}
	return uc.funcionario(ctx, p.ID, p.CPF)
}

// DesvincularFuncionario volta o passageiro a particular.
func (uc *CasosAdmin) DesvincularFuncionario(ctx context.Context, passageiroID string) error {
	return uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		p, err := uc.d.Passageiros.Buscar(ctx, passageiroID)
		if err != nil {
			return err
		}
		p.VirarParticular()
		return uc.d.Passageiros.Salvar(ctx, p)
	})
}

// ListarFuncionarios traz os funcionários da empresa em ordem alfabética.
func (uc *CasosAdmin) ListarFuncionarios(ctx context.Context, empresaID string) ([]Funcionario, error) {
	if _, err := uc.d.Empresas.Buscar(ctx, empresaID); err != nil {
		return nil, err
	}
	ps, err := uc.d.Passageiros.DaEmpresa(ctx, empresaID)
	if err != nil {
		return nil, err
	}
	out := make([]Funcionario, 0, len(ps))
	for _, p := range ps {
		f, err := uc.funcionario(ctx, p.ID, p.CPF)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Nome) < strings.ToLower(out[j].Nome) })
	return out, nil
}

func (uc *CasosAdmin) empresaAtiva(ctx context.Context, id string) (empresa.Empresa, error) {
	e, err := uc.d.Empresas.Buscar(ctx, id)
	if err == nil && !e.Ativa {
		err = empresa.ErrInativa
	}
	return e, err
}

// funcionario junta o passageiro com o nome e o telefone da conta dele.
func (uc *CasosAdmin) funcionario(ctx context.Context, passageiroID, documento string) (Funcionario, error) {
	f := Funcionario{PassageiroID: passageiroID, CPF: documento}
	c, err := uc.d.Contas.BuscarPorDono(ctx, conta.Passageiro, passageiroID)
	if errors.Is(err, ErrNaoEncontrado) {
		return f, nil
	}
	f.Nome, f.Telefone = c.Nome, c.Telefone
	return f, err
}
