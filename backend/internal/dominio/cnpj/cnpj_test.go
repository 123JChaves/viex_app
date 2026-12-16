package cnpj

import "testing"

func TestNormalizar(teste *testing.T) {
	validos := map[string]string{
		"11.222.333/0001-81": "11222333000181",
		"11222333000181":     "11222333000181",
		"12.abc.345/01de-35": "12ABC34501DE35", // formato novo, com letras
	}
	for entrada, esperado := range validos {
		got, err := Normalizar(entrada)
		if err != nil || got != esperado {
			teste.Errorf("Normalizar(%q) = %q, %v", entrada, got, err)
		}
	}
	for _, entrada := range []string{"", "11.222.333/0001-82", "00.000.000/0000-00", "11222333000", "<script>", "12ABC34501DE3A", "11.222.333/0001-81; DROP"} {
		if _, err := Normalizar(entrada); err != ErrInvalido {
			teste.Errorf("Normalizar(%q) deveria falhar", entrada)
		}
	}
}

func TestFormatado(teste *testing.T) {
	if got := Formatado("11222333000181"); got != "11.222.333/0001-81" {
		teste.Errorf("Formatado = %q", got)
	}
}
