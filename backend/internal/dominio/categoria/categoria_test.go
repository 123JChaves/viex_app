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

func TestAtendeSegueAHierarquia(teste *testing.T) {
	casos := []struct {
		motorista, pedida Categoria
		atende            bool
	}{
		{Comum, Comum, true}, {Comum, Executivo, false}, {Comum, Premium, false},
		{Executivo, Comum, true}, {Executivo, Executivo, true}, {Executivo, Premium, false},
		{Premium, Comum, true}, {Premium, Executivo, true}, {Premium, Premium, true},
		{Categoria("x"), Comum, false}, {Premium, Categoria("x"), false},
	}
	for _, caso := range casos {
		if obtido := caso.motorista.Atende(caso.pedida); obtido != caso.atende {
			teste.Errorf("%s atende %s = %v, esperado %v", caso.motorista, caso.pedida, obtido, caso.atende)
		}
	}
}
