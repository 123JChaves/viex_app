package main

import (
	"crypto/rand"
	"fmt"
	"os"
	"strconv"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

type config struct {
	Endereco string
	// BancoURL vazio = dados em memória (somem ao reiniciar).
	BancoURL string
	Demo     bool
	Regras   aplicacao.Regras
	// JWTSegredo assina os tokens de login. Vazio = um segredo novo a cada
	// vez que a API sobe (todos precisam entrar de novo depois de reiniciar).
	JWTSegredo    []byte
	JWTGerado     bool
	AdminTelefone string
	AdminSenha    string
	// GoogleMapsChave vazia = rotas em linha reta e endereços de demonstração.
	GoogleMapsChave string
	// ArquivosPasta guarda as fotos de CNH e CRLV quando há banco.
	ArquivosPasta string
	// RedisURL vazia = eventos de pagamento só no log.
	RedisURL string
	// PagamentoSegredo confere a assinatura dos webhooks do provedor.
	PagamentoSegredo string
}

// segredoDeDesenvolvimento assina os webhooks do gateway simulado quando
// PAGAMENTO_WEBHOOK_SECRET está vazio. Não serve para provedor real.
const segredoDeDesenvolvimento = "viex-webhook-desenvolvimento"

// lerConfig lê as variáveis de ambiente (ver .env.example).
func lerConfig() (config, error) {
	cfg := config{
		Endereco: ":" + envOuPadrao("PORT", "8000"),
		BancoURL: os.Getenv("DATABASE_URL"),
		Demo:     os.Getenv("VIEX_DEMO") != "0",
		Regras:   aplicacao.RegrasProvisorias(),
	}
	cfg.AdminTelefone, cfg.AdminSenha = os.Getenv("ADMIN_TELEFONE"), os.Getenv("ADMIN_SENHA")
	cfg.GoogleMapsChave = os.Getenv("GOOGLE_MAPS_API_KEY")
	cfg.ArquivosPasta = envOuPadrao("VIEX_ARQUIVOS_DIR", "dados/arquivos")
	cfg.RedisURL = os.Getenv("REDIS_URL")
	cfg.PagamentoSegredo = envOuPadrao("PAGAMENTO_WEBHOOK_SECRET", segredoDeDesenvolvimento)
	if (cfg.AdminTelefone == "") != (cfg.AdminSenha == "") {
		return cfg, fmt.Errorf("preencha ADMIN_TELEFONE e ADMIN_SENHA juntos no .env")
	}
	switch segredo := os.Getenv("JWT_SECRET"); {
	case segredo == "":
		cfg.JWTSegredo, cfg.JWTGerado = make([]byte, 32), true
		if _, err := rand.Read(cfg.JWTSegredo); err != nil {
			return cfg, err
		}
	case len(segredo) < 32:
		return cfg, fmt.Errorf("JWT_SECRET precisa ter pelo menos 32 caracteres (ou deixe vazio e rode npm run banco, que gera um)")
	default:
		cfg.JWTSegredo = []byte(segredo)
	}
	var err error
	if cfg.Regras.TaxaBP, err = inteiroDoAmbiente("VIEX_TAXA_BP", cfg.Regras.TaxaBP, 0, 10000); err != nil {
		return cfg, err
	}
	custo := &cfg.Regras.CustoCartao
	if custo.PercentualBP, err = inteiroDoAmbiente("VIEX_CARTAO_TAXA_BP", custo.PercentualBP, 0, 9999); err != nil {
		return cfg, err
	}
	if custo.FixoCentavos, err = inteiroDoAmbiente("VIEX_CARTAO_TAXA_FIXA", custo.FixoCentavos, 0, 100000); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func inteiroDoAmbiente(nome string, padrao, min, max int64) (int64, error) {
	valor := os.Getenv(nome)
	if valor == "" {
		return padrao, nil
	}
	quantidade, err := strconv.ParseInt(valor, 10, 64)
	if err != nil || quantidade < min || quantidade > max {
		return 0, fmt.Errorf("%s=%q: use um inteiro de %d a %d", nome, valor, min, max)
	}
	return quantidade, nil
}

func envOuPadrao(nome, padrao string) string {
	if valor := os.Getenv(nome); valor != "" {
		return valor
	}
	return padrao
}
