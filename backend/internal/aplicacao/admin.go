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
type CasosAdmin struct{ dependencias Dependencias }

// Aprovar libera o motorista para ficar online (documentos conferidos).
func (casos *CasosAdmin) Aprovar(ctx context.Context, id string) (motoristaAtual motorista.Motorista, err error) {
	err = alterarMotorista(ctx, casos.dependencias, id, func(motoristaEmEdicao *motorista.Motorista) error {
		motoristaEmEdicao.Aprovar()
		motoristaAtual = *motoristaEmEdicao
		return nil
	})
	return motoristaAtual, err
}

// Suspender tira a aprovação e o motorista sai do ar.
func (casos *CasosAdmin) Suspender(ctx context.Context, id string) (motoristaAtual motorista.Motorista, err error) {
	err = alterarMotorista(ctx, casos.dependencias, id, func(motoristaEmEdicao *motorista.Motorista) error {
		motoristaEmEdicao.Suspender()
		motoristaAtual = *motoristaEmEdicao
		return casos.dependencias.Localizador.Remover(ctx, motoristaEmEdicao.ID)
	})
	return motoristaAtual, err
}

// ListarMotoristas traz os cadastros pendentes primeiro, depois os mais novos.
func (casos *CasosAdmin) ListarMotoristas(ctx context.Context) ([]motorista.Motorista, error) {
	lista, err := casos.dependencias.Motoristas.Listar(ctx)
	sort.Slice(lista, func(indice, posicao int) bool {
		if lista[indice].Aprovado != lista[posicao].Aprovado {
			return !lista[indice].Aprovado
		}
		return lista[indice].CriadoEm.After(lista[posicao].CriadoEm)
	})
	return lista, err
}

func (casos *CasosAdmin) ListarCorridas(ctx context.Context, limite int) ([]corrida.Corrida, error) {
	return casos.dependencias.Corridas.Recentes(ctx, limite)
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

func (casos *CasosAdmin) Resumo(ctx context.Context) (resumo Resumo, err error) {
	agora := casos.dependencias.Relogio.Agora()
	inicioDoDia := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, agora.Location())

	hoje, err := casos.dependencias.Corridas.CriadasDesde(ctx, inicioDoDia)
	if err != nil {
		return resumo, err
	}
	resumo.CorridasHoje = len(hoje)
	for _, corridaAtual := range hoje {
		if corridaAtual.Status == corrida.Finalizada {
			resumo.FaturamentoHoje += corridaAtual.Preco
			resumo.TaxasHoje += corridaAtual.Taxa
		}
	}
	if resumo.CorridasEmCurso, err = casos.dependencias.Corridas.ContarEmCurso(ctx); err != nil {
		return resumo, err
	}
	motoristas, err := casos.dependencias.Motoristas.Listar(ctx)
	for _, motorista := range motoristas {
		if motorista.Online {
			resumo.MotoristasOnline++
		}
		if !motorista.Aprovado {
			resumo.AprovacoesPendentes++
		}
	}
	return resumo, err
}

// TarifaCategoria é a tarifa de uma categoria com a taxa do VIEX.
type TarifaCategoria struct {
	Categoria categoria.Categoria
	Tabela    tarifa.Tabela
	TaxaBP    int64
}

// Tarifas devolve as tarifas em uso, na ordem das categorias.
func (casos *CasosAdmin) Tarifas() []TarifaCategoria {
	out := make([]TarifaCategoria, 0, len(categoria.Todas))
	for _, categoriaAtual := range categoria.Todas {
		out = append(out, TarifaCategoria{categoriaAtual, casos.dependencias.Regras.Tarifas[categoriaAtual], casos.dependencias.Regras.TaxaBP})
	}
	return out
}
