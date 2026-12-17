package mapas

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

const chaveDeTeste = "chave-de-teste"

// googleFalso responde como as APIs do Google, conferindo chave e campos.
func googleFalso(teste *testing.T) (*Google, *httptest.Server) {
	teste.Helper()
	servidor := httptest.NewServer(http.HandlerFunc(func(resposta http.ResponseWriter, requisicao *http.Request) {
		chave := requisicao.Header.Get("X-Goog-Api-Key")
		if requisicao.URL.Path == "/geocode" {
			chave = requisicao.URL.Query().Get("key")
		}
		if chave != chaveDeTeste {
			resposta.WriteHeader(http.StatusForbidden)
			return
		}
		switch {
		case requisicao.URL.Path == "/rotas":
			if requisicao.Header.Get("X-Goog-FieldMask") == "" {
				teste.Error("Routes exige X-Goog-FieldMask")
			}
			var pedido map[string]any
			_ = json.NewDecoder(requisicao.Body).Decode(&pedido)
			if pedido["travelMode"] != "DRIVE" {
				teste.Errorf("modo %v", pedido["travelMode"])
			}
			_, _ = resposta.Write([]byte(`{"routes":[{"distanceMeters":5230,"duration":"754s","polyline":{"encodedPolyline":"abc~d"}}]}`))
		case requisicao.URL.Path == "/lugares/places:autocomplete":
			_, _ = resposta.Write([]byte(`{"suggestions":[
				{"placePrediction":{"placeId":"P1","text":{"text":"Rua A, 10 - Centro"},"structuredFormat":{"mainText":{"text":"Rua A, 10"},"secondaryText":{"text":"Centro, Campo Mourão - PR"}}}},
				{"queryPrediction":{"text":{"text":"pizza"}}}]}`))
		case requisicao.URL.Path == "/lugares/places/P1":
			if requisicao.URL.Query().Get("sessionToken") != "sessao1" {
				teste.Error("sessionToken não foi enviado")
			}
			_, _ = resposta.Write([]byte(`{"formattedAddress":"Rua A, 10 - Centro, Campo Mourão - PR","location":{"latitude":-24.05,"longitude":-52.38}}`))
		case requisicao.URL.Path == "/geocode":
			_, _ = resposta.Write([]byte(`{"status":"OK","results":[{"formatted_address":"Rua B, 20 - Campo Mourão"}]}`))
		default:
			resposta.WriteHeader(http.StatusNotFound)
		}
	}))
	teste.Cleanup(servidor.Close)
	google := NovoGoogle(chaveDeTeste)
	google.RotasURL, google.LugaresURL, google.GeocodingURL = servidor.URL+"/rotas", servidor.URL+"/lugares/", servidor.URL+"/geocode"
	return google, servidor
}

func TestRotaDoGoogle(teste *testing.T) {
	google, _ := googleFalso(teste)
	trajeto, err := google.Calcular(context.Background(), geo.Ponto{Lat: -24.04, Lng: -52.37}, geo.Ponto{Lat: -24.06, Lng: -52.39})
	if err != nil || trajeto.DistanciaM != 5230 || trajeto.DuracaoS != 754 || trajeto.Polilinha != "abc~d" {
		teste.Fatalf("%+v %v", trajeto, err)
	}
}

func TestEnderecosDoGoogle(teste *testing.T) {
	google, _ := googleFalso(teste)
	ctx := context.Background()
	sugestoes, err := google.Sugerir(ctx, "rua a", geo.Ponto{Lat: -24.04, Lng: -52.37}, "sessao1")
	if err != nil || len(sugestoes) != 1 || sugestoes[0].ID != "P1" || sugestoes[0].Secundario != "Centro, Campo Mourão - PR" {
		teste.Fatalf("%+v %v", sugestoes, err)
	}
	endereco, err := google.Detalhar(ctx, "P1", "sessao1")
	if err != nil || endereco.Ponto.Lat != -24.05 || !strings.HasPrefix(endereco.Texto, "Rua A, 10") {
		teste.Fatalf("%+v %v", endereco, err)
	}
	if _, err := google.Detalhar(ctx, "nao-existe", ""); !errors.Is(err, aplicacao.ErrNaoEncontrado) {
		teste.Fatalf("lugar inexistente: %v", err)
	}
	doPonto, err := google.DoPonto(ctx, geo.Ponto{Lat: -24.04, Lng: -52.37})
	if err != nil || doPonto.Texto != "Rua B, 20 - Campo Mourão" {
		teste.Fatalf("%+v %v", doPonto, err)
	}
}

func TestErroDoGoogleNaoMostraAChave(teste *testing.T) {
	google, servidor := googleFalso(teste)
	google.Chave = "outra-chave-secreta"
	if _, err := google.Calcular(context.Background(), geo.Ponto{}, geo.Ponto{}); !errors.Is(err, aplicacao.ErrMapaIndisponivel) {
		teste.Fatalf("chave recusada deveria virar mapa indisponível: %v", err)
	}
	servidor.Close()
	_, err := google.DoPonto(context.Background(), geo.Ponto{Lat: -24, Lng: -52})
	if err == nil || strings.Contains(err.Error(), "outra-chave-secreta") {
		teste.Fatalf("erro não pode trazer a chave: %v", err)
	}
}

func TestDemonstracaoAchaSemAcento(teste *testing.T) {
	sugestoes, _ := Demonstracao{}.Sugerir(context.Background(), "rodoviaria", geo.Ponto{}, "")
	if len(sugestoes) != 1 {
		teste.Fatalf("%+v", sugestoes)
	}
	endereco, err := Demonstracao{}.Detalhar(context.Background(), sugestoes[0].ID, "")
	if err != nil || endereco.Ponto.Lat == 0 {
		teste.Fatalf("%+v %v", endereco, err)
	}
}

func TestMotivoDoGoogleSemAChave(teste *testing.T) {
	corpo := []byte(`{"error":{"code":403,"message":"Requests to this API are blocked. key=segredo123","status":"PERMISSION_DENIED","details":[{"reason":"API_KEY_SERVICE_BLOCKED"}]}}`)
	motivo := motivoDoGoogle(corpo, "segredo123")
	if !strings.Contains(motivo, "PERMISSION_DENIED API_KEY_SERVICE_BLOCKED") || strings.Contains(motivo, "segredo123") {
		teste.Fatalf("motivo: %q", motivo)
	}
	if motivoDoGoogle([]byte("<html>"), "x") != "" {
		teste.Fatal("resposta sem JSON não tem motivo")
	}
}
