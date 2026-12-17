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

	"github.com/123JChaves/viex_app/backend/internal/adaptadores/exemplo"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/gateway"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/mapas"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/memoria"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/pix"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/rotas"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/seguranca"
	"github.com/123JChaves/viex_app/backend/internal/adaptadores/sistema"
	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
)

const telAdmin, senhaAdmin = "44911112222", "senha-do-admin"

const segredoWebhook = "segredo-do-webhook-de-teste"

func novoHandler(teste *testing.T) http.Handler {
	teste.Helper()
	casos := aplicacao.NovosCasos(aplicacao.Dependencias{
		Corridas: memoria.NovasCorridas(), Motoristas: memoria.NovosMotoristas(), Passageiros: memoria.NovosPassageiros(),
		Empresas: memoria.NovasEmpresas(), Vinculos: memoria.NovosVinculos(), Contas: memoria.NovasContas(), Tarifas: memoria.NovasTarifas(), Senhas: seguranca.Senhas{Iteracoes: 1000},
		Tokens:     seguranca.Tokens{Segredo: []byte(strings.Repeat("k", 32)), Validade: time.Hour, ValidadeAdmin: time.Hour},
		Transacoes: &memoria.Transacoes{}, Localizador: memoria.NovoLocalizador(), Rotas: rotas.Provisoria(),
		Pagamentos: gateway.NovoSimulado(segredoWebhook), Financeiro: memoria.NovoFinanceiro(), Eventos: memoria.NovosEventos(), Pix: pix.BRCode{}, Relogio: sistema.Relogio{}, IDs: sistema.IDs{}, Enderecos: mapas.Demonstracao{}, Arquivos: memoria.NovosArquivos(),
		Regras: aplicacao.RegrasProvisorias(),
	})
	if err := casos.Acesso.GarantirAdmin(context.Background(), telAdmin, senhaAdmin); err != nil {
		teste.Fatal(err)
	}
	return NovoServidor(casos).Rotas()
}

// chamar faz o pedido com o token (se houver) e devolve o status.
func chamar(teste *testing.T, api http.Handler, token, metodo, url string, corpo, saida any) int {
	teste.Helper()
	var buf bytes.Buffer
	if corpo != nil {
		_ = json.NewEncoder(&buf).Encode(corpo)
	}
	req := httptest.NewRequest(metodo, url, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if saida != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), saida); err != nil {
			teste.Fatalf("%s %s: %v (%s)", metodo, url, err, rec.Body.String())
		}
	}
	return rec.Code
}

func cadastrar(teste *testing.T, api http.Handler, papel string, corpo map[string]string) acessoDTO {
	teste.Helper()
	var acesso acessoDTO
	if codigo := chamar(teste, api, "", "POST", "/v1/acesso/"+papel, corpo, &acesso); codigo != 201 || acesso.Token == "" || acesso.ID == "" {
		teste.Fatalf("cadastro de %s: %d %+v", papel, codigo, acesso)
	}
	return acesso
}

func entrar(teste *testing.T, api http.Handler, papel, tel, senha string) acessoDTO {
	teste.Helper()
	var acesso acessoDTO
	if codigo := chamar(teste, api, "", "POST", "/v1/acesso/entrar", map[string]string{"papel": papel, "telefone": tel, "senha": senha}, &acesso); codigo != 200 {
		teste.Fatalf("entrar como %s: %d", papel, codigo)
	}
	return acesso
}

// enviarArquivo manda bytes crus (a foto) e devolve o status.
func enviarArquivo(api http.Handler, token, url string, dados []byte) int {
	req := httptest.NewRequest("PUT", url, bytes.NewReader(dados))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	return rec.Code
}

