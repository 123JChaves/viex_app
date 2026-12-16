package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

// fusoDoRelatorio: as datas do filtro são dias de Campo Mourão.
var fusoDoRelatorio = func() *time.Location {
	if fuso, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return fuso
	}
	return time.FixedZone("BRT", -3*60*60)
}()

var errDataInvalida = errors.New("data inválida: use AAAA-MM-DD")

// periodoDaQuery lê ?de= e ?ate= (AAAA-MM-DD, os dois dias entram).
// Sem datas, vale o mês atual.
func periodoDaQuery(requisicao *http.Request, agora time.Time) (aplicacao.Periodo, error) {
	consulta := requisicao.URL.Query()
	hoje := agora.In(fusoDoRelatorio)
	de := time.Date(hoje.Year(), hoje.Month(), 1, 0, 0, 0, 0, fusoDoRelatorio)
	ate := de.AddDate(0, 1, 0)
	if valor := consulta.Get("de"); valor != "" {
		data, err := time.ParseInLocation(time.DateOnly, valor, fusoDoRelatorio)
		if err != nil {
			return aplicacao.Periodo{}, errDataInvalida
		}
		de = data
	}
	if valor := consulta.Get("ate"); valor != "" {
		data, err := time.ParseInLocation(time.DateOnly, valor, fusoDoRelatorio)
		if err != nil {
			return aplicacao.Periodo{}, errDataInvalida
		}
		ate = data.AddDate(0, 0, 1)
	}
	return aplicacao.Periodo{De: de, Ate: ate}, nil
}

type totaisDTO struct {
	Corridas    int   `json:"corridas"`
	Finalizadas int   `json:"finalizadas"`
	Canceladas  int   `json:"canceladas"`
	Valor       int64 `json:"valor"`
}

func paraTotais(totais aplicacao.Totais) totaisDTO {
	return totaisDTO{totais.Corridas, totais.Finalizadas, totais.Canceladas, totais.Valor}
}

type periodoDTO struct {
	De  string `json:"de"`
	Ate string `json:"ate"`
}

func paraPeriodo(periodo aplicacao.Periodo) periodoDTO {
	return periodoDTO{periodo.De.In(fusoDoRelatorio).Format(time.DateOnly), periodo.Ate.Add(-time.Nanosecond).In(fusoDoRelatorio).Format(time.DateOnly)}
}

type resumoEmpresaDTO struct {
	EmpresaID string `json:"empresaId"`
	Nome      string `json:"nome"`
	Ativa     bool   `json:"ativa"`
	totaisDTO
}

func (servidor *Servidor) resumoEmpresas(resposta http.ResponseWriter, requisicao *http.Request) {
	periodo, err := periodoDaQuery(requisicao, time.Now())
	if err != nil {
		responderErro(resposta, err)
		return
	}
	lista, err := servidor.casos.Admin.ResumoEmpresas(requisicao.Context(), periodo)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	linhas := make([]resumoEmpresaDTO, 0, len(lista))
	for _, totaisDaEmpresa := range lista {
		linhas = append(linhas, resumoEmpresaDTO{totaisDaEmpresa.Empresa.ID, totaisDaEmpresa.Empresa.Nome, totaisDaEmpresa.Empresa.Ativa, paraTotais(totaisDaEmpresa.Totais)})
	}
	responder(resposta, http.StatusOK, map[string]any{"periodo": paraPeriodo(periodo), "empresas": linhas})
}

type funcionarioDoRelatorioDTO struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	totaisDTO
}

type corridaDaEmpresaDTO struct {
	corridaDTO
	Funcionario string `json:"funcionario"`
}

type relatorioEmpresaDTO struct {
	Empresa        empresaDTO                  `json:"empresa"`
	Periodo        periodoDTO                  `json:"periodo"`
	Totais         totaisDTO                   `json:"totais"`
	PorFuncionario []funcionarioDoRelatorioDTO `json:"porFuncionario"`
	Corridas       []corridaDaEmpresaDTO       `json:"corridas"`
}

func (servidor *Servidor) relatorioDaEmpresa(resposta http.ResponseWriter, requisicao *http.Request) {
	periodo, err := periodoDaQuery(requisicao, time.Now())
	if err != nil {
		responderErro(resposta, err)
		return
	}
	rel, err := servidor.casos.Admin.RelatorioDaEmpresa(requisicao.Context(), requisicao.PathValue("id"), periodo, requisicao.URL.Query().Get("funcionario"))
	if err != nil {
		responderErro(resposta, err)
		return
	}
	out := relatorioEmpresaDTO{
		Empresa: paraEmpresa(rel.Empresa), Periodo: paraPeriodo(rel.Periodo), Totais: paraTotais(rel.Totais),
		PorFuncionario: make([]funcionarioDoRelatorioDTO, 0, len(rel.PorFuncionario)),
		Corridas:       make([]corridaDaEmpresaDTO, 0, len(rel.Corridas)),
	}
	for _, totaisDoFuncionario := range rel.PorFuncionario {
		out.PorFuncionario = append(out.PorFuncionario, funcionarioDoRelatorioDTO{totaisDoFuncionario.PassageiroID, totaisDoFuncionario.Nome, paraTotais(totaisDoFuncionario.Totais)})
	}
	for _, corridaDaEmpresa := range rel.Corridas {
		out.Corridas = append(out.Corridas, corridaDaEmpresaDTO{paraCorrida(corridaDaEmpresa.Corrida), corridaDaEmpresa.Funcionario})
	}
	responder(resposta, http.StatusOK, out)
}
