package httpapi

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/categoria"
	"github.com/123JChaves/viex_app/backend/internal/dominio/conta"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
)

type chaveSessao struct{}

// sessaoDe devolve quem está logado (só nas rotas protegidas por exigir).
func sessaoDe(r *http.Request) aplicacao.Sessao {
	s, _ := r.Context().Value(chaveSessao{}).(aplicacao.Sessao)
	return s
}

// exigir só deixa passar quem mandou um token válido de um dos papéis.
func (s *Servidor) exigir(h http.HandlerFunc, papeis ...conta.Papel) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		sessao, err := s.casos.Acesso.LerSessao(strings.TrimSpace(token))
		if err != nil {
			responderErro(w, err)
			return
		}
		for _, p := range papeis {
			if sessao.Papel == p {
				h(w, r.WithContext(context.WithValue(r.Context(), chaveSessao{}, sessao)))
				return
			}
		}
		responderErro(w, aplicacao.ErrProibido)
	}
}

// doDono protege as rotas /passageiros/{id} e /motoristas/{id}: cada um só
// mexe nos próprios dados. O admin pode consultar.
func (s *Servidor) doDono(h http.HandlerFunc, papel conta.Papel, adminPode bool) http.HandlerFunc {
	papeis := []conta.Papel{papel}
	if adminPode {
		papeis = append(papeis, conta.Admin)
	}
	return s.exigir(func(w http.ResponseWriter, r *http.Request) {
		if sessao := sessaoDe(r); sessao.Papel != conta.Admin && sessao.DonoID != r.PathValue("id") {
			responderErro(w, aplicacao.ErrProibido)
			return
		}
		h(w, r)
	}, papeis...)
}

// daCorrida só deixa passar o passageiro da corrida, o motorista dela (ou a
// quem ela foi oferecida) e o admin.
func (s *Servidor) daCorrida(h http.HandlerFunc, papeis ...conta.Papel) http.HandlerFunc {
	return s.exigir(func(w http.ResponseWriter, r *http.Request) {
		c, err := s.casos.Corridas.Consultar(r.Context(), r.PathValue("id"))
		if err != nil {
			responderErro(w, err)
			return
		}
		if !participa(sessaoDe(r), c) {
			responderErro(w, aplicacao.ErrProibido)
			return
		}
		h(w, r)
	}, papeis...)
}

func participa(s aplicacao.Sessao, c corrida.Corrida) bool {
	switch s.Papel {
	case conta.Admin:
		return true
	case conta.Passageiro:
		return c.PassageiroID == s.DonoID
	case conta.Motorista:
		return c.MotoristaID == s.DonoID || c.OfertadaA == s.DonoID
	}
	return false
}

// Rotas de acesso

type acessoDTO struct {
	Token string `json:"token,omitempty"`
	Papel string `json:"papel"`
	ID    string `json:"id"`
	Nome  string `json:"nome"`
}

func paraAcesso(a aplicacao.Acesso) acessoDTO {
	return acessoDTO{Token: a.Token, Papel: string(a.Sessao.Papel), ID: a.Sessao.DonoID, Nome: a.Sessao.Nome}
}

func (s *Servidor) responderAcesso(w http.ResponseWriter, status int, a aplicacao.Acesso, err error) {
	if err != nil {
		responderErro(w, err)
		return
	}
	responder(w, status, paraAcesso(a))
}

func (s *Servidor) cadastrarPassageiro(w http.ResponseWriter, r *http.Request) {
	var in struct{ Nome, Telefone, CPF, Senha string }
	if !lerJSON(w, r, &in) {
		return
	}
	a, err := s.casos.Acesso.CadastrarPassageiro(r.Context(), in.Nome, in.Telefone, in.CPF, in.Senha)
	s.responderAcesso(w, http.StatusCreated, a, err)
}

func (s *Servidor) cadastrarMotorista(w http.ResponseWriter, r *http.Request) {
	var in struct{ Nome, Telefone, Senha, Categoria string }
	if !lerJSON(w, r, &in) {
		return
	}
	cat, err := categoria.Parse(in.Categoria)
	if err != nil {
		responderErro(w, err)
		return
	}
	a, err := s.casos.Acesso.CadastrarMotorista(r.Context(), in.Nome, in.Telefone, in.Senha, cat)
	s.responderAcesso(w, http.StatusCreated, a, err)
}

