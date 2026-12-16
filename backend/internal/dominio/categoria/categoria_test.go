package categoria

import "testing"

func TestParse(t *testing.T) {
	if c, err := Parse("executivo"); err != nil || c.Info().Veiculo != "Sedã completo, 4 portas" {
		t.Fatalf("%v %v", c, err)
	}
	if _, err := Parse("luxo"); err == nil {
		t.Fatal("categoria desconhecida deveria falhar")
	}
}
