package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

func TestCadastroELogin(t *testing.T) {
	c := novosCasos(t)
	a, err := c.Acesso.CadastrarPassageiro(ctx, "Bia", "(44) 97777-6666", "abcdef")
	exigir(t, err)
	if a.Token == "" || a.Sessao.Papel != conta.Passageiro || a.Sessao.Nome != "Bia" {
		t.Fatalf("acesso %+v", a)
	}
	if _, err := c.Passageiros.Consultar(ctx, a.Sessao.DonoID); err != nil {
		t.Fatalf("o passageiro deveria existir: %v", err)
	}
	if _, err := c.Acesso.CadastrarPassageiro(ctx, "Outra", "44977776666", "abcdef"); !errors.Is(err, aplicacao.ErrTelefoneEmUso) {
		t.Fatalf("telefone repetido: %v", err)
	}
	if _, err := c.Acesso.Entrar(ctx, conta.Passageiro, "44977776666", "errada"); !errors.Is(err, aplicacao.ErrLoginInvalido) {
		t.Fatalf("senha errada: %v", err)
	}
	if _, err := c.Acesso.Entrar(ctx, conta.Motorista, "44977776666", "abcdef"); !errors.Is(err, aplicacao.ErrLoginInvalido) {
		t.Fatalf("conta de passageiro não entra como motorista: %v", err)
	}
	e, err := c.Acesso.Entrar(ctx, conta.Passageiro, "5544977776666", "abcdef")
	exigir(t, err)
	s, err := c.Acesso.LerSessao(e.Token)
	exigir(t, err)
	if s.DonoID != a.Sessao.DonoID {
		t.Fatalf("sessão %+v", s)
	}

	m, err := c.Acesso.CadastrarMotorista(ctx, "Ana", "44988887777", "123456", categoria.Premium)
	exigir(t, err)
	mm, err := c.Motoristas.Consultar(ctx, m.Sessao.DonoID)
	exigir(t, err)
	if mm.Aprovado || mm.Nome != "Ana" {
		t.Fatalf("motorista novo deve esperar aprovação: %+v", mm)
	}

	exigir(t, c.Acesso.GarantirAdmin(ctx, "44911112222", "primeira"))
	exigir(t, c.Acesso.GarantirAdmin(ctx, "44911112222", "segunda"))
	if _, err := c.Acesso.Entrar(ctx, conta.Admin, "44911112222", "primeira"); err == nil {
		t.Fatal("a senha antiga do admin não deveria valer")
	}
	_, err = c.Acesso.Entrar(ctx, conta.Admin, "44911112222", "segunda")
	exigir(t, err)

	// Primeiro admin sem login só se ainda não houver nenhum (aqui já há)
	if _, err := c.Acesso.CadastrarAdmin(ctx, nil, "Outro", "44933334444", "senha-forte"); !errors.Is(err, aplicacao.ErrJaTemAdmin) {
		t.Fatalf("segundo admin sem login: %v", err)
	}
	sessaoAdmin := aplicacao.Sessao{Papel: conta.Admin}
	_, err = c.Acesso.CadastrarAdmin(ctx, &sessaoAdmin, "Outro", "44933334444", "senha-forte")
	exigir(t, err)
}

func TestPrimeiroAdmin(t *testing.T) {
	c := novosCasos(t)
	a, err := c.Acesso.CadastrarAdmin(ctx, nil, "Juliano", "44911112222", "senha-forte")
	exigir(t, err)
	if a.Sessao.Papel != conta.Admin {
		t.Fatalf("acesso %+v", a)
	}
	_, err = c.Acesso.Entrar(ctx, conta.Admin, "44911112222", "senha-forte")
	exigir(t, err)
}
