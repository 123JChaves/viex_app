package aplicacao

import (
	"context"
	"sort"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

// CasosAdmin são os casos de uso do painel da administração.
type CasosAdmin struct{ d Dependencias }

// Aprovar libera o motorista para ficar online (documentos conferidos).
func (uc *CasosAdmin) Aprovar(ctx context.Context, id string) (m motorista.Motorista, err error) {
	err = alterarMotorista(ctx, uc.d, id, func(mm *motorista.Motorista) error {
		mm.Aprovar()
		m = *mm
		return nil
	})
	return m, err
}

// Suspender tira a aprovação e o motorista sai do ar.
func (uc *CasosAdmin) Suspender(ctx context.Context, id string) (m motorista.Motorista, err error) {
	err = alterarMotorista(ctx, uc.d, id, func(mm *motorista.Motorista) error {
		mm.Suspender()
		m = *mm
		return uc.d.Localizador.Remover(ctx, mm.ID)
	})
	return m, err
}

// ListarMotoristas traz os cadastros pendentes primeiro, depois os mais novos.
func (uc *CasosAdmin) ListarMotoristas(ctx context.Context) ([]motorista.Motorista, error) {
	lista, err := uc.d.Motoristas.Listar(ctx)
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].Aprovado != lista[j].Aprovado {
			return !lista[i].Aprovado
		}
		return lista[i].CriadoEm.After(lista[j].CriadoEm)
	})
	return lista, err
}

func (uc *CasosAdmin) ListarCorridas(ctx context.Context, limite int) ([]corrida.Corrida, error) {
	return uc.d.Corridas.Recentes(ctx, limite)
}

// Resumo são os números da visão geral do dia.
type Resumo struct {
	CorridasHoje        int
	CorridasEmCurso     int
	MotoristasOnline    int
	FaturamentoHoje     int64
	TaxasHoje           int64
	AprovacoesPendentes int
}

func (uc *CasosAdmin) Resumo(ctx context.Context) (r Resumo, err error) {
	agora := uc.d.Relogio.Agora()
	inicioDoDia := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, agora.Location())

	hoje, err := uc.d.Corridas.CriadasDesde(ctx, inicioDoDia)
	if err != nil {
		return r, err
	}
	r.CorridasHoje = len(hoje)
	for _, c := range hoje {
		if c.Status == corrida.Finalizada {
			r.FaturamentoHoje += c.Preco
			r.TaxasHoje += c.Taxa
		}
	}
	if r.CorridasEmCurso, err = uc.d.Corridas.ContarEmCurso(ctx); err != nil {
		return r, err
	}
	motoristas, err := uc.d.Motoristas.Listar(ctx)
	for _, m := range motoristas {
		if m.Online {
			r.MotoristasOnline++
		}
		if !m.Aprovado {
			r.AprovacoesPendentes++
		}
	}
	return r, err
}

// TarifaCategoria é a tarifa de uma categoria com a taxa do VIEX.
type TarifaCategoria struct {
	Categoria categoria.Categoria
	Tabela    tarifa.Tabela
	TaxaBP    int64
}

// Tarifas devolve as tarifas em uso, na ordem das categorias.
func (uc *CasosAdmin) Tarifas() []TarifaCategoria {
	out := make([]TarifaCategoria, 0, len(categoria.Todas))
	for _, c := range categoria.Todas {
		out = append(out, TarifaCategoria{c, uc.d.Regras.Tarifas[c], uc.d.Regras.TaxaBP})
	}
	return out
}
