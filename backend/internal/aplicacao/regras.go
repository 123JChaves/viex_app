package aplicacao

import (
	"github.com/123JChaves/viex_app/backend/internal/dominio/pagamento"
	"github.com/123JChaves/viex_app/backend/internal/dominio/tarifa"
)

// Regras são os parâmetros de negócio ajustáveis (hoje por variável de
// ambiente; depois pelo painel do admin).
type Regras struct {
	TaxaBP      int64                          // taxa do VIEX em pontos-base (1500 = 15%)
	RaioBuscaM  float64                        // até onde procurar motoristas
	Tarifas     map[tarifa.Chave]tarifa.Tabela // usadas até o painel gravar outras
	CustoCartao pagamento.CustoCartao
	CidadePix   string // cidade que vai no QR Pix
}

// RegrasProvisorias valem até as definições finais de Campo Mourão.
func RegrasProvisorias() Regras {
	return Regras{
		TaxaBP:      1500,
		RaioBuscaM:  8000,
		Tarifas:     tarifa.Provisorias,
		CustoCartao: pagamento.CustoCartaoProvisorio(),
		CidadePix:   "Campo Mourao",
	}
}
