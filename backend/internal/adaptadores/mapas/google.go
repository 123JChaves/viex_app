// Package mapas fala com o Google Maps Platform: rotas (Routes API),
// sugestões de endereço (Places API New) e endereço de um ponto (Geocoding).
//
// A chave fica só no backend; os apps nunca a veem.
package mapas

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/123JChaves/viex_app/backend/internal/aplicacao"
	"github.com/123JChaves/viex_app/backend/internal/dominio/corrida"
	"github.com/123JChaves/viex_app/backend/internal/dominio/geo"
)

// Endereços padrão das APIs do Google (trocados nos testes).
const (
	rotasURL      = "https://routes.googleapis.com/directions/v2:computeRoutes"
	lugaresURL    = "https://places.googleapis.com/v1/"
	geocodingURL  = "https://maps.googleapis.com/maps/api/geocode/json"
	raioSugestaoM = 30000 // sugestões perto de quem busca (30 km)
)

// ErrGoogle é o erro de aplicação para "mapa fora do ar" (a API responde 503).
var ErrGoogle = aplicacao.ErrMapaIndisponivel

type Google struct {
	Chave   string
	Cliente *http.Client
	// Bases das APIs; vazias usam as do Google.
	RotasURL, LugaresURL, GeocodingURL string
}

// NovoGoogle usa um cliente com tempo limite curto: o passageiro está esperando.
func NovoGoogle(chave string) *Google {
	return &Google{Chave: chave, Cliente: &http.Client{Timeout: 6 * time.Second}}
}

func (google *Google) base(valor, padrao string) string {
	if valor != "" {
		return valor
	}
	return padrao
}

type latLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func paraLatLng(ponto geo.Ponto) latLng { return latLng{ponto.Lat, ponto.Lng} }

// Calcular pede a rota de carro, com trânsito, ao Google Routes.
func (google *Google) Calcular(ctx context.Context, origem, destino geo.Ponto) (corrida.Trajeto, error) {
	type local struct {
		Location struct {
			LatLng latLng `json:"latLng"`
		} `json:"location"`
	}
	var pedido struct {
		Origin            local  `json:"origin"`
		Destination       local  `json:"destination"`
		TravelMode        string `json:"travelMode"`
		RoutingPreference string `json:"routingPreference"`
		LanguageCode      string `json:"languageCode"`
		Units             string `json:"units"`
	}
	pedido.Origin.Location.LatLng, pedido.Destination.Location.LatLng = paraLatLng(origem), paraLatLng(destino)
	pedido.TravelMode, pedido.RoutingPreference, pedido.LanguageCode, pedido.Units = "DRIVE", "TRAFFIC_AWARE", "pt-BR", "METRIC"

	var resposta struct {
		Routes []struct {
			DistanceMeters int64  `json:"distanceMeters"`
			Duration       string `json:"duration"` // ex.: "754s"
			Polyline       struct {
				EncodedPolyline string `json:"encodedPolyline"`
			} `json:"polyline"`
		} `json:"routes"`
	}
	err := google.enviar(ctx, http.MethodPost, google.base(google.RotasURL, rotasURL), pedido,
		"routes.distanceMeters,routes.duration,routes.polyline.encodedPolyline", &resposta)
	if err != nil {
		return corrida.Trajeto{}, err
	}
	if len(resposta.Routes) == 0 {
		return corrida.Trajeto{}, fmt.Errorf("%w: nenhuma rota de carro entre os pontos", ErrGoogle)
	}
	rota := resposta.Routes[0]
	segundos, err := strconv.ParseFloat(strings.TrimSuffix(rota.Duration, "s"), 64)
	if err != nil {
		return corrida.Trajeto{}, fmt.Errorf("%w: duração %q", ErrGoogle, rota.Duration)
	}
	return corrida.Trajeto{
		Origem: origem, Destino: destino, DistanciaM: rota.DistanceMeters, DuracaoS: int64(segundos),
		Polilinha: rota.Polyline.EncodedPolyline,
	}, nil
}

// Sugerir usa o Autocomplete do Places (New), só no Brasil, perto de quem busca.
func (google *Google) Sugerir(ctx context.Context, texto string, perto geo.Ponto, sessao string) ([]aplicacao.Sugestao, error) {
	var pedido struct {
		Input        string `json:"input"`
		LocationBias struct {
			Circle struct {
				Center latLng  `json:"center"`
				Radius float64 `json:"radius"`
			} `json:"circle"`
		} `json:"locationBias"`
		IncludedRegionCodes []string `json:"includedRegionCodes"`
		LanguageCode        string   `json:"languageCode"`
		SessionToken        string   `json:"sessionToken,omitempty"`
	}
	pedido.Input, pedido.IncludedRegionCodes, pedido.LanguageCode, pedido.SessionToken = texto, []string{"br"}, "pt-BR", sessao
	pedido.LocationBias.Circle.Center, pedido.LocationBias.Circle.Radius = paraLatLng(perto), raioSugestaoM

	type textoGoogle struct {
		Text string `json:"text"`
	}
	var resposta struct {
		Suggestions []struct {
			PlacePrediction *struct {
				PlaceID          string      `json:"placeId"`
				Text             textoGoogle `json:"text"`
				StructuredFormat struct {
					MainText      textoGoogle `json:"mainText"`
					SecondaryText textoGoogle `json:"secondaryText"`
				} `json:"structuredFormat"`
			} `json:"placePrediction"`
		} `json:"suggestions"`
	}
	if err := google.enviar(ctx, http.MethodPost, google.base(google.LugaresURL, lugaresURL)+"places:autocomplete", pedido, "", &resposta); err != nil {
		return nil, err
	}
	out := []aplicacao.Sugestao{}
	for _, sugestao := range resposta.Suggestions {
		lugar := sugestao.PlacePrediction
		if lugar == nil || lugar.PlaceID == "" {
			continue
		}
		principal := lugar.StructuredFormat.MainText.Text
		if principal == "" {
			principal = lugar.Text.Text
		}
		out = append(out, aplicacao.Sugestao{ID: lugar.PlaceID, Principal: principal, Secundario: lugar.StructuredFormat.SecondaryText.Text})
	}
	return out, nil
}

