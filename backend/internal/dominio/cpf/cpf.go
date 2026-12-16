// Package cpf confere o CPF do passageiro: só dígitos, 11 números e os dois
// dígitos verificadores certos. Aceita com ou sem pontos e traço.
package cpf

import "errors"

var ErrInvalido = errors.New("CPF inválido: confira os 11 números")

// Normalizar devolve só os 11 dígitos de um CPF válido.
// "123.456.789-09" vira "12345678909".
func Normalizar(texto string) (string, error) {
	if len(texto) > 20 {
		return "", ErrInvalido
	}
	dados := make([]byte, 0, 11)
	for indice := 0; indice < len(texto); indice++ {
		switch caractere := texto[indice]; {
		case caractere >= '0' && caractere <= '9':
			dados = append(dados, caractere)
		case caractere == '.' || caractere == '-' || caractere == ' ':
		default:
			return "", ErrInvalido
		}
	}
	if len(dados) != 11 || todosIguais(dados) || verificador(dados[:9]) != dados[9] || verificador(dados[:10]) != dados[10] {
		return "", ErrInvalido
	}
	return string(dados), nil
}

// verificador calcula o próximo dígito do CPF a partir dos anteriores.
func verificador(dados []byte) byte {
	soma, peso := 0, len(dados)+1
	for _, caractere := range dados {
		soma += int(caractere-'0') * peso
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
func todosIguais(dados []byte) bool {
	for _, caractere := range dados[1:] {
		if caractere != dados[0] {
			return false
		}
	}
	return true
}

// Mascarado mostra só os 2 últimos dígitos: ***.***.***-09.
func Mascarado(numero string) string {
	if len(numero) != 11 {
		return ""
	}
	return "***.***.***-" + numero[9:]
}

// ComVerificadores completa 9 dígitos com os 2 verificadores. Serve só para
// dados de demonstração e testes.
func ComVerificadores(base string) string {
	if len(base) != 9 {
		return ""
	}
	dados := []byte(base)
	for _, caractere := range dados {
		if caractere < '0' || caractere > '9' {
			return ""
		}
	}
	dados = append(dados, verificador(dados))
	return string(append(dados, verificador(dados)))
}
