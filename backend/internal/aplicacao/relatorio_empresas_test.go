package aplicacao_test

import (
	"errors"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func TestRelatorioDeCorridasDaEmpresa(teste *testing.T) {
	casos := novosCasos(teste)
	motorista := motoristaOnline(teste, casos, "Bia", categoria.Comum, centro, 5000)
	ana := funcionarioDeEmpresa(teste, casos)
	empresas, err := casos.Admin.ListarEmpresas(ctx)
	exigir(teste, err)
	empresaID := empresas[0].ID
	beto, err := casos.Admin.CadastrarFuncionario(ctx, empresaID, "Beto", "44944445555", "529.982.247-25", "abcdef", aplicacao.DadosDoVinculo{})
	exigir(teste, err)

	corrida, err := casos.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{
		PassageiroID: ana, Categoria: categoria.Comum, Origem: centro, Destino: destino, Pagamento: pagamento.Faturada,
		EnderecoOrigem: "Av. Capitão Índio Bandeira, 1000", EnderecoDestino: "Rodoviária de Campo Mourão",
	})
	exigir(teste, err)
	fim := levarAteOFim(teste, casos, corrida.ID, motorista)
	solicitar(teste, casos, beto.PassageiroID, categoria.Comum, pagamento.Faturada) // fica em andamento
	solicitar(teste, casos, "p1", categoria.Comum, pagamento.Dinheiro)              // particular: não entra

	agora := time.Now()
	periodo := aplicacao.Periodo{De: agora.Add(-24 * time.Hour), Ate: agora.Add(24 * time.Hour)}
	resumo, err := casos.Admin.ResumoEmpresas(ctx, periodo)
	exigir(teste, err)
	if len(resumo) != 1 || resumo[0].Corridas != 2 || resumo[0].Finalizadas != 1 || resumo[0].Valor != fim.Preco {
		teste.Fatalf("resumo: %+v", resumo)
	}

	relatorio, err := casos.Admin.RelatorioDaEmpresa(ctx, empresaID, periodo, "")
	exigir(teste, err)
	if relatorio.Totais.Corridas != 2 || len(relatorio.Corridas) != 2 || len(relatorio.PorFuncionario) != 2 {
		teste.Fatalf("relatório: %+v", relatorio)
	}
	relatorioDaAna, err := casos.Admin.RelatorioDaEmpresa(ctx, empresaID, periodo, ana)
	exigir(teste, err)
	if len(relatorioDaAna.Corridas) != 1 || relatorioDaAna.Totais.Valor != fim.Preco || len(relatorioDaAna.PorFuncionario) != 2 {
		teste.Fatalf("filtro por funcionário: %+v", relatorioDaAna)
	}
	got := relatorioDaAna.Corridas[0]
	if got.Funcionario != "Funcionária Teste" || got.EnderecoOrigem != "Av. Capitão Índio Bandeira, 1000" || got.EnderecoDestino != "Rodoviária de Campo Mourão" {
		teste.Fatalf("corrida do relatório: %+v", got)
	}

	// Fora do período não aparece nada; período ao contrário é recusado.
	antes := aplicacao.Periodo{De: agora.Add(-72 * time.Hour), Ate: agora.Add(-48 * time.Hour)}
	if relatorio, err := casos.Admin.RelatorioDaEmpresa(ctx, empresaID, antes, ""); err != nil || len(relatorio.Corridas) != 0 {
		teste.Fatalf("fora do período: %v %+v", err, relatorio)
	}
	if _, err := casos.Admin.ResumoEmpresas(ctx, aplicacao.Periodo{De: periodo.Ate, Ate: periodo.De}); !errors.Is(err, aplicacao.ErrPeriodoInvalido) {
		teste.Fatalf("período invertido: %v", err)
	}
}

func TestEnderecoComScriptERecusado(teste *testing.T) {
	casos := novosCasos(teste)
	_, err := casos.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{
		PassageiroID: "p1", Categoria: categoria.Comum, Origem: centro, Destino: destino, Pagamento: pagamento.Dinheiro,
		EnderecoOrigem: "Rua <b>1</b>",
	})
	if err == nil {
		teste.Fatal("endereço com < > deveria ser recusado")
	}
}
