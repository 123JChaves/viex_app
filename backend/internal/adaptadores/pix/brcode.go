// Package pix implementa o GeradorPix: monta o "Pix Copia e Cola" (BR Code
// estático, padrão EMV do Banco Central) que vira o QR code de pagamento.
//
// O QR estático leva o pagamento direto para a chave Pix do recebedor, sem
// passar pelo VIEX. O VIEX não fica sabendo sozinho que o Pix foi pago: quem
// confirma é o motorista. Para confirmação automática será preciso um QR
// dinâmico emitido pelo gateway de pagamento (com webhook).
package pix

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

// Limites de tamanho do padrão EMV.
const (
	maxNome      = 25
	maxCidade    = 15
	maxTxID      = 25
	maxDescricao = 40
)

// BRCode gera o código estático. Centavos 0 deixa o valor em aberto.
type BRCode struct{}

func campo(id, valor string) string { return fmt.Sprintf("%s%02d%s", id, len(valor), valor) }

// limpar tira acentos e caracteres fora do padrão EMV e corta no tamanho.
func limpar(texto string, max int, soAlfanum bool) string {
	var saida strings.Builder
	for _, caractere := range norm.NFD.String(texto) {
		if unicode.Is(unicode.Mn, caractere) {
			continue
		}
		if soAlfanum && !(caractere >= 'a' && caractere <= 'z' || caractere >= 'A' && caractere <= 'Z' || caractere >= '0' && caractere <= '9') {
			continue
		}
		if caractere > 126 {
			continue
		}
		saida.WriteRune(caractere)
	}
	out := strings.TrimSpace(saida.String())
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// CopiaECola monta o texto do BR Code. O mesmo texto é o conteúdo do QR.
func (BRCode) CopiaECola(cobrancaPix aplicacao.CobrancaPix) (string, error) {
	chave := strings.TrimSpace(cobrancaPix.Chave)
	if chave == "" {
		return "", aplicacao.ErrSemChavePix
	}
	conta := campo("00", "br.gov.bcb.pix") + campo("01", chave)
	if digitos := limpar(cobrancaPix.Descricao, maxDescricao, false); digitos != "" {
		conta += campo("02", digitos)
	}
	txid := limpar(cobrancaPix.TxID, maxTxID, true)
	if txid == "" {
		txid = "***"
	}
	nome := strings.ToUpper(limpar(cobrancaPix.Nome, maxNome, false))
	if nome == "" {
		nome = "VIEX"
	}
	cidade := strings.ToUpper(limpar(cobrancaPix.Cidade, maxCidade, false))
	if cidade == "" {
		cidade = "CAMPO MOURAO"
	}

	texto := campo("00", "01") +
		campo("26", conta) +
		campo("52", "0000") +
		campo("53", "986")
	if cobrancaPix.Centavos > 0 {
		texto += campo("54", fmt.Sprintf("%d.%02d", cobrancaPix.Centavos/100, cobrancaPix.Centavos%100))
	}
	texto += campo("58", "BR") +
		campo("59", nome) +
		campo("60", cidade) +
		campo("62", campo("05", txid)) +
		"6304"
	return texto + fmt.Sprintf("%04X", crc16(texto)), nil
}

// crc16 é o CRC16-CCITT (polinômio 0x1021, valor inicial 0xFFFF) exigido pelo padrão.
func crc16(texto string) uint16 {
	crc := uint16(0xFFFF)
	for indice := 0; indice < len(texto); indice++ {
		crc ^= uint16(texto[indice]) << 8
		for posicao := 0; posicao < 8; posicao++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
