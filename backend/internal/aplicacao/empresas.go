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
func (casos *CasosAdmin) CadastrarEmpresa(ctx context.Context, nome, documento string) (empresa.Empresa, error) {
	empresaAtual, err := empresa.Nova(casos.dependencias.IDs.Novo(), nome, documento, casos.dependencias.Relogio.Agora())
	if err != nil {
		return empresa.Empresa{}, err
	}
	return empresaAtual, casos.dependencias.Empresas.Salvar(ctx, empresaAtual)
}

// ListarEmpresas traz as empresas em ordem alfabética.
func (casos *CasosAdmin) ListarEmpresas(ctx context.Context) ([]empresa.Empresa, error) {
	lista, err := casos.dependencias.Empresas.Listar(ctx)
	sort.Slice(lista, func(indice, posicao int) bool {
		return strings.ToLower(lista[indice].Nome) < strings.ToLower(lista[posicao].Nome)
	})
	return lista, err
}

// AtivarEmpresa e DesativarEmpresa: desativada, os funcionários não pedem
// mais corrida faturada (continuam podendo pagar de outro jeito).
func (casos *CasosAdmin) AtivarEmpresa(ctx context.Context, id string) (empresa.Empresa, error) {
	return casos.alterarEmpresa(ctx, id, (*empresa.Empresa).Ativar)
}

func (casos *CasosAdmin) DesativarEmpresa(ctx context.Context, id string) (empresa.Empresa, error) {
	return casos.alterarEmpresa(ctx, id, (*empresa.Empresa).Desativar)
}

func (casos *CasosAdmin) alterarEmpresa(ctx context.Context, id string, mudar func(*empresa.Empresa)) (empresaAtual empresa.Empresa, err error) {
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if empresaAtual, err = casos.dependencias.Empresas.Buscar(ctx, id); err != nil {
			return err
		}
		mudar(&empresaAtual)
		return casos.dependencias.Empresas.Salvar(ctx, empresaAtual)
	})
	return empresaAtual, err
}

// CadastrarFuncionario cria a conta de passageiro e já liga à empresa. O
// funcionário entra no app com o telefone e a senha definidos aqui.
func (casos *CasosAdmin) CadastrarFuncionario(ctx context.Context, empresaID, nome, telefone, documento, senha string, dados DadosDoVinculo) (Funcionario, error) {
	if _, err := casos.empresaAtiva(ctx, empresaID); err != nil {
		return Funcionario{}, err
	}
	if _, err := passageiro.Novo("", documento); err != nil {
		return Funcionario{}, err
	}
	acesso := &CasosAcesso{casos.dependencias}
	var vinculo empresa.Vinculo
	_, err := acesso.cadastrar(ctx, conta.Passageiro, nome, telefone, senha, func(ctx context.Context, id string) error {
		passageiroAtual, err := passageiro.Novo(id, documento)
		if err != nil {
			return err
		}
		if err := casos.dependencias.Passageiros.Salvar(ctx, passageiroAtual); err != nil {
			return err
		}
		vinculo, err = casos.vincular(ctx, empresaID, id, dados)
		return err
	})
	if err != nil {
		return Funcionario{}, err
	}
	return casos.funcionario(ctx, vinculo)
}

// VincularFuncionario liga à empresa um passageiro que já tem conta, pelo CPF.
// O cadastro pessoal dele não muda: só nasce o vínculo.
func (casos *CasosAdmin) VincularFuncionario(ctx context.Context, empresaID, documento string, dados DadosDoVinculo) (Funcionario, error) {
	cpfLimpo, err := cpf.Normalizar(documento)
	if err != nil {
		return Funcionario{}, err
	}
	var vinculo empresa.Vinculo
	err = casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		if _, err := casos.empresaAtiva(ctx, empresaID); err != nil {
			return err
		}
		passageiro, err := casos.dependencias.Passageiros.BuscarPorCPF(ctx, cpfLimpo)
		if err != nil {
			return err
		}
		vinculo, err = casos.vincular(ctx, empresaID, passageiro.ID, dados)
		return err
	})
	if err != nil {
		return Funcionario{}, err
	}
	return casos.funcionario(ctx, vinculo)
}

