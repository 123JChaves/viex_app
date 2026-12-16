package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestLerLinhasEnv(teste *testing.T) {
	texto := `
# comentário
PORT=8000
export VIEX_DEMO=0
JWT_SECRET="abc def"
NOME='com # dentro'
VAZIO=
TAXA=1500 # provisório
SEM_IGUAL
`
	got := lerLinhasEnv(bufio.NewScanner(strings.NewReader(texto)))
	want := map[string]string{
		"PORT": "8000", "VIEX_DEMO": "0", "JWT_SECRET": "abc def",
		"NOME": "com # dentro", "VAZIO": "", "TAXA": "1500",
	}
	if len(got) != len(want) {
		teste.Fatalf("lidas %d variáveis, esperava %d: %v", len(got), len(want), got)
	}
	for chave, valor := range want {
		if got[chave] != valor {
			teste.Errorf("%s = %q, esperava %q", chave, got[chave], valor)
		}
	}
}
