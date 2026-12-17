package aplicacao_test

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/adaptadores/exemplo"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/gateway"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/memoria"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/pix"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/postgres"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/rotas"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/seguranca"
	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
)

var (
	ctx     = context.Background()
	centro  = geo.Ponto{Lat: -24.0456, Lng: -52.3787}
	destino = geo.Ponto{Lat: -24.0600, Lng: -52.3900}
)

// relogioFixo e idsEmSequencia deixam os testes previsíveis.
type relogioFixo struct{ instante time.Time }

func (relogio relogioFixo) Agora() time.Time { return relogio.instante }

type idsEmSequencia struct{ contador int }

func (geradorIDs *idsEmSequencia) Novo() string {
	geradorIDs.contador++
	return fmt.Sprintf("id%03d", geradorIDs.contador)
}

// novosCasos monta os casos de uso com os repositórios em memória. Com
// VIEX_TEST_DATABASE_URL definida, os mesmos testes rodam no PostgreSQL.
func novosCasos(teste *testing.T) aplicacao.Casos {
	teste.Helper()
	casos, _ := novosCasosComEventos(teste)
	return casos
}

// segredoWebhook assina os webhooks do gateway simulado nos testes.
const segredoWebhook = "segredo-do-webhook-de-teste"

// novosCasosComEventos devolve também os eventos publicados, para conferir.
func novosCasosComEventos(teste *testing.T) (aplicacao.Casos, *memoria.Eventos) {
	teste.Helper()
	return novosCasosNoRelogio(teste, relogioFixo{time.Now()})
}

// relogioMovel deixa o teste avançar o tempo (prazos de oferta e pendência).
type relogioMovel struct{ instante time.Time }

func (relogio *relogioMovel) Agora() time.Time { return relogio.instante }

func novosCasosNoRelogio(teste *testing.T, relogio aplicacao.Relogio) (aplicacao.Casos, *memoria.Eventos) {
	teste.Helper()
	eventos := memoria.NovosEventos()
	dependencias := aplicacao.Dependencias{
		Corridas:    memoria.NovasCorridas(),
		Motoristas:  memoria.NovosMotoristas(),
		Passageiros: memoria.NovosPassageiros(),
		Empresas:    memoria.NovasEmpresas(),
		Vinculos:    memoria.NovosVinculos(),
		Contas:      memoria.NovasContas(),
		Tarifas:     memoria.NovasTarifas(),
		Senhas:      seguranca.Senhas{Iteracoes: 1000},
		Tokens:      seguranca.Tokens{Segredo: []byte("segredo-de-teste-com-32-caracteres!"), Validade: time.Hour, ValidadeAdmin: time.Hour},
		Transacoes:  &memoria.Transacoes{},
		Localizador: memoria.NovoLocalizador(),
		Arquivos:    memoria.NovosArquivos(),
		Rotas:       rotas.Provisoria(),
		Pagamentos:  gateway.NovoSimulado(segredoWebhook),
		Financeiro:  memoria.NovoFinanceiro(),
		Eventos:     eventos,
		Pix:         pix.BRCode{},
		Relogio:     relogio,
		IDs:         &idsEmSequencia{},
		Regras:      aplicacao.RegrasProvisorias(),
	}
	if url := os.Getenv("VIEX_TEST_DATABASE_URL"); url != "" {
		banco, err := postgres.Abrir(ctx, url)
		exigir(teste, err)
		teste.Cleanup(banco.Fechar)
		exigir(teste, banco.ApagarTudoParaTestes(ctx))
		dependencias.Corridas, dependencias.Motoristas, dependencias.Passageiros, dependencias.Contas = banco.Corridas(), banco.Motoristas(), banco.Passageiros(), banco.Contas()
		dependencias.Empresas, dependencias.Vinculos, dependencias.Tarifas = banco.Empresas(), banco.Vinculos(), banco.Tarifas()
		dependencias.Transacoes, dependencias.Localizador = banco.Transacoes(), banco.Localizador()
		dependencias.Financeiro = banco.Financeiro()
	}
	return aplicacao.NovosCasos(dependencias), eventos
}

