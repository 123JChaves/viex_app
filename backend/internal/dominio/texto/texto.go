// Package texto limpa o que o usuário digita antes de entrar no domínio.
//
// A ideia é aceitar só o que faz sentido para cada campo: um nome tem letras,
// espaços, apóstrofo, hífen e ponto; nunca <, >, aspas, barras ou caracteres
// de controle. Assim um "<script>" nem chega ao banco.
package texto

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const NomeMaximo = 80

var (
	ErrNomeInvalido  = errors.New("nome inválido: use só letras, espaços, apóstrofo, hífen e ponto (até 80 caracteres)")
	ErrTextoInvalido = errors.New("texto inválido: tem caracteres não permitidos ou é longo demais")
)

// Nome tira espaços sobrando ("  Ana   Maria " vira "Ana Maria") e confere os
// caracteres. Devolve "" sem erro quando não sobrou nada: quem chama decide a
// mensagem de "informe o nome".
func Nome(texto string) (string, error) {
	if !utf8.ValidString(texto) {
		return "", ErrNomeInvalido
	}
	texto = strings.Join(strings.Fields(texto), " ")
	if texto == "" {
		return "", nil
	}
	if utf8.RuneCountInString(texto) > NomeMaximo {
		return "", ErrNomeInvalido
	}
	letras := 0
	for _, caractere := range texto {
		switch {
		case unicode.IsLetter(caractere):
			letras++
		case unicode.Is(unicode.Mn, caractere), caractere == ' ', caractere == '\'', caractere == '’', caractere == '-', caractere == '.':
		default:
			return "", ErrNomeInvalido
		}
	}
	if letras == 0 {
		return "", ErrNomeInvalido
	}
	return texto, nil
}

// Simples serve para campos curtos sem regra própria (chave Pix, bandeira do
// cartão): tira espaços das pontas e recusa caracteres de controle, < > " ` e
// textos maiores que maximo.
func Simples(texto string, maximo int) (string, error) {
	texto = strings.TrimSpace(texto)
	if !utf8.ValidString(texto) || utf8.RuneCountInString(texto) > maximo {
		return "", ErrTextoInvalido
	}
	for _, caractere := range texto {
		if unicode.IsControl(caractere) || strings.ContainsRune("<>\"`\\", caractere) || unicode.Is(unicode.Cf, caractere) {
			return "", ErrTextoInvalido
		}
	}
	return texto, nil
}
