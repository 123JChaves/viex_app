package pontuacao

import "testing"

func TestRegras(t *testing.T) {
	p := Nova()
	p.Aplicar(Aceitou)
	if p.Pontos != 100 {
		t.Fatalf("não pode passar de 100: %d", p.Pontos)
	}
	p.Aplicar(Rejeitou)
	if p.Pontos != 98 {
		t.Fatalf("rejeição deveria tirar 2: %d", p.Pontos)
	}
	p.Aplicar(CancelouAposAceitar)
	if p.Pontos != 88 {
		t.Fatalf("cancelamento deveria tirar 10: %d", p.Pontos)
	}
	p.Aplicar(Aceitou)
	if p.Pontos != 90 {
		t.Fatalf("aceite deveria somar 2: %d", p.Pontos)
	}
}

func TestBloqueioAbaixoDe70(t *testing.T) {
	p := Pontuacao{Pontos: 70}
	if p.Bloqueado() {
		t.Fatal("70 pontos ainda não bloqueia")
	}
	p.Aplicar(Rejeitou)
	if !p.Bloqueado() {
		t.Fatal("68 pontos deveria bloquear")
	}
	p.Aplicar(Aceitou)
	if p.Bloqueado() {
		t.Fatal("voltando a 70 deveria desbloquear")
	}
}

func TestNaoFicaNegativo(t *testing.T) {
	p := Pontuacao{Pontos: 5}
	p.Aplicar(CancelouAposAceitar)
	if p.Pontos != 0 {
		t.Fatalf("got %d", p.Pontos)
	}
}
