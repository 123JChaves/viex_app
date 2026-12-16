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
func sessaoDe(requisicao *http.Request) aplicacao.Sessao {
	sessao, _ := requisicao.Context().Value(chaveSessao{}).(aplicacao.Sessao)
	return sessao
}

// exigir só deixa passar quem mandou um token válido de um dos papéis.
func (servidor *Servidor) exigir(proximo http.HandlerFunc, papeis ...conta.Papel) http.HandlerFunc {
	return func(resposta http.ResponseWriter, requisicao *http.Request) {
		token, _ := strings.CutPrefix(requisicao.Header.Get("Authorization"), "Bearer ")
		sessao, err := servidor.casos.Acesso.LerSessao(strings.TrimSpace(token))
		if err != nil {
			responderErro(resposta, err)
			return
		}
		for _, papel := range papeis {
			if sessao.Papel == papel {
				proximo(resposta, requisicao.WithContext(context.WithValue(requisicao.Context(), chaveSessao{}, sessao)))
				return
			}
		}
		responderErro(resposta, aplicacao.ErrProibido)
	}
}

// doDono protege as rotas /passageiros/{id} e /motoristas/{id}: cada um só
// mexe nos próprios dados. O admin pode consultar.
func (servidor *Servidor) doDono(proximo http.HandlerFunc, papel conta.Papel, adminPode bool) http.HandlerFunc {
	papeis := []conta.Papel{papel}
	if adminPode {
		papeis = append(papeis, conta.Admin)
	}
	return servidor.exigir(func(resposta http.ResponseWriter, requisicao *http.Request) {
		if sessao := sessaoDe(requisicao); sessao.Papel != conta.Admin && sessao.DonoID != requisicao.PathValue("id") {
			responderErro(resposta, aplicacao.ErrProibido)
			return
		}
		proximo(resposta, requisicao)
	}, papeis...)
}

// daCorrida só deixa passar o passageiro da corrida, o motorista dela (ou a
// quem ela foi oferecida) e o admin.
func (servidor *Servidor) daCorrida(proximo http.HandlerFunc, papeis ...conta.Papel) http.HandlerFunc {
	return servidor.exigir(func(resposta http.ResponseWriter, requisicao *http.Request) {
		corrida, err := servidor.casos.Corridas.Consultar(requisicao.Context(), requisicao.PathValue("id"))
		if err != nil {
			responderErro(resposta, err)
			return
		}
		if !participa(sessaoDe(requisicao), corrida) {
			responderErro(resposta, aplicacao.ErrProibido)
			return
		}
		proximo(resposta, requisicao)
	}, papeis...)
}