// completarCadastroPelaAPI faz o caminho do app do motorista: aprovar antes
// falha, os dados e as fotos entram, e o admin consegue ver as fotos.
func completarCadastroPelaAPI(teste *testing.T, api http.Handler, adm, token, id string) {
	teste.Helper()
	base := "/v1/motoristas/" + id
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/motoristas/"+id+"/aprovar", nil, nil); codigo != 409 {
		teste.Fatalf("aprovar sem cadastro deveria dar 409, deu %d", codigo)
	}
	dados := exemplo.Dados(7, time.Now())
	corpo := map[string]any{
		"cpf": dados.CPF, "placa": dados.Placa, "marca": dados.Marca, "modelo": dados.Modelo, "cor": dados.Cor, "ano": dados.Ano,
		"cnhNumero": dados.CNHNumero, "cnhCategoria": dados.CNHCategoria, "cnhValidade": dados.CNHValidade.Format("02/01/2006"), "cnhEar": true,
	}
	var motorista motoristaDTO
	if codigo := chamar(teste, api, token, "PUT", base+"/cadastro", corpo, &motorista); codigo != 200 || motorista.Cadastro.CPF != dados.CPF || len(motorista.Pendencias) != 2 {
		teste.Fatalf("cadastro: %d %+v", codigo, motorista)
	}
	if codigo := enviarArquivo(api, token, base+"/documentos/cnh", []byte("isto não é imagem")); codigo != 415 {
		teste.Fatalf("texto no lugar da foto deveria dar 415, deu %d", codigo)
	}
	if codigo := enviarArquivo(api, adm, base+"/documentos/cnh", exemplo.Foto("cnh")); codigo != 403 {
		teste.Fatalf("admin não envia foto pelo motorista: %d", codigo)
	}
	for _, foto := range []string{"cnh", "crlv"} {
		if codigo := enviarArquivo(api, token, base+"/documentos/"+foto, exemplo.Foto("cnh")); codigo != 200 {
			teste.Fatalf("foto %s: %d", foto, codigo)
		}
	}
	req := httptest.NewRequest("GET", "/v1/admin/motoristas/"+id+"/documentos/crlv", nil)
	req.Header.Set("Authorization", "Bearer "+adm)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || rec.Body.Len() == 0 {
		teste.Fatalf("admin vendo a foto: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if codigo := enviarArquivo(api, token, base+"/documentos/perfil", exemplo.Foto("cnh")); codigo != 200 {
		teste.Fatalf("foto do perfil: %d", codigo)
	}
	perfil := httptest.NewRequest("GET", base+"/foto-perfil", nil)
	perfil.Header.Set("Authorization", "Bearer "+token)
	recPerfil := httptest.NewRecorder()
	api.ServeHTTP(recPerfil, perfil)
	if recPerfil.Code != 200 || recPerfil.Header().Get("Content-Type") != "image/png" {
		teste.Fatalf("motorista vendo a própria foto: %d", recPerfil.Code)
	}
	if codigo := chamar(teste, api, token, "GET", "/v1/admin/motoristas/"+id+"/documentos/crlv", nil, nil); codigo != 403 {
		teste.Fatalf("motorista não usa a rota do admin: %d", codigo)
	}
}

