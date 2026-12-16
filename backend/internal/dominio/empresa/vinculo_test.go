package empresa

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

func TestVinculo(t *testing.T) {
	agora := time.Now()
	v, err := NovoVinculo("v1", "e1", "p1", " 123 ", "Financeiro", agora)
	if err != nil || v.Matricula != "123" || !v.Ativo() {
		t.Fatalf("NovoVinculo = %+v, %v", v, err)
	}
	if _, err := NovoVinculo("v2", "e1", "p1", "<b>", "", agora); !errors.Is(err, texto.ErrTextoInvalido) {
		t.Errorf("matrícula com tag: %v", err)
	}
	if err := v.Encerrar(agora.Add(time.Hour)); err != nil || v.Ativo() {
		t.Fatalf("Encerrar: %v %+v", err, v)
	}
	if err := v.Encerrar(agora); !errors.Is(err, ErrVinculoEncerrado) {
		t.Errorf("encerrar duas vezes: %v", err)
	}
}
