package aplicacao

import (
	"context"
	"sort"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

// CasosAdmin são os casos de uso do painel da administração.
type CasosAdmin struct{ dependencias Dependencias }

// Aprovar libera o motorista para ficar online. Só aprova cadastro completo
// (CPF, veículo, CNH e fotos); a conferência das fotos é feita pelo admin.
func (casos *CasosAdmin) Aprovar(ctx context.Context, id string) (motoristaAtual motorista.Motorista, err error) {
	err = alterarMotorista(ctx, casos.dependencias, id, func(motoristaEmEdicao *motorista.Motorista) error {
		if err := motoristaEmEdicao.Aprovar(); err != nil {
			return err
		}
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

// TarifaEmUso é uma tabela de preço (categoria ou empresas) com a taxa do VIEX.
type TarifaEmUso struct {
	Chave  tarifa.Chave
	Tabela tarifa.Tabela
	TaxaBP int64
	// Provisoria é verdadeiro enquanto o painel não gravou esta tabela.
	Provisoria bool
}

// Tarifas devolve as tabelas em uso, na ordem do painel.
func (casos *CasosAdmin) Tarifas(ctx context.Context) ([]TarifaEmUso, error) {
	out := make([]TarifaEmUso, 0, len(tarifa.Chaves))
	for _, chave := range tarifa.Chaves {
		tabela, ok, err := casos.dependencias.Tarifas.Buscar(ctx, chave)
		if err != nil {
			return nil, err
		}
		if !ok {
			tabela = casos.dependencias.Regras.Tarifas[chave]
		}
		out = append(out, TarifaEmUso{chave, tabela, casos.dependencias.Regras.TaxaBP, !ok})
	}
	return out, nil
}

// DefinirTarifa grava a tabela de uma categoria (ou das empresas). Vale para
// as próximas corridas; as já pedidas mantêm o preço combinado.
func (casos *CasosAdmin) DefinirTarifa(ctx context.Context, chave tarifa.Chave, tabela tarifa.Tabela) (TarifaEmUso, error) {
	if tabela.Modo == tarifa.Faixas {
		tabela.Bandeirada, tabela.PorKm, tabela.PorMinuto, tabela.TarifaMinima, tabela.MinimaAteMetros = 0, 0, 0, 0, 0
	} else {
		tabela.Faixas = nil
	}
	if err := tabela.Validar(); err != nil {
		return TarifaEmUso{}, err
	}
	if err := casos.dependencias.Tarifas.Salvar(ctx, chave, tabela); err != nil {
		return TarifaEmUso{}, err
	}
	return TarifaEmUso{chave, tabela, casos.dependencias.Regras.TaxaBP, false}, nil
}

// FotoDoMotorista devolve a foto de um documento (ou do perfil) do motorista.
func (casos *CasosAdmin) FotoDoMotorista(ctx context.Context, id string, foto motorista.Foto) (dados []byte, tipo string, err error) {
	motoristaAtual, err := casos.dependencias.Motoristas.Buscar(ctx, id)
	if err != nil {
		return nil, "", err
	}
	chave := motoristaAtual.Cadastro.FotoCNH
	switch foto {
	case motorista.FotoCRLV:
		chave = motoristaAtual.Cadastro.FotoCRLV
	case motorista.FotoPerfil:
		chave = motoristaAtual.Cadastro.FotoPerfil
	}
	if chave == "" {
		return nil, "", ErrSemFoto
	}
	dados, err = casos.dependencias.Arquivos.Abrir(ctx, chave)
	return dados, TipoDaFoto(chave), err
}
