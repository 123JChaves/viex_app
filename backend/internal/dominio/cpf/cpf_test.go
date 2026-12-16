package cpf

import "testing"

func TestNormalizar(teste *testing.T) {
	validos := map[string]string{
		"529.982.247-25": "52998224725",
		"52998224725":    "52998224725",
		"111.444.777-35": "11144477735",
	}
	for entrada, esperado := range validos {
		got, err := Normalizar(entrada)
		if err != nil || got != esperado {
			teste.Errorf("Normalizar(%q) = %q, %v", entrada, got, err)
		}
	}
	invalidos := []string{"", "123", "529.982.247-26", "111.111.111-11", "000.000.000-00",
		"5299822472<", "<script>", "52998224725 OR 1=1", "529982247251"}
	for _, entrada := range invalidos {
		if _, err := Normalizar(entrada); err != ErrInvalido {
			teste.Errorf("Normalizar(%q) deveria falhar", entrada)
		}
	}
}

func TestMascarado(teste *testing.T) {
	if got := Mascarado("52998224725"); got != "***.***.***-25" {
		teste.Errorf("Mascarado = %q", got)
	}
}

func TestComVerificadores(teste *testing.T) {
	if numero := ComVerificadores("123456789"); numero != "12345678909" {
		teste.Fatalf("esperava 12345678909, veio %q", numero)
	}
	if ComVerificadores("12345678") != "" || ComVerificadores("12345678a") != "" {
		teste.Fatal("base inválida deveria voltar vazia")
	}
}
