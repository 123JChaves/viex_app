package seguranca

import (
	"strings"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

func TestSenhas(teste *testing.T) {
	senhas := Senhas{Iteracoes: 1000}
	hash, err := senhas.Gerar("minha senha")
	if err != nil || strings.Contains(hash, "minha senha") {
		teste.Fatalf("hash: %q %v", hash, err)
	}
	outroHash, _ := senhas.Gerar("minha senha")
	if hash == outroHash {
		teste.Fatal("cada hash deve ter um sal diferente")
	}
	if !senhas.Conferir(hash, "minha senha") || senhas.Conferir(hash, "outra senha") || senhas.Conferir("lixo", "minha senha") {
		teste.Fatal("conferência errada")
	}
}

func TestTokens(teste *testing.T) {
	agora := time.Unix(1_800_000_000, 0)
	tokens := Tokens{Segredo: []byte(strings.Repeat("s", 32)), Validade: time.Hour, ValidadeAdmin: time.Minute,
		Agora: func() time.Time { return agora }}
	sessao := aplicacao.Sessao{ContaID: "c1", Papel: conta.Passageiro, DonoID: "p1", Nome: "Ana"}
	tok, err := tokens.Emitir(sessao)
	if err != nil {
		teste.Fatal(err)
	}
	if lido, err := tokens.Ler(tok); err != nil || lido != sessao {
		teste.Fatalf("lido %+v %v", lido, err)
	}
	outro := tokens
	outro.Segredo = []byte(strings.Repeat("x", 32))
	if _, err := outro.Ler(tok); err == nil {
		teste.Fatal("token com outro segredo foi aceito")
	}
	partes := strings.Split(tok, ".")
	if _, err := tokens.Ler(partes[0] + "." + b64url.EncodeToString([]byte(`{"sub":"c1","papel":"admin","exp":9999999999}`)) + "." + partes[2]); err == nil {
		teste.Fatal("token alterado foi aceito")
	}
	tarde := tokens
	tarde.Agora = func() time.Time { return agora.Add(2 * time.Hour) }
	if _, err := tarde.Ler(tok); err == nil {
		teste.Fatal("token vencido foi aceito")
	}
	if _, err := (Tokens{Segredo: []byte("curto")}).Emitir(sessao); err == nil {
		teste.Fatal("segredo curto deveria falhar")
	}
}
