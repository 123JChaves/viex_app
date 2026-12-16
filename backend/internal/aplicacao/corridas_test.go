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

func TestCorridaCompletaDescontaTaxaDosCreditos(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Ana", categoria.Executivo, centro, 10000)
	corrida := solicitar(teste, casos, "p1", categoria.Executivo, pagamento.PixMotorista)
	if corrida.OfertadaA != id {
		teste.Fatalf("deveria ofertar para Ana: %+v", corrida)
	}
	fim := levarAteOFim(teste, casos, corrida.ID, id)

	if saldo := saldoDoMotorista(teste, casos, id); saldo != 10000-fim.Taxa {
		teste.Fatalf("saldo %d, taxa %d", saldo, fim.Taxa)
	}
	if fim.Taxa != fim.Preco*15/100 {
		teste.Fatalf("taxa deveria ser 15%% do preço: %d de %d", fim.Taxa, fim.Preco)
	}
	_, err := casos.Corridas.Avaliar(ctx, corrida.ID, 5)
	exigir(teste, err)
	if metas, _ := casos.Motoristas.Metas(ctx, id); metas.Avaliacao != 5 || metas.Pontuacao != 100 {
		teste.Fatalf("metas %+v", metas)
	}
}

func TestSemCreditoOuDeOutraCategoriaNaoRecebeCorrida(teste *testing.T) {
	casos := novosCasos(teste)
	motoristaOnline(teste, casos, "Comum", categoria.Comum, centro, 10000)
	motoristaOnline(teste, casos, "Sem crédito", categoria.Premium, centro, 0)
	recarregarPassageiro(teste, casos, "p1", 50000)
	funcionario := funcionarioDeEmpresa(teste, casos)
	for _, forma := range []pagamento.Forma{pagamento.PixMotorista, pagamento.Saldo, pagamento.Faturada, pagamento.Dinheiro} {
		quem := "p1"
		if forma == pagamento.Faturada {
			quem = funcionario
		}
		if corridaAtual := solicitar(teste, casos, quem, categoria.Premium, forma); corridaAtual.Status != corrida.SemMotorista {
			teste.Fatalf("%s: não deveria ter motorista: %+v", forma, corridaAtual)
		}
	}
}

func TestFaturadaCreditaMotorista(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Bia", categoria.Comum, centro, 5000)
	corrida := solicitar(teste, casos, funcionarioDeEmpresa(teste, casos), categoria.Comum, pagamento.Faturada)
	if corrida.EmpresaID == "" {
		teste.Fatalf("corrida faturada sem empresa: %+v", corrida)
	}
	fim := levarAteOFim(teste, casos, corrida.ID, id)
	if saldo := saldoDoMotorista(teste, casos, id); saldo != 5000+fim.Preco-fim.Taxa {
		teste.Fatalf("saldo %d", saldo)
	}
	if metas, _ := casos.Motoristas.Metas(ctx, id); metas.CorridasFaturadas != 1 {
		teste.Fatalf("metas %+v", metas)
	}
}

func TestRejeicaoPassaParaOProximo(teste *testing.T) {
	casos := novosCasos(teste)
	perto := motoristaOnline(teste, casos, "Perto", categoria.Comum, centro, 10000)
	longe := motoristaOnline(teste, casos, "Longe", categoria.Comum, geo.Ponto{Lat: -24.0500, Lng: -52.3800}, 10000)
	corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	if corrida.OfertadaA != perto {
		teste.Fatal("deveria ofertar ao mais perto primeiro")
	}
	corrida, err := casos.Corridas.Rejeitar(ctx, corrida.ID, perto)
	exigir(teste, err)
	if corrida.OfertadaA != longe {
		teste.Fatalf("depois da rejeição deveria ir para o próximo: %+v", corrida)
	}
	if motorista, _ := casos.Motoristas.Consultar(ctx, perto); motorista.Pontuacao.Pontos != 98 {
		teste.Fatalf("rejeição deveria tirar 2 pontos: %d", motorista.Pontuacao.Pontos)
	}
}

