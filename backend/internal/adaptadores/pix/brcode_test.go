package pix

import (
	"errors"
	"strings"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

func TestCRC16(t *testing.T) {
	// Valor de referência do CRC16-CCITT (FFFF) para "123456789"
	if got := crc16("123456789"); got != 0x29B1 {
		t.Fatalf("crc %04X", got)
	}
}

func TestCopiaECola(t *testing.T) {
	s, err := BRCode{}.CopiaECola(aplicacao.CobrancaPix{Chave: "motorista@exemplo.com", Nome: "João da Silva", Cidade: "Campo Mourão", Centavos: 1445, TxID: "corrida-abc123"})
	if err != nil {
		t.Fatal(err)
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
	for _, e := range esperados {
		if !strings.Contains(s, e) {
			t.Fatalf("faltou %q em %q", e, s)
		}
	}
	// O CRC no fim tem de bater com o resto do texto
	if crc := s[len(s)-4:]; crc != strings.ToUpper(crc) || len(crc) != 4 {
		t.Fatalf("crc inválido %q", crc)
	}
	corpo := s[:len(s)-4]
	if got := s[len(s)-4:]; got != hex4(crc16(corpo)) {
		t.Fatalf("crc não confere: %s", got)
	}
}

func TestSemChave(t *testing.T) {
	if _, err := (BRCode{}).CopiaECola(aplicacao.CobrancaPix{}); !errors.Is(err, aplicacao.ErrSemChavePix) {
		t.Fatalf("esperava ErrSemChavePix, veio %v", err)
	}
}

func hex4(v uint16) string {
	const d = "0123456789ABCDEF"
	return string([]byte{d[v>>12&0xF], d[v>>8&0xF], d[v>>4&0xF], d[v&0xF]})
}
