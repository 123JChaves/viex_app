package httpapi

import "testing"

func TestChamadaPendenteDoMotorista(teste *testing.T) {
	api := novoHandler(teste)
	pos := pontoDTO{Lat: -24.0456, Lng: -52.3787}
	adm := entrar(teste, api, "admin", telAdmin, senhaAdmin).Token
	acesso := cadastrar(teste, api, "motorista", map[string]string{"nome": "Gil", "telefone": "44933332222", "senha": "123456", "categoria": "comum"})
	base := "/v1/motoristas/" + acesso.ID
	completarCadastroPelaAPI(teste, api, adm, acesso.Token, acesso.ID)
	chamar(teste, api, adm, "POST", "/v1/admin/motoristas/"+acesso.ID+"/aprovar", nil, nil)
	chamar(teste, api, acesso.Token, "POST", base+"/carteira/recarga", map[string]int64{"valor": 5000}, nil)
	chamar(teste, api, acesso.Token, "POST", base+"/online", map[string]any{"online": true, "posicao": pos}, nil)

	passageiro := cadastrar(teste, api, "passageiro", map[string]string{"nome": "Bia", "telefone": "44977776666", "cpf": "12345678909", "senha": "abcdef"})
	var pedida corridaDTO
	corpo := map[string]any{"categoria": "comum", "origem": pos, "destino": pontoDTO{Lat: -24.06, Lng: -52.39}}
	if codigo := chamar(teste, api, passageiro.Token, "POST", "/v1/corridas", corpo, &pedida); codigo != 201 || pedida.OfertadaA != acesso.ID {
		teste.Fatalf("solicitar: %d %+v", codigo, pedida)
	}
	var vazia []corridaDTO
	if codigo := chamar(teste, api, acesso.Token, "GET", base+"/pendencias", nil, &vazia); codigo != 200 || len(vazia) != 0 {
		teste.Fatalf("sem pendências ainda: %d %+v", codigo, vazia)
	}
	chamar(teste, api, acesso.Token, "POST", "/v1/corridas/"+pedida.ID+"/rejeitar", nil, nil)
	var pendentes []corridaDTO
	if codigo := chamar(teste, api, acesso.Token, "GET", base+"/pendencias", nil, &pendentes); codigo != 200 || len(pendentes) != 1 || pendentes[0].ID != pedida.ID {
		teste.Fatalf("pendências: %d %+v", codigo, pendentes)
	}
	var assumida corridaDTO
	if codigo := chamar(teste, api, acesso.Token, "POST", "/v1/corridas/"+pedida.ID+"/assumir", nil, &assumida); codigo != 200 || assumida.Status != "aceita" || assumida.MotoristaID != acesso.ID {
		teste.Fatalf("assumir: %d %+v", codigo, assumida)
	}
	if codigo := chamar(teste, api, acesso.Token, "POST", "/v1/corridas/"+pedida.ID+"/assumir", nil, nil); codigo != 409 {
		teste.Fatalf("assumir de novo deveria dar 409, deu %d", codigo)
	}
	if codigo := chamar(teste, api, passageiro.Token, "GET", base+"/pendencias", nil, nil); codigo != 403 {
		teste.Fatalf("passageiro não vê pendências: %d", codigo)
	}
}
