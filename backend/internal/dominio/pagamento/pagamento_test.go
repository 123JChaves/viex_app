package pagamento

import "testing"

func TestCustoDoCartao(t *testing.T) {
	c := CustoCartao{PercentualBP: 399, FixoCentavos: 39}
	if custo, liquido := c.Calcular(10000); custo != 438 || liquido != 9562 {
		t.Fatalf("custo %d líquido %d", custo, liquido)
	}
	if custo, liquido := c.Calcular(20); custo != 20 || liquido != 0 {
		t.Fatalf("custo não pode passar do valor: %d %d", custo, liquido)
	}
}

func TestFormas(t *testing.T) {
	if f, _ := ParseForma(""); f != PixMotorista {
		t.Fatal("vazio deveria ser Pix ao motorista")
	}
	if _, err := ParseForma("cheque"); err == nil {
		t.Fatal("forma desconhecida deveria falhar")
	}
	for _, f := range []Forma{PixMotorista, Dinheiro, CartaoDebito, CartaoCredito} {
		if !f.PagaNaHoraAoMotorista() {
			t.Fatalf("%s é pago na hora", f)
		}
	}
	if Saldo.PagaNaHoraAoMotorista() || Faturada.PagaNaHoraAoMotorista() {
		t.Fatal("saldo e faturada não são pagos ao motorista na hora")
	}
}
