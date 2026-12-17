package httpapi

import "testing"

func TestCorridaAbertaPeloMotorista(teste *testing.T) {
	api := novoHandler(teste)
	pos := pontoDTO{Lat: -24.0456, Lng: -52.3787}
	adm := entrar(teste, api, "admin", telAdmin, senhaAdmin).Token
	acesso := cadastrar(teste, api, "motorista", map[string]string{"nome": "Gil", "telefone": "44933332222", "senha": "123456", "categoria": "comum"})
	base := "/v1/motoristas/" + acesso.ID
	completarCadastroPelaAPI(teste, api, adm, acesso.Token, acesso.ID)
	chamar(teste, api, adm, "POST", "/v1/admin/motoristas/"+acesso.ID+"/aprovar", nil, nil)
	chamar(teste, api, acesso.Token, "POST", base+"/carteira/recarga", map[string]int64{"valor": 5000}, nil)
	chamar(teste, api, acesso.Token, "POST", base+"/online", map[string]any{"online": true, "posicao": pos}, nil)

	pedido := map[string]any{
		"origem": pos, "destino": pontoDTO{Lat: -24.06, Lng: -52.39}, "passageiros": 2, "formaPagamento": "dinheiro",
		"enderecoOrigem": "Praça", "enderecoDestino": "Rodoviária",
		"paradas": []map[string]any{{"ponto": pontoDTO{Lat: -24.05, Lng: -52.38}, "endereco": "Mercado"}},
	}
	var aberta corridaDTO
	if codigo := chamar(teste, api, acesso.Token, "POST", base+"/corridas", pedido, &aberta); codigo != 201 ||
		!aberta.DaRua || aberta.Status != "em_andamento" || len(aberta.Paradas) != 1 || aberta.Passageiros != 2 || aberta.Preco <= 0 {
		teste.Fatalf("abrir: %d %+v", codigo, aberta)
	}
	if codigo := chamar(teste, api, acesso.Token, "POST", base+"/corridas", pedido, nil); codigo != 409 {
		teste.Fatalf("segunda corrida aberta deveria dar 409, deu %d", codigo)
	}
	var finalizada corridaDTO
	if codigo := chamar(teste, api, acesso.Token, "POST", "/v1/corridas/"+aberta.ID+"/finalizar", nil, &finalizada); codigo != 200 || finalizada.Status != "finalizada" {
		teste.Fatalf("finalizar: %d %+v", codigo, finalizada)
	}
	pedido["passageiros"] = 5
	if codigo := chamar(teste, api, acesso.Token, "POST", base+"/corridas", pedido, nil); codigo != 400 {
		teste.Fatalf("5 passageiros deveria dar 400, deu %d", codigo)
	}
	// Só o próprio motorista abre corrida por ele.
	outro := cadastrar(teste, api, "motorista", map[string]string{"nome": "Ivo", "telefone": "44922221111", "senha": "123456", "categoria": "comum"})
	if codigo := chamar(teste, api, outro.Token, "POST", base+"/corridas", pedido, nil); codigo != 403 {
		teste.Fatalf("outro motorista deveria dar 403, deu %d", codigo)
	}
	// O motorista também busca endereços.
	if codigo := chamar(teste, api, acesso.Token, "GET", "/v1/enderecos/sugestoes?texto=Rua&lat=-24.0456&lng=-52.3787", nil, nil); codigo != 200 {
		teste.Fatalf("busca de endereço do motorista: %d", codigo)
	}
}
