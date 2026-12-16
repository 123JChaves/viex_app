// Package memoria implementa as portas de persistência em memória, para o
// protótipo e os testes. Em produção entram os adaptadores de PostgreSQL e
// Redis com as mesmas interfaces.
package memoria

import (
	"context"
	"sync"
)

// Transacoes serializa os casos de uso: um de cada vez lê e grava.
type Transacoes struct{ mu sync.Mutex }

func (t *Transacoes) Executar(ctx context.Context, fn func(ctx context.Context) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return fn(ctx)
}