func TestFluxoCompletoPelaAPI(teste *testing.T) {
	api := novoHandler(teste)
	pos := pontoDTO{Lat: -24.0456, Lng: -52.3787}
	adm := entrar(teste, api, "admin", telAdmin, senhaAdmin).Token

	acessoMotorista := cadastrar(teste, api, "motorista", map[string]string{"nome": "Ana", "telefone": "(44) 98888-7777", "senha": "123456", "categoria": "premium"})
	tokenMotorista := acessoMotorista.Token
	if codigo := chamar(teste, api, tokenMotorista, "POST", "/v1/motoristas/"+acessoMotorista.ID+"/online", map[string]any{"online": true, "posicao": pos}, nil); codigo != 403 {
		teste.Fatalf("motorista não aprovado deveria receber 403, recebeu %d", codigo)
	}
	completarCadastroPelaAPI(teste, api, adm, tokenMotorista, acessoMotorista.ID)
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/motoristas/"+acessoMotorista.ID+"/aprovar", nil, nil); codigo != 200 {
		teste.Fatalf("aprovar: %d", codigo)
	}
	chamar(teste, api, tokenMotorista, "POST", "/v1/motoristas/"+acessoMotorista.ID+"/carteira/recarga", map[string]int64{"valor": 5000}, nil)
	chamar(teste, api, tokenMotorista, "POST", "/v1/motoristas/"+acessoMotorista.ID+"/online", map[string]any{"online": true, "posicao": pos}, nil)

	acessoPassageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	tokenPassageiro := acessoPassageiro.Token
	var corrida corridaDTO
	corpo := map[string]any{"categoria": "premium", "origem": pos, "destino": pontoDTO{Lat: -24.06, Lng: -52.39}}
	if codigo := chamar(teste, api, tokenPassageiro, "POST", "/v1/corridas", corpo, &corrida); codigo != 201 || corrida.OfertadaA != acessoMotorista.ID || corrida.PassageiroID != acessoPassageiro.ID {
		teste.Fatalf("solicitar: %d %+v", codigo, corrida)
	}
	var oferta corridaDTO
	if codigo := chamar(teste, api, tokenMotorista, "GET", "/v1/motoristas/"+acessoMotorista.ID+"/corrida", nil, &oferta); codigo != 200 || oferta.ID != corrida.ID {
		teste.Fatalf("oferta: %d %+v", codigo, oferta)
	}
	posicaoDoMotorista := "/v1/corridas/" + corrida.ID + "/motorista/posicao"
	if codigo := chamar(teste, api, tokenPassageiro, "GET", posicaoDoMotorista, nil, nil); codigo != 204 {
		teste.Fatalf("antes do aceite não mostra o motorista: %d", codigo)
	}
	for _, acao := range []string{"aceitar", "iniciar", "finalizar"} {
		if codigo := chamar(teste, api, tokenMotorista, "POST", "/v1/corridas/"+corrida.ID+"/"+acao, map[string]string{}, &corrida); codigo != 200 {
			teste.Fatalf("%s: %d", acao, codigo)
		}
		if acao == "aceitar" {
			chamar(teste, api, tokenMotorista, "POST", "/v1/motoristas/"+acessoMotorista.ID+"/localizacao", pontoDTO{Lat: -24.05, Lng: -52.38}, nil)
			var ponto pontoDTO
			if codigo := chamar(teste, api, tokenPassageiro, "GET", posicaoDoMotorista, nil, &ponto); codigo != 200 || ponto.Lat != -24.05 {
				teste.Fatalf("passageiro deveria ver o motorista a caminho: %d %+v", codigo, ponto)
			}
			if codigo := chamar(teste, api, tokenMotorista, "GET", posicaoDoMotorista, nil, nil); codigo != 403 {
				teste.Fatalf("rota é do passageiro: %d", codigo)
			}
		}
	}
	if codigo := chamar(teste, api, tokenPassageiro, "GET", posicaoDoMotorista, nil, nil); codigo != 204 {
		teste.Fatalf("depois do fim não mostra mais: %d", codigo)
	}
	if codigo := chamar(teste, api, tokenMotorista, "GET", "/v1/motoristas/"+acessoMotorista.ID+"/corrida", nil, nil); codigo != 204 {
		teste.Fatalf("sem corrida deveria dar 204, deu %d", codigo)
	}

	// Depois do fim, o passageiro pode avisar que paga em dinheiro.
	if codigo := chamar(teste, api, tokenMotorista, "POST", "/v1/corridas/"+corrida.ID+"/pagar-em-dinheiro", nil, nil); codigo != 403 {
		teste.Fatalf("só o passageiro troca a forma: %d", codigo)
	}
	var emDinheiro corridaDTO
	if codigo := chamar(teste, api, tokenPassageiro, "POST", "/v1/corridas/"+corrida.ID+"/pagar-em-dinheiro", nil, &emDinheiro); codigo != 200 || emDinheiro.FormaPagamento != "dinheiro" {
		teste.Fatalf("pagar em dinheiro: %d %+v", codigo, emDinheiro)
	}

	// QR Pix: sem chave cadastrada dá conflito; com chave, sai o código
	if codigo := chamar(teste, api, tokenMotorista, "GET", "/v1/corridas/"+corrida.ID+"/pix", nil, nil); codigo != 409 {
		teste.Fatalf("pix sem chave deveria dar 409, deu %d", codigo)
	}
	chamar(teste, api, tokenMotorista, "POST", "/v1/motoristas/"+acessoMotorista.ID+"/pix", map[string]string{"chave": "ana@exemplo.com"}, nil)
	var pixResp map[string]string
	if codigo := chamar(teste, api, tokenMotorista, "GET", "/v1/corridas/"+corrida.ID+"/pix?valor=2000", nil, &pixResp); codigo != 200 || !strings.Contains(pixResp["copiaECola"], "540520.00") {
		teste.Fatalf("pix: %d %v", codigo, pixResp)
	}

	// Passageiro: cartão, recarga e corrida paga com saldo
	var cartao map[string]string
	if codigo := chamar(teste, api, tokenPassageiro, "POST", "/v1/passageiros/"+acessoPassageiro.ID+"/cartoes", map[string]string{"token": "tok_teste_1", "bandeira": "visa", "final": "4242"}, &cartao); codigo != 201 {
		teste.Fatalf("cartão: %d", codigo)
	}
	if _, temToken := cartao["token"]; temToken {
		teste.Fatal("a API nunca devolve o token do cartão")
	}
	var rec recargaDTO
	if codigo := chamar(teste, api, tokenPassageiro, "POST", "/v1/passageiros/"+acessoPassageiro.ID+"/recarga", map[string]any{"cartaoId": cartao["id"], "valor": 10000}, &rec); codigo != 200 || rec.Creditado != 9562 {
		teste.Fatalf("recarga: %d %+v", codigo, rec)
	}
	semSaldo := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Caio", "telefone": "44966665555", "cpf": "13579246828", "senha": "abcdef"})
	pedido := map[string]any{"categoria": "premium", "formaPagamento": "saldo", "origem": pos, "destino": pos}
	if codigo := chamar(teste, api, semSaldo.Token, "POST", "/v1/corridas", pedido, nil); codigo != 402 {
		teste.Fatalf("sem saldo deveria dar 402, deu %d", codigo)
	}

	var metas metasDTO
	chamar(teste, api, tokenMotorista, "GET", "/v1/motoristas/"+acessoMotorista.ID+"/metas", nil, &metas)
	if metas.SaldoCreditos != 5000-corrida.Taxa || metas.Pontuacao != 100 {
		teste.Fatalf("metas %+v", metas)
	}
	if codigo := chamar(teste, api, tokenMotorista, "POST", "/v1/corridas/"+corrida.ID+"/aceitar", nil, nil); codigo != 409 {
		teste.Fatalf("aceitar corrida finalizada deveria dar 409, deu %d", codigo)
	}
	var resumo resumoDTO
	chamar(teste, api, adm, "GET", "/v1/admin/resumo", nil, &resumo)
	var tarifas []struct {
		Chave  string `json:"chave"`
		PorKm  int64  `json:"porKm"`
		TaxaBP int64  `json:"taxaBP"`
	}
	if codigo := chamar(teste, api, adm, "GET", "/v1/admin/tarifas", nil, &tarifas); codigo != 200 || len(tarifas) != 4 || tarifas[3].Chave != "empresas" || tarifas[0].PorKm == 0 || tarifas[0].TaxaBP == 0 {
		teste.Fatalf("tarifas do admin: %d %+v", codigo, tarifas)
	}
	if resumo.CorridasHoje != 1 || resumo.FaturamentoHoje != corrida.Preco {
		teste.Fatalf("resumo %+v", resumo)
	}
	var lista []motoristaComMetasDTO
	if chamar(teste, api, adm, "GET", "/v1/admin/motoristas", nil, &lista); len(lista) != 1 || lista[0].Metas.SaldoCreditos != metas.SaldoCreditos {
		teste.Fatalf("lista do admin %+v", lista)
	}
}

