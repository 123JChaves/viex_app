// Comando api sobe o backend do VIEX. Este é o único lugar que conhece todas
// as camadas: lê a configuração, monta os adaptadores, entrega-os aos casos
// de uso e liga o servidor HTTP (raiz de composição).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/adaptadores/arquivos"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/eventos"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/gateway"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/httpapi"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/mapas"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/memoria"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/pix"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/postgres"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/rotas"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/seguranca"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/sistema"
	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

const tempoParaEncerrar = 10 * time.Second

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)
	if arquivo, err := carregarEnv(); err != nil {
		log.Error("não foi possível ler o .env", "erro", err)
		os.Exit(1)
	} else if arquivo != "" {
		log.Info("variáveis carregadas", "arquivo", arquivo)
	}
	cfg, err := lerConfig()
	if err != nil {
		log.Error("configuração inválida", "erro", err)
		os.Exit(1)
	}

	deps, fechar, err := montarDependencias(context.Background(), cfg, log)
	if err != nil {
		log.Error("falha ao preparar os dados", "erro", err)
		os.Exit(1)
	}
	defer fechar()
	if cfg.BancoURL != "" {
		log.Info("dados no PostgreSQL")
	} else {
		log.Info("dados em memória: somem ao reiniciar (defina DATABASE_URL para usar o PostgreSQL)")
	}
	if cfg.JWTGerado {
		log.Warn("JWT_SECRET vazio: os logins valem só até a API reiniciar (rode npm run banco para gerar um)")
	}
	casos := aplicacao.NovosCasos(deps)
	if cfg.AdminTelefone != "" {
		if err := casos.Acesso.GarantirAdmin(context.Background(), cfg.AdminTelefone, cfg.AdminSenha); err != nil {
			log.Error("conta do admin", "erro", err)
			os.Exit(1)
		}
		log.Info("conta do admin pronta", "telefone", cfg.AdminTelefone)
	} else {
		log.Info("admin pelo .env desligado: crie o primeiro admin com POST /v1/acesso/admin (só do próprio computador)")
	}
	if cfg.Demo {
		if err := semearDemonstracao(context.Background(), casos); err != nil {
			log.Error("falha ao criar dados de demonstração", "erro", err)
			os.Exit(1)
		}
		log.Info("dados de demonstração prontos (desligue com VIEX_DEMO=0)", "logins", loginsDemo())
	}
	log.Info("configuração", "taxaBP", cfg.Regras.TaxaBP,
		"cartaoBP", cfg.Regras.CustoCartao.PercentualBP, "cartaoFixo", cfg.Regras.CustoCartao.FixoCentavos)

	srv := &http.Server{Addr: cfg.Endereco, Handler: httpapi.NovoServidor(casos).Rotas(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Info("VIEX API ouvindo", "addr", cfg.Endereco)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("servidor parou", "erro", err)
			os.Exit(1)
		}
	}()
	esperarSinalDeParada()
	ctx, cancel := context.WithTimeout(context.Background(), tempoParaEncerrar)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

// montarDependencias liga cada porta ao seu adaptador. Com DATABASE_URL os
// dados ficam no PostgreSQL; sem ela, em memória. Para trocar o gateway
// simulado pelo real, ou ligar o Redis, só muda aqui.
func montarDependencias(ctx context.Context, cfg config, log *slog.Logger) (aplicacao.Dependencias, func(), error) {
	dependencias := aplicacao.Dependencias{
		Corridas:    memoria.NovasCorridas(),
		Motoristas:  memoria.NovosMotoristas(),
		Passageiros: memoria.NovosPassageiros(),
		Empresas:    memoria.NovasEmpresas(),
		Vinculos:    memoria.NovosVinculos(),
		Contas:      memoria.NovasContas(),
		Tarifas:     memoria.NovasTarifas(),
		Arquivos:    memoria.NovosArquivos(),
		Senhas:      seguranca.Senhas{},
		Tokens:      seguranca.Tokens{Segredo: cfg.JWTSegredo, Validade: 30 * 24 * time.Hour, ValidadeAdmin: 12 * time.Hour},
		Transacoes:  &memoria.Transacoes{},
		Localizador: memoria.NovoLocalizador(),
		Rotas:       rotas.Provisoria(),
		Enderecos:   mapas.Demonstracao{},
		Pagamentos:  gateway.NovoSimulado(cfg.PagamentoSegredo),
		Financeiro:  memoria.NovoFinanceiro(),
		Eventos:     eventos.Log{Log: log},
		Pix:         pix.BRCode{},
		Relogio:     sistema.Relogio{},
		IDs:         sistema.IDs{},
		Regras:      cfg.Regras,
	}
	if cfg.GoogleMapsChave != "" {
		google := mapas.NovoGoogle(cfg.GoogleMapsChave)
		dependencias.Rotas = rotas.ComReserva{Principal: google, Reserva: rotas.Provisoria(), Log: log}
		dependencias.Enderecos = google
		log.Info("mapas pelo Google (rotas reais e busca de endereço)")
	} else {
		log.Info("sem GOOGLE_MAPS_API_KEY: rotas em linha reta e endereços de demonstração")
	}
	fecharEventos := func() {}
	if cfg.RedisURL != "" {
		redis, err := eventos.NovoRedis(cfg.RedisURL, log)
		if err != nil {
			return dependencias, nil, err
		}
		dependencias.Eventos, fecharEventos = redis, redis.Fechar
		log.Info("eventos de pagamento no Redis", "canal", eventos.CanalPagamentos)
	} else {
		log.Info("sem REDIS_URL: eventos de pagamento só no log")
	}
	log.Info("pagamentos pelo gateway simulado (nenhum provedor real ligado)")
	if cfg.BancoURL == "" {
		return dependencias, fecharEventos, nil
	}
	conectar, cancelar := context.WithTimeout(ctx, 15*time.Second)
	defer cancelar()
	banco, err := postgres.Abrir(conectar, cfg.BancoURL)
	if err != nil {
		fecharEventos()
		return dependencias, nil, err
	}
	dependencias.Corridas, dependencias.Motoristas, dependencias.Passageiros, dependencias.Contas = banco.Corridas(), banco.Motoristas(), banco.Passageiros(), banco.Contas()
	dependencias.Empresas, dependencias.Vinculos, dependencias.Tarifas = banco.Empresas(), banco.Vinculos(), banco.Tarifas()
	dependencias.Transacoes, dependencias.Localizador = banco.Transacoes(), banco.Localizador()
	dependencias.Arquivos = arquivos.Disco{Pasta: cfg.ArquivosPasta}
	dependencias.Financeiro = banco.Financeiro()
	return dependencias, func() { banco.Fechar(); fecharEventos() }, nil
}

func esperarSinalDeParada() {
	parar := make(chan os.Signal, 1)
	signal.Notify(parar, os.Interrupt, syscall.SIGTERM)
	<-parar
}
