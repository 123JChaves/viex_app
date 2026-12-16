package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/adaptadores/gateway"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/memoria"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/pix"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/rotas"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/seguranca"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/sistema"
	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

const telAdmin, senhaAdmin = "44911112222", "senha-do-admin"

func novoHandler(t *testing.T) http.Handler {
	t.Helper()
	casos := aplicacao.NovosCasos(aplicacao.Dependencias{
		Corridas: memoria.NovasCorridas(), Motoristas: memoria.NovosMotoristas(), Passageiros: memoria.NovosPassageiros(),
		Empresas: memoria.NovasEmpresas(), Vinculos: memoria.NovosVinculos(), Contas: memoria.NovasContas(), Senhas: seguranca.Senhas{Iteracoes: 1000},
		Tokens:     seguranca.Tokens{Segredo: []byte(strings.Repeat("k", 32)), Validade: time.Hour, ValidadeAdmin: time.Hour},
		Transacoes: &memoria.Transacoes{}, Localizador: memoria.NovoLocalizador(), Rotas: rotas.Provisoria(),
		Gateway: gateway.Simulado{}, Pix: pix.BRCode{}, Relogio: sistema.Relogio{}, IDs: sistema.IDs{},
		Regras: aplicacao.RegrasProvisorias(),
	})
	if err := casos.Acesso.GarantirAdmin(context.Background(), telAdmin, senhaAdmin); err != nil {
		t.Fatal(err)
	}
	return NovoServidor(casos).Rotas()
}

// chamar faz o pedido com o token (se houver) e devolve o status.
func chamar(t *testing.T, h http.Handler, token, metodo, url string, corpo, saida any) int {
	t.Helper()
	var buf bytes.Buffer
	if corpo != nil {
		_ = json.NewEncoder(&buf).Encode(corpo)
	}
	req := httptest.NewRequest(metodo, url, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if saida != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), saida); err != nil {
			t.Fatalf("%s %s: %v (%s)", metodo, url, err, rec.Body.String())
		}
	}
	return rec.Code
}

func cadastrar(t *testing.T, h http.Handler, papel string, corpo map[string]string) acessoDTO {
	t.Helper()
	var a acessoDTO
	if c := chamar(t, h, "", "POST", "/v1/acesso/"+papel, corpo, &a); c != 201 || a.Token == "" || a.ID == "" {
		t.Fatalf("cadastro de %s: %d %+v", papel, c, a)
	}
	return a
}

func entrar(t *testing.T, h http.Handler, papel, tel, senha string) acessoDTO {
	t.Helper()
	var a acessoDTO
	if c := chamar(t, h, "", "POST", "/v1/acesso/entrar", map[string]string{"papel": papel, "telefone": tel, "senha": senha}, &a); c != 200 {
		t.Fatalf("entrar como %s: %d", papel, c)
	}
	return a
}

