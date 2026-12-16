// Package arquivos guarda as fotos dos documentos numa pasta do servidor.
// A pasta não é servida pelo nginx: só a API lê, e só para o admin.
package arquivos

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

type Disco struct{ Pasta string }

var errChave = errors.New("nome de arquivo inválido")

// caminho impede sair da pasta (".." ou caminho absoluto).
func (disco Disco) caminho(chave string) (string, error) {
	limpa := filepath.Clean(filepath.FromSlash(chave))
	if chave == "" || filepath.IsAbs(limpa) || limpa == "." || strings.HasPrefix(limpa, "..") {
		return "", errChave
	}
	return filepath.Join(disco.Pasta, limpa), nil
}

// Salvar grava num arquivo temporário e renomeia: nunca fica foto pela metade.
// Pastas 0700 e arquivos 0600: só o usuário da API lê (dados pessoais, LGPD).
func (disco Disco) Salvar(_ context.Context, chave string, dados []byte) error {
	caminho, err := disco.caminho(chave)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o700); err != nil {
		return fmt.Errorf("criar pasta de arquivos: %w", err)
	}
	temporario, err := os.CreateTemp(filepath.Dir(caminho), ".envio-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporario.Name())
	if _, err := temporario.Write(dados); err != nil {
		temporario.Close()
		return err
	}
	if err := temporario.Chmod(0o600); err != nil {
		temporario.Close()
		return err
	}
	if err := temporario.Close(); err != nil {
		return err
	}
	return os.Rename(temporario.Name(), caminho)
}

func (disco Disco) Abrir(_ context.Context, chave string) ([]byte, error) {
	caminho, err := disco.caminho(chave)
	if err != nil {
		return nil, err
	}
	dados, err := os.ReadFile(caminho)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, aplicacao.ErrNaoEncontrado
	}
	return dados, err
}
