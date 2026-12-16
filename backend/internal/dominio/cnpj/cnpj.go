// Package cnpj confere o CNPJ das empresas clientes. Aceita com ou sem pontos,
// barra e traço, e já aceita o CNPJ com letras que a Receita começa a emitir
// em julho de 2026 (as 12 primeiras posições podem ter A-Z; os 2 dígitos
// verificadores continuam sendo números).
package cnpj

import (
	"errors"
	"strings"
)

var ErrInvalido = errors.New("CNPJ inválido: confira os 14 caracteres")

var pesos = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

// Normalizar devolve os 14 caracteres de um CNPJ válido, com letras em
// maiúsculas. "12.ABC.345/01DE-35" vira "12ABC34501DE35".
func Normalizar(s string) (string, error) {
	if len(s) > 24 {
		return "", ErrInvalido
	}
	d := make([]byte, 0, 14)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9', c >= 'A' && c <= 'Z':
			d = append(d, c)
		case c >= 'a' && c <= 'z':
			d = append(d, c-'a'+'A')
		case c == '.' || c == '/' || c == '-' || c == ' ':
		default:
			return "", ErrInvalido
		}
	}
	if len(d) != 14 || !numero(d[12]) || !numero(d[13]) || strings.Count(string(d), string(d[0])) == 14 {
		return "", ErrInvalido
	}
	if verificador(d[:12]) != d[12] || verificador(d[:13]) != d[13] {
		return "", ErrInvalido
	}
	return string(d), nil
}

// verificador: cada caractere vale o código ASCII menos 48 (0-9 continuam
// 0-9; A vale 17, B 18...), multiplicado pelos pesos da Receita.
func verificador(d []byte) byte {
	p := pesos[len(pesos)-len(d):]
	soma := 0
	for i, c := range d {
		soma += int(c-'0') * p[i]
	}
	resto := soma % 11
	if resto < 2 {
		return '0'
	}
	return byte('0' + 11 - resto)
}

func numero(c byte) bool { return c >= '0' && c <= '9' }

// Formatado mostra o CNPJ como 12.345.678/0001-95.
func Formatado(c string) string {
	if len(c) != 14 {
		return c
	}
	return c[:2] + "." + c[2:5] + "." + c[5:8] + "/" + c[8:12] + "-" + c[12:]
}