func TestAcessoProtegido(teste *testing.T) {
	api := novoHandler(teste)
	acessoPassageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	outro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Duda", "telefone": "44955554444", "cpf": "19283746546", "senha": "abcdef"})
	acessoMotorista := cadastrar(teste, api, "motorista", map[string]string{"nome": "Ana", "telefone": "44988887777", "senha": "123456", "categoria": "comum"})

	casos := []struct {
		nome, token, metodo, url string
		status                   int
	}{
		{"sem token", "", "GET", "/v1/passageiros/" + acessoPassageiro.ID, 401},
		{"token falso", "abc.def.ghi", "GET", "/v1/passageiros/" + acessoPassageiro.ID, 401},
		{"dados de outro passageiro", outro.Token, "GET", "/v1/passageiros/" + acessoPassageiro.ID, 403},
		{"passageiro no painel admin", acessoPassageiro.Token, "GET", "/v1/admin/resumo", 403},
		{"motorista no painel admin", acessoMotorista.Token, "GET", "/v1/admin/motoristas", 403},
		{"passageiro nas tarifas do admin", acessoPassageiro.Token, "GET", "/v1/admin/tarifas", 403},
		{"passageiro como motorista", acessoPassageiro.Token, "POST", "/v1/motoristas/" + acessoMotorista.ID + "/online", 403},
		{"motorista pedindo corrida", acessoMotorista.Token, "POST", "/v1/corridas", 403},
		{"os próprios dados", acessoPassageiro.Token, "GET", "/v1/passageiros/" + acessoPassageiro.ID, 200},
	}
	for _, caso := range casos {
		if got := chamar(teste, api, caso.token, caso.metodo, caso.url, map[string]any{}, nil); got != caso.status {
			teste.Errorf("%s: esperava %d, veio %d", caso.nome, caso.status, got)
		}
	}

	// Telefone repetido, senha errada e login certo
	if codigo := chamar(teste, api, "", "POST", "/v1/acesso/passageiro", map[string]string{"nome": "X", "telefone": "+55 44 97777-6666", "cpf": "56473829164", "senha": "abcdef"}, nil); codigo != 409 {
		teste.Errorf("telefone repetido deveria dar 409, deu %d", codigo)
	}
	if codigo := chamar(teste, api, "", "POST", "/v1/acesso/entrar", map[string]string{"papel": "passageiro", "telefone": "44977776666", "senha": "errada"}, nil); codigo != 401 {
		teste.Errorf("senha errada deveria dar 401, deu %d", codigo)
	}
	var eu acessoDTO
	tok := entrar(teste, api, "passageiro", "(44) 97777-6666", "abcdef").Token
	if codigo := chamar(teste, api, tok, "GET", "/v1/acesso/eu", nil, &eu); codigo != 200 || eu.ID != acessoPassageiro.ID || eu.Nome != "Bia" {
		teste.Errorf("eu: %d %+v", codigo, eu)
	}
	// O mesmo telefone pode ter conta de passageiro e de motorista
	cadastrar(teste, api, "motorista", map[string]string{"nome": "Bia", "telefone": "44977776666", "senha": "abcdef", "categoria": "comum"})

	// A corrida de um passageiro não aparece para outro
	var corrida corridaDTO
	pos := pontoDTO{Lat: -24.0456, Lng: -52.3787}
	chamar(teste, api, acessoPassageiro.Token, "POST", "/v1/corridas", map[string]any{"categoria": "comum", "origem": pos, "destino": pos}, &corrida)
	if codigo := chamar(teste, api, outro.Token, "GET", "/v1/corridas/"+corrida.ID, nil, nil); codigo != 403 {
		teste.Errorf("corrida de outro passageiro deveria dar 403, deu %d", codigo)
	}
	if codigo := chamar(teste, api, outro.Token, "POST", "/v1/corridas/"+corrida.ID+"/cancelar", nil, nil); codigo != 403 {
		teste.Errorf("cancelar corrida de outro deveria dar 403, deu %d", codigo)
	}
}

