// Package pagamento tem as regras de como o passageiro paga e de quanto custa
// a recarga com cartão.
package pagamento

import "errors"

var ErrFormaInvalida = errors.New("forma de pagamento inválida: use pix_motorista, dinheiro, debito, credito, saldo ou faturada")

// Forma diz como o passageiro paga a corrida.
type Forma string

const (
	// PixMotorista: QR Pix direto na conta do motorista. É a forma padrão.
	PixMotorista Forma = "pix_motorista"
	// Dinheiro, débito e crédito: pagos na hora ao motorista, na maquininha
	// dele, sem cartão cadastrado no app.
	Dinheiro      Forma = "dinheiro"
	CartaoDebito  Forma = "debito"
	CartaoCredito Forma = "credito"
	// Saldo: saldo VIEX do passageiro, recarregado com cartão.
	Saldo Forma = "saldo"
	// Faturada: a empresa paga depois.
	Faturada Forma = "faturada"
)

// ParseForma valida o texto recebido. Vazio vale Pix ao motorista.
func ParseForma(s string) (Forma, error) {
	switch f := Forma(s); f {
	case PixMotorista, Dinheiro, CartaoDebito, CartaoCredito, Saldo, Faturada:
		return f, nil
	case "":
		return PixMotorista, nil
	}
	return "", ErrFormaInvalida
}

// PagaNaHoraAoMotorista diz se o passageiro paga direto ao motorista. Nesses
// casos o VIEX só desconta a taxa dos créditos do motorista, e o motorista
// pode oferecer o QR Pix.
func (f Forma) PagaNaHoraAoMotorista() bool {
	return f == PixMotorista || f == Dinheiro || f == CartaoDebito || f == CartaoCredito
}
