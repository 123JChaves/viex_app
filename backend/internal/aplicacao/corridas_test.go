package aplicacao_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/carteira"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/motorista"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

func TestCorridaCompletaDescontaTaxaDosCreditos(t *testing.T) {
	c := novosCasos(t)
	id := motoristaOnline(t, c, "Ana", categoria.Executivo, centro, 10000)
	cr := solicitar(t, c, "p1", categoria.Executivo, pagamento.PixMotorista)
	if cr.OfertadaA != id {
		t.Fatalf("deveria ofertar para Ana: %+v", cr)
	}
	fim := levarAteOFim(t, c, cr.ID, id)

	if saldo := saldoDoMotorista(t, c, id); saldo != 10000-fim.Taxa {
		t.Fatalf("saldo %d, taxa %d", saldo, fim.Taxa)
	}
	if fim.Taxa != fim.Preco*15/100 {
		t.Fatalf("taxa deveria ser 15%% do preço: %d de %d", fim.Taxa, fim.Preco)
	}
	_, err := c.Corridas.Avaliar(ctx, cr.ID, 5)
	exigir(t, err)
	if metas, _ := c.Motoristas.Metas(ctx, id); metas.Avaliacao != 5 || metas.Pontuacao != 100 {
		t.Fatalf("metas %+v", metas)
	}
}

func TestSemCreditoOuDeOutraCategoriaNaoRecebeCorrida(t *testing.T) {
	c := novosCasos(t)
	motoristaOnline(t, c, "Comum", categoria.Comum, centro, 10000)
	motoristaOnline(t, c, "Sem crédito", categoria.Premium, centro, 0)
	recarregarPassageiro(t, c, "p1", 50000)
	funcionario := funcionarioDeEmpresa(t, c)
	for _, forma := range []pagamento.Forma{pagamento.PixMotorista, pagamento.Saldo, pagamento.Faturada, pagamento.Dinheiro} {
		quem := "p1"
		if forma == pagamento.Faturada {
			quem = funcionario
		}
		if cr := solicitar(t, c, quem, categoria.Premium, forma); cr.Status != corrida.SemMotorista {
			t.Fatalf("%s: não deveria ter motorista: %+v", forma, cr)
		}
	}
}

func TestFaturadaCreditaMotorista(t *testing.T) {
	c := novosCasos(t)
	id := motoristaOnline(t, c, "Bia", categoria.Comum, centro, 5000)
	cr := solicitar(t, c, funcionarioDeEmpresa(t, c), categoria.Comum, pagamento.Faturada)
	if cr.EmpresaID == "" {
		t.Fatalf("corrida faturada sem empresa: %+v", cr)
	}
	fim := levarAteOFim(t, c, cr.ID, id)
	if saldo := saldoDoMotorista(t, c, id); saldo != 5000+fim.Preco-fim.Taxa {
		t.Fatalf("saldo %d", saldo)
	}
	if metas, _ := c.Motoristas.Metas(ctx, id); metas.CorridasFaturadas != 1 {
		t.Fatalf("metas %+v", metas)
	}
}

func TestRejeicaoPassaParaOProximo(t *testing.T) {
	c := novosCasos(t)
	perto := motoristaOnline(t, c, "Perto", categoria.Comum, centro, 10000)
	longe := motoristaOnline(t, c, "Longe", categoria.Comum, geo.Ponto{Lat: -24.0500, Lng: -52.3800}, 10000)
	cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
	if cr.OfertadaA != perto {
		t.Fatal("deveria ofertar ao mais perto primeiro")
	}
	cr, err := c.Corridas.Rejeitar(ctx, cr.ID, perto)
	exigir(t, err)
	if cr.OfertadaA != longe {
		t.Fatalf("depois da rejeição deveria ir para o próximo: %+v", cr)
	}
	if m, _ := c.Motoristas.Consultar(ctx, perto); m.Pontuacao.Pontos != 98 {
		t.Fatalf("rejeição deveria tirar 2 pontos: %d", m.Pontuacao.Pontos)
	}
}

