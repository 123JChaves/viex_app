package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cnpj"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cpf"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
)

type empresaDTO struct {
	ID       string    `json:"id"`
	Nome     string    `json:"nome"`
	CNPJ     string    `json:"cnpj"`
	Ativa    bool      `json:"ativa"`
	CriadaEm time.Time `json:"criadaEm"`
}

func paraEmpresa(empresaAtual empresa.Empresa) empresaDTO {
	return empresaDTO{empresaAtual.ID, empresaAtual.Nome, cnpj.Formatado(empresaAtual.CNPJ), empresaAtual.Ativa, empresaAtual.CriadaEm}
}

// funcionarioDTO mostra só o final do CPF (LGPD).
type funcionarioDTO struct {
	VinculoID   string    `json:"vinculoId"`
	ID          string    `json:"id"`
	Nome        string    `json:"nome"`
	Telefone    string    `json:"telefone"`
	CPF         string    `json:"cpf"`
	Matricula   string    `json:"matricula"`
	CentroCusto string    `json:"centroCusto"`
	Desde       time.Time `json:"desde"`
}

func paraFuncionario(funcionario aplicacao.Funcionario) funcionarioDTO {
	return funcionarioDTO{funcionario.VinculoID, funcionario.PassageiroID, funcionario.Nome, funcionario.Telefone, cpf.Mascarado(funcionario.CPF), funcionario.Matricula, funcionario.CentroCusto, funcionario.Desde}
}

func (servidor *Servidor) listarEmpresas(resposta http.ResponseWriter, requisicao *http.Request) {
	lista, err := servidor.casos.Admin.ListarEmpresas(requisicao.Context())
	if err != nil {
		responderErro(resposta, err)
		return
	}
	out := make([]empresaDTO, 0, len(lista))
	for _, empresa := range lista {
		out = append(out, paraEmpresa(empresa))
	}
	responder(resposta, http.StatusOK, out)
}

func (servidor *Servidor) cadastrarEmpresa(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct{ Nome, CNPJ string }
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	empresa, err := servidor.casos.Admin.CadastrarEmpresa(requisicao.Context(), entrada.Nome, entrada.CNPJ)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusCreated, paraEmpresa(empresa))
}

func (servidor *Servidor) acaoNaEmpresa(acao func(ctx context.Context, id string) (empresa.Empresa, error)) http.HandlerFunc {
	return func(resposta http.ResponseWriter, requisicao *http.Request) {
		empresa, err := acao(requisicao.Context(), requisicao.PathValue("id"))
		if err != nil {
			responderErro(resposta, err)
			return
		}
		responder(resposta, http.StatusOK, paraEmpresa(empresa))
	}
}

func (servidor *Servidor) listarFuncionarios(resposta http.ResponseWriter, requisicao *http.Request) {
	lista, err := servidor.casos.Admin.ListarFuncionarios(requisicao.Context(), requisicao.PathValue("id"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	out := make([]funcionarioDTO, 0, len(lista))
	for _, funcionario := range lista {
		out = append(out, paraFuncionario(funcionario))
	}
	responder(resposta, http.StatusOK, out)
}

// cadastrarFuncionario cria a conta nova do funcionário, já ligada à empresa.
func (servidor *Servidor) cadastrarFuncionario(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct{ Nome, Telefone, CPF, Senha, Matricula, CentroCusto string }
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	funcionario, err := servidor.casos.Admin.CadastrarFuncionario(requisicao.Context(), requisicao.PathValue("id"), entrada.Nome, entrada.Telefone, entrada.CPF, entrada.Senha,
		aplicacao.DadosDoVinculo{Matricula: entrada.Matricula, CentroCusto: entrada.CentroCusto})
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusCreated, paraFuncionario(funcionario))
}

// vincularFuncionario liga à empresa um passageiro que já tem conta.
func (servidor *Servidor) vincularFuncionario(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct{ CPF, Matricula, CentroCusto string }
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	funcionario, err := servidor.casos.Admin.VincularFuncionario(requisicao.Context(), requisicao.PathValue("id"), entrada.CPF,
		aplicacao.DadosDoVinculo{Matricula: entrada.Matricula, CentroCusto: entrada.CentroCusto})
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, http.StatusCreated, paraFuncionario(funcionario))
}

// desligarFuncionario encerra o vínculo (o histórico fica guardado).
func (servidor *Servidor) desligarFuncionario(resposta http.ResponseWriter, requisicao *http.Request) {
	if err := servidor.casos.Admin.DesligarFuncionario(requisicao.Context(), requisicao.PathValue("id")); err != nil {
		responderErro(resposta, err)
		return
	}
	resposta.WriteHeader(http.StatusNoContent)
}