// Detalhar busca o endereço completo e o ponto de um lugar sugerido.
func (google *Google) Detalhar(ctx context.Context, id, sessao string) (aplicacao.Endereco, error) {
	consulta := url.Values{"languageCode": {"pt-BR"}}
	if sessao != "" {
		consulta.Set("sessionToken", sessao)
	}
	var resposta struct {
		FormattedAddress string `json:"formattedAddress"`
		Location         latLng `json:"location"`
	}
	endereco := google.base(google.LugaresURL, lugaresURL) + "places/" + url.PathEscape(id) + "?" + consulta.Encode()
	if err := google.enviar(ctx, http.MethodGet, endereco, nil, "formattedAddress,location", &resposta); err != nil {
		return aplicacao.Endereco{}, err
	}
	return aplicacao.Endereco{Texto: resposta.FormattedAddress, Ponto: geo.Ponto{Lat: resposta.Location.Latitude, Lng: resposta.Location.Longitude}}, nil
}

// DoPonto usa o Geocoding reverso para achar o endereço de um ponto.
func (google *Google) DoPonto(ctx context.Context, ponto geo.Ponto) (aplicacao.Endereco, error) {
	consulta := url.Values{
		"latlng":      {strconv.FormatFloat(ponto.Lat, 'f', 6, 64) + "," + strconv.FormatFloat(ponto.Lng, 'f', 6, 64)},
		"language":    {"pt-BR"},
		"result_type": {"street_address|premise|route"},
		"key":         {google.Chave},
	}
	var resposta struct {
		Status  string `json:"status"`
		Results []struct {
			FormattedAddress string `json:"formatted_address"`
		} `json:"results"`
	}
	if err := google.enviar(ctx, http.MethodGet, google.base(google.GeocodingURL, geocodingURL)+"?"+consulta.Encode(), nil, "", &resposta); err != nil {
		return aplicacao.Endereco{}, err
	}
	if len(resposta.Results) == 0 {
		return aplicacao.Endereco{Ponto: ponto}, nil
	}
	return aplicacao.Endereco{Texto: resposta.Results[0].FormattedAddress, Ponto: ponto}, nil
}

// enviar faz a chamada com a chave no cabeçalho (Routes e Places) e lê o JSON.
// O erro devolvido não traz a chave nem o corpo inteiro da resposta.
func (google *Google) enviar(ctx context.Context, metodo, endereco string, corpo any, campos string, saida any) error {
	var leitor io.Reader
	if corpo != nil {
		dados, err := json.Marshal(corpo)
		if err != nil {
			return err
		}
		leitor = bytes.NewReader(dados)
	}
	requisicao, err := http.NewRequestWithContext(ctx, metodo, endereco, leitor)
	if err != nil {
		return err
	}
	if corpo != nil {
		requisicao.Header.Set("Content-Type", "application/json")
	}
	requisicao.Header.Set("X-Goog-Api-Key", google.Chave)
	if campos != "" {
		requisicao.Header.Set("X-Goog-FieldMask", campos)
	}
	resposta, err := google.Cliente.Do(requisicao)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrGoogle, semChave(err.Error(), google.Chave))
	}
	defer resposta.Body.Close()
	dados, err := io.ReadAll(io.LimitReader(resposta.Body, 2<<20))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrGoogle, err)
	}
	if resposta.StatusCode == http.StatusNotFound {
		return aplicacao.ErrNaoEncontrado
	}
	if resposta.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d%s", ErrGoogle, resposta.StatusCode, motivoDoGoogle(dados, google.Chave))
	}
	if err := json.Unmarshal(dados, saida); err != nil {
		return fmt.Errorf("%w: resposta inválida", ErrGoogle)
	}
	return nil
}

// motivoDoGoogle tira da resposta de erro do Google o motivo (por exemplo
// API_KEY_SERVICE_BLOCKED ou PERMISSION_DENIED), para o log dizer o que
// ajustar no Google Cloud. Nunca inclui a chave.
func motivoDoGoogle(dados []byte, chave string) string {
	var resposta struct {
		Error struct {
			Status  string `json:"status"`
			Message string `json:"message"`
			Details []struct {
				Reason string `json:"reason"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal(dados, &resposta) != nil || resposta.Error.Status == "" {
		return ""
	}
	motivo := " " + resposta.Error.Status
	for _, detalhe := range resposta.Error.Details {
		if detalhe.Reason != "" {
			motivo += " " + detalhe.Reason
		}
	}
	mensagem := resposta.Error.Message
	if len(mensagem) > 200 {
		mensagem = mensagem[:200]
	}
	return semChave(motivo+": "+mensagem, chave)
}

func semChave(texto, chave string) string {
	if chave == "" {
		return texto
	}
	return strings.ReplaceAll(texto, chave, "***")
}
