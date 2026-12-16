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
func Nome(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", ErrNomeInvalido
	}
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "", nil
	}
	if utf8.RuneCountInString(s) > NomeMaximo {
		return "", ErrNomeInvalido
	}
	letras := 0
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			letras++
		case unicode.Is(unicode.Mn, r), r == ' ', r == '\'', r == '’', r == '-', r == '.':
		default:
			return "", ErrNomeInvalido
		}
	}
	if letras == 0 {
		return "", ErrNomeInvalido
	}
	return s, nil
}

// Simples serve para campos curtos sem regra própria (chave Pix, bandeira do
// cartão): tira espaços das pontas e recusa caracteres de controle, < > " ` e
// textos maiores que maximo.
func Simples(s string, maximo int) (string, error) {
	s = strings.TrimSpace(s)
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > maximo {
		return "", ErrTextoInvalido
	}
	for _, r := range s {
		if unicode.IsControl(r) || strings.ContainsRune("<>\"`\\", r) || unicode.Is(unicode.Cf, r) {
			return "", ErrTextoInvalido
		}
	}
	return s, nil
}
