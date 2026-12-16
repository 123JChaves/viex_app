package pix

import (
	"errors"
	"strings"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

func TestCRC16(teste *testing.T) {
	// Valor de referência do CRC16-CCITT (FFFF) para "123456789"
	if got := crc16("123456789"); got != 0x29B1 {
		teste.Fatalf("crc %04X", got)
	}
}

func TestCopiaECola(teste *testing.T) {
	texto, err := BRCode{}.CopiaECola(aplicacao.CobrancaPix{Chave: "motorista@exemplo.com", Nome: "João da Silva", Cidade: "Campo Mourão", Centavos: 1445, TxID: "corrida-abc123"})
	if err != nil {
		teste.Fatal(err)
	}
	esperados := []string{
		"000201",
		"0014br.gov.bcb.pix0121motorista@exemplo.com",
		"5303986",
		"540514.45",
		"5802BR",
		"5913JOAO DA SILVA",
		"6012CAMPO MOURAO",
		"62170513corridaabc123",
		"6304",
	}
	for _, trecho := range esperados {
		if !strings.Contains(texto, trecho) {
			teste.Fatalf("faltou %q em %q", trecho, texto)
		}
	}
	// O CRC no fim tem de bater com o resto do texto
	if crc := texto[len(texto)-4:]; crc != strings.ToUpper(crc) || len(crc) != 4 {
		teste.Fatalf("crc inválido %q", crc)
	}
	corpo := texto[:len(texto)-4]
	if got := texto[len(texto)-4:]; got != hex4(crc16(corpo)) {
		teste.Fatalf("crc não confere: %s", got)
	}
}

func TestSemChave(teste *testing.T) {
	if _, err := (BRCode{}).CopiaECola(aplicacao.CobrancaPix{}); !errors.Is(err, aplicacao.ErrSemChavePix) {
		teste.Fatalf("esperava ErrSemChavePix, veio %v", err)
	}
}

func hex4(valor uint16) string {
	const digitosHex = "0123456789ABCDEF"
	return string([]byte{digitosHex[valor>>12&0xF], digitosHex[valor>>8&0xF], digitosHex[valor>>4&0xF], digitosHex[valor&0xF]})
}
