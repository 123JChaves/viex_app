package tarifa

import "testing"

func TestEstimar(teste *testing.T) {
	tab := Tabela{Bandeirada: 400, PorKm: 200, PorMinuto: 30, TarifaMinima: 900}
	if got := Estimar(tab, 5000, 600); got != 400+1000+300 {
		teste.Fatalf("got %d", got)
	}
	if got := Estimar(tab, 500, 60); got != 900 {
		teste.Fatalf("tarifa mínima não aplicada: %d", got)
	}
}
