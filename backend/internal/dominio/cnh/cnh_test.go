package cnh

import (
	"errors"
	"testing"
	"time"
)

func numeroValido(base string) string { return ComVerificadores(base) }

func TestNumero(teste *testing.T) {
	for _, base := range []string{"123456789", "987654321", "026503064", "100000001", "555555556"} {
		numero := numeroValido(base)
		if obtido, err := NormalizarNumero(numero[:3] + "." + numero[3:]); err != nil || obtido != numero {
			teste.Fatalf("%s: %v %v", numero, obtido, err)
		}
		trocado := []byte(numero)
		trocado[10] = '0' + (trocado[10]-'0'+1)%10
		if _, err := NormalizarNumero(string(trocado)); !errors.Is(err, ErrNumero) {
			teste.Errorf("%s com dígito errado passou", trocado)
		}
	}
	for _, invalido := range []string{"", "1234567890", "11111111111", "1234567890a"} {
		if _, err := NormalizarNumero(invalido); !errors.Is(err, ErrNumero) {
			teste.Errorf("%q deveria ser inválido", invalido)
		}
	}
}

func TestNova(teste *testing.T) {
	hoje := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	numero := numeroValido("123456789")
	if cnh, err := Nova(numero, " ab ", hoje.AddDate(2, 0, 0), true, hoje); err != nil || cnh.Categoria != "AB" {
		teste.Fatalf("%+v %v", cnh, err)
	}
	if _, err := Nova(numero, "A", hoje.AddDate(2, 0, 0), true, hoje); !errors.Is(err, ErrCategoria) {
		teste.Fatal("categoria A só moto")
	}
	if _, err := Nova(numero, "B", hoje.AddDate(0, 0, -1), true, hoje); !errors.Is(err, ErrVencida) {
		teste.Fatal("vencida")
	}
	if _, err := Nova(numero, "B", hoje, true, hoje); err != nil {
		teste.Fatal("vence hoje ainda vale:", err)
	}
	if _, err := Nova(numero, "B", hoje.AddDate(2, 0, 0), false, hoje); !errors.Is(err, ErrSemEAR) {
		teste.Fatal("sem EAR")
	}
	if Mascarada(numero) != "*******"+numero[7:] {
		teste.Fatal(Mascarada(numero))
	}
}