func TestCancelamentosERejeicoesBloqueiamOMotorista(t *testing.T) {
	c := novosCasos(t)
	id := motoristaOnline(t, c, "Caio", categoria.Comum, centro, 100000)
	for range 3 {
		cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
		_, err := c.Corridas.Aceitar(ctx, cr.ID, id)
		exigir(t, err)
		_, err = c.Corridas.CancelarPeloMotorista(ctx, cr.ID, id)
		exigir(t, err)
	}
	// 100 → 90 → 82 → 74 (aceite soma 2, até o teto de 100; cancelamento tira 10)
	m, _ := c.Motoristas.Consultar(ctx, id)
	if m.Pontuacao.Pontos != 74 || m.Pontuacao.Bloqueado() {
		t.Fatalf("pontos %d", m.Pontuacao.Pontos)
	}
	for _, esperado := range []int{72, 70} {
		cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
		_, err := c.Corridas.Rejeitar(ctx, cr.ID, id)
		exigir(t, err)
		if m, _ = c.Motoristas.Consultar(ctx, id); m.Pontuacao.Pontos != esperado || !m.Online {
			t.Fatalf("esperava %d pontos e online: %+v", esperado, m)
		}
	}
	cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
	_, err := c.Corridas.Rejeitar(ctx, cr.ID, id) // 68: bloqueia
	exigir(t, err)
	if m, _ = c.Motoristas.Consultar(ctx, id); !m.Pontuacao.Bloqueado() || m.Online {
		t.Fatalf("deveria estar bloqueado e offline: %+v", m)
	}
	if err := c.Motoristas.DefinirOnline(ctx, id, true, centro); !errors.Is(err, motorista.ErrBloqueado) {
		t.Fatalf("não deveria conseguir ficar online: %v", err)
	}
	if cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista); cr.Status != corrida.SemMotorista {
		t.Fatal("bloqueado não recebe oferta")
	}
}

func TestSoOMotoristaOfertadoAceita(t *testing.T) {
	c := novosCasos(t)
	motoristaOnline(t, c, "A", categoria.Comum, centro, 10000)
	outro, _ := c.Motoristas.Cadastrar(ctx, "B", categoria.Comum)
	cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
	if _, err := c.Corridas.Aceitar(ctx, cr.ID, outro.ID); !errors.Is(err, corrida.ErrNaoOfertada) {
		t.Fatalf("esperava ErrNaoOfertada, veio %v", err)
	}
}

func TestCorridaDoMotoristaMostraOfertaEDepoisACorridaEmCurso(t *testing.T) {
	c := novosCasos(t)
	id := motoristaOnline(t, c, "Ana", categoria.Comum, centro, 10000)
	if _, ok, _ := c.Corridas.DoMotorista(ctx, id); ok {
		t.Fatal("sem corrida ainda")
	}
	cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
	if oferta, ok, _ := c.Corridas.DoMotorista(ctx, id); !ok || oferta.ID != cr.ID {
		t.Fatal("deveria mostrar a oferta")
	}
	levarAteOFim(t, c, cr.ID, id)
	if _, ok, _ := c.Corridas.DoMotorista(ctx, id); ok {
		t.Fatal("finalizada não aparece mais")
	}
	if _, _, err := c.Corridas.DoMotorista(ctx, "nao-existe"); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		t.Fatal("motorista inexistente deveria dar ErrNaoEncontrado")
	}
}

func TestCorridaPagaComSaldo(t *testing.T) {
	c := novosCasos(t)
	id := motoristaOnline(t, c, "Ana", categoria.Executivo, centro, 5000)
	if _, err := c.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{PassageiroID: "p1", Categoria: categoria.Executivo, Origem: centro, Destino: destino, Pagamento: pagamento.Saldo}); !errors.Is(err, carteira.ErrSaldoInsuficiente) {
		t.Fatalf("sem saldo não pode pedir corrida paga com saldo: %v", err)
	}
	recarregarPassageiro(t, c, "p1", 10000)
	cr := solicitar(t, c, "p1", categoria.Executivo, pagamento.Saldo)
	if saldo := saldoDoPassageiro(t, c, "p1"); saldo != 9562-cr.Preco {
		t.Fatalf("preço deveria ficar reservado: %d", saldo)
	}
	fim := levarAteOFim(t, c, cr.ID, id)
	if saldo := saldoDoMotorista(t, c, id); saldo != 5000+fim.Preco-fim.Taxa {
		t.Fatalf("motorista deveria receber o valor sem a taxa: %d", saldo)
	}

	cr2 := solicitar(t, c, "p1", categoria.Executivo, pagamento.Saldo)
	antes := saldoDoPassageiro(t, c, "p1")
	_, err := c.Corridas.CancelarPeloPassageiro(ctx, cr2.ID)
	exigir(t, err)
	if depois := saldoDoPassageiro(t, c, "p1"); depois != antes+cr2.Preco {
		t.Fatalf("estorno: antes %d depois %d", antes, depois)
	}
}

