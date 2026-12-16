package arquivos

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

func TestDisco(teste *testing.T) {
	pasta := teste.TempDir()
	disco := Disco{Pasta: pasta}
	ctx := context.Background()
	if err := disco.Salvar(ctx, "motoristas/m1/cnh-1.jpg", []byte("foto")); err != nil {
		teste.Fatal(err)
	}
	dados, err := disco.Abrir(ctx, "motoristas/m1/cnh-1.jpg")
	if err != nil || string(dados) != "foto" {
		teste.Fatalf("%q %v", dados, err)
	}
	info, _ := os.Stat(filepath.Join(pasta, "motoristas", "m1", "cnh-1.jpg"))
	if info.Mode().Perm() != 0o600 {
		teste.Fatalf("permissão %v", info.Mode().Perm())
	}
	if _, err := disco.Abrir(ctx, "motoristas/m1/nao.jpg"); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		teste.Fatal(err)
	}
	for _, ruim := range []string{"../fora.jpg", "/etc/passwd", "", "motoristas/../../x"} {
		if err := disco.Salvar(ctx, ruim, []byte("x")); err == nil {
			teste.Errorf("%q deveria ser recusado", ruim)
		}
	}
}
