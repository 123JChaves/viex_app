package pontuacao

import "testing"

func TestRegras(teste *testing.T) {
	pontuacao := Nova()
	pontuacao.Aplicar(Aceitou)
	if pontuacao.Pontos != 100 {
		teste.Fatalf("não pode passar de 100: %d", pontuacao.Pontos)
	}
	pontuacao.Aplicar(Rejeitou)
	if pontuacao.Pontos != 98 {
		teste.Fatalf("rejeição deveria tirar 2: %d", pontuacao.Pontos)
	}
	pontuacao.Aplicar(CancelouAposAceitar)
	if pontuacao.Pontos != 88 {
		teste.Fatalf("cancelamento deveria tirar 10: %d", pontuacao.Pontos)
	}
	pontuacao.Aplicar(Aceitou)
	if pontuacao.Pontos != 90 {
		teste.Fatalf("aceite deveria somar 2: %d", pontuacao.Pontos)
	}
}

func TestBloqueioAbaixoDe70(teste *testing.T) {
	pontuacao := Pontuacao{Pontos: 70}
	if pontuacao.Bloqueado() {
		teste.Fatal("70 pontos ainda não bloqueia")
	}
	pontuacao.Aplicar(Rejeitou)
	if !pontuacao.Bloqueado() {
		teste.Fatal("68 pontos deveria bloquear")
	}
	pontuacao.Aplicar(Aceitou)
	if pontuacao.Bloqueado() {
		teste.Fatal("voltando a 70 deveria desbloquear")
	}
}

func TestNaoFicaNegativo(teste *testing.T) {
	pontuacao := Pontuacao{Pontos: 5}
	pontuacao.Aplicar(CancelouAposAceitar)
	if pontuacao.Pontos != 0 {
		teste.Fatalf("got %d", pontuacao.Pontos)
	}
}