func TestCancelamentoDoPassageiroLiberaOMotorista(t *testing.T) {
	c := novosCasos(t)
	id := motoristaOnline(t, c, "Ana", categoria.Comum, centro, 10000)
	cr := solicitar(t, c, "p1", categoria.Comum, pagamento.Dinheiro)
	_, err := c.Corridas.Aceitar(ctx, cr.ID, id)
	exigir(t, err)
	_, err = c.Corridas.CancelarPeloPassageiro(ctx, cr.ID)
	exigir(t, err)
	if m, _ := c.Motoristas.Consultar(ctx, id); m.Ocupado {
		t.Fatal("motorista deveria ficar livre")
	}
}

func TestPixDaCorrida(t *testing.T) {
	c := novosCasos(t)
	id := motoristaOnline(t, c, "Ana Souza", categoria.Comum, centro, 5000)
	cr := solicitar(t, c, "p1", categoria.Comum, pagamento.PixMotorista)
	if _, err := c.Corridas.PixDaCorrida(ctx, cr.ID, 0); !errors.Is(err, aplicacao.ErrSemMotorista) {
		t.Fatalf("antes do aceite não há para quem pagar: %v", err)
	}
	_, err := c.Corridas.Aceitar(ctx, cr.ID, id)
	exigir(t, err)
	if _, err := c.Corridas.PixDaCorrida(ctx, cr.ID, 0); !errors.Is(err, aplicacao.ErrSemChavePix) {
		t.Fatalf("sem chave Pix cadastrada deveria falhar: %v", err)
	}
	_, err = c.Motoristas.DefinirChavePix(ctx, id, "ana@exemplo.com")
	exigir(t, err)

	codigo, err := c.Corridas.PixDaCorrida(ctx, cr.ID, 0)
	exigir(t, err)
	valor := fmt.Sprintf("%d.%02d", cr.Preco/100, cr.Preco%100)
	if !strings.Contains(codigo, "ana@exemplo.com") || !strings.Contains(codigo, valor) {
		t.Fatalf("código sem chave ou valor %s: %s", valor, codigo)
	}
	if outro, _ := c.Corridas.PixDaCorrida(ctx, cr.ID, 2000); !strings.Contains(outro, "540520.00") {
		t.Fatalf("valor editado pelo motorista não entrou: %s", outro)
	}
	faturada := solicitar(t, c, funcionarioDeEmpresa(t, c), categoria.Comum, pagamento.Faturada)
	if _, err := c.Corridas.PixDaCorrida(ctx, faturada.ID, 0); !errors.Is(err, aplicacao.ErrSemPix) {
		t.Fatal("corrida faturada não tem Pix")
	}
}

func TestPagamentoNaHoraDescontaTaxaEPermiteQR(t *testing.T) {
	for _, forma := range []pagamento.Forma{pagamento.Dinheiro, pagamento.CartaoDebito, pagamento.CartaoCredito} {
		c := novosCasos(t)
		id := motoristaOnline(t, c, "Ana", categoria.Comum, centro, 5000)
		_, err := c.Motoristas.DefinirChavePix(ctx, id, "ana@exemplo.com")
		exigir(t, err)
		cr := solicitar(t, c, "p1", categoria.Comum, forma)
		fim := levarAteOFim(t, c, cr.ID, id)
		if saldo := saldoDoMotorista(t, c, id); saldo != 5000-fim.Taxa {
			t.Fatalf("%s: taxa deveria sair dos créditos: %d", forma, saldo)
		}
		if _, err := c.Corridas.PixDaCorrida(ctx, cr.ID, 0); err != nil {
			t.Fatalf("%s: o motorista pode optar por receber via QR: %v", forma, err)
		}
	}
}
