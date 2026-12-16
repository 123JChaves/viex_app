package veiculo

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
)

func TestPlaca(teste *testing.T) {
	for entrada, esperado := range map[string]string{"abc-1234": "ABC1234", "ABC 1D23": "ABC1D23", " bra2e19 ": "BRA2E19"} {
		if obtido, err := NormalizarPlaca(entrada); err != nil || obtido != esperado {
			teste.Errorf("%q: %q %v", entrada, obtido, err)
		}
	}
	for _, invalida := range []string{"", "AB1234", "1BC1234", "ABCD123", "ABC12345", "ABC1DD3"} {
		if _, err := NormalizarPlaca(invalida); !errors.Is(err, ErrPlaca) {
			teste.Errorf("%q deveria ser inválida", invalida)
		}
	}
	if PlacaFormatada("ABC1234") != "ABC-1234" || PlacaFormatada("ABC1D23") != "ABC1D23" {
		teste.Fatal("formatação")
	}
}

func TestNovo(teste *testing.T) {
	if carro, err := Novo("abc1d23", "Toyota", "Corolla", "Prata", 2023, categoria.Premium, 2026); err != nil || carro.Placa != "ABC1D23" {
		teste.Fatalf("%+v %v", carro, err)
	}
	if _, err := Novo("abc1d23", "Toyota", "Corolla", "Prata", 2020, categoria.Premium, 2026); !errors.Is(err, ErrAnoPremium) {
		teste.Fatal("premium com 6 anos")
	}
	if _, err := Novo("abc1d23", "Fiat", "Uno", "Branco", 2010, categoria.Comum, 2026); err != nil {
		teste.Fatal(err)
	}
	if _, err := Novo("abc1d23", "", "Uno", "Branco", 2010, categoria.Comum, 2026); !errors.Is(err, ErrDadosVeiculo) {
		teste.Fatal("sem marca")
	}
	if _, err := Novo("abc1d23", "Fiat", "Uno", "Branco", 2030, categoria.Comum, 2026); !errors.Is(err, ErrAno) {
		teste.Fatal("ano futuro")
	}
}
