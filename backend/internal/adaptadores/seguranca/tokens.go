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

func (t Tokens) agora() time.Time {
	if t.Agora != nil {
		return t.Agora()
	}
	return time.Now()
}

func (t Tokens) Emitir(s aplicacao.Sessao) (string, error) {
	if len(t.Segredo) < 32 {
		return "", errors.New("JWT_SECRET precisa ter pelo menos 32 caracteres")
	}
	validade := t.Validade
	if s.Papel == conta.Admin {
		validade = t.ValidadeAdmin
	}
	agora := t.agora()
	corpo, err := json.Marshal(dados{Sub: s.ContaID, Papel: string(s.Papel), Dono: s.DonoID, Nome: s.Nome,
		Emitir: agora.Unix(), Vence: agora.Add(validade).Unix()})
	if err != nil {
		return "", err
	}
	conteudo := cabecalho + "." + b64url.EncodeToString(corpo)
	return conteudo + "." + t.assinar(conteudo), nil
}

func (t Tokens) Ler(token string) (aplicacao.Sessao, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 3 || partes[0] != cabecalho || len(t.Segredo) < 32 {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	if !hmac.Equal([]byte(t.assinar(partes[0]+"."+partes[1])), []byte(partes[2])) {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	corpo, err := b64url.DecodeString(partes[1])
	if err != nil {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	var d dados
	if err := json.Unmarshal(corpo, &d); err != nil || d.Sub == "" || t.agora().Unix() >= d.Vence {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	papel, err := conta.ParsePapel(d.Papel)
	if err != nil {
		return aplicacao.Sessao{}, ErrTokenInvalido
	}
	return aplicacao.Sessao{ContaID: d.Sub, Papel: papel, DonoID: d.Dono, Nome: d.Nome}, nil
}

func (t Tokens) assinar(conteudo string) string {
	m := hmac.New(sha256.New, t.Segredo)
	m.Write([]byte(conteudo))
	return b64url.EncodeToString(m.Sum(nil))
}