func TestLimiteDeTentativas(teste *testing.T) {
	api := novoHandler(teste)
	errado := map[string]string{"papel": "admin", "telefone": telAdmin, "senha": "chute"}
	for indice := 0; indice < 10; indice++ {
		chamar(teste, api, "", "POST", "/v1/acesso/entrar", errado, nil)
	}
	if codigo := chamar(teste, api, "", "POST", "/v1/acesso/entrar", map[string]string{"papel": "admin", "telefone": telAdmin, "senha": senhaAdmin}, nil); codigo != 429 {
		teste.Fatalf("depois de 10 erros deveria dar 429, deu %d", codigo)
	}
}

func TestErrosDeEntrada(teste *testing.T) {
	api := novoHandler(teste)
	acessoPassageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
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
	for _, caso := range casos {
		if got := chamar(teste, api, acessoPassageiro.Token, caso.metodo, caso.url, caso.corpo, nil); got != caso.status {
			teste.Errorf("%s %s: esperava %d, veio %d", caso.metodo, caso.url, caso.status, got)
		}
	}
	for _, corpo := range []map[string]string{
		{"nome": " ", "telefone": "44911110000", "senha": "abcdef", "categoria": "comum"},
		{"nome": "Ana", "telefone": "123", "senha": "abcdef", "categoria": "comum"},
		{"nome": "Ana", "telefone": "44911110000", "senha": "123", "categoria": "comum"},
		{"nome": "Ana", "telefone": "44911110000", "senha": "abcdef", "categoria": "luxo"},
	} {
		if got := chamar(teste, api, "", "POST", "/v1/acesso/motorista", corpo, nil); got != 400 {
			teste.Errorf("cadastro %v: esperava 400, veio %d", corpo, got)
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/corridas", strings.NewReader("{"))
	req.Header.Set("Authorization", "Bearer "+acessoPassageiro.Token)
	api.ServeHTTP(rec, req)
	if rec.Code != 400 {
		teste.Errorf("JSON quebrado deveria dar 400, deu %d", rec.Code)
	}
}

func TestCadastrarAdmin(teste *testing.T) {
	api := NovoServidor(aplicacao.NovosCasos(aplicacao.Dependencias{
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
		for chave, valor := range extra {
			req.Header.Set(chave, valor)
		}
		rec := httptest.NewRecorder()
		api.ServeHTTP(rec, req)
		return rec.Code
	}
	primeiro := map[string]string{"nome": "Juliano", "telefone": "44911112222", "senha": "senha-forte"}
	for _, outro := range []string{"192.168.0.5:5000", "10.0.0.7:5000", "200.150.1.2:5000"} {
		if codigo := pedir(outro, "", nil, primeiro); codigo != 403 {
			teste.Fatalf("de outro aparelho (%s) deveria dar 403, deu %d", outro, codigo)
		}
	}
	if codigo := pedir("127.0.0.1:5000", "", map[string]string{"X-Forwarded-For": "8.8.8.8"}, primeiro); codigo != 403 {
		teste.Fatalf("pelo ngrok ou Nginx deveria dar 403, deu %d", codigo)
	}
	if codigo := pedir("172.18.0.1:5000", "", nil, primeiro); codigo != 201 {
		teste.Fatalf("primeiro admin pelo Windows com a API no Docker: %d", codigo)
	}
	segundo := map[string]string{"nome": "Outro", "telefone": "44933334444", "senha": "senha-forte"}
	if codigo := pedir("127.0.0.1:5000", "", nil, segundo); codigo != 403 {
		teste.Fatalf("segundo admin sem login deveria dar 403, deu %d", codigo)
	}
	tok := entrar(teste, api, "admin", "44911112222", "senha-forte").Token
	if codigo := pedir("192.168.0.5:5000", tok, nil, segundo); codigo != 201 {
		teste.Fatalf("admin logado cria outro admin: %d", codigo)
	}
	acessoPassageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	if codigo := pedir("127.0.0.1:5000", acessoPassageiro.Token, nil, map[string]string{"nome": "X", "telefone": "44955556666", "senha": "abcdef"}); codigo != 403 {
		teste.Fatalf("passageiro não cria admin: %d", codigo)
	}
}

func TestEntradasPerigosas(teste *testing.T) {
	api := novoHandler(teste)
	cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "529.982.247-25", "senha": "abcdef"})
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
	for _, caso := range casos {
		if got := chamar(teste, api, "", "POST", "/v1/acesso/passageiro", caso.corpo, nil); got != caso.status {
			teste.Errorf("%s: esperava %d, veio %d", caso.nome, caso.status, got)
		}
	}

	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	for chave, valor := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY"} {
		if rec.Header().Get(chave) != valor {
			teste.Errorf("cabeçalho %s = %q", chave, rec.Header().Get(chave))
		}
	}
}

func TestEmpresasPeloPainel(teste *testing.T) {
	api := novoHandler(teste)
	adm := entrar(teste, api, "admin", telAdmin, senhaAdmin).Token
	var empresa empresaDTO
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/empresas", map[string]string{"nome": "Cooperativa Mourão", "cnpj": "11222333000181"}, &empresa); codigo != 201 || empresa.CNPJ != "11.222.333/0001-81" {
		teste.Fatalf("cadastrar empresa: %d %+v", codigo, empresa)
	}
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/empresas", map[string]string{"nome": "Outra", "cnpj": "11.222.333/0001-81"}, nil); codigo != 409 {
		teste.Errorf("CNPJ repetido deveria dar 409, deu %d", codigo)
	}
	var funcionario funcionarioDTO
	corpo := map[string]string{"nome": "Carla", "telefone": "44955556666", "cpf": "52998224725", "senha": "abcdef", "matricula": "A-17"}
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/empresas/"+empresa.ID+"/funcionarios", corpo, &funcionario); codigo != 201 || funcionario.CPF != "***.***.***-25" || funcionario.Matricula != "A-17" {
		teste.Fatalf("cadastrar funcionário: %d %+v", codigo, funcionario)
	}
	var lista []funcionarioDTO
	if codigo := chamar(teste, api, adm, "GET", "/v1/admin/empresas/"+empresa.ID+"/funcionarios", nil, &lista); codigo != 200 || len(lista) != 1 {
		teste.Fatalf("listar funcionários: %d %+v", codigo, lista)
	}
	// Passageiro comum não mexe em empresas.
	acessoPassageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	if codigo := chamar(teste, api, acessoPassageiro.Token, "GET", "/v1/admin/empresas", nil, nil); codigo != 403 {
		teste.Errorf("passageiro em /admin/empresas deveria dar 403, deu %d", codigo)
	}
	// Ligar de novo a mesma pessoa dá conflito; desligar encerra o vínculo.
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/empresas/"+empresa.ID+"/funcionarios/vincular", map[string]string{"cpf": "529.982.247-25"}, nil); codigo != 409 {
		teste.Errorf("já ligado deveria dar 409, deu %d", codigo)
	}
	var eu passageiroDTO
	tok := entrar(teste, api, "passageiro", "44955556666", "abcdef").Token
	if codigo := chamar(teste, api, tok, "GET", "/v1/passageiros/"+funcionario.ID, nil, &eu); codigo != 200 || eu.Papel != "funcionario" || eu.Empresa != "Cooperativa Mourão" {
		teste.Fatalf("funcionário: %d %+v", codigo, eu)
	}
	if codigo := chamar(teste, api, adm, "POST", "/v1/admin/vinculos/"+funcionario.VinculoID+"/encerrar", nil, nil); codigo != 204 {
		teste.Fatalf("desligar: %d", codigo)
	}
	var depois passageiroDTO
	if codigo := chamar(teste, api, tok, "GET", "/v1/passageiros/"+funcionario.ID, nil, &depois); codigo != 200 || depois.Papel != "particular" || depois.Empresa != "" {
		teste.Fatalf("depois de desligado: %d %+v", codigo, depois)
	}
}

