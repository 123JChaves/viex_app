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

func (periodo Periodo) valido() bool {
	return periodo.Ate.After(periodo.De) && periodo.Ate.Sub(periodo.De) <= periodoMaximo
}

// Totais somam as corridas. Valor e taxas contam só as finalizadas, que são
// as que a empresa paga.
type Totais struct {
	Corridas    int
	Finalizadas int
	Canceladas  int
	Valor       int64
}

func (totais *Totais) somar(corridaAtual corrida.Corrida) {
	totais.Corridas++
	switch corridaAtual.Status {
	case corrida.Finalizada:
		totais.Finalizadas++
		totais.Valor += corridaAtual.Preco
	case corrida.Cancelada:
		totais.Canceladas++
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
func (casos *CasosAdmin) ResumoEmpresas(ctx context.Context, periodo Periodo) ([]TotaisDaEmpresa, error) {
	if !periodo.valido() {
		return nil, ErrPeriodoInvalido
	}
	empresas, err := casos.ListarEmpresas(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TotaisDaEmpresa, 0, len(empresas))
	for _, empresa := range empresas {
		corridas, err := casos.dependencias.Corridas.DaEmpresa(ctx, empresa.ID, periodo.De, periodo.Ate, "")
		if err != nil {
			return nil, err
		}
		linha := TotaisDaEmpresa{Empresa: empresa}
		for _, corrida := range corridas {
			linha.somar(corrida)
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
func (casos *CasosAdmin) RelatorioDaEmpresa(ctx context.Context, empresaID string, periodo Periodo, passageiroID string) (RelatorioEmpresa, error) {
	if !periodo.valido() {
		return RelatorioEmpresa{}, ErrPeriodoInvalido
	}
	empresa, err := casos.dependencias.Empresas.Buscar(ctx, empresaID)
	if err != nil {
		return RelatorioEmpresa{}, err
	}
	corridas, err := casos.dependencias.Corridas.DaEmpresa(ctx, empresaID, periodo.De, periodo.Ate, "")
	if err != nil {
		return RelatorioEmpresa{}, err
	}
	relatorio := RelatorioEmpresa{Empresa: empresa, Periodo: periodo, PorFuncionario: []TotaisDoFuncionario{}, Corridas: []CorridaDaEmpresa{}}
	porID := map[string]*TotaisDoFuncionario{}
	for _, corrida := range corridas {
		totaisDoFuncionario := porID[corrida.PassageiroID]
		if totaisDoFuncionario == nil {
			totaisDoFuncionario = &TotaisDoFuncionario{PassageiroID: corrida.PassageiroID, Nome: casos.nomeDoPassageiro(ctx, corrida.PassageiroID)}
			porID[corrida.PassageiroID] = totaisDoFuncionario
		}
		totaisDoFuncionario.somar(corrida)
		if passageiroID != "" && corrida.PassageiroID != passageiroID {
			continue
		}
		relatorio.Totais.somar(corrida)
		relatorio.Corridas = append(relatorio.Corridas, CorridaDaEmpresa{Corrida: corrida, Funcionario: totaisDoFuncionario.Nome})
	}
	for _, totaisDoFuncionario := range porID {
		relatorio.PorFuncionario = append(relatorio.PorFuncionario, *totaisDoFuncionario)
	}
	sort.Slice(relatorio.PorFuncionario, func(indice, posicao int) bool {
		return strings.ToLower(relatorio.PorFuncionario[indice].Nome) < strings.ToLower(relatorio.PorFuncionario[posicao].Nome)
	})
	return relatorio, nil
}

func (casos *CasosAdmin) nomeDoPassageiro(ctx context.Context, id string) string {
	contaAtual, err := casos.dependencias.Contas.BuscarPorDono(ctx, conta.Passageiro, id)
	if err != nil {
		return ""
	}
	return contaAtual.Nome
}
