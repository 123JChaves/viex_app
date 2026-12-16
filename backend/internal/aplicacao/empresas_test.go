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

func TestEmpresaEFuncionarios(t *testing.T) {
	c := novosCasos(t)
	e, err := c.Admin.CadastrarEmpresa(ctx, "Cooperativa Mourão", "11.222.333/0001-81")
	exigir(t, err)
	if _, err := c.Admin.CadastrarEmpresa(ctx, "Outra", "11222333000181"); !errors.Is(err, aplicacao.ErrCNPJEmUso) {
		t.Fatalf("CNPJ repetido: %v", err)
	}
	if _, err := c.Admin.CadastrarEmpresa(ctx, "Outra", "11.222.333/0001-82"); !errors.Is(err, cnpj.ErrInvalido) {
		t.Fatalf("CNPJ inválido: %v", err)
	}

	// Funcionário novo: ganha conta e já entra no app.
	f, err := c.Admin.CadastrarFuncionario(ctx, e.ID, "Carla Souza", "44955556666", "529.982.247-25", "abcdef",
		aplicacao.DadosDoVinculo{Matricula: "A-17", CentroCusto: "Financeiro"})
	exigir(t, err)
	if f.Nome != "Carla Souza" || f.Telefone != "44955556666" || f.Matricula != "A-17" || f.CentroCusto != "Financeiro" {
		t.Fatalf("funcionário %+v", f)
	}
	a, err := c.Acesso.Entrar(ctx, conta.Passageiro, "44955556666", "abcdef")
	exigir(t, err)
	if a.Sessao.DonoID != f.PassageiroID {
		t.Fatalf("sessão %+v", a.Sessao)
	}

	// Passageiro particular que já existia é ligado pelo CPF.
	part, err := c.Acesso.CadastrarPassageiro(ctx, "Diego Lima", "44944443333", "98765432100", "abcdef")
	exigir(t, err)
	motoristaOnline(t, c, "Ana", categoria.Comum, centro, 10000)
	if _, err := c.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{PassageiroID: part.Sessao.DonoID, Categoria: categoria.Comum,
		Origem: centro, Destino: centro, Pagamento: pagamento.Faturada}); !errors.Is(err, empresa.ErrSemVinculo) {
		t.Fatalf("particular não pode faturar: %v", err)
	}
	if nome, ok, _ := c.Passageiros.EmpresaAtual(ctx, part.Sessao.DonoID); ok || nome != "" {
		t.Fatal("particular não tem empresa")
	}
	diego, err := c.Admin.VincularFuncionario(ctx, e.ID, "987.654.321-00", aplicacao.DadosDoVinculo{})
	exigir(t, err)
	if nome, ok, _ := c.Passageiros.EmpresaAtual(ctx, part.Sessao.DonoID); !ok || nome != "Cooperativa Mourão" {
		t.Fatalf("empresa atual: %q %v", nome, ok)
	}
	// Um vínculo ativo por vez: não liga a outra empresa sem desligar antes.
	outra, err := c.Admin.CadastrarEmpresa(ctx, "Outra Empresa", "12.ABC.345/01DE-35")
	exigir(t, err)
	if _, err := c.Admin.VincularFuncionario(ctx, outra.ID, "98765432100", aplicacao.DadosDoVinculo{}); !errors.Is(err, aplicacao.ErrJaVinculado) {
		t.Fatalf("dois vínculos ativos: %v", err)
	}

	lista, err := c.Admin.ListarFuncionarios(ctx, e.ID)
	exigir(t, err)
	if len(lista) != 2 || lista[0].Nome != "Carla Souza" || lista[1].Nome != "Diego Lima" {
		t.Fatalf("lista %+v", lista)
	}

	// Empresa desativada não fatura; funcionário desligado volta a particular.
	_, err = c.Admin.DesativarEmpresa(ctx, e.ID)
	exigir(t, err)
	if _, err := c.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{PassageiroID: f.PassageiroID, Categoria: categoria.Comum,
		Origem: centro, Destino: centro, Pagamento: pagamento.Faturada}); !errors.Is(err, empresa.ErrInativa) {
		t.Fatalf("empresa desativada: %v", err)
	}
	exigir(t, c.Admin.DesligarFuncionario(ctx, diego.VinculoID))
	if lista, _ := c.Admin.ListarFuncionarios(ctx, e.ID); len(lista) != 1 {
		t.Fatalf("depois de desligar: %+v", lista)
	}
	if err := c.Admin.DesligarFuncionario(ctx, diego.VinculoID); !errors.Is(err, empresa.ErrVinculoEncerrado) {
		t.Fatalf("desligar duas vezes: %v", err)
	}
	// Desligado, pode ser ligado a outra empresa (o vínculo antigo fica no histórico).
	_, err = c.Admin.VincularFuncionario(ctx, outra.ID, "98765432100", aplicacao.DadosDoVinculo{})
	exigir(t, err)
}