func TestRelatorioDeEmpresasPeloPainel(teste *testing.T) {
	api := novoHandler(teste)
	adm := entrar(teste, api, "admin", telAdmin, senhaAdmin).Token
	var empresa empresaDTO
	chamar(teste, api, adm, "POST", "/v1/admin/empresas", map[string]string{"nome": "Cooperativa Mourão", "cnpj": "11222333000181"}, &empresa)
	var funcionario funcionarioDTO
	chamar(teste, api, adm, "POST", "/v1/admin/empresas/"+empresa.ID+"/funcionarios",
		map[string]string{"nome": "Carla", "telefone": "44955556666", "cpf": "52998224725", "senha": "abcdef"}, &funcionario)
	tok := entrar(teste, api, "passageiro", "44955556666", "abcdef").Token
	pedido := map[string]any{
		"categoria": "comum", "formaPagamento": "faturada",
		"origem": map[string]float64{"lat": -24.0456, "lng": -52.3787}, "destino": map[string]float64{"lat": -24.06, "lng": -52.39},
		"enderecoOrigem": "Rua Harrison José Borges, 50", "enderecoDestino": "UTFPR",
	}
	var corrida corridaDTO
	if codigo := chamar(teste, api, tok, "POST", "/v1/corridas", pedido, &corrida); codigo != 201 || corrida.EnderecoOrigem != "Rua Harrison José Borges, 50" {
		teste.Fatalf("solicitar: %d %+v", codigo, corrida)
	}
	pedido["enderecoDestino"] = "<script>"
	if codigo := chamar(teste, api, tok, "POST", "/v1/corridas", pedido, nil); codigo != 400 {
		teste.Errorf("endereço com script deveria dar 400, deu %d", codigo)
	}

	var resumo struct {
		Periodo  periodoDTO         `json:"periodo"`
		Empresas []resumoEmpresaDTO `json:"empresas"`
	}
	if codigo := chamar(teste, api, adm, "GET", "/v1/admin/empresas/corridas", nil, &resumo); codigo != 200 || len(resumo.Empresas) != 1 || resumo.Empresas[0].Corridas != 1 {
		teste.Fatalf("resumo: %d %+v", codigo, resumo)
	}
	var rel relatorioEmpresaDTO
	url := "/v1/admin/empresas/" + empresa.ID + "/corridas?funcionario=" + funcionario.ID
	if codigo := chamar(teste, api, adm, "GET", url, nil, &rel); codigo != 200 || len(rel.Corridas) != 1 || rel.Corridas[0].Funcionario != "Carla" || rel.Corridas[0].EnderecoDestino != "UTFPR" {
		teste.Fatalf("relatório: %d %+v", codigo, rel)
	}
	if codigo := chamar(teste, api, adm, "GET", "/v1/admin/empresas/"+empresa.ID+"/corridas?de=2020-01-01&ate=2020-01-31", nil, &rel); codigo != 200 || len(rel.Corridas) != 0 || rel.Periodo.Ate != "2020-01-31" {
		teste.Fatalf("período antigo: %d %+v", codigo, rel)
	}
	for _, consulta := range []string{"?de=ontem", "?de=2020-01-01&ate=2022-01-01", "?de=2020-02-01&ate=2020-01-01"} {
		if codigo := chamar(teste, api, adm, "GET", "/v1/admin/empresas/corridas"+consulta, nil, nil); codigo != 400 {
			teste.Errorf("%s deveria dar 400, deu %d", consulta, codigo)
		}
	}
	if codigo := chamar(teste, api, tok, "GET", "/v1/admin/empresas/corridas", nil, nil); codigo != 403 {
		teste.Errorf("passageiro no relatório deveria dar 403, deu %d", codigo)
	}
	if codigo := chamar(teste, api, adm, "GET", "/v1/admin/empresas/nao-existe/corridas", nil, nil); codigo != 404 {
		teste.Errorf("empresa que não existe deveria dar 404, deu %d", codigo)
	}
}

