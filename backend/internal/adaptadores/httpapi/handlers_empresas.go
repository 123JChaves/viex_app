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

func paraEmpresa(e empresa.Empresa) empresaDTO {
	return empresaDTO{e.ID, e.Nome, cnpj.Formatado(e.CNPJ), e.Ativa, e.CriadaEm}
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

func paraFuncionario(f aplicacao.Funcionario) funcionarioDTO {
	return funcionarioDTO{f.VinculoID, f.PassageiroID, f.Nome, f.Telefone, cpf.Mascarado(f.CPF), f.Matricula, f.CentroCusto, f.Desde}
}

func (s *Servidor) listarEmpresas(w http.ResponseWriter, r *http.Request) {
	lista, err := s.casos.Admin.ListarEmpresas(r.Context())
	if err != nil {
		responderErro(w, err)
		return
	}
	out := make([]empresaDTO, 0, len(lista))
	for _, e := range lista {
		out = append(out, paraEmpresa(e))
	}
	responder(w, http.StatusOK, out)
}

func (s *Servidor) cadastrarEmpresa(w http.ResponseWriter, r *http.Request) {
	var in struct{ Nome, CNPJ string }
	if !lerJSON(w, r, &in) {
		return
	}
	e, err := s.casos.Admin.CadastrarEmpresa(r.Context(), in.Nome, in.CNPJ)
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusCreated, paraEmpresa(e))
}

func (s *Servidor) acaoNaEmpresa(acao func(ctx context.Context, id string) (empresa.Empresa, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		e, err := acao(r.Context(), r.PathValue("id"))
		if err != nil {
			responderErro(w, err)
			return
		}
		responder(w, http.StatusOK, paraEmpresa(e))
	}
}

func (s *Servidor) listarFuncionarios(w http.ResponseWriter, r *http.Request) {
	lista, err := s.casos.Admin.ListarFuncionarios(r.Context(), r.PathValue("id"))
	if err != nil {
		responderErro(w, err)
		return
	}
	out := make([]funcionarioDTO, 0, len(lista))
	for _, f := range lista {
		out = append(out, paraFuncionario(f))
	}
	responder(w, http.StatusOK, out)
}

// cadastrarFuncionario cria a conta nova do funcionário, já ligada à empresa.
func (s *Servidor) cadastrarFuncionario(w http.ResponseWriter, r *http.Request) {
	var in struct{ Nome, Telefone, CPF, Senha, Matricula, CentroCusto string }
	if !lerJSON(w, r, &in) {
		return
	}
	f, err := s.casos.Admin.CadastrarFuncionario(r.Context(), r.PathValue("id"), in.Nome, in.Telefone, in.CPF, in.Senha,
		aplicacao.DadosDoVinculo{Matricula: in.Matricula, CentroCusto: in.CentroCusto})
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusCreated, paraFuncionario(f))
}

// vincularFuncionario liga à empresa um passageiro que já tem conta.
func (s *Servidor) vincularFuncionario(w http.ResponseWriter, r *http.Request) {
	var in struct{ CPF, Matricula, CentroCusto string }
	if !lerJSON(w, r, &in) {
		return
	}
	f, err := s.casos.Admin.VincularFuncionario(r.Context(), r.PathValue("id"), in.CPF,
		aplicacao.DadosDoVinculo{Matricula: in.Matricula, CentroCusto: in.CentroCusto})
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, http.StatusCreated, paraFuncionario(f))
}

// desligarFuncionario encerra o vínculo (o histórico fica guardado).
func (s *Servidor) desligarFuncionario(w http.ResponseWriter, r *http.Request) {
	if err := s.casos.Admin.DesligarFuncionario(r.Context(), r.PathValue("id")); err != nil {
		responderErro(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
