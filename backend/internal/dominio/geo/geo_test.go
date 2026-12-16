package geo

import "testing"

func TestDistanciaEntreCampoMouraoECascavel(teste *testing.T) {
	distancia := DistanciaM(Ponto{-24.0456, -52.3787}, Ponto{-24.9555, -53.4552})
	if distancia < 140000 || distancia > 155000 {
		teste.Fatalf("deveria dar ~148 km, deu %.0f m", distancia)
	}
}
