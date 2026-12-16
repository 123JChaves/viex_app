package empresa

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

func TestVinculo(teste *testing.T) {
	agora := time.Now()
	vinculo, err := NovoVinculo("v1", "e1", "p1", " 123 ", "Financeiro", agora)
	if err != nil || vinculo.Matricula != "123" || !vinculo.Ativo() {
		teste.Fatalf("NovoVinculo = %+v, %v", vinculo, err)
	}
	if _, err := NovoVinculo("v2", "e1", "p1", "<b>", "", agora); !errors.Is(err, texto.ErrTextoInvalido) {
		teste.Errorf("matrícula com tag: %v", err)
	}
	if err := vinculo.Encerrar(agora.Add(time.Hour)); err != nil || vinculo.Ativo() {
		teste.Fatalf("Encerrar: %v %+v", err, vinculo)
	}
	if err := vinculo.Encerrar(agora); !errors.Is(err, ErrVinculoEncerrado) {
		teste.Errorf("encerrar duas vezes: %v", err)
	}
}
