package conta

import "testing"

func TestNormalizarTelefone(t *testing.T) {
	bons := map[string]string{
		"(44) 99999-8888":   "44999998888",
		"+55 44 99999-8888": "44999998888",
		"4433334444":        "4433334444",
		"55 (44) 3333-4444": "4433334444",
	}
	for entrada, esperado := range bons {
		if got, err := NormalizarTelefone(entrada); err != nil || got != esperado {
			t.Errorf("%q: got %q, %v; esperado %q", entrada, got, err, esperado)
		}
	}
	for _, ruim := range []string{"", "999998888", "044999998888", "449999988881234"} {
		if _, err := NormalizarTelefone(ruim); err == nil {
			t.Errorf("%q deveria ser inválido", ruim)
		}
	}
}

func TestValidarSenha(t *testing.T) {
	if ValidarSenha("12345") == nil {
		t.Error("senha curta passou")
	}
	if ValidarSenha("123456") != nil {
		t.Error("senha de 6 caracteres deveria passar")
	}
}
