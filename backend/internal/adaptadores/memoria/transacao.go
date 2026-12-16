// Package memoria implementa as portas de persistência em memória, para o
// protótipo e os testes. Em produção entram os adaptadores de PostgreSQL e
// Redis com as mesmas interfaces.
package memoria

import (
	"context"
	"sync"
)

// Transacoes serializa os casos de uso: um de cada vez lê e grava.
type Transacoes struct{ trava sync.Mutex }

func (transacoes *Transacoes) Executar(ctx context.Context, funcao func(ctx context.Context) error) error {
	transacoes.trava.Lock()
	defer transacoes.trava.Unlock()
	return funcao(ctx)
}
