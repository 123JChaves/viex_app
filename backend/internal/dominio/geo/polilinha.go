package geo

import (
	"errors"
	"math"
	"strings"
)

// ErrPolilinha indica um desenho de rota mal formado.
var ErrPolilinha = errors.New("polilinha inválida")

// DecodificarPolilinha lê o formato "encoded polyline" do Google (precisão 5).
func DecodificarPolilinha(texto string) ([]Ponto, error) {
	pontos := []Ponto{}
	var lat, lng int64
	for posicao := 0; posicao < len(texto); {
		for indice := 0; indice < 2; indice++ {
			var resultado int64
			var deslocamento uint
			for {
				if posicao >= len(texto) {
					return nil, ErrPolilinha
				}
				parte := int64(texto[posicao]) - 63
				posicao++
				if parte < 0 || deslocamento > 60 {
					return nil, ErrPolilinha
				}
				resultado |= (parte & 0x1f) << deslocamento
				deslocamento += 5
				if parte < 0x20 {
					break
				}
			}
			delta := resultado >> 1
			if resultado&1 != 0 {
				delta = ^delta
			}
			if indice == 0 {
				lat += delta
			} else {
				lng += delta
			}
		}
		pontos = append(pontos, Ponto{Lat: float64(lat) / 1e5, Lng: float64(lng) / 1e5})
	}
	return pontos, nil
}

// CodificarPolilinha escreve os pontos no formato "encoded polyline" do Google.
func CodificarPolilinha(pontos []Ponto) string {
	var saida strings.Builder
	var latAntes, lngAntes int64
	for _, ponto := range pontos {
		lat, lng := int64(math.Round(ponto.Lat*1e5)), int64(math.Round(ponto.Lng*1e5))
		escreverNumero(&saida, lat-latAntes)
		escreverNumero(&saida, lng-lngAntes)
		latAntes, lngAntes = lat, lng
	}
	return saida.String()
}

func escreverNumero(saida *strings.Builder, valor int64) {
	codigo := valor << 1
	if valor < 0 {
		codigo = ^codigo
	}
	for codigo >= 0x20 {
		saida.WriteByte(byte((0x20 | (codigo & 0x1f)) + 63))
		codigo >>= 5
	}
	saida.WriteByte(byte(codigo + 63))
}