func TestTarifasPeloPainel(teste *testing.T) {
	api := novoHandler(teste)
	adm := entrar(teste, api, "admin", telAdmin, senhaAdmin).Token
	faixas := map[string]any{"modo": "faixas", "faixas": []map[string]int64{
		{"ateMetros": 9000, "preco": 1500}, {"ateMetros": 15000, "preco": 2500}, {"ateMetros": 0, "preco": 4000},
	}}
	var gravada tarifaDTO
	if codigo := chamar(teste, api, adm, "PUT", "/v1/admin/tarifas/comum", faixas, &gravada); codigo != 200 || gravada.Modo != "faixas" || len(gravada.Faixas) != 3 || gravada.Provisoria {
		teste.Fatalf("gravar faixas: %d %+v", codigo, gravada)
	}
	empresas := map[string]any{"modo": "km_minuto", "bandeirada": 700, "porKm": 300, "porMinuto": 0, "tarifaMinima": 2000, "minimaAteMetros": 5000}
	if codigo := chamar(teste, api, adm, "PUT", "/v1/admin/tarifas/empresas", empresas, nil); codigo != 200 {
		teste.Fatalf("gravar empresas: %d", codigo)
	}
	invalidas := map[string]any{"modo": "faixas", "faixas": []map[string]int64{{"ateMetros": 9000, "preco": 1500}}}
	if codigo := chamar(teste, api, adm, "PUT", "/v1/admin/tarifas/comum", invalidas, nil); codigo != 400 {
		teste.Fatalf("faixa final sem 'acima de' deveria dar 400: %d", codigo)
	}
	if codigo := chamar(teste, api, adm, "PUT", "/v1/admin/tarifas/luxo", faixas, nil); codigo != 400 {
		teste.Fatalf("tarifa desconhecida deveria dar 400: %d", codigo)
	}

	pontos := map[string]any{"origem": map[string]float64{"lat": -24.0456, "lng": -52.3787}, "destino": map[string]float64{"lat": -24.06, "lng": -52.39}}
	var estimativas []estimativaDTO
	chamar(teste, api, "", "POST", "/v1/corridas/estimativa", pontos, &estimativas)
	if estimativas[0].Categoria != "comum" || estimativas[0].Preco != 1500 {
		teste.Fatalf("comum por faixas (até 9 km) deveria custar 1500: %+v", estimativas[0])
	}
	pontos["formaPagamento"] = "faturada"
	chamar(teste, api, "", "POST", "/v1/corridas/estimativa", pontos, &estimativas)
	if estimativas[0].Preco != 2000 {
		teste.Fatalf("empresa até 5 km paga a mínima de 2000: %+v", estimativas[0])
	}

}

