// Package conta é o acesso ao VIEX: quem entra, com qual telefone e em qual
// papel (passageiro, motorista ou administração). A senha nunca fica aqui em
// texto: só o resumo (hash) gerado por quem implementa aplicacao.Senhas.
package conta

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/123JChaves/viex_app/backend/internal/dominio/texto"
)

type Papel string

const (
	Passageiro Papel = "passageiro"
	Motorista  Papel = "motorista"
	Admin      Papel = "admin"
)

const SenhaMinima = 6

var (
	ErrTelefoneInvalido = errors.New("telefone inválido: use DDD + número, como 44999998888")
	ErrSenhaCurta       = errors.New("a senha precisa ter pelo menos 6 caracteres")
	ErrSenhaLonga       = errors.New("a senha pode ter no máximo 72 caracteres")
	ErrNomeVazio        = errors.New("informe o nome")
	ErrPapelInvalido    = errors.New("papel inválido: use passageiro, motorista ou admin")
)

type Conta struct {
	ID        string
	Papel     Papel
	Telefone  string // só dígitos, com DDD, sem o 55
	Nome      string
	SenhaHash string
	// DonoID é o id do passageiro ou do motorista desta conta (vazio no admin).
	DonoID   string
	CriadaEm time.Time
}

func ParsePapel(texto string) (Papel, error) {
	switch papel := Papel(strings.ToLower(strings.TrimSpace(texto))); papel {
	case Passageiro, Motorista, Admin:
		return papel, nil
	}
	return "", ErrPapelInvalido
}

// NormalizarTelefone deixa só os dígitos e tira o 55 do Brasil.
// Aceita DDD + 8 ou 9 dígitos: "(44) 99999-8888" vira "44999998888".
func NormalizarTelefone(texto string) (string, error) {
	var saida strings.Builder
	for _, caractere := range texto {
		if caractere >= '0' && caractere <= '9' {
			saida.WriteRune(caractere)
		}
	}
	digitos := saida.String()
	if len(digitos) >= 12 && strings.HasPrefix(digitos, "55") {
		digitos = digitos[2:]
	}
	if len(digitos) != 10 && len(digitos) != 11 || digitos[0] == '0' {
		return "", ErrTelefoneInvalido
	}
	return digitos, nil
}

// ValidarSenha confere o tamanho antes de gerar o hash.
func ValidarSenha(senha string) error {
	if utf8.RuneCountInString(senha) < SenhaMinima {
		return ErrSenhaCurta
	}
	if len(senha) > 72 {
		return ErrSenhaLonga
	}
	return nil
}

// Nova monta uma conta com telefone e nome já conferidos.
func Nova(id string, papel Papel, telefone, nome, senhaHash, donoID string, agora time.Time) (Conta, error) {
	tel, err := NormalizarTelefone(telefone)
	if err != nil {
		return Conta{}, err
	}
	nome, err = texto.Nome(nome)
	if err != nil {
		return Conta{}, err
	}
	if nome == "" {
		return Conta{}, ErrNomeVazio
	}
	return Conta{ID: id, Papel: papel, Telefone: tel, Nome: nome, SenhaHash: senhaHash, DonoID: donoID, CriadaEm: agora}, nil
}
