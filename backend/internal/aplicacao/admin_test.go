package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func TestAprovacaoResumoESuspensao(teste *testing.T) {
	casos := novosCasos(teste)
	pendente, _ := casos.Motoristas.Cadastrar(ctx, "Novo", categoria.Comum)
	if err := casos.Motoristas.DefinirOnline(ctx, pendente.ID, true, centro); !errors.Is(err, motorista.ErrNaoAprovado) {
		teste.Fatalf("sem aprovação não pode ficar online: %v", err)
	}
	if resumo, _ := casos.Admin.Resumo(ctx); resumo.AprovacoesPendentes != 1 {
		teste.Fatalf("resumo %+v", resumo)
	}

	id := motoristaOnline(teste, casos, "Ana", categoria.Comum, centro, 10000)
	if lista, _ := casos.Admin.ListarMotoristas(ctx); lista[0].ID != pendente.ID {
		teste.Fatal("pendentes devem vir primeiro")
	}
	corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	fim := levarAteOFim(teste, casos, corrida.ID, id)
	resumoDoDia, _ := casos.Admin.Resumo(ctx)
	if resumoDoDia.CorridasHoje != 1 || resumoDoDia.FaturamentoHoje != fim.Preco || resumoDoDia.TaxasHoje != fim.Taxa || resumoDoDia.MotoristasOnline != 1 {
		teste.Fatalf("resumo %+v", resumoDoDia)
	}

	_, err := casos.Admin.Suspender(ctx, id)
	exigir(teste, err)
	if resumo, _ := casos.Admin.Resumo(ctx); resumo.MotoristasOnline != 0 || resumo.AprovacoesPendentes != 2 {
		teste.Fatalf("suspenso deveria sair do ar: %+v", resumo)
	}
	if outra := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista); outra.OfertadaA != "" {
		teste.Fatal("suspenso não recebe oferta")
	}
	if lista, _ := casos.Admin.ListarCorridas(ctx, 1); len(lista) != 1 {
		teste.Fatalf("limite não respeitado: %d", len(lista))
	}
}
