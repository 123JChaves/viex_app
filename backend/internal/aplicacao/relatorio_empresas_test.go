package aplicacao_test

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func TestRelatorioDeCorridasDaEmpresa(t *testing.T) {
	c := novosCasos(t)
	motorista := motoristaOnline(t, c, "Bia", categoria.Comum, centro, 5000)
	ana := funcionarioDeEmpresa(t, c)
	empresas, err := c.Admin.ListarEmpresas(ctx)
	exigir(t, err)
	empresaID := empresas[0].ID
	beto, err := c.Admin.CadastrarFuncionario(ctx, empresaID, "Beto", "44944445555", "529.982.247-25", "abcdef", aplicacao.DadosDoVinculo{})
	exigir(t, err)

	cr, err := c.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{
		PassageiroID: ana, Categoria: categoria.Comum, Origem: centro, Destino: destino, Pagamento: pagamento.Faturada,
		EnderecoOrigem: "Av. Capitão Índio Bandeira, 1000", EnderecoDestino: "Rodoviária de Campo Mourão",
	})
	exigir(t, err)
	fim := levarAteOFim(t, c, cr.ID, motorista)
	solicitar(t, c, beto.PassageiroID, categoria.Comum, pagamento.Faturada) // fica em andamento
	solicitar(t, c, "p1", categoria.Comum, pagamento.Dinheiro)              // particular: não entra

	agora := time.Now()
	p := aplicacao.Periodo{De: agora.Add(-24 * time.Hour), Ate: agora.Add(24 * time.Hour)}
	resumo, err := c.Admin.ResumoEmpresas(ctx, p)
	exigir(t, err)
	if len(resumo) != 1 || resumo[0].Corridas != 2 || resumo[0].Finalizadas != 1 || resumo[0].Valor != fim.Preco {
		t.Fatalf("resumo: %+v", resumo)
	}

	r, err := c.Admin.RelatorioDaEmpresa(ctx, empresaID, p, "")
	exigir(t, err)
	if r.Totais.Corridas != 2 || len(r.Corridas) != 2 || len(r.PorFuncionario) != 2 {
		t.Fatalf("relatório: %+v", r)
	}
	so, err := c.Admin.RelatorioDaEmpresa(ctx, empresaID, p, ana)
	exigir(t, err)
	if len(so.Corridas) != 1 || so.Totais.Valor != fim.Preco || len(so.PorFuncionario) != 2 {
		t.Fatalf("filtro por funcionário: %+v", so)
	}
	got := so.Corridas[0]
	if got.Funcionario != "Funcionária Teste" || got.EnderecoOrigem != "Av. Capitão Índio Bandeira, 1000" || got.EnderecoDestino != "Rodoviária de Campo Mourão" {
		t.Fatalf("corrida do relatório: %+v", got)
	}

	// Fora do período não aparece nada; período ao contrário é recusado.
	antes := aplicacao.Periodo{De: agora.Add(-72 * time.Hour), Ate: agora.Add(-48 * time.Hour)}
	if r, err := c.Admin.RelatorioDaEmpresa(ctx, empresaID, antes, ""); err != nil || len(r.Corridas) != 0 {
		t.Fatalf("fora do período: %v %+v", err, r)
	}
	if _, err := c.Admin.ResumoEmpresas(ctx, aplicacao.Periodo{De: p.Ate, Ate: p.De}); !errors.Is(err, aplicacao.ErrPeriodoInvalido) {
		t.Fatalf("período invertido: %v", err)
	}
}

func TestEnderecoComScriptERecusado(t *testing.T) {
	c := novosCasos(t)
	_, err := c.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{
		PassageiroID: "p1", Categoria: categoria.Comum, Origem: centro, Destino: destino, Pagamento: pagamento.Dinheiro,
		EnderecoOrigem: "Rua <b>1</b>",
	})
	if err == nil {
		t.Fatal("endereço com < > deveria ser recusado")
	}
}