func TestBuscaDeEnderecoPeloPassageiro(teste *testing.T) {
	api := novoHandler(teste)
	passageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	var sugestoes []sugestaoDTO
	if codigo := chamar(teste, api, passageiro.Token, "GET", "/v1/enderecos/sugestoes?texto=utfpr&lat=-24.04&lng=-52.37&sessao=abc-123", nil, &sugestoes); codigo != 200 || len(sugestoes) != 1 {
		teste.Fatalf("sugestões: %d %+v", codigo, sugestoes)
	}
	var endereco enderecoDTO
	if codigo := chamar(teste, api, passageiro.Token, "GET", "/v1/enderecos/detalhe?id="+sugestoes[0].ID+"&sessao=abc-123", nil, &endereco); codigo != 200 || endereco.Ponto.Lat == 0 {
		teste.Fatalf("detalhe: %d %+v", codigo, endereco)
	}
	for _, caso := range []struct {
		url    string
		token  string
		status int
	}{
		{"/v1/enderecos/sugestoes?texto=ut&lat=-24&lng=-52", passageiro.Token, 400},
		{"/v1/enderecos/sugestoes?texto=utfpr&lat=52&lng=24", passageiro.Token, 400},
		{"/v1/enderecos/sugestoes?texto=utfpr&lat=-24&lng=-52&sessao=a%20b", passageiro.Token, 400},
		{"/v1/enderecos/sugestoes?texto=utfpr&lat=-24&lng=-52", "", 401},
		{"/v1/enderecos/detalhe?id=nao-existe", passageiro.Token, 404},
	} {
		if codigo := chamar(teste, api, caso.token, "GET", caso.url, nil, nil); codigo != caso.status {
			teste.Errorf("%s: %d, esperado %d", caso.url, codigo, caso.status)
		}
	}
}