func TestCancelamentosERejeicoesBloqueiamOMotorista(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Caio", categoria.Comum, centro, 100000)
	for range 3 {
		corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
		_, err := casos.Corridas.Aceitar(ctx, corrida.ID, id)
		exigir(teste, err)
		_, err = casos.Corridas.CancelarPeloMotorista(ctx, corrida.ID, id)
		exigir(teste, err)
	}
	// 100 → 90 → 82 → 74 (aceite soma 2, até o teto de 100; cancelamento tira 10)
	motoristaAtual, _ := casos.Motoristas.Consultar(ctx, id)
	if motoristaAtual.Pontuacao.Pontos != 74 || motoristaAtual.Pontuacao.Bloqueado() {
		teste.Fatalf("pontos %d", motoristaAtual.Pontuacao.Pontos)
	}
	for _, esperado := range []int{72, 70} {
		corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
		_, err := casos.Corridas.Rejeitar(ctx, corrida.ID, id)
		exigir(teste, err)
		if motoristaAtual, _ = casos.Motoristas.Consultar(ctx, id); motoristaAtual.Pontuacao.Pontos != esperado || !motoristaAtual.Online {
			teste.Fatalf("esperava %d pontos e online: %+v", esperado, motoristaAtual)
		}
	}
	corridaAtual := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	_, err := casos.Corridas.Rejeitar(ctx, corridaAtual.ID, id) // 68: bloqueia
	exigir(teste, err)
	if motoristaAtual, _ = casos.Motoristas.Consultar(ctx, id); !motoristaAtual.Pontuacao.Bloqueado() || motoristaAtual.Online {
		teste.Fatalf("deveria estar bloqueado e offline: %+v", motoristaAtual)
	}
	if err := casos.Motoristas.DefinirOnline(ctx, id, true, centro); !errors.Is(err, motorista.ErrBloqueado) {
		teste.Fatalf("não deveria conseguir ficar online: %v", err)
	}
	if corridaAtual := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista); corridaAtual.Status != corrida.SemMotorista {
		teste.Fatal("bloqueado não recebe oferta")
	}
}

func TestSoOMotoristaOfertadoAceita(teste *testing.T) {
	casos := novosCasos(teste)
	motoristaOnline(teste, casos, "A", categoria.Comum, centro, 10000)
	outro, _ := casos.Motoristas.Cadastrar(ctx, "B", categoria.Comum)
	corridaAtual := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	if _, err := casos.Corridas.Aceitar(ctx, corridaAtual.ID, outro.ID); !errors.Is(err, corrida.ErrNaoOfertada) {
		teste.Fatalf("esperava ErrNaoOfertada, veio %v", err)
	}
}

func TestCorridaDoMotoristaMostraOfertaEDepoisACorridaEmCurso(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Ana", categoria.Comum, centro, 10000)
	if _, ok, _ := casos.Corridas.DoMotorista(ctx, id); ok {
		teste.Fatal("sem corrida ainda")
	}
	corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	if oferta, ok, _ := casos.Corridas.DoMotorista(ctx, id); !ok || oferta.ID != corrida.ID {
		teste.Fatal("deveria mostrar a oferta")
	}
	levarAteOFim(teste, casos, corrida.ID, id)
	if _, ok, _ := casos.Corridas.DoMotorista(ctx, id); ok {
		teste.Fatal("finalizada não aparece mais")
	}
	if _, _, err := casos.Corridas.DoMotorista(ctx, "nao-existe"); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		teste.Fatal("motorista inexistente deveria dar ErrNaoEncontrado")
	}
}