// cadastrarAdmin: com token de admin, cria outro admin. Sem token, cria o
// primeiro admin, mas só se o pedido vier do próprio computador: pelo
// ngrok, pelo Nginx ou de outro aparelho, a resposta é 403.
func (s *Servidor) cadastrarAdmin(w http.ResponseWriter, r *http.Request) {
	var in struct{ Nome, Telefone, Senha string }
	if !lerJSON(w, r, &in) {
		return
	}
	var quem *aplicacao.Sessao
	if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		sessao, err := s.casos.Acesso.LerSessao(strings.TrimSpace(token))
		if err != nil {
			responderErro(w, err)
			return
		}
		quem = &sessao
	} else if !doProprioComputador(r) {
		responderErro(w, aplicacao.ErrProibido)
		return
	}
	if quem != nil && quem.Papel != conta.Admin {
		responderErro(w, aplicacao.ErrProibido)
		return
	}
	a, err := s.casos.Acesso.CadastrarAdmin(r.Context(), quem, in.Nome, in.Telefone, in.Senha)
	s.responderAcesso(w, http.StatusCreated, a, err)
}

// doProprioComputador: conexão direta, sem proxy no meio (ngrok e Nginx
// mandam X-Forwarded-For), vinda de 127.0.0.1/::1 ou da rede interna do
// Docker (172.16.0.0/12: é por ela que chega o pedido do Windows quando a API
// roda no Docker com a porta publicada só em 127.0.0.1).
func doProprioComputador(r *http.Request) bool {
	if r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("X-Real-Ip") != "" || r.Header.Get("Forwarded") != "" {
		return false
	}
	ip := net.ParseIP(ipDe(r))
	return ip != nil && (ip.IsLoopback() || redeDocker.Contains(ip))
}

var _, redeDocker, _ = net.ParseCIDR("172.16.0.0/12")

func (s *Servidor) entrar(w http.ResponseWriter, r *http.Request) {
	var in struct{ Papel, Telefone, Senha string }
	if !lerJSON(w, r, &in) {
		return
	}
	papel, err := conta.ParsePapel(in.Papel)
	if err != nil {
		responderErro(w, err)
		return
	}
	tel, _ := conta.NormalizarTelefone(in.Telefone)
	chave := string(papel) + "|" + tel + "|" + ipDe(r)
	if !s.tentativas.pode(chave) {
		responder(w, http.StatusTooManyRequests, map[string]string{"erro": "muitas tentativas: espere 15 minutos e tente de novo"})
		return
	}
	a, err := s.casos.Acesso.Entrar(r.Context(), papel, in.Telefone, in.Senha)
	if errors.Is(err, aplicacao.ErrLoginInvalido) {
		s.tentativas.falhou(chave)
	} else if err == nil {
		s.tentativas.limpar(chave)
	}
	s.responderAcesso(w, http.StatusOK, a, err)
}

// eu devolve quem é o dono do token (o app usa para conferir o login salvo).
func (s *Servidor) eu(w http.ResponseWriter, r *http.Request) {
	se := sessaoDe(r)
	responder(w, http.StatusOK, acessoDTO{Papel: string(se.Papel), ID: se.DonoID, Nome: se.Nome})
}

func ipDe(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limiteTentativas barra quem erra a senha muitas vezes seguidas.
type limiteTentativas struct {
	mu     sync.Mutex
	erros  map[string][]time.Time
	maximo int
	janela time.Duration
	agora  func() time.Time
}

func novoLimite() *limiteTentativas {
	return &limiteTentativas{erros: map[string][]time.Time{}, maximo: 10, janela: 15 * time.Minute, agora: time.Now}
}

func (l *limiteTentativas) recentes(chave string) []time.Time {
	limite := l.agora().Add(-l.janela)
	lista := l.erros[chave][:0]
	for _, t := range l.erros[chave] {
		if t.After(limite) {
			lista = append(lista, t)
		}
	}
	if len(lista) == 0 {
		delete(l.erros, chave)
		return nil
	}
	l.erros[chave] = lista
	return lista
}

func (l *limiteTentativas) pode(chave string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recentes(chave)) < l.maximo
}

func (l *limiteTentativas) falhou(chave string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.erros) > 100_000 { // proteção de memória
		l.erros = map[string][]time.Time{}
	}
	l.erros[chave] = append(l.recentes(chave), l.agora())
}

func (l *limiteTentativas) limpar(chave string) {
	l.mu.Lock()
	delete(l.erros, chave)
	l.mu.Unlock()
}