func participa(sessao aplicacao.Sessao, corridaAtual corrida.Corrida) bool {
	switch sessao.Papel {
	case conta.Admin:
		return true
	case conta.Passageiro:
		return corridaAtual.PassageiroID == sessao.DonoID
	case conta.Motorista:
		return corridaAtual.MotoristaID == sessao.DonoID || corridaAtual.OfertadaA == sessao.DonoID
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

func paraAcesso(acesso aplicacao.Acesso) acessoDTO {
	return acessoDTO{Token: acesso.Token, Papel: string(acesso.Sessao.Papel), ID: acesso.Sessao.DonoID, Nome: acesso.Sessao.Nome}
}

func (servidor *Servidor) responderAcesso(resposta http.ResponseWriter, status int, acesso aplicacao.Acesso, err error) {
	if err != nil {
		responderErro(resposta, err)
		return
	}
	responder(resposta, status, paraAcesso(acesso))
}

func (servidor *Servidor) cadastrarPassageiro(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct{ Nome, Telefone, CPF, Senha string }
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	acesso, err := servidor.casos.Acesso.CadastrarPassageiro(requisicao.Context(), entrada.Nome, entrada.Telefone, entrada.CPF, entrada.Senha)
	servidor.responderAcesso(resposta, http.StatusCreated, acesso, err)
}

func (servidor *Servidor) cadastrarMotorista(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct{ Nome, Telefone, Senha, Categoria string }
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	cat, err := categoria.Parse(entrada.Categoria)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	acesso, err := servidor.casos.Acesso.CadastrarMotorista(requisicao.Context(), entrada.Nome, entrada.Telefone, entrada.Senha, cat)
	servidor.responderAcesso(resposta, http.StatusCreated, acesso, err)
}

// cadastrarAdmin: com token de admin, cria outro admin. Sem token, cria o
// primeiro admin, mas só se o pedido vier do próprio computador: pelo
// ngrok, pelo Nginx ou de outro aparelho, a resposta é 403.
func (servidor *Servidor) cadastrarAdmin(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct{ Nome, Telefone, Senha string }
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	var quem *aplicacao.Sessao
	if token, ok := strings.CutPrefix(requisicao.Header.Get("Authorization"), "Bearer "); ok {
		sessao, err := servidor.casos.Acesso.LerSessao(strings.TrimSpace(token))
		if err != nil {
			responderErro(resposta, err)
			return
		}
		quem = &sessao
	} else if !doProprioComputador(requisicao) {
		responderErro(resposta, aplicacao.ErrProibido)
		return
	}
	if quem != nil && quem.Papel != conta.Admin {
		responderErro(resposta, aplicacao.ErrProibido)
		return
	}
	acesso, err := servidor.casos.Acesso.CadastrarAdmin(requisicao.Context(), quem, entrada.Nome, entrada.Telefone, entrada.Senha)
	servidor.responderAcesso(resposta, http.StatusCreated, acesso, err)
}

// doProprioComputador: conexão direta, sem proxy no meio (ngrok e Nginx
// mandam X-Forwarded-For), vinda de 127.0.0.1/::1 ou da rede interna do
// Docker (172.16.0.0/12: é por ela que chega o pedido do Windows quando a API
// roda no Docker com a porta publicada só em 127.0.0.1).
func doProprioComputador(requisicao *http.Request) bool {
	if requisicao.Header.Get("X-Forwarded-For") != "" || requisicao.Header.Get("X-Real-Ip") != "" || requisicao.Header.Get("Forwarded") != "" {
		return false
	}
	ip := net.ParseIP(ipDe(requisicao))
	return ip != nil && (ip.IsLoopback() || redeDocker.Contains(ip))
}

var _, redeDocker, _ = net.ParseCIDR("172.16.0.0/12")

func (servidor *Servidor) entrar(resposta http.ResponseWriter, requisicao *http.Request) {
	var entrada struct{ Papel, Telefone, Senha string }
	if !lerJSON(resposta, requisicao, &entrada) {
		return
	}
	papel, err := conta.ParsePapel(entrada.Papel)
	if err != nil {
		responderErro(resposta, err)
		return
	}
	tel, _ := conta.NormalizarTelefone(entrada.Telefone)
	chave := string(papel) + "|" + tel + "|" + ipDe(requisicao)
	if !servidor.tentativas.pode(chave) {
		responder(resposta, http.StatusTooManyRequests, map[string]string{"erro": "muitas tentativas: espere 15 minutos e tente de novo"})
		return
	}
	acesso, err := servidor.casos.Acesso.Entrar(requisicao.Context(), papel, entrada.Telefone, entrada.Senha)
	if errors.Is(err, aplicacao.ErrLoginInvalido) {
		servidor.tentativas.falhou(chave)
	} else if err == nil {
		servidor.tentativas.limpar(chave)
	}
	servidor.responderAcesso(resposta, http.StatusOK, acesso, err)
}

// eu devolve quem é o dono do token (o app usa para conferir o login salvo).
func (servidor *Servidor) eu(resposta http.ResponseWriter, requisicao *http.Request) {
	sessao := sessaoDe(requisicao)
	responder(resposta, http.StatusOK, acessoDTO{Papel: string(sessao.Papel), ID: sessao.DonoID, Nome: sessao.Nome})
}

func ipDe(requisicao *http.Request) string {
	host, _, err := net.SplitHostPort(requisicao.RemoteAddr)
	if err != nil {
		return requisicao.RemoteAddr
	}
	return host
}

// limiteTentativas barra quem erra a senha muitas vezes seguidas.
type limiteTentativas struct {
	trava  sync.Mutex
	erros  map[string][]time.Time
	maximo int
	janela time.Duration
	agora  func() time.Time
}

func novoLimite() *limiteTentativas {
	return &limiteTentativas{erros: map[string][]time.Time{}, maximo: 10, janela: 15 * time.Minute, agora: time.Now}
}

func (limitador *limiteTentativas) recentes(chave string) []time.Time {
	limite := limitador.agora().Add(-limitador.janela)
	lista := limitador.erros[chave][:0]
	for _, instante := range limitador.erros[chave] {
		if instante.After(limite) {
			lista = append(lista, instante)
		}
	}
	if len(lista) == 0 {
		delete(limitador.erros, chave)
		return nil
	}
	limitador.erros[chave] = lista
	return lista
}

func (limitador *limiteTentativas) pode(chave string) bool {
	limitador.trava.Lock()
	defer limitador.trava.Unlock()
	return len(limitador.recentes(chave)) < limitador.maximo
}

func (limitador *limiteTentativas) falhou(chave string) {
	limitador.trava.Lock()
	defer limitador.trava.Unlock()
	if len(limitador.erros) > 100_000 { // proteção de memória
		limitador.erros = map[string][]time.Time{}
	}
	limitador.erros[chave] = append(limitador.recentes(chave), limitador.agora())
}

func (limitador *limiteTentativas) limpar(chave string) {
	limitador.trava.Lock()
	delete(limitador.erros, chave)
	limitador.trava.Unlock()
}
