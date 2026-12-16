package empresa

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/cnpj"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

func TestNova(teste *testing.T) {
	agora := time.Now()
	empresa, err := Nova("e1", "  Cooperativa & Filhos Ltda ", "11.222.333/0001-81", agora)
	if err != nil || empresa.Nome != "Cooperativa & Filhos Ltda" || empresa.CNPJ != "11222333000181" || !empresa.Ativa {
		teste.Fatalf("Nova = %+v, %v", empresa, err)
	}
	if _, err := Nova("e2", "", "11222333000181", agora); !errors.Is(err, ErrNomeVazio) {
		teste.Errorf("sem nome: %v", err)
	}
	if _, err := Nova("e3", "<script>", "11222333000181", agora); !errors.Is(err, texto.ErrTextoInvalido) {
		teste.Errorf("nome com script: %v", err)
	}
	if _, err := Nova("e4", "Empresa", "123", agora); !errors.Is(err, cnpj.ErrInvalido) {
		teste.Errorf("CNPJ inválido: %v", err)
	}
}
