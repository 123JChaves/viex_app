package tarifa

import "testing"

func TestEstimar(t *testing.T) {
	tab := Tabela{Bandeirada: 400, PorKm: 200, PorMinuto: 30, TarifaMinima: 900}
	if got := Estimar(tab, 5000, 600); got != 400+1000+300 {
		t.Fatalf("got %d", got)
	}
	if got := Estimar(tab, 500, 60); got != 900 {
		t.Fatalf("tarifa mínima não aplicada: %d", got)
	}
}