// numeroDeExemplo deixa o CPF de cada motorista de teste diferente.
var numeroDeExemplo atomic.Int64

func motoristaOnline(teste *testing.T, casos aplicacao.Casos, nome string, cat categoria.Categoria, ponto geo.Ponto, creditos int64) string {
	teste.Helper()
	motorista, err := casos.Motoristas.Cadastrar(ctx, nome, cat)
	exigir(teste, err)
	exigir(teste, exemplo.CompletarCadastro(ctx, casos, motorista.ID, int(numeroDeExemplo.Add(1)), time.Now()))
	_, err = casos.Admin.Aprovar(ctx, motorista.ID)
	exigir(teste, err)
	if creditos > 0 {
		_, err = casos.Motoristas.RecarregarCreditos(ctx, motorista.ID, creditos)
		exigir(teste, err)
	}
	exigir(teste, casos.Motoristas.DefinirOnline(ctx, motorista.ID, true, ponto))
	return motorista.ID
}

func solicitar(teste *testing.T, casos aplicacao.Casos, passageiroID string, cat categoria.Categoria, forma pagamento.Forma) corrida.Corrida {
	teste.Helper()
	corridaAtual, err := casos.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{
		PassageiroID: passageiroID, Categoria: cat, Origem: centro, Destino: destino, Pagamento: forma,
	})
	exigir(teste, err)
	return corridaAtual
}

// levarAteOFim aceita, inicia e finaliza a corrida.
func levarAteOFim(teste *testing.T, casos aplicacao.Casos, corridaID, motoristaID string) corrida.Corrida {
	teste.Helper()
	var corridaAtual corrida.Corrida
	var err error
	for _, passo := range []func(context.Context, string, string) (corrida.Corrida, error){
		casos.Corridas.Aceitar, casos.Corridas.Iniciar, casos.Corridas.Finalizar,
	} {
		corridaAtual, err = passo(ctx, corridaID, motoristaID)
		exigir(teste, err)
	}
	return corridaAtual
}

func recarregarPassageiro(teste *testing.T, casos aplicacao.Casos, passageiroID string, valor int64) aplicacao.Recarga {
	teste.Helper()
	cartao, err := casos.Passageiros.AdicionarCartao(ctx, passageiroID, "tok_teste_1", "visa", "4242")
	exigir(teste, err)
	recarga, err := casos.Passageiros.Recarregar(ctx, passageiroID, cartao.ID, valor)
	exigir(teste, err)
	return recarga
}

func saldoDoMotorista(teste *testing.T, casos aplicacao.Casos, id string) int64 {
	teste.Helper()
	motorista, err := casos.Motoristas.Consultar(ctx, id)
	exigir(teste, err)
	return motorista.Carteira.Saldo
}

func saldoDoPassageiro(teste *testing.T, casos aplicacao.Casos, id string) int64 {
	teste.Helper()
	passageiro, err := casos.Passageiros.Consultar(ctx, id)
	exigir(teste, err)
	return passageiro.Carteira.Saldo
}

func exigir(teste *testing.T, err error) {
	teste.Helper()
	if err != nil {
		teste.Fatal(err)
	}
}

// funcionarioDeEmpresa cria uma empresa e um funcionário dela, que pode
// pedir corrida faturada. Devolve o id do passageiro.
func funcionarioDeEmpresa(teste *testing.T, casos aplicacao.Casos) string {
	teste.Helper()
	empresa, err := casos.Admin.CadastrarEmpresa(ctx, "Cooperativa Teste", "11.222.333/0001-81")
	exigir(teste, err)
	funcionario, err := casos.Admin.CadastrarFuncionario(ctx, empresa.ID, "Funcionária Teste", "44933332222", "246.813.579-28", "abcdef", aplicacao.DadosDoVinculo{})
	exigir(teste, err)
	return funcionario.PassageiroID
}
