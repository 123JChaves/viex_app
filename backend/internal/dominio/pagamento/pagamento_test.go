package pagamento

import "testing"

func TestCustoDoCartao(teste *testing.T) {
	custoCartao := CustoCartao{PercentualBP: 399, FixoCentavos: 39}
	if custo, liquido := custoCartao.Calcular(10000); custo != 438 || liquido != 9562 {
		teste.Fatalf("custo %d líquido %d", custo, liquido)
	}
	if custo, liquido := custoCartao.Calcular(20); custo != 20 || liquido != 0 {
		teste.Fatalf("custo não pode passar do valor: %d %d", custo, liquido)
	}
}

func TestFormas(teste *testing.T) {
	if forma, _ := ParseForma(""); forma != PixMotorista {
		teste.Fatal("vazio deveria ser Pix ao motorista")
	}
	if _, err := ParseForma("cheque"); err == nil {
		teste.Fatal("forma desconhecida deveria falhar")
	}
	for _, forma := range []Forma{PixMotorista, Dinheiro, CartaoDebito, CartaoCredito} {
		if !forma.PagaNaHoraAoMotorista() {
			teste.Fatalf("%s é pago na hora", forma)
		}
	}
	if Saldo.PagaNaHoraAoMotorista() || Faturada.PagaNaHoraAoMotorista() {
		teste.Fatal("saldo e faturada não são pagos ao motorista na hora")
	}
}