func TestCorridaPagaComSaldo(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Ana", categoria.Executivo, centro, 5000)
	if _, err := casos.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{PassageiroID: "p1", Categoria: categoria.Executivo, Origem: centro, Destino: destino, Pagamento: pagamento.Saldo}); !errors.Is(err, carteira.ErrSaldoInsuficiente) {
		teste.Fatalf("sem saldo não pode pedir corrida paga com saldo: %v", err)
	}
	recarregarPassageiro(teste, casos, "p1", 10000)
	corrida := solicitar(teste, casos, "p1", categoria.Executivo, pagamento.Saldo)
	if saldo := saldoDoPassageiro(teste, casos, "p1"); saldo != 9562-corrida.Preco {
		teste.Fatalf("preço deveria ficar reservado: %d", saldo)
	}
	fim := levarAteOFim(teste, casos, corrida.ID, id)
	if saldo := saldoDoMotorista(teste, casos, id); saldo != 5000+fim.Preco-fim.Taxa {
		teste.Fatalf("motorista deveria receber o valor sem a taxa: %d", saldo)
	}

	cr2 := solicitar(teste, casos, "p1", categoria.Executivo, pagamento.Saldo)
	antes := saldoDoPassageiro(teste, casos, "p1")
	_, err := casos.Corridas.CancelarPeloPassageiro(ctx, cr2.ID)
	exigir(teste, err)
	if depois := saldoDoPassageiro(teste, casos, "p1"); depois != antes+cr2.Preco {
		teste.Fatalf("estorno: antes %d depois %d", antes, depois)
	}
}

func TestCancelamentoDoPassageiroLiberaOMotorista(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Ana", categoria.Comum, centro, 10000)
	corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.Dinheiro)
	_, err := casos.Corridas.Aceitar(ctx, corrida.ID, id)
	exigir(teste, err)
	_, err = casos.Corridas.CancelarPeloPassageiro(ctx, corrida.ID)
	exigir(teste, err)
	if motorista, _ := casos.Motoristas.Consultar(ctx, id); motorista.Ocupado {
		teste.Fatal("motorista deveria ficar livre")
	}
}

func TestPixDaCorrida(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Ana Souza", categoria.Comum, centro, 5000)
	corrida := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	if _, err := casos.Corridas.PixDaCorrida(ctx, corrida.ID, 0); !errors.Is(err, aplicacao.ErrSemMotorista) {
		teste.Fatalf("antes do aceite não há para quem pagar: %v", err)
	}
	_, err := casos.Corridas.Aceitar(ctx, corrida.ID, id)
	exigir(teste, err)
	if _, err := casos.Corridas.PixDaCorrida(ctx, corrida.ID, 0); !errors.Is(err, aplicacao.ErrSemChavePix) {
		teste.Fatalf("sem chave Pix cadastrada deveria falhar: %v", err)
	}
	_, err = casos.Motoristas.DefinirChavePix(ctx, id, "ana@exemplo.com")
	exigir(teste, err)

	codigo, err := casos.Corridas.PixDaCorrida(ctx, corrida.ID, 0)
	exigir(teste, err)
	valor := fmt.Sprintf("%d.%02d", corrida.Preco/100, corrida.Preco%100)
	if !strings.Contains(codigo, "ana@exemplo.com") || !strings.Contains(codigo, valor) {
		teste.Fatalf("código sem chave ou valor %s: %s", valor, codigo)
	}
	if outro, _ := casos.Corridas.PixDaCorrida(ctx, corrida.ID, 2000); !strings.Contains(outro, "540520.00") {
		teste.Fatalf("valor editado pelo motorista não entrou: %s", outro)
	}
	faturada := solicitar(teste, casos, funcionarioDeEmpresa(teste, casos), categoria.Comum, pagamento.Faturada)
	if _, err := casos.Corridas.PixDaCorrida(ctx, faturada.ID, 0); !errors.Is(err, aplicacao.ErrSemPix) {
		teste.Fatal("corrida faturada não tem Pix")
	}
}

func TestPagamentoNaHoraDescontaTaxaEPermiteQR(teste *testing.T) {
	for _, forma := range []pagamento.Forma{pagamento.Dinheiro, pagamento.CartaoDebito, pagamento.CartaoCredito} {
		casos := novosCasos(teste)
		id := motoristaOnline(teste, casos, "Ana", categoria.Comum, centro, 5000)
		_, err := casos.Motoristas.DefinirChavePix(ctx, id, "ana@exemplo.com")
		exigir(teste, err)
		corrida := solicitar(teste, casos, "p1", categoria.Comum, forma)
		fim := levarAteOFim(teste, casos, corrida.ID, id)
		if saldo := saldoDoMotorista(teste, casos, id); saldo != 5000-fim.Taxa {
			teste.Fatalf("%s: taxa deveria sair dos créditos: %d", forma, saldo)
		}
		if _, err := casos.Corridas.PixDaCorrida(ctx, corrida.ID, 0); err != nil {
			teste.Fatalf("%s: o motorista pode optar por receber via QR: %v", forma, err)
		}
	}
}

