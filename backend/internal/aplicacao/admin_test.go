package aplicacao_test

import (
	"errors"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func TestAprovacaoResumoESuspensao(t *testing.T) {
	c := novosCasos(t)
	pendente, _ := c.Motoristas.Cadastrar(ctx, "Novo", categoria.Comum)
	if err := c.Motoristas.DefinirOnline(ctx, pendente.ID, true, centro); !errors.Is(err, motorista.ErrNaoAprovado) {
		t.Fatalf("sem aprovação não pode ficar online: %v", err)
	}
	if r, _ := c.Admin.Resumo(ctx); r.AprovacoesPendentes != 1 {
		t.Fatalf("resumo %+v", r)
	}

	id := motoristaOnline(t, c, "Ana", categoria.Comum, centro, 10000)
	if lista, _ := c.Admin.ListarMotoristas(ctx); lista[0].ID != pendente.ID {
		t.Fatal("pendentes devem vir primeiro")
	}
	cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
	fim := levarAteOFim(t, c, cr.ID, id)
	r, _ := c.Admin.Resumo(ctx)
	if r.CorridasHoje != 1 || r.FaturamentoHoje != fim.Preco || r.TaxasHoje != fim.Taxa || r.MotoristasOnline != 1 {
		t.Fatalf("resumo %+v", r)
	}

	_, err := c.Admin.Suspender(ctx, id)
	exigir(t, err)
	if r, _ := c.Admin.Resumo(ctx); r.MotoristasOnline != 0 || r.AprovacoesPendentes != 2 {
		t.Fatalf("suspenso deveria sair do ar: %+v", r)
	}
	if outra := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista); outra.OfertadaA != "" {
		t.Fatal("suspenso não recebe oferta")
	}
	if lista, _ := c.Admin.ListarCorridas(ctx, 1); len(lista) != 1 {
		t.Fatalf("limite não respeitado: %d", len(lista))
	}
}