func TestFluxoCompletoPelaAPI(t *testing.T) {
	h := novoHandler(t)
	pos := pontoDTO{Lat: -24.0456, Lng: -52.3787}
	adm := entrar(t, h, "admin", telAdmin, senhaAdmin).Token

	m := cadastrar(t, h, "motorista", map[string]string{"nome": "Ana", "telefone": "(44) 98888-7777", "senha": "123456", "categoria": "premium"})
	mt := m.Token
	if c := chamar(t, h, mt, "POST", "/v1/motoristas/"+m.ID+"/online", map[string]any{"online": true, "posicao": pos}, nil); c != 403 {
		t.Fatalf("motorista não aprovado deveria receber 403, recebeu %d", c)
	}
	if c := chamar(t, h, adm, "POST", "/v1/admin/motoristas/"+m.ID+"/aprovar", nil, nil); c != 200 {
		t.Fatalf("aprovar: %d", c)
	}
	chamar(t, h, mt, "POST", "/v1/motoristas/"+m.ID+"/carteira/recarga", map[string]int64{"valor": 5000}, nil)
	chamar(t, h, mt, "POST", "/v1/motoristas/"+m.ID+"/online", map[string]any{"online": true, "posicao": pos}, nil)

	p := cadastrar(t, h, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	pt := p.Token
	var cr corridaDTO
	corpo := map[string]any{"categoria": "premium", "origem": pos, "destino": pontoDTO{Lat: -24.06, Lng: -52.39}}
	if c := chamar(t, h, pt, "POST", "/v1/corridas", corpo, &cr); c != 201 || cr.OfertadaA != m.ID || cr.PassageiroID != p.ID {
		t.Fatalf("solicitar: %d %+v", c, cr)
	}
	var oferta corridaDTO
	if c := chamar(t, h, mt, "GET", "/v1/motoristas/"+m.ID+"/corrida", nil, &oferta); c != 200 || oferta.ID != cr.ID {
		t.Fatalf("oferta: %d %+v", c, oferta)
	}
	for _, acao := range []string{"aceitar", "iniciar", "finalizar"} {
		if c := chamar(t, h, mt, "POST", "/v1/corridas/"+cr.ID+"/"+acao, map[string]string{}, &cr); c != 200 {
			t.Fatalf("%s: %d", acao, c)
		}
	}
	if c := chamar(t, h, mt, "GET", "/v1/motoristas/"+m.ID+"/corrida", nil, nil); c != 204 {
		t.Fatalf("sem corrida deveria dar 204, deu %d", c)
	}

	// QR Pix: sem chave cadastrada dá conflito; com chave, sai o código
	if c := chamar(t, h, mt, "GET", "/v1/corridas/"+cr.ID+"/pix", nil, nil); c != 409 {
		t.Fatalf("pix sem chave deveria dar 409, deu %d", c)
	}
	chamar(t, h, mt, "POST", "/v1/motoristas/"+m.ID+"/pix", map[string]string{"chave": "ana@exemplo.com"}, nil)
	var pixResp map[string]string
	if c := chamar(t, h, mt, "GET", "/v1/corridas/"+cr.ID+"/pix?valor=2000", nil, &pixResp); c != 200 || !strings.Contains(pixResp["copiaECola"], "540520.00") {
		t.Fatalf("pix: %d %v", c, pixResp)
	}

	// Passageiro: cartão, recarga e corrida paga com saldo
	var cartao map[string]string
	if c := chamar(t, h, pt, "POST", "/v1/passageiros/"+p.ID+"/cartoes", map[string]string{"token": "tok_teste_1", "bandeira": "visa", "final": "4242"}, &cartao); c != 201 {
		t.Fatalf("cartão: %d", c)
	}
	if _, temToken := cartao["token"]; temToken {
		t.Fatal("a API nunca devolve o token do cartão")
	}
	var rec recargaDTO
	if c := chamar(t, h, pt, "POST", "/v1/passageiros/"+p.ID+"/recarga", map[string]any{"cartaoId": cartao["id"], "valor": 10000}, &rec); c != 200 || rec.Creditado != 9562 {
		t.Fatalf("recarga: %d %+v", c, rec)
	}
	semSaldo := cadastrar(t, h, "passageiro", map[string]string{"nome": "Caio", "telefone": "44966665555", "cpf": "13579246828", "senha": "abcdef"})
	pedido := map[string]any{"categoria": "premium", "formaPagamento": "saldo", "origem": pos, "destino": pos}
	if c := chamar(t, h, semSaldo.Token, "POST", "/v1/corridas", pedido, nil); c != 402 {
		t.Fatalf("sem saldo deveria dar 402, deu %d", c)
	}

	var metas metasDTO
	chamar(t, h, mt, "GET", "/v1/motoristas/"+m.ID+"/metas", nil, &metas)
	if metas.SaldoCreditos != 5000-cr.Taxa || metas.Pontuacao != 100 {
		t.Fatalf("metas %+v", metas)
	}
	if c := chamar(t, h, mt, "POST", "/v1/corridas/"+cr.ID+"/aceitar", nil, nil); c != 409 {
		t.Fatalf("aceitar corrida finalizada deveria dar 409, deu %d", c)
	}
	var resumo resumoDTO
	chamar(t, h, adm, "GET", "/v1/admin/resumo", nil, &resumo)
	var tarifas []struct {
		Categoria string `json:"categoria"`
		PorKm     int64  `json:"porKm"`
		TaxaBP    int64  `json:"taxaBP"`
	}
	if c := chamar(t, h, adm, "GET", "/v1/admin/tarifas", nil, &tarifas); c != 200 || len(tarifas) != 3 || tarifas[0].PorKm == 0 || tarifas[0].TaxaBP == 0 {
		t.Fatalf("tarifas do admin: %d %+v", c, tarifas)
	}
	if resumo.CorridasHoje != 1 || resumo.FaturamentoHoje != cr.Preco {
		t.Fatalf("resumo %+v", resumo)
	}
	var lista []motoristaComMetasDTO
	if chamar(t, h, adm, "GET", "/v1/admin/motoristas", nil, &lista); len(lista) != 1 || lista[0].Metas.SaldoCreditos != metas.SaldoCreditos {
		t.Fatalf("lista do admin %+v", lista)
	}
}

func TestAcessoProtegido(t *testing.T) {
	h := novoHandler(t)
	p := cadastrar(t, h, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	outro := cadastrar(t, h, "passageiro", map[string]string{"nome": "Duda", "telefone": "44955554444", "cpf": "19283746546", "senha": "abcdef"})
	m := cadastrar(t, h, "motorista", map[string]string{"nome": "Ana", "telefone": "44988887777", "senha": "123456", "categoria": "comum"})

	casos := []struct {
		nome, token, metodo, url string
		status                   int
	}{
		{"sem token", "", "GET", "/v1/passageiros/" + p.ID, 401},
		{"token falso", "abc.def.ghi", "GET", "/v1/passageiros/" + p.ID, 401},
		{"dados de outro passageiro", outro.Token, "GET", "/v1/passageiros/" + p.ID, 403},
		{"passageiro no painel admin", p.Token, "GET", "/v1/admin/resumo", 403},
		{"motorista no painel admin", m.Token, "GET", "/v1/admin/motoristas", 403},
		{"passageiro nas tarifas do admin", p.Token, "GET", "/v1/admin/tarifas", 403},
		{"passageiro como motorista", p.Token, "POST", "/v1/motoristas/" + m.ID + "/online", 403},
		{"motorista pedindo corrida", m.Token, "POST", "/v1/corridas", 403},
		{"os próprios dados", p.Token, "GET", "/v1/passageiros/" + p.ID, 200},
	}
	for _, c := range casos {
		if got := chamar(t, h, c.token, c.metodo, c.url, map[string]any{}, nil); got != c.status {
			t.Errorf("%s: esperava %d, veio %d", c.nome, c.status, got)
		}
	}

	// Telefone repetido, senha errada e login certo
	if c := chamar(t, h, "", "POST", "/v1/acesso/passageiro", map[string]string{"nome": "X", "telefone": "+55 44 97777-6666", "cpf": "56473829164", "senha": "abcdef"}, nil); c != 409 {
		t.Errorf("telefone repetido deveria dar 409, deu %d", c)
	}
	if c := chamar(t, h, "", "POST", "/v1/acesso/entrar", map[string]string{"papel": "passageiro", "telefone": "44977776666", "senha": "errada"}, nil); c != 401 {
		t.Errorf("senha errada deveria dar 401, deu %d", c)
	}
	var eu acessoDTO
	tok := entrar(t, h, "passageiro", "(44) 97777-6666", "abcdef").Token
	if c := chamar(t, h, tok, "GET", "/v1/acesso/eu", nil, &eu); c != 200 || eu.ID != p.ID || eu.Nome != "Bia" {
		t.Errorf("eu: %d %+v", c, eu)
	}
	// O mesmo telefone pode ter conta de passageiro e de motorista
	cadastrar(t, h, "motorista", map[string]string{"nome": "Bia", "telefone": "44977776666", "senha": "abcdef", "categoria": "comum"})

	// A corrida de um passageiro não aparece para outro
	var cr corridaDTO
	pos := pontoDTO{Lat: -24.0456, Lng: -52.3787}
	chamar(t, h, p.Token, "POST", "/v1/corridas", map[string]any{"categoria": "comum", "origem": pos, "destino": pos}, &cr)
	if c := chamar(t, h, outro.Token, "GET", "/v1/corridas/"+cr.ID, nil, nil); c != 403 {
		t.Errorf("corrida de outro passageiro deveria dar 403, deu %d", c)
	}
	if c := chamar(t, h, outro.Token, "POST", "/v1/corridas/"+cr.ID+"/cancelar", nil, nil); c != 403 {
		t.Errorf("cancelar corrida de outro deveria dar 403, deu %d", c)
	}
}

func TestLimiteDeTentativas(t *testing.T) {
	h := novoHandler(t)
	errado := map[string]string{"papel": "admin", "telefone": telAdmin, "senha": "chute"}
	for i := 0; i < 10; i++ {
		chamar(t, h, "", "POST", "/v1/acesso/entrar", errado, nil)
	}
	if c := chamar(t, h, "", "POST", "/v1/acesso/entrar", map[string]string{"papel": "admin", "telefone": telAdmin, "senha": senhaAdmin}, nil); c != 429 {
		t.Fatalf("depois de 10 erros deveria dar 429, deu %d", c)
	}
}

func TestErrosDeEntrada(t *testing.T) {
	h := novoHandler(t)
	p := cadastrar(t, h, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	casos := []struct {
		metodo, url string
		corpo       any
		status      int
	}{
		{"POST", "/v1/corridas", map[string]any{"categoria": "luxo"}, 400},
		{"POST", "/v1/corridas", map[string]any{"categoria": "comum", "formaPagamento": "cheque"}, 400},
		{"GET", "/v1/corridas/nao-existe", nil, 404},
		{"GET", "/v1/recarga/simular?valor=abc", nil, 400},
	}
	for _, c := range casos {
		if got := chamar(t, h, p.Token, c.metodo, c.url, c.corpo, nil); got != c.status {
			t.Errorf("%s %s: esperava %d, veio %d", c.metodo, c.url, c.status, got)
		}
	}
	for _, corpo := range []map[string]string{
		{"nome": " ", "telefone": "44911110000", "senha": "abcdef", "categoria": "comum"},
		{"nome": "Ana", "telefone": "123", "senha": "abcdef", "categoria": "comum"},
		{"nome": "Ana", "telefone": "44911110000", "senha": "123", "categoria": "comum"},
		{"nome": "Ana", "telefone": "44911110000", "senha": "abcdef", "categoria": "luxo"},
	} {
		if got := chamar(t, h, "", "POST", "/v1/acesso/motorista", corpo, nil); got != 400 {
			t.Errorf("cadastro %v: esperava 400, veio %d", corpo, got)
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/corridas", strings.NewReader("{"))
	req.Header.Set("Authorization", "Bearer "+p.Token)
	h.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("JSON quebrado deveria dar 400, deu %d", rec.Code)
	}
}

func TestCadastrarAdmin(t *testing.T) {
	h := NovoServidor(aplicacao.NovosCasos(aplicacao.Dependencias{
		Contas: memoria.NovasContas(), Passageiros: memoria.NovosPassageiros(), Senhas: seguranca.Senhas{Iteracoes: 1000},
		Tokens:     seguranca.Tokens{Segredo: []byte(strings.Repeat("k", 32)), Validade: time.Hour, ValidadeAdmin: time.Hour},
		Transacoes: &memoria.Transacoes{}, Relogio: sistema.Relogio{}, IDs: sistema.IDs{},
	})).Rotas()
	pedir := func(remoto, token string, extra map[string]string, corpo any) int {
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(corpo)
		req := httptest.NewRequest("POST", "/v1/acesso/admin", &buf)
		req.RemoteAddr = remoto
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		for k, v := range extra {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	primeiro := map[string]string{"nome": "Juliano", "telefone": "44911112222", "senha": "senha-forte"}
	for _, outro := range []string{"192.168.0.5:5000", "10.0.0.7:5000", "200.150.1.2:5000"} {
		if c := pedir(outro, "", nil, primeiro); c != 403 {
			t.Fatalf("de outro aparelho (%s) deveria dar 403, deu %d", outro, c)
		}
	}
	if c := pedir("127.0.0.1:5000", "", map[string]string{"X-Forwarded-For": "8.8.8.8"}, primeiro); c != 403 {
		t.Fatalf("pelo ngrok ou Nginx deveria dar 403, deu %d", c)
	}
	if c := pedir("172.18.0.1:5000", "", nil, primeiro); c != 201 {
		t.Fatalf("primeiro admin pelo Windows com a API no Docker: %d", c)
	}
	segundo := map[string]string{"nome": "Outro", "telefone": "44933334444", "senha": "senha-forte"}
	if c := pedir("127.0.0.1:5000", "", nil, segundo); c != 403 {
		t.Fatalf("segundo admin sem login deveria dar 403, deu %d", c)
	}
	tok := entrar(t, h, "admin", "44911112222", "senha-forte").Token
	if c := pedir("192.168.0.5:5000", tok, nil, segundo); c != 201 {
		t.Fatalf("admin logado cria outro admin: %d", c)
	}
	p := cadastrar(t, h, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	if c := pedir("127.0.0.1:5000", p.Token, nil, map[string]string{"nome": "X", "telefone": "44955556666", "senha": "abcdef"}); c != 403 {
		t.Fatalf("passageiro não cria admin: %d", c)
	}
}

func TestEntradasPerigosas(t *testing.T) {
	h := novoHandler(t)
	cadastrar(t, h, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "529.982.247-25", "senha": "abcdef"})
	casos := []struct {
		nome   string
		corpo  map[string]string
		status int
	}{
		{"CPF repetido", map[string]string{"nome": "Duda", "telefone": "44955554444", "cpf": "52998224725", "senha": "abcdef"}, 409},
		{"sem CPF", map[string]string{"nome": "Duda", "telefone": "44955554444", "senha": "abcdef"}, 400},
		{"CPF inválido", map[string]string{"nome": "Duda", "telefone": "44955554444", "cpf": "111.111.111-11", "senha": "abcdef"}, 400},
		{"nome com script", map[string]string{"nome": "<script>alert(1)</script>", "telefone": "44955554444", "cpf": "98765432100", "senha": "abcdef"}, 400},
		{"campo desconhecido", map[string]string{"nome": "Duda", "telefone": "44955554444", "cpf": "98765432100", "senha": "abcdef", "papel": "admin"}, 400},
	}
	for _, c := range casos {
		if got := chamar(t, h, "", "POST", "/v1/acesso/passageiro", c.corpo, nil); got != c.status {
			t.Errorf("%s: esperava %d, veio %d", c.nome, c.status, got)
		}
	}

	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	for k, v := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY"} {
		if rec.Header().Get(k) != v {
			t.Errorf("cabeçalho %s = %q", k, rec.Header().Get(k))
		}
	}
}

func TestEmpresasPeloPainel(t *testing.T) {
	h := novoHandler(t)
	adm := entrar(t, h, "admin", telAdmin, senhaAdmin).Token
	var e empresaDTO
	if c := chamar(t, h, adm, "POST", "/v1/admin/empresas", map[string]string{"nome": "Cooperativa Mourão", "cnpj": "11222333000181"}, &e); c != 201 || e.CNPJ != "11.222.333/0001-81" {
		t.Fatalf("cadastrar empresa: %d %+v", c, e)
	}
	if c := chamar(t, h, adm, "POST", "/v1/admin/empresas", map[string]string{"nome": "Outra", "cnpj": "11.222.333/0001-81"}, nil); c != 409 {
		t.Errorf("CNPJ repetido deveria dar 409, deu %d", c)
	}
	var f funcionarioDTO
	corpo := map[string]string{"nome": "Carla", "telefone": "44955556666", "cpf": "52998224725", "senha": "abcdef", "matricula": "A-17"}
	if c := chamar(t, h, adm, "POST", "/v1/admin/empresas/"+e.ID+"/funcionarios", corpo, &f); c != 201 || f.CPF != "***.***.***-25" || f.Matricula != "A-17" {
		t.Fatalf("cadastrar funcionário: %d %+v", c, f)
	}
	var lista []funcionarioDTO
	if c := chamar(t, h, adm, "GET", "/v1/admin/empresas/"+e.ID+"/funcionarios", nil, &lista); c != 200 || len(lista) != 1 {
		t.Fatalf("listar funcionários: %d %+v", c, lista)
	}
	// Passageiro comum não mexe em empresas.
	p := cadastrar(t, h, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	if c := chamar(t, h, p.Token, "GET", "/v1/admin/empresas", nil, nil); c != 403 {
		t.Errorf("passageiro em /admin/empresas deveria dar 403, deu %d", c)
	}
	// Ligar de novo a mesma pessoa dá conflito; desligar encerra o vínculo.
	if c := chamar(t, h, adm, "POST", "/v1/admin/empresas/"+e.ID+"/funcionarios/vincular", map[string]string{"cpf": "529.982.247-25"}, nil); c != 409 {
		t.Errorf("já ligado deveria dar 409, deu %d", c)
	}
	var eu passageiroDTO
	tok := entrar(t, h, "passageiro", "44955556666", "abcdef").Token
	if c := chamar(t, h, tok, "GET", "/v1/passageiros/"+f.ID, nil, &eu); c != 200 || eu.Papel != "funcionario" || eu.Empresa != "Cooperativa Mourão" {
		t.Fatalf("funcionário: %d %+v", c, eu)
	}
	if c := chamar(t, h, adm, "POST", "/v1/admin/vinculos/"+f.VinculoID+"/encerrar", nil, nil); c != 204 {
		t.Fatalf("desligar: %d", c)
	}
	var depois passageiroDTO
	if c := chamar(t, h, tok, "GET", "/v1/passageiros/"+f.ID, nil, &depois); c != 200 || depois.Papel != "particular" || depois.Empresa != "" {
		t.Fatalf("depois de desligado: %d %+v", c, depois)
	}
}

func TestRelatorioDeEmpresasPeloPainel(t *testing.T) {
	h := novoHandler(t)
	adm := entrar(t, h, "admin", telAdmin, senhaAdmin).Token
	var e empresaDTO
	chamar(t, h, adm, "POST", "/v1/admin/empresas", map[string]string{"nome": "Cooperativa Mourão", "cnpj": "11222333000181"}, &e)
	var f funcionarioDTO
	chamar(t, h, adm, "POST", "/v1/admin/empresas/"+e.ID+"/funcionarios",
		map[string]string{"nome": "Carla", "telefone": "44955556666", "cpf": "52998224725", "senha": "abcdef"}, &f)
	tok := entrar(t, h, "passageiro", "44955556666", "abcdef").Token
	pedido := map[string]any{
		"categoria": "comum", "formaPagamento": "faturada",
		"origem": map[string]float64{"lat": -24.0456, "lng": -52.3787}, "destino": map[string]float64{"lat": -24.06, "lng": -52.39},
		"enderecoOrigem": "Rua Harrison José Borges, 50", "enderecoDestino": "UTFPR",
	}
	var cr corridaDTO
	if c := chamar(t, h, tok, "POST", "/v1/corridas", pedido, &cr); c != 201 || cr.EnderecoOrigem != "Rua Harrison José Borges, 50" {
		t.Fatalf("solicitar: %d %+v", c, cr)
	}
	pedido["enderecoDestino"] = "<script>"
	if c := chamar(t, h, tok, "POST", "/v1/corridas", pedido, nil); c != 400 {
		t.Errorf("endereço com script deveria dar 400, deu %d", c)
	}

	var resumo struct {
		Periodo  periodoDTO         `json:"periodo"`
		Empresas []resumoEmpresaDTO `json:"empresas"`
	}
	if c := chamar(t, h, adm, "GET", "/v1/admin/empresas/corridas", nil, &resumo); c != 200 || len(resumo.Empresas) != 1 || resumo.Empresas[0].Corridas != 1 {
		t.Fatalf("resumo: %d %+v", c, resumo)
	}
	var rel relatorioEmpresaDTO
	url := "/v1/admin/empresas/" + e.ID + "/corridas?funcionario=" + f.ID
	if c := chamar(t, h, adm, "GET", url, nil, &rel); c != 200 || len(rel.Corridas) != 1 || rel.Corridas[0].Funcionario != "Carla" || rel.Corridas[0].EnderecoDestino != "UTFPR" {
		t.Fatalf("relatório: %d %+v", c, rel)
	}
	if c := chamar(t, h, adm, "GET", "/v1/admin/empresas/"+e.ID+"/corridas?de=2020-01-01&ate=2020-01-31", nil, &rel); c != 200 || len(rel.Corridas) != 0 || rel.Periodo.Ate != "2020-01-31" {
		t.Fatalf("período antigo: %d %+v", c, rel)
	}
	for _, q := range []string{"?de=ontem", "?de=2020-01-01&ate=2022-01-01", "?de=2020-02-01&ate=2020-01-01"} {
		if c := chamar(t, h, adm, "GET", "/v1/admin/empresas/corridas"+q, nil, nil); c != 400 {
			t.Errorf("%s deveria dar 400, deu %d", q, c)
		}
	}
	if c := chamar(t, h, tok, "GET", "/v1/admin/empresas/corridas", nil, nil); c != 403 {
		t.Errorf("passageiro no relatório deveria dar 403, deu %d", c)
	}
	if c := chamar(t, h, adm, "GET", "/v1/admin/empresas/nao-existe/corridas", nil, nil); c != 404 {
		t.Errorf("empresa que não existe deveria dar 404, deu %d", c)
	}
}
