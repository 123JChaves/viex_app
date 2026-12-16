// Package cpf confere o CPF do passageiro: só dígitos, 11 números e os dois
// dígitos verificadores certos. Aceita com ou sem pontos e traço.
package cpf

import "errors"

var ErrInvalido = errors.New("CPF inválido: confira os 11 números")

// Normalizar devolve só os 11 dígitos de um CPF válido.
// "123.456.789-09" vira "12345678909".
func Normalizar(s string) (string, error) {
	if len(s) > 20 {
		return "", ErrInvalido
	}
	d := make([]byte, 0, 11)
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			d = append(d, c)
		case c == '.' || c == '-' || c == ' ':
		default:
			return "", ErrInvalido
		}
	}
	if len(d) != 11 || todosIguais(d) || verificador(d[:9]) != d[9] || verificador(d[:10]) != d[10] {
		return "", ErrInvalido
	}
	return string(d), nil
}

// verificador calcula o próximo dígito do CPF a partir dos anteriores.
func verificador(d []byte) byte {
	soma, peso := 0, len(d)+1
	for _, c := range d {
		soma += int(c-'0') * peso
		peso--
	}
	resto := soma * 10 % 11
	if resto == 10 {
		resto = 0
	}
	return byte('0' + resto)
}

// todosIguais barra 000.000.000-00, 111.111.111-11 e parecidos, que passam na
// conta dos verificadores mas não existem.
func todosIguais(d []byte) bool {
	for _, c := range d[1:] {
		if c != d[0] {
			return false
		}
	}
	return true
}

// Mascarado mostra só os 2 últimos dígitos: ***.***.***-09.
func Mascarado(c string) string {
	if len(c) != 11 {
		return ""
	}
	return "***.***.***-" + c[9:]
}
