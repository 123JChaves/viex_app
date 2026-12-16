package aplicacao

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
)

// ErrPeriodoInvalido: o fim do período vem antes do início, ou o período passa de um ano.
var ErrPeriodoInvalido = errors.New("período inválido: use até 1 ano, com o início antes do fim")

const periodoMaximo = 366 * 24 * time.Hour

// Periodo é [De, Ate): De entra, Ate não.
type Periodo struct{ De, Ate time.Time }

func (p Periodo) valido() bool { return p.Ate.After(p.De) && p.Ate.Sub(p.De) <= periodoMaximo }

// Totais somam as corridas. Valor e taxas contam só as finalizadas, que são
// as que a empresa paga.
type Totais struct {
	Corridas    int
	Finalizadas int
	Canceladas  int
	Valor       int64
}

func (t *Totais) somar(c corrida.Corrida) {
	t.Corridas++
	switch c.Status {
	case corrida.Finalizada:
		t.Finalizadas++
		t.Valor += c.Preco
	case corrida.Cancelada:
		t.Canceladas++
	}
}

// TotaisDaEmpresa é uma linha do resumo de todas as empresas.
type TotaisDaEmpresa struct {
	Empresa empresa.Empresa
	Totais
}

// CorridaDaEmpresa é a corrida com o nome de quem andou.
type CorridaDaEmpresa struct {
	corrida.Corrida
	Funcionario string
}

// TotaisDoFuncionario é uma linha do relatório por funcionário.
type TotaisDoFuncionario struct {
	PassageiroID string
	Nome         string
	Totais
}

// RelatorioEmpresa é o que a tela de corridas da empresa mostra.
type RelatorioEmpresa struct {
	Empresa        empresa.Empresa
	Periodo        Periodo
	Totais         Totais
	PorFuncionario []TotaisDoFuncionario
	Corridas       []CorridaDaEmpresa
}

// ResumoEmpresas traz, para cada empresa, quantas corridas faturadas ela
// teve no período e quanto deve.
func (uc *CasosAdmin) ResumoEmpresas(ctx context.Context, p Periodo) ([]TotaisDaEmpresa, error) {
	if !p.valido() {
		return nil, ErrPeriodoInvalido
	}
	empresas, err := uc.ListarEmpresas(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TotaisDaEmpresa, 0, len(empresas))
	for _, e := range empresas {
		cs, err := uc.d.Corridas.DaEmpresa(ctx, e.ID, p.De, p.Ate, "")
		if err != nil {
			return nil, err
		}
		linha := TotaisDaEmpresa{Empresa: e}
		for _, c := range cs {
			linha.somar(c)
		}
		out = append(out, linha)
	}
	return out, nil
}

// RelatorioDaEmpresa traz as corridas da empresa no período, com totais
// gerais e por funcionário. Com passageiroID, os totais e a lista ficam só
// com as daquele funcionário; PorFuncionario continua com todos, para a tela
// poder trocar o filtro. Entra também quem já foi desligado: a corrida
// continua sendo da empresa.
func (uc *CasosAdmin) RelatorioDaEmpresa(ctx context.Context, empresaID string, p Periodo, passageiroID string) (RelatorioEmpresa, error) {
	if !p.valido() {
		return RelatorioEmpresa{}, ErrPeriodoInvalido
	}
	e, err := uc.d.Empresas.Buscar(ctx, empresaID)
	if err != nil {
		return RelatorioEmpresa{}, err
	}
	cs, err := uc.d.Corridas.DaEmpresa(ctx, empresaID, p.De, p.Ate, "")
	if err != nil {
		return RelatorioEmpresa{}, err
	}
	r := RelatorioEmpresa{Empresa: e, Periodo: p, PorFuncionario: []TotaisDoFuncionario{}, Corridas: []CorridaDaEmpresa{}}
	porID := map[string]*TotaisDoFuncionario{}
	for _, c := range cs {
		f := porID[c.PassageiroID]
		if f == nil {
			f = &TotaisDoFuncionario{PassageiroID: c.PassageiroID, Nome: uc.nomeDoPassageiro(ctx, c.PassageiroID)}
			porID[c.PassageiroID] = f
		}
		f.somar(c)
		if passageiroID != "" && c.PassageiroID != passageiroID {
			continue
		}
		r.Totais.somar(c)
		r.Corridas = append(r.Corridas, CorridaDaEmpresa{Corrida: c, Funcionario: f.Nome})
	}
	for _, f := range porID {
		r.PorFuncionario = append(r.PorFuncionario, *f)
	}
	sort.Slice(r.PorFuncionario, func(i, j int) bool {
		return strings.ToLower(r.PorFuncionario[i].Nome) < strings.ToLower(r.PorFuncionario[j].Nome)
	})
	return r, nil
}

func (uc *CasosAdmin) nomeDoPassageiro(ctx context.Context, id string) string {
	c, err := uc.d.Contas.BuscarPorDono(ctx, conta.Passageiro, id)
	if err != nil {
		return ""
	}
	return c.Nome
}
