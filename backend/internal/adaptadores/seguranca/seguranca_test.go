package seguranca

import (
	"strings"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

func TestSenhas(t *testing.T) {
	s := Senhas{Iteracoes: 1000}
	h, err := s.Gerar("minha senha")
	if err != nil || strings.Contains(h, "minha senha") {
		t.Fatalf("hash: %q %v", h, err)
	}
	h2, _ := s.Gerar("minha senha")
	if h == h2 {
		t.Fatal("cada hash deve ter um sal diferente")
	}
	if !s.Conferir(h, "minha senha") || s.Conferir(h, "outra senha") || s.Conferir("lixo", "minha senha") {
		t.Fatal("conferência errada")
	}
}

func TestTokens(t *testing.T) {
	agora := time.Unix(1_800_000_000, 0)
	tk := Tokens{Segredo: []byte(strings.Repeat("s", 32)), Validade: time.Hour, ValidadeAdmin: time.Minute,
		Agora: func() time.Time { return agora }}
	s := aplicacao.Sessao{ContaID: "c1", Papel: conta.Passageiro, DonoID: "p1", Nome: "Ana"}
	tok, err := tk.Emitir(s)
	if err != nil {
		t.Fatal(err)
	}
	if lido, err := tk.Ler(tok); err != nil || lido != s {
		t.Fatalf("lido %+v %v", lido, err)
	}
	outro := tk
	outro.Segredo = []byte(strings.Repeat("x", 32))
	if _, err := outro.Ler(tok); err == nil {
		t.Fatal("token com outro segredo foi aceito")
	}
	partes := strings.Split(tok, ".")
	if _, err := tk.Ler(partes[0] + "." + b64url.EncodeToString([]byte(`{"sub":"c1","papel":"admin","exp":9999999999}`)) + "." + partes[2]); err == nil {
		t.Fatal("token alterado foi aceito")
	}
	tarde := tk
	tarde.Agora = func() time.Time { return agora.Add(2 * time.Hour) }
	if _, err := tarde.Ler(tok); err == nil {
		t.Fatal("token vencido foi aceito")
	}
	if _, err := (Tokens{Segredo: []byte("curto")}).Emitir(s); err == nil {
		t.Fatal("segredo curto deveria falhar")
	}
}
