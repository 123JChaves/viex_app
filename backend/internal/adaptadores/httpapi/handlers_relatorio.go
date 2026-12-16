package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

// fusoDoRelatorio: as datas do filtro são dias de Campo Mourão.
var fusoDoRelatorio = func() *time.Location {
	if l, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return l
	}
	return time.FixedZone("BRT", -3*60*60)
}()

var errDataInvalida = errors.New("data inválida: use AAAA-MM-DD")

// periodoDaQuery lê ?de= e ?ate= (AAAA-MM-DD, os dois dias entram).
// Sem datas, vale o mês atual.
func periodoDaQuery(r *http.Request, agora time.Time) (aplicacao.Periodo, error) {
	q := r.URL.Query()
	hoje := agora.In(fusoDoRelatorio)
	de := time.Date(hoje.Year(), hoje.Month(), 1, 0, 0, 0, 0, fusoDoRelatorio)
	ate := de.AddDate(0, 1, 0)
	if v := q.Get("de"); v != "" {
		d, err := time.ParseInLocation(time.DateOnly, v, fusoDoRelatorio)
		if err != nil {
			return aplicacao.Periodo{}, errDataInvalida
		}
		de = d
	}
	if v := q.Get("ate"); v != "" {
		d, err := time.ParseInLocation(time.DateOnly, v, fusoDoRelatorio)
		if err != nil {
			return aplicacao.Periodo{}, errDataInvalida
		}
		ate = d.AddDate(0, 0, 1)
	}
	return aplicacao.Periodo{De: de, Ate: ate}, nil
}

type totaisDTO struct {
	Corridas    int   `json:"corridas"`
	Finalizadas int   `json:"finalizadas"`
	Canceladas  int   `json:"canceladas"`
	Valor       int64 `json:"valor"`
}

func paraTotais(t aplicacao.Totais) totaisDTO {
	return totaisDTO{t.Corridas, t.Finalizadas, t.Canceladas, t.Valor}
}

type periodoDTO struct {
	De  string `json:"de"`
	Ate string `json:"ate"`
}

func paraPeriodo(p aplicacao.Periodo) periodoDTO {
	return periodoDTO{p.De.In(fusoDoRelatorio).Format(time.DateOnly), p.Ate.Add(-time.Nanosecond).In(fusoDoRelatorio).Format(time.DateOnly)}
}

type resumoEmpresaDTO struct {
	EmpresaID string `json:"empresaId"`
	Nome      string `json:"nome"`
	Ativa     bool   `json:"ativa"`
	totaisDTO
}

func (s *Servidor) resumoEmpresas(w http.ResponseWriter, r *http.Request) {
	p, err := periodoDaQuery(r, time.Now())
	if err != nil {
		responderErro(w, err)
		return
	}
	lista, err := s.casos.Admin.ResumoEmpresas(r.Context(), p)
	if err != nil {
		responderErro(w, err)
		return
	}
	linhas := make([]resumoEmpresaDTO, 0, len(lista))
	for _, l := range lista {
		linhas = append(linhas, resumoEmpresaDTO{l.Empresa.ID, l.Empresa.Nome, l.Empresa.Ativa, paraTotais(l.Totais)})
	}
	responder(w, http.StatusOK, map[string]any{"periodo": paraPeriodo(p), "empresas": linhas})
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

func (s *Servidor) relatorioDaEmpresa(w http.ResponseWriter, r *http.Request) {
	p, err := periodoDaQuery(r, time.Now())
	if err != nil {
		responderErro(w, err)
		return
	}
	rel, err := s.casos.Admin.RelatorioDaEmpresa(r.Context(), r.PathValue("id"), p, r.URL.Query().Get("funcionario"))
	if err != nil {
		responderErro(w, err)
		return
	}
	out := relatorioEmpresaDTO{
		Empresa: paraEmpresa(rel.Empresa), Periodo: paraPeriodo(rel.Periodo), Totais: paraTotais(rel.Totais),
		PorFuncionario: make([]funcionarioDoRelatorioDTO, 0, len(rel.PorFuncionario)),
		Corridas:       make([]corridaDaEmpresaDTO, 0, len(rel.Corridas)),
	}
	for _, f := range rel.PorFuncionario {
		out.PorFuncionario = append(out.PorFuncionario, funcionarioDoRelatorioDTO{f.PassageiroID, f.Nome, paraTotais(f.Totais)})
	}
	for _, c := range rel.Corridas {
		out.Corridas = append(out.Corridas, corridaDaEmpresaDTO{paraCorrida(c.Corrida), c.Funcionario})
	}
	responder(w, http.StatusOK, out)
}
