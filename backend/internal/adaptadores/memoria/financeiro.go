package memoria

import (
	"context"
	"sort"
	"sync"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/financeiro"
)

// Financeiro guarda cobranças e recebedores em memória (dev e testes).
type Financeiro struct {
	cobrancas   *tabela[financeiro.Cobranca]
	recebedores *tabela[financeiro.Recebedor]
}

func NovoFinanceiro() *Financeiro {
	return &Financeiro{
		cobrancas: novaTabela(func(cobranca financeiro.Cobranca) financeiro.Cobranca {
			cobranca.Divisao = append([]financeiro.Parte(nil), cobranca.Divisao...)
			return cobranca
		}),
		recebedores: novaTabela(func(recebedor financeiro.Recebedor) financeiro.Recebedor { return recebedor }),
	}
}

func (repositorio *Financeiro) SalvarCobranca(_ context.Context, cobranca financeiro.Cobranca) error {
	repositorio.cobrancas.salvar(cobranca.ID, cobranca)
	return nil
}

func (repositorio *Financeiro) BuscarCobranca(_ context.Context, id string) (financeiro.Cobranca, error) {
	return repositorio.cobrancas.buscar(id)
}

func (repositorio *Financeiro) CobrancaDoProvedor(_ context.Context, provedor, provedorID string) (financeiro.Cobranca, error) {
	achadas := repositorio.cobrancas.filtrar(func(cobranca financeiro.Cobranca) bool {
		return provedorID != "" && cobranca.Provedor == provedor && cobranca.ProvedorID == provedorID
	})
	if len(achadas) == 0 {
		return financeiro.Cobranca{}, aplicacao.ErrNaoEncontrado
	}
	return achadas[0], nil
}

func (repositorio *Financeiro) CobrancasDe(_ context.Context, referencia string) ([]financeiro.Cobranca, error) {
	achadas := repositorio.cobrancas.filtrar(func(cobranca financeiro.Cobranca) bool { return cobranca.Referencia == referencia })
	sort.Slice(achadas, func(indice, posicao int) bool { return achadas[indice].CriadaEm.Before(achadas[posicao].CriadaEm) })
	return achadas, nil
}

func (repositorio *Financeiro) SalvarRecebedor(_ context.Context, recebedor financeiro.Recebedor) error {
	repositorio.recebedores.salvar(recebedor.MotoristaID, recebedor)
	return nil
}

func (repositorio *Financeiro) BuscarRecebedor(_ context.Context, motoristaID string) (financeiro.Recebedor, bool, error) {
	recebedor, err := repositorio.recebedores.buscar(motoristaID)
	if err != nil {
		return recebedor, false, nil
	}
	return recebedor, true, nil
}

func (repositorio *Financeiro) RecebedorDoProvedor(_ context.Context, provedor, provedorID string) (financeiro.Recebedor, error) {
	achados := repositorio.recebedores.filtrar(func(recebedor financeiro.Recebedor) bool {
		return provedorID != "" && recebedor.Provedor == provedor && recebedor.ProvedorID == provedorID
	})
	if len(achados) == 0 {
		return financeiro.Recebedor{}, aplicacao.ErrNaoEncontrado
	}
	return achados[0], nil
}

// Eventos guarda os eventos publicados, para os testes conferirem.
type Eventos struct {
	trava      sync.Mutex
	publicados []financeiro.Evento
}

func NovosEventos() *Eventos { return &Eventos{} }

func (eventos *Eventos) Publicar(_ context.Context, evento financeiro.Evento) error {
	eventos.trava.Lock()
	eventos.publicados = append(eventos.publicados, evento)
	eventos.trava.Unlock()
	return nil
}

// Publicados devolve uma cópia do que foi publicado até agora.
func (eventos *Eventos) Publicados() []financeiro.Evento {
	eventos.trava.Lock()
	defer eventos.trava.Unlock()
	return append([]financeiro.Evento(nil), eventos.publicados...)
}
