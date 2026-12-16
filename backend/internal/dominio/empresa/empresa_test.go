package empresa

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/cnpj"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

func TestNova(t *testing.T) {
	agora := time.Now()
	e, err := Nova("e1", "  Cooperativa & Filhos Ltda ", "11.222.333/0001-81", agora)
	if err != nil || e.Nome != "Cooperativa & Filhos Ltda" || e.CNPJ != "11222333000181" || !e.Ativa {
		t.Fatalf("Nova = %+v, %v", e, err)
	}
	if _, err := Nova("e2", "", "11222333000181", agora); !errors.Is(err, ErrNomeVazio) {
		t.Errorf("sem nome: %v", err)
	}
	if _, err := Nova("e3", "<script>", "11222333000181", agora); !errors.Is(err, texto.ErrTextoInvalido) {
		t.Errorf("nome com script: %v", err)
	}
	if _, err := Nova("e4", "Empresa", "123", agora); !errors.Is(err, cnpj.ErrInvalido) {
		t.Errorf("CNPJ inválido: %v", err)
	}
}
