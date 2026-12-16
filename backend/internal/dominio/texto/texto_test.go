package texto

import (
	"strings"
	"testing"
)

func TestNome(teste *testing.T) {
	bons := map[string]string{
		"  Ana   Maria ":          "Ana Maria",
		"José D'Ávila":            "José D'Ávila",
		"Maria-Clara dos S. Lima": "Maria-Clara dos S. Lima",
		"   ":                     "",
	}
	for entrada, esperado := range bons {
		got, err := Nome(entrada)
		if err != nil || got != esperado {
			teste.Errorf("Nome(%q) = %q, %v", entrada, got, err)
		}
	}
	ruins := []string{"<script>alert(1)</script>", "Ana<b>", "Robert'); DROP TABLE contas;--",
		"Ana\x00", "João‮", "123", "'''", strings.Repeat("a", 81), "Ana \"Bia\"", "a/b", "\xff"}
	for _, entrada := range ruins {
		if _, err := Nome(entrada); err != ErrNomeInvalido {
			teste.Errorf("Nome(%q) deveria falhar", entrada)
		}
	}
}

func TestSimples(teste *testing.T) {
	if got, err := Simples("  motorista@exemplo.com.br ", 77); err != nil || got != "motorista@exemplo.com.br" {
		teste.Errorf("Simples = %q, %v", got, err)
	}
	for _, entrada := range []string{"<img src=x>", "a\nb", "x\"y", strings.Repeat("a", 78)} {
		if _, err := Simples(entrada, 77); err != ErrTextoInvalido {
			teste.Errorf("Simples(%q) deveria falhar", entrada)
		}
	}
}
