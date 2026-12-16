package pagamento

// CustoCartao é a tarifa do gateway numa cobrança de cartão, descontada da
// recarga de saldo do passageiro.
type CustoCartao struct {
	PercentualBP int64 // pontos-base: 399 = 3,99%
	FixoCentavos int64 // por transação
}

// CustoCartaoProvisorio vale até a escolha do gateway.
func CustoCartaoProvisorio() CustoCartao { return CustoCartao{PercentualBP: 399, FixoCentavos: 39} }

// Calcular devolve o custo do cartão e quanto sobra para virar saldo.
func (custoCartao CustoCartao) Calcular(valor int64) (custo, liquido int64) {
	const arredondamento = 5000
	custo = (valor*custoCartao.PercentualBP+arredondamento)/10000 + custoCartao.FixoCentavos
	if custo > valor {
		custo = valor
	}
	return custo, valor - custo
}
