package aplicacao

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cpf"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/passageiro"
)

// Funcionario é o vínculo ativo junto com o nome e o telefone da conta,
// como o painel mostra.
type Funcionario struct {
	VinculoID    string
	PassageiroID string
	Nome         string
	Telefone     string
	CPF          string
	Matricula    string
	CentroCusto  string
	Desde        time.Time
}

// DadosDoVinculo são os dados que a empresa usa (ambos opcionais).
type DadosDoVinculo struct {
	Matricula   string
	CentroCusto string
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

// CadastrarFuncionario cria a conta de passageiro e já liga à empresa. O
// funcionário entra no app com o telefone e a senha definidos aqui.
func (uc *CasosAdmin) CadastrarFuncionario(ctx context.Context, empresaID, nome, telefone, documento, senha string, dados DadosDoVinculo) (Funcionario, error) {
	if _, err := uc.empresaAtiva(ctx, empresaID); err != nil {
		return Funcionario{}, err
	}
	if _, err := passageiro.Novo("", documento); err != nil {
		return Funcionario{}, err
	}
	acesso := &CasosAcesso{uc.d}
	var v empresa.Vinculo
	_, err := acesso.cadastrar(ctx, conta.Passageiro, nome, telefone, senha, func(ctx context.Context, id string) error {
		p, err := passageiro.Novo(id, documento)
		if err != nil {
			return err
		}
		if err := uc.d.Passageiros.Salvar(ctx, p); err != nil {
			return err
		}
		v, err = uc.vincular(ctx, empresaID, id, dados)
		return err
	})
	if err != nil {
		return Funcionario{}, err
	}
	return uc.funcionario(ctx, v)
}

// VincularFuncionario liga à empresa um passageiro que já tem conta, pelo CPF.
// O cadastro pessoal dele não muda: só nasce o vínculo.
func (uc *CasosAdmin) VincularFuncionario(ctx context.Context, empresaID, documento string, dados DadosDoVinculo) (Funcionario, error) {
	c, err := cpf.Normalizar(documento)
	if err != nil {
		return Funcionario{}, err
	}
	var v empresa.Vinculo
	err = uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if _, err := uc.empresaAtiva(ctx, empresaID); err != nil {
			return err
		}
		p, err := uc.d.Passageiros.BuscarPorCPF(ctx, c)
		if err != nil {
			return err
		}
		v, err = uc.vincular(ctx, empresaID, p.ID, dados)
		return err
	})
	if err != nil {
		return Funcionario{}, err
	}
	return uc.funcionario(ctx, v)
}

// DesligarFuncionario encerra o vínculo: o passageiro volta a ser comum, e o
// histórico fica guardado.
func (uc *CasosAdmin) DesligarFuncionario(ctx context.Context, vinculoID string) error {
	return uc.d.Transacoes.Executar(ctx, func(ctx context.Context) error {
		v, err := uc.d.Vinculos.Buscar(ctx, vinculoID)
		if err != nil {
			return err
		}
		if err := v.Encerrar(uc.d.Relogio.Agora()); err != nil {
			return err
		}
		return uc.d.Vinculos.Salvar(ctx, v)
	})
}

// ListarFuncionarios traz os vínculos ativos da empresa em ordem alfabética.
func (uc *CasosAdmin) ListarFuncionarios(ctx context.Context, empresaID string) ([]Funcionario, error) {
	if _, err := uc.d.Empresas.Buscar(ctx, empresaID); err != nil {
		return nil, err
	}
	vs, err := uc.d.Vinculos.AtivosDaEmpresa(ctx, empresaID)
	if err != nil {
		return nil, err
	}
	out := make([]Funcionario, 0, len(vs))
	for _, v := range vs {
		f, err := uc.funcionario(ctx, v)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Nome) < strings.ToLower(out[j].Nome) })
	return out, nil
}

func (uc *CasosAdmin) vincular(ctx context.Context, empresaID, passageiroID string, dados DadosDoVinculo) (empresa.Vinculo, error) {
	if _, ok, err := uc.d.Vinculos.AtivoDoPassageiro(ctx, passageiroID); err != nil || ok {
		if err == nil {
			err = ErrJaVinculado
		}
		return empresa.Vinculo{}, err
	}
	v, err := empresa.NovoVinculo(uc.d.IDs.Novo(), empresaID, passageiroID, dados.Matricula, dados.CentroCusto, uc.d.Relogio.Agora())
	if err != nil {
		return empresa.Vinculo{}, err
	}
	return v, uc.d.Vinculos.Salvar(ctx, v)
}

func (uc *CasosAdmin) empresaAtiva(ctx context.Context, id string) (empresa.Empresa, error) {
	e, err := uc.d.Empresas.Buscar(ctx, id)
	if err == nil && !e.Ativa {
		err = empresa.ErrInativa
	}
	return e, err
}

// funcionario junta o vínculo com o CPF e o nome e telefone da conta.
func (uc *CasosAdmin) funcionario(ctx context.Context, v empresa.Vinculo) (Funcionario, error) {
	f := Funcionario{VinculoID: v.ID, PassageiroID: v.PassageiroID, Matricula: v.Matricula, CentroCusto: v.CentroCusto, Desde: v.Inicio}
	p, err := uc.d.Passageiros.Buscar(ctx, v.PassageiroID)
	if err != nil {
		return f, err
	}
	f.CPF = p.CPF
	c, err := uc.d.Contas.BuscarPorDono(ctx, conta.Passageiro, v.PassageiroID)
	if errors.Is(err, ErrNaoEncontrado) {
		return f, nil
	}
	f.Nome, f.Telefone = c.Nome, c.Telefone
	return f, err
}
