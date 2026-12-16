package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestLerLinhasEnv(t *testing.T) {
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
		t.Fatalf("lidas %d variáveis, esperava %d: %v", len(got), len(want), got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, esperava %q", k, got[k], v)
		}
	}
}
