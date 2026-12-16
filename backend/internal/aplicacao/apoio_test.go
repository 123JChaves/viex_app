package aplicacao_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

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
type relogioFixo struct{ t time.Time }

func (r relogioFixo) Agora() time.Time { return r.t }

type idsEmSequencia struct{ n int }

func (g *idsEmSequencia) Novo() string {
	g.n++
	return fmt.Sprintf("id%03d", g.n)
}

// novosCasos monta os casos de uso com os repositórios em memória. Com
// VIEX_TEST_DATABASE_URL definida, os mesmos testes rodam no PostgreSQL.
func novosCasos(t *testing.T) aplicacao.Casos {
	t.Helper()
	d := aplicacao.Dependencias{
		Corridas:    memoria.NovasCorridas(),
		Motoristas:  memoria.NovosMotoristas(),
		Passageiros: memoria.NovosPassageiros(),
		Empresas:    memoria.NovasEmpresas(),
		Vinculos:    memoria.NovosVinculos(),
		Contas:      memoria.NovasContas(),
		Senhas:      seguranca.Senhas{Iteracoes: 1000},
		Tokens:      seguranca.Tokens{Segredo: []byte("segredo-de-teste-com-32-caracteres!"), Validade: time.Hour, ValidadeAdmin: time.Hour},
		Transacoes:  &memoria.Transacoes{},
		Localizador: memoria.NovoLocalizador(),
		Rotas:       rotas.Provisoria(),
		Gateway:     gateway.Simulado{},
		Pix:         pix.BRCode{},
		Relogio:     relogioFixo{time.Now()},
		IDs:         &idsEmSequencia{},
		Regras:      aplicacao.RegrasProvisorias(),
	}
	if url := os.Getenv("VIEX_TEST_DATABASE_URL"); url != "" {
		b, err := postgres.Abrir(ctx, url)
		exigir(t, err)
		t.Cleanup(b.Fechar)
		exigir(t, b.ApagarTudoParaTestes(ctx))
		d.Corridas, d.Motoristas, d.Passageiros, d.Contas = b.Corridas(), b.Motoristas(), b.Passageiros(), b.Contas()
		d.Empresas, d.Vinculos = b.Empresas(), b.Vinculos()
		d.Transacoes, d.Localizador = b.Transacoes(), b.Localizador()
	}
	return aplicacao.NovosCasos(d)
}

func motoristaOnline(t *testing.T, c aplicacao.Casos, nome string, cat categoria.Categoria, p geo.Ponto, creditos int64) string {
	t.Helper()
	m, err := c.Motoristas.Cadastrar(ctx, nome, cat)
	exigir(t, err)
	_, err = c.Admin.Aprovar(ctx, m.ID)
	exigir(t, err)
	if creditos > 0 {
		_, err = c.Motoristas.RecarregarCreditos(ctx, m.ID, creditos)
		exigir(t, err)
	}
	exigir(t, c.Motoristas.DefinirOnline(ctx, m.ID, true, p))
	return m.ID
}

func solicitar(t *testing.T, c aplicacao.Casos, passageiroID string, cat categoria.Categoria, forma pagamento.Forma) corrida.Corrida {
	t.Helper()
	cr, err := c.Corridas.Solicitar(ctx, aplicacao.PedidoCorrida{
		PassageiroID: passageiroID, Categoria: cat, Origem: centro, Destino: destino, Pagamento: forma,
	})
	exigir(t, err)
	return cr
}

// levarAteOFim aceita, inicia e finaliza a corrida.
func levarAteOFim(t *testing.T, c aplicacao.Casos, corridaID, motoristaID string) corrida.Corrida {
	t.Helper()
	var cr corrida.Corrida
	var err error
	for _, passo := range []func(context.Context, string, string) (corrida.Corrida, error){
		c.Corridas.Aceitar, c.Corridas.Iniciar, c.Corridas.Finalizar,
	} {
		cr, err = passo(ctx, corridaID, motoristaID)
		exigir(t, err)
	}
	return cr
}

func recarregarPassageiro(t *testing.T, c aplicacao.Casos, passageiroID string, valor int64) aplicacao.Recarga {
	t.Helper()
	cartao, err := c.Passageiros.AdicionarCartao(ctx, passageiroID, "tok_teste_1", "visa", "4242")
	exigir(t, err)
	r, err := c.Passageiros.Recarregar(ctx, passageiroID, cartao.ID, valor)
	exigir(t, err)
	return r
}

func saldoDoMotorista(t *testing.T, c aplicacao.Casos, id string) int64 {
	t.Helper()
	m, err := c.Motoristas.Consultar(ctx, id)
	exigir(t, err)
	return m.Carteira.Saldo
}

func saldoDoPassageiro(t *testing.T, c aplicacao.Casos, id string) int64 {
	t.Helper()
	p, err := c.Passageiros.Consultar(ctx, id)
	exigir(t, err)
	return p.Carteira.Saldo
}

func exigir(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// funcionarioDeEmpresa cria uma empresa e um funcionário dela, que pode
// pedir corrida faturada. Devolve o id do passageiro.
func funcionarioDeEmpresa(t *testing.T, c aplicacao.Casos) string {
	t.Helper()
	e, err := c.Admin.CadastrarEmpresa(ctx, "Cooperativa Teste", "11.222.333/0001-81")
	exigir(t, err)
	f, err := c.Admin.CadastrarFuncionario(ctx, e.ID, "Funcionária Teste", "44933332222", "246.813.579-28", "abcdef", aplicacao.DadosDoVinculo{})
	exigir(t, err)
	return f.PassageiroID
}
