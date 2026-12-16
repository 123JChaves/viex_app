package geo

import "testing"

func TestDistanciaEntreCampoMouraoECascavel(t *testing.T) {
	d := DistanciaM(Ponto{-24.0456, -52.3787}, Ponto{-24.9555, -53.4552})
	if d < 140000 || d > 155000 {
		t.Fatalf("deveria dar ~148 km, deu %.0f m", d)
	}
}
