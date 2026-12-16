package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cpf"
	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

func TestCadastroELogin(teste *testing.T) {
	casos := novosCasos(teste)
	acesso, err := casos.Acesso.CadastrarPassageiro(ctx, "Bia", "(44) 97777-6666", "529.982.247-25", "abcdef")
	exigir(teste, err)
	if acesso.Token == "" || acesso.Sessao.Papel != conta.Passageiro || acesso.Sessao.Nome != "Bia" {
		teste.Fatalf("acesso %+v", acesso)
	}
	if _, err := casos.Passageiros.Consultar(ctx, acesso.Sessao.DonoID); err != nil {
		teste.Fatalf("o passageiro deveria existir: %v", err)
	}
	if _, err := casos.Acesso.CadastrarPassageiro(ctx, "Outra", "44977776666", "98765432100", "abcdef"); !errors.Is(err, aplicacao.ErrTelefoneEmUso) {
		teste.Fatalf("telefone repetido: %v", err)
	}
	if _, err := casos.Acesso.CadastrarPassageiro(ctx, "Outra", "44911119999", "52998224725", "abcdef"); !errors.Is(err, aplicacao.ErrCPFEmUso) {
		teste.Fatalf("CPF repetido: %v", err)
	}
	if _, err := casos.Acesso.CadastrarPassageiro(ctx, "Outra", "44911118888", "", "abcdef"); !errors.Is(err, cpf.ErrInvalido) {
		teste.Fatalf("sem CPF: %v", err)
	}
	if _, err := casos.Acesso.CadastrarPassageiro(ctx, "<script>alert(1)</script>", "44911117777", "24681357928", "abcdef"); !errors.Is(err, texto.ErrNomeInvalido) {
		teste.Fatalf("nome com script: %v", err)
	}
	if _, err := casos.Acesso.Entrar(ctx, conta.Passageiro, "44977776666", "errada"); !errors.Is(err, aplicacao.ErrLoginInvalido) {
		teste.Fatalf("senha errada: %v", err)
	}
	if _, err := casos.Acesso.Entrar(ctx, conta.Motorista, "44977776666", "abcdef"); !errors.Is(err, aplicacao.ErrLoginInvalido) {
		teste.Fatalf("conta de passageiro não entra como motorista: %v", err)
	}
	entrada, err := casos.Acesso.Entrar(ctx, conta.Passageiro, "5544977776666", "abcdef")
	exigir(teste, err)
	sessao, err := casos.Acesso.LerSessao(entrada.Token)
	exigir(teste, err)
	if sessao.DonoID != acesso.Sessao.DonoID {
		teste.Fatalf("sessão %+v", sessao)
	}

	acessoMotorista, err := casos.Acesso.CadastrarMotorista(ctx, "Ana", "44988887777", "123456", categoria.Premium)
	exigir(teste, err)
	motoristaConsultado, err := casos.Motoristas.Consultar(ctx, acessoMotorista.Sessao.DonoID)
	exigir(teste, err)
	if motoristaConsultado.Aprovado || motoristaConsultado.Nome != "Ana" {
		teste.Fatalf("motorista novo deve esperar aprovação: %+v", motoristaConsultado)
	}

	exigir(teste, casos.Acesso.GarantirAdmin(ctx, "44911112222", "primeira"))
	exigir(teste, casos.Acesso.GarantirAdmin(ctx, "44911112222", "segunda"))
	if _, err := casos.Acesso.Entrar(ctx, conta.Admin, "44911112222", "primeira"); err == nil {
		teste.Fatal("a senha antiga do admin não deveria valer")
	}
	_, err = casos.Acesso.Entrar(ctx, conta.Admin, "44911112222", "segunda")
	exigir(teste, err)

	// Primeiro admin sem login só se ainda não houver nenhum (aqui já há)
	if _, err := casos.Acesso.CadastrarAdmin(ctx, nil, "Outro", "44933334444", "senha-forte"); !errors.Is(err, aplicacao.ErrJaTemAdmin) {
		teste.Fatalf("segundo admin sem login: %v", err)
	}
	sessaoAdmin := aplicacao.Sessao{Papel: conta.Admin}
	_, err = casos.Acesso.CadastrarAdmin(ctx, &sessaoAdmin, "Outro", "44933334444", "senha-forte")
	exigir(teste, err)
}

func TestPrimeiroAdmin(teste *testing.T) {
	casos := novosCasos(teste)
	acesso, err := casos.Acesso.CadastrarAdmin(ctx, nil, "Juliano", "44911112222", "senha-forte")
	exigir(teste, err)
	if acesso.Sessao.Papel != conta.Admin {
		teste.Fatalf("acesso %+v", acesso)
	}
	_, err = casos.Acesso.Entrar(ctx, conta.Admin, "44911112222", "senha-forte")
	exigir(teste, err)
}
