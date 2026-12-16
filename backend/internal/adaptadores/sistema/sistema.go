// Package sistema implementa relógio e geração de ids com a biblioteca padrão.
package sistema

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Relogio struct{}

func (Relogio) Agora() time.Time { return time.Now() }

// IDs gera ids aleatórios de 16 caracteres hexadecimais.
type IDs struct{}

func (IDs) Novo() string {
	conteudo := make([]byte, 8)
	_, _ = rand.Read(conteudo)
	return hex.EncodeToString(conteudo)
}