// DesligarFuncionario encerra o vínculo: o passageiro volta a ser comum, e o
// histórico fica guardado.
func (casos *CasosAdmin) DesligarFuncionario(ctx context.Context, vinculoID string) error {
	return casos.dependencias.Transacoes.Executar(ctx, func(ctx context.Context) error {
		vinculo, err := casos.dependencias.Vinculos.Buscar(ctx, vinculoID)
		if err != nil {
			return err
		}
		if err := vinculo.Encerrar(casos.dependencias.Relogio.Agora()); err != nil {
			return err
		}
		return casos.dependencias.Vinculos.Salvar(ctx, vinculo)
	})
}

// ListarFuncionarios traz os vínculos ativos da empresa em ordem alfabética.
func (casos *CasosAdmin) ListarFuncionarios(ctx context.Context, empresaID string) ([]Funcionario, error) {
	if _, err := casos.dependencias.Empresas.Buscar(ctx, empresaID); err != nil {
		return nil, err
	}
	vinculos, err := casos.dependencias.Vinculos.AtivosDaEmpresa(ctx, empresaID)
	if err != nil {
		return nil, err
	}
	out := make([]Funcionario, 0, len(vinculos))
	for _, vinculo := range vinculos {
		funcionarioAtual, err := casos.funcionario(ctx, vinculo)
		if err != nil {
			return nil, err
		}
		out = append(out, funcionarioAtual)
	}
	sort.Slice(out, func(indice, posicao int) bool {
		return strings.ToLower(out[indice].Nome) < strings.ToLower(out[posicao].Nome)
	})
	return out, nil
}

func (casos *CasosAdmin) vincular(ctx context.Context, empresaID, passageiroID string, dados DadosDoVinculo) (empresa.Vinculo, error) {
	if _, ok, err := casos.dependencias.Vinculos.AtivoDoPassageiro(ctx, passageiroID); err != nil || ok {
		if err == nil {
			err = ErrJaVinculado
		}
		return empresa.Vinculo{}, err
	}
	vinculo, err := empresa.NovoVinculo(casos.dependencias.IDs.Novo(), empresaID, passageiroID, dados.Matricula, dados.CentroCusto, casos.dependencias.Relogio.Agora())
	if err != nil {
		return empresa.Vinculo{}, err
	}
	return vinculo, casos.dependencias.Vinculos.Salvar(ctx, vinculo)
}

func (casos *CasosAdmin) empresaAtiva(ctx context.Context, id string) (empresa.Empresa, error) {
	empresaAtual, err := casos.dependencias.Empresas.Buscar(ctx, id)
	if err == nil && !empresaAtual.Ativa {
		err = empresa.ErrInativa
	}
	return empresaAtual, err
}

// funcionario junta o vínculo com o CPF e o nome e telefone da conta.
func (casos *CasosAdmin) funcionario(ctx context.Context, vinculo empresa.Vinculo) (Funcionario, error) {
	funcionarioAtual := Funcionario{VinculoID: vinculo.ID, PassageiroID: vinculo.PassageiroID, Matricula: vinculo.Matricula, CentroCusto: vinculo.CentroCusto, Desde: vinculo.Inicio}
	passageiro, err := casos.dependencias.Passageiros.Buscar(ctx, vinculo.PassageiroID)
	if err != nil {
		return funcionarioAtual, err
	}
	funcionarioAtual.CPF = passageiro.CPF
	contaAtual, err := casos.dependencias.Contas.BuscarPorDono(ctx, conta.Passageiro, vinculo.PassageiroID)
	if errors.Is(err, ErrNaoEncontrado) {
		return funcionarioAtual, nil
	}
	funcionarioAtual.Nome, funcionarioAtual.Telefone = contaAtual.Nome, contaAtual.Telefone
	return funcionarioAtual, err
}
