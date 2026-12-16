package memoria

import (
	"context"
	"sync"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

// Contas guarda as contas de acesso, uma por telefone em cada papel.
type Contas struct {
	trava sync.RWMutex
	porID map[string]conta.Conta
}

func NovasContas() *Contas { return &Contas{porID: map[string]conta.Conta{}} }

func (repositorio *Contas) BuscarPorTelefone(_ context.Context, papel conta.Papel, telefone string) (conta.Conta, error) {
	repositorio.trava.RLock()
	defer repositorio.trava.RUnlock()
	for _, conta := range repositorio.porID {
		if conta.Papel == papel && conta.Telefone == telefone {
			return conta, nil
		}
	}
	return conta.Conta{}, aplicacao.ErrNaoEncontrado
}

func (repositorio *Contas) Criar(_ context.Context, contaAtual conta.Conta) error {
	repositorio.trava.Lock()
	defer repositorio.trava.Unlock()
	for _, outra := range repositorio.porID {
		if outra.Papel == contaAtual.Papel && outra.Telefone == contaAtual.Telefone {
			return aplicacao.ErrTelefoneEmUso
		}
	}
	repositorio.porID[contaAtual.ID] = contaAtual
	return nil
}

func (repositorio *Contas) BuscarPorDono(_ context.Context, papel conta.Papel, donoID string) (conta.Conta, error) {
	repositorio.trava.RLock()
	defer repositorio.trava.RUnlock()
	for _, conta := range repositorio.porID {
		if conta.Papel == papel && conta.DonoID == donoID {
			return conta, nil
		}
	}
	return conta.Conta{}, aplicacao.ErrNaoEncontrado
}

func (repositorio *Contas) ExistePapel(_ context.Context, papel conta.Papel) (bool, error) {
	repositorio.trava.RLock()
	defer repositorio.trava.RUnlock()
	for _, conta := range repositorio.porID {
		if conta.Papel == papel {
			return true, nil
		}
	}
	return false, nil
}

func (repositorio *Contas) Salvar(_ context.Context, contaAtual conta.Conta) error {
	repositorio.trava.Lock()
	repositorio.porID[contaAtual.ID] = contaAtual
	repositorio.trava.Unlock()
	return nil
}
