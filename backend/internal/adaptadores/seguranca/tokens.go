package seguranca

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
)

var ErrTokenInvalido = errors.New("token inválido ou vencido")

// Tokens emite JWT HS256 assinados com o JWT_SECRET.
type Tokens struct {
	Segredo []byte
	// Validade de cada token. O admin tem um prazo menor.
	Validade, ValidadeAdmin time.Duration
	Agora                   func() time.Time
}

var (
	b64url    = base64.RawURLEncoding
	cabecalho = b64url.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
)

type dados struct {
	Sub    string `json:"sub"`
	Papel  string `json:"papel"`
	Dono   string `json:"dono,omitempty"`
	Nome   string `json:"nome,omitempty"`
	Emitir int64  `json:"iat"`
	Vence  int64  `json:"exp"`
}

func (tokens Tokens) agora() time.Time {
	if tokens.Agora != nil {
		return tokens.Agora()
	}
	return time.Now()
}

func (tokens Tokens) Emitir(sessao aplicacao.Sessao) (string, error) {
	if len(tokens.Segredo) < 32 {
		return "", errors.New("JWT_SECRET precisa ter pelo menos 32 caracteres")
	}
	validade := tokens.Validade
	if sessao.Papel == conta.Admin {
		validade = tokens.ValidadeAdmin
	}
	agora := tokens.agora()
	corpo, err := json.Marshal(dados{Sub: sessao.ContaID, Papel: string(sessao.Papel), Dono: sessao.DonoID, Nome: sessao.Nome,
		Emitir: agora.Unix(), Vence: agora.Add(validade).Unix()})
	if err != nil {
		return "", err
	}
	conteudo := cabecalho + "." + b64url.EncodeToString(corpo)
	return conteudo + "." + tokens.assinar(conteudo), nil
}

func (tokens Tokens) Ler(token string) (aplicacao.Sessao, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 3 || partes[0] != cabecalho || len(tokens.Segredo) < 32 {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	if !hmac.Equal([]byte(tokens.assinar(partes[0]+"."+partes[1])), []byte(partes[2])) {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	corpo, err := b64url.DecodeString(partes[1])
	if err != nil {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	var carga dados
	if err := json.Unmarshal(corpo, &carga); err != nil || carga.Sub == "" || tokens.agora().Unix() >= carga.Vence {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	papel, err := conta.ParsePapel(carga.Papel)
	if err != nil {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	return aplicacao.Sessao{ContaID: carga.Sub, Papel: papel, DonoID: carga.Dono, Nome: carga.Nome}, nil
}

func (tokens Tokens) assinar(conteudo string) string {
	hash := hmac.New(sha256.New, tokens.Segredo)
	hash.Write([]byte(conteudo))
	return b64url.EncodeToString(hash.Sum(nil))
}
