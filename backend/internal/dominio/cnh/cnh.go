// Package cnh valida a Carteira Nacional de Habilitação do motorista.
package cnh

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrNumero        = errors.New("número da CNH inválido: confira os 11 dígitos")
	ErrCategoria     = errors.New("a CNH precisa ser categoria B ou maior (B, AB, C, D, E ou AC, AD, AE)")
	ErrVencida       = errors.New("a CNH está vencida")
	ErrSemEAR        = errors.New("a CNH precisa ter a observação EAR (exerce atividade remunerada)")
	ErrValidade      = errors.New("informe a validade da CNH")
	ErrValidadeLonge = errors.New("validade da CNH muito distante: confira a data")
)

// Categorias que permitem dirigir carro de passeio.
var categoriasValidas = map[string]bool{"B": true, "AB": true, "C": true, "AC": true, "D": true, "AD": true, "E": true, "AE": true}

// CNH são os dados que o VIEX guarda da habilitação.
type CNH struct {
	Numero    string
	Categoria string
	Validade  time.Time
	// EAR: a CNH tem a observação "exerce atividade remunerada", exigida de
	// quem dirige por aplicativo.
	EAR bool
}

// Nova valida e normaliza os dados (número só com dígitos, categoria em maiúsculas).
func Nova(numero, categoria string, validade time.Time, ear bool, hoje time.Time) (CNH, error) {
	digitos, err := NormalizarNumero(numero)
	if err != nil {
		return CNH{}, err
	}
	categoria = strings.ToUpper(strings.TrimSpace(categoria))
	if !categoriasValidas[categoria] {
		return CNH{}, ErrCategoria
	}
	if validade.IsZero() {
		return CNH{}, ErrValidade
	}
	dia := func(momento time.Time) time.Time {
		return time.Date(momento.Year(), momento.Month(), momento.Day(), 0, 0, 0, 0, time.UTC)
	}
	if dia(validade).Before(dia(hoje)) {
		return CNH{}, ErrVencida
	}
	if validade.After(hoje.AddDate(12, 0, 0)) {
		return CNH{}, ErrValidadeLonge
	}
	if !ear {
		return CNH{}, ErrSemEAR
	}
	return CNH{Numero: digitos, Categoria: categoria, Validade: dia(validade), EAR: true}, nil
}

// NormalizarNumero tira pontos e espaços e confere os dígitos verificadores.
func NormalizarNumero(numero string) (string, error) {
	var digitos []byte
	for _, letra := range numero {
		switch {
		case letra >= '0' && letra <= '9':
			digitos = append(digitos, byte(letra-'0'))
		case letra == '.' || letra == '-' || letra == ' ':
		default:
			return "", ErrNumero
		}
	}
	if len(digitos) != 11 || todosIguais(digitos) {
		return "", ErrNumero
	}
	primeiro, segundo := verificadores(digitos[:9])
	if digitos[9] != primeiro || digitos[10] != segundo {
		return "", ErrNumero
	}
	texto := make([]byte, 11)
	for indice, digito := range digitos {
		texto[indice] = '0' + digito
	}
	return string(texto), nil
}

// ComVerificadores completa 9 dígitos com os 2 verificadores. Serve para
// dados de demonstração e testes; não inventa CNH real de ninguém.
func ComVerificadores(base string) string {
	if len(base) != 9 {
		return ""
	}
	digitos := make([]byte, 9)
	for indice := range base {
		if base[indice] < '0' || base[indice] > '9' {
			return ""
		}
		digitos[indice] = base[indice] - '0'
	}
	primeiro, segundo := verificadores(digitos)
	return base + string(rune('0'+primeiro)) + string(rune('0'+segundo))
}

// verificadores calcula os dois dígitos finais da CNH (algoritmo do Denatran).
func verificadores(base []byte) (byte, byte) {
	soma := 0
	for indice, peso := 0, 9; indice < 9; indice, peso = indice+1, peso-1 {
		soma += int(base[indice]) * peso
	}
	primeiro, desconto := soma%11, 0
	if primeiro >= 10 {
		primeiro, desconto = 0, 2
	}
	soma = 0
	for indice, peso := 0, 1; indice < 9; indice, peso = indice+1, peso+1 {
		soma += int(base[indice]) * peso
	}
	segundo := soma%11 - desconto
	if segundo < 0 {
		segundo += 11
	}
	if segundo >= 10 {
		segundo = 0
	}
	return byte(primeiro), byte(segundo)
}

func todosIguais(digitos []byte) bool {
	for _, digito := range digitos {
		if digito != digitos[0] {
			return false
		}
	}
	return true
}

// Mascarada mostra só os 4 últimos dígitos (para listas e relatórios).
func Mascarada(numero string) string {
	if len(numero) < 4 {
		return ""
	}
	return "*******" + numero[len(numero)-4:]
}
