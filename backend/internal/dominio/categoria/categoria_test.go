package categoria

import "testing"

func TestParse(teste *testing.T) {
	if categoria, err := Parse("executivo"); err != nil || categoria.Info().Veiculo != "Sedã completo, 4 portas" {
		teste.Fatalf("%v %v", categoria, err)
	}
	if _, err := Parse("luxo"); err == nil {
		teste.Fatal("categoria desconhecida deveria falhar")
	}
}
