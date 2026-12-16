// Package seguranca implementa as portas de senha e de token com a
// biblioteca padrão do Go: PBKDF2-SHA256 para as senhas e JWT HS256 para os
// tokens de acesso.
package seguranca

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// Senhas guarda as senhas como "pbkdf2-sha256$iteracoes$sal$resumo".
// O número de iterações segue a recomendação da OWASP para PBKDF2-SHA256.
type Senhas struct{ Iteracoes int }

const iteracoesPadrao = 600_000

var b64 = base64.RawStdEncoding

func (senhas Senhas) iteracoes() int {
	if senhas.Iteracoes > 0 {
		return senhas.Iteracoes
	}
	return iteracoesPadrao
}

func (senhas Senhas) Gerar(senha string) (string, error) {
	sal := make([]byte, 16)
	if _, err := rand.Read(sal); err != nil {
		return "", err
	}
	quantidade := senhas.iteracoes()
	chave, err := pbkdf2.Key(sha256.New, senha, sal, quantidade, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", quantidade, b64.EncodeToString(sal), b64.EncodeToString(chave)), nil
}

func (Senhas) Conferir(hash, senha string) bool {
	partes := strings.Split(hash, "$")
	if len(partes) != 4 || partes[0] != "pbkdf2-sha256" {
		return false
	}
	quantidade, err := strconv.Atoi(partes[1])
	if err != nil || quantidade < 1 || quantidade > 10_000_000 {
		return false
	}
	sal, err1 := b64.DecodeString(partes[2])
	esperado, err2 := b64.DecodeString(partes[3])
	if err1 != nil || err2 != nil || len(esperado) == 0 {
		return false
	}
	chave, err := pbkdf2.Key(sha256.New, senha, sal, quantidade, len(esperado))
	return err == nil && subtle.ConstantTimeCompare(chave, esperado) == 1
}
