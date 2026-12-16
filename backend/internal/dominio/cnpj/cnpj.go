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
func Normalizar(texto string) (string, error) {
	if len(texto) > 24 {
		return "", ErrInvalido
	}
	dados := make([]byte, 0, 14)
	for indice := 0; indice < len(texto); indice++ {
		caractere := texto[indice]
		switch {
		case caractere >= '0' && caractere <= '9', caractere >= 'A' && caractere <= 'Z':
			dados = append(dados, caractere)
		case caractere >= 'a' && caractere <= 'z':
			dados = append(dados, caractere-'a'+'A')
		case caractere == '.' || caractere == '/' || caractere == '-' || caractere == ' ':
		default:
			return "", ErrInvalido
		}
	}
	if len(dados) != 14 || !numero(dados[12]) || !numero(dados[13]) || strings.Count(string(dados), string(dados[0])) == 14 {
		return "", ErrInvalido
	}
	if verificador(dados[:12]) != dados[12] || verificador(dados[:13]) != dados[13] {
		return "", ErrInvalido
	}
	return string(dados), nil
}

// verificador: cada caractere vale o código ASCII menos 48 (0-9 continuam
// 0-9; A vale 17, B 18...), multiplicado pelos pesos da Receita.
func verificador(dados []byte) byte {
	pesosUsados := pesos[len(pesos)-len(dados):]
	soma := 0
	for indice, caractere := range dados {
		soma += int(caractere-'0') * pesosUsados[indice]
	}
	resto := soma % 11
	if resto < 2 {
		return '0'
	}
	return byte('0' + 11 - resto)
}

func numero(caractere byte) bool { return caractere >= '0' && caractere <= '9' }

// Formatado mostra o CNPJ como 12.345.678/0001-95.
func Formatado(numero string) string {
	if len(numero) != 14 {
		return numero
	}
	return numero[:2] + "." + numero[2:5] + "." + numero[5:8] + "/" + numero[8:12] + "-" + numero[12:]
}
