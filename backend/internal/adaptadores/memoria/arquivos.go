package memoria

import (
	"context"
	"slices"
	"sync"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

// Arquivos guarda as fotos em memória (testes e modo sem disco).
type Arquivos struct {
	trava sync.RWMutex
	dados map[string][]byte
}

func NovosArquivos() *Arquivos { return &Arquivos{dados: map[string][]byte{}} }

func (arquivos *Arquivos) Salvar(_ context.Context, chave string, dados []byte) error {
	arquivos.trava.Lock()
	arquivos.dados[chave] = slices.Clone(dados)
	arquivos.trava.Unlock()
	return nil
}

func (arquivos *Arquivos) Abrir(_ context.Context, chave string) ([]byte, error) {
	arquivos.trava.RLock()
	defer arquivos.trava.RUnlock()
	dados, ok := arquivos.dados[chave]
	if !ok {
		return nil, aplicacao.ErrNaoEncontrado
	}
	return slices.Clone(dados), nil
}
