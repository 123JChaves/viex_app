package geo

import "testing"

func TestPolilinhaIdaEVolta(teste *testing.T) {
	// Exemplo da documentação do Google.
	pontos, err := DecodificarPolilinha("_p~iF~ps|U_ulLnnqC_mqNvxq`@")
	if err != nil || len(pontos) != 3 || pontos[0] != (Ponto{38.5, -120.2}) || pontos[2] != (Ponto{43.252, -126.453}) {
		teste.Fatalf("decodificar: %v %v", pontos, err)
	}
	if texto := CodificarPolilinha(pontos); texto != "_p~iF~ps|U_ulLnnqC_mqNvxq`@" {
		teste.Fatalf("codificar: %q", texto)
	}
	if _, err := DecodificarPolilinha("_p~iF~ps|"); err == nil {
		teste.Fatal("polilinha cortada deveria falhar")
	}
}