func TestCategoriaMaiorAtendeCorridaMenor(teste *testing.T) {
	casos := novosCasos(teste)
	premium := motoristaOnline(teste, casos, "Ana", categoria.Premium, centro, 10000)
	comum := solicitar(teste, casos, "p1", categoria.Comum, pagamento.Dinheiro)
	if comum.OfertadaA != premium {
		teste.Fatalf("premium deveria receber corrida comum: %+v", comum)
	}

	outros := novosCasos(teste)
	motoristaOnline(teste, outros, "Bia", categoria.Comum, centro, 10000)
	executiva := solicitar(teste, outros, "p1", categoria.Executivo, pagamento.Dinheiro)
	if executiva.OfertadaA != "" {
		teste.Fatalf("comum não pode receber corrida executiva: %+v", executiva)
	}
}

func TestPassageiroPagaEmDinheiro(teste *testing.T) {
	casos := novosCasos(teste)
	id := motoristaOnline(teste, casos, "Ana", categoria.Comum, centro, 10000)

	// Pix trocado por dinheiro depois do fim: a taxa já saiu dos créditos.
	corridaPix := solicitar(teste, casos, "p1", categoria.Comum, pagamento.PixMotorista)
	fim := levarAteOFim(teste, casos, corridaPix.ID, id)
	trocada, err := casos.Corridas.PagarEmDinheiro(ctx, fim.ID)
	exigir(teste, err)
	if trocada.Pagamento != pagamento.Dinheiro {
		teste.Fatalf("deveria virar dinheiro: %s", trocada.Pagamento)
	}
	if salva, _ := casos.Corridas.Consultar(ctx, fim.ID); salva.Pagamento != pagamento.Dinheiro {
		teste.Fatal("troca não foi gravada")
	}

	// Saldo trocado por dinheiro durante a corrida: a reserva volta.
	recarregarPassageiro(teste, casos, "p2", 10000)
	corridaSaldo := solicitar(teste, casos, "p2", categoria.Comum, pagamento.Saldo)
	reservado := saldoDoPassageiro(teste, casos, "p2")
	_, err = casos.Corridas.Aceitar(ctx, corridaSaldo.ID, id)
	exigir(teste, err)
	_, err = casos.Corridas.PagarEmDinheiro(ctx, corridaSaldo.ID)
	exigir(teste, err)
	if saldo := saldoDoPassageiro(teste, casos, "p2"); saldo != reservado+corridaSaldo.Preco {
		teste.Fatalf("reserva deveria voltar: %d", saldo)
	}
	antes := saldoDoMotorista(teste, casos, id)
	_, err = casos.Corridas.Iniciar(ctx, corridaSaldo.ID, id)
	exigir(teste, err)
	_, err = casos.Corridas.Finalizar(ctx, corridaSaldo.ID, id)
	exigir(teste, err)
	if depois := saldoDoMotorista(teste, casos, id); depois != antes-corridaSaldo.Taxa {
		teste.Fatalf("em dinheiro, só a taxa sai dos créditos: antes %d depois %d", antes, depois)
	}

	// Saldo já finalizado não muda: o valor já foi para o motorista.
	corridaFinal := solicitar(teste, casos, "p2", categoria.Comum, pagamento.Saldo)
	levarAteOFim(teste, casos, corridaFinal.ID, id)
	if _, err := casos.Corridas.PagarEmDinheiro(ctx, corridaFinal.ID); !errors.Is(err, corrida.ErrDinheiroNaoPermitido) {
		teste.Fatalf("saldo finalizado não pode virar dinheiro: %v", err)
	}
}
