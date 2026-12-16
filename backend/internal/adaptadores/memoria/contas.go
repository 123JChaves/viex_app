package memoria

import (
	"context"
	"sync"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

// Contas guarda as contas de acesso, uma por telefone em cada papel.
type Contas struct {
	mu    sync.RWMutex
	porID map[string]conta.Conta
}

func NovasContas() *Contas { return &Contas{porID: map[string]conta.Conta{}} }

func (r *Contas) BuscarPorTelefone(_ context.Context, papel conta.Papel, telefone string) (conta.Conta, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.porID {
		if c.Papel == papel && c.Telefone == telefone {
			return c, nil
		}
	}
	return conta.Conta{}, aplicacao.ErrNaoEncontrado
}

func (r *Contas) Criar(_ context.Context, c conta.Conta) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, outra := range r.porID {
		if outra.Papel == c.Papel && outra.Telefone == c.Telefone {
			return aplicacao.ErrTelefoneEmUso
		}
	}
	r.porID[c.ID] = c
	return nil
}

func (r *Contas) BuscarPorDono(_ context.Context, papel conta.Papel, donoID string) (conta.Conta, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.porID {
		if c.Papel == papel && c.DonoID == donoID {
			return c, nil
		}
	}
	return conta.Conta{}, aplicacao.ErrNaoEncontrado
}

func (r *Contas) ExistePapel(_ context.Context, papel conta.Papel) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.porID {
		if c.Papel == papel {
			return true, nil
		}
	}
	return false, nil
}

func (r *Contas) Salvar(_ context.Context, c conta.Conta) error {
	r.mu.Lock()
	r.porID[c.ID] = c
	r.mu.Unlock()
	return nil
}
