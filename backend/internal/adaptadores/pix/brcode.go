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
func limpar(s string, max int, soAlfanum bool) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if soAlfanum && !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			continue
		}
		if r > 126 {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// CopiaECola monta o texto do BR Code. O mesmo texto é o conteúdo do QR.
func (BRCode) CopiaECola(c aplicacao.CobrancaPix) (string, error) {
	chave := strings.TrimSpace(c.Chave)
	if chave == "" {
		return "", aplicacao.ErrSemChavePix
	}
	conta := campo("00", "br.gov.bcb.pix") + campo("01", chave)
	if d := limpar(c.Descricao, maxDescricao, false); d != "" {
		conta += campo("02", d)
	}
	txid := limpar(c.TxID, maxTxID, true)
	if txid == "" {
		txid = "***"
	}
	nome := strings.ToUpper(limpar(c.Nome, maxNome, false))
	if nome == "" {
		nome = "VIEX"
	}
	cidade := strings.ToUpper(limpar(c.Cidade, maxCidade, false))
	if cidade == "" {
		cidade = "CAMPO MOURAO"
	}

	s := campo("00", "01") +
		campo("26", conta) +
		campo("52", "0000") +
		campo("53", "986")
	if c.Centavos > 0 {
		s += campo("54", fmt.Sprintf("%d.%02d", c.Centavos/100, c.Centavos%100))
	}
	s += campo("58", "BR") +
		campo("59", nome) +
		campo("60", cidade) +
		campo("62", campo("05", txid)) +
		"6304"
	return s + fmt.Sprintf("%04X", crc16(s)), nil
}

// crc16 é o CRC16-CCITT (polinômio 0x1021, valor inicial 0xFFFF) exigido pelo padrão.
func crc16(s string) uint16 {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for j := 0; j < 8; j++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
