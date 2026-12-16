package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/cnpj"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/empresa"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func TestEmpresaEFuncionarios(teste *testing.T) {
	casos := novosCasos(teste)
	empresaAtual, err := casos.Admin.CadastrarEmpresa(ctx, "Cooperativa Mourão", "11.222.333/0001-81")
	exigir(teste, err)
	if _, err := casos.Admin.CadastrarEmpresa(ctx, "Outra", "11222333000181"); !errors.Is(err, aplicacao.ErrCNPJEmUso) {
		teste.Fatalf("CNPJ repetido: %v", err)
	}
	if _, err := casos.Admin.CadastrarEmpresa(ctx, "Outra", "11.222.333/0001-82"); !errors.Is(err, cnpj.ErrInvalido) {
		teste.Fatalf("CNPJ inválido: %v", err)
	}

	// Funcionário novo: ganha conta e já entra no app.
	funcionario, err := casos.Admin.CadastrarFuncionario(ctx, empresaAtual.ID, "Carla Souza", "44955556666", "529.982.247-25", "abcdef",
		aplicacao.DadosDoVinculo{Matricula: "A-17", CentroCusto: "Financeiro"})
	exigir(teste, err)
	if funcionario.Nome != "Carla Souza" || funcionario.Telefone != "44955556666" || funcionario.Matricula != "A-17" || funcionario.CentroCusto != "Financeiro" {
		teste.Fatalf("funcionário %+v", funcionario)
	}
	acesso, err := casos.Acesso.Entrar(ctx, conta.Passageiro, "44955556666", "abcdef")
	exigir(teste, err)
	if acesso.Sessao.DonoID != funcionario.PassageiroID {
		teste.Fatalf("sessão %+v", acesso.Sessao)
	}

	// Passageiro particular que já existia é ligado pelo CPF.
	part, err := casos.Acesso.CadastrarPassageiro(ctx, "Diego Lima", "44944443333", "98765432100", "abcdef")
	exigir(teste, err)
	motoristaOnline(teste, casos, "Ana", categoria.Comum, centro, 10000)
	if _, err := casos.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{PassageiroID: part.Sessao.DonoID, Categoria: categoria.Comum,
		Origem: centro, Destino: centro, Pagamento: pagamento.Faturada}); !errors.Is(err, empresa.ErrSemVinculo) {
		teste.Fatalf("particular não pode faturar: %v", err)
	}
	if nome, ok, _ := casos.Passageiros.EmpresaAtual(ctx, part.Sessao.DonoID); ok || nome != "" {
		teste.Fatal("particular não tem empresa")
	}
	diego, err := casos.Admin.VincularFuncionario(ctx, empresaAtual.ID, "987.654.321-00", aplicacao.DadosDoVinculo{})
	exigir(teste, err)
	if nome, ok, _ := casos.Passageiros.EmpresaAtual(ctx, part.Sessao.DonoID); !ok || nome != "Cooperativa Mourão" {
		teste.Fatalf("empresa atual: %q %v", nome, ok)
	}
	// Um vínculo ativo por vez: não liga a outra empresa sem desligar antes.
	outra, err := casos.Admin.CadastrarEmpresa(ctx, "Outra Empresa", "12.ABC.345/01DE-35")
	exigir(teste, err)
	if _, err := casos.Admin.VincularFuncionario(ctx, outra.ID, "98765432100", aplicacao.DadosDoVinculo{}); !errors.Is(err, aplicacao.ErrJaVinculado) {
		teste.Fatalf("dois vínculos ativos: %v", err)
	}

	lista, err := casos.Admin.ListarFuncionarios(ctx, empresaAtual.ID)
	exigir(teste, err)
	if len(lista) != 2 || lista[0].Nome != "Carla Souza" || lista[1].Nome != "Diego Lima" {
		teste.Fatalf("lista %+v", lista)
	}

	// Empresa desativada não fatura; funcionário desligado volta a particular.
	_, err = casos.Admin.DesativarEmpresa(ctx, empresaAtual.ID)
	exigir(teste, err)
	if _, err := casos.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{PassageiroID: funcionario.PassageiroID, Categoria: categoria.Comum,
		Origem: centro, Destino: centro, Pagamento: pagamento.Faturada}); !errors.Is(err, empresa.ErrInativa) {
		teste.Fatalf("empresa desativada: %v", err)
	}
	exigir(teste, casos.Admin.DesligarFuncionario(ctx, diego.VinculoID))
	if lista, _ := casos.Admin.ListarFuncionarios(ctx, empresaAtual.ID); len(lista) != 1 {
		teste.Fatalf("depois de desligar: %+v", lista)
	}
	if err := casos.Admin.DesligarFuncionario(ctx, diego.VinculoID); !errors.Is(err, empresa.ErrVinculoEncerrado) {
		teste.Fatalf("desligar duas vezes: %v", err)
	}
	// Desligado, pode ser ligado a outra empresa (o vínculo antigo fica no histórico).
	_, err = casos.Admin.VincularFuncionario(ctx, outra.ID, "98765432100", aplicacao.DadosDoVinculo{})
	exigir(teste, err)
}
