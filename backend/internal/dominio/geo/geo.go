// Package geo tem as regras de posição e distância usadas no despacho.
package geo

import "math"

// Ponto é uma coordenada em graus decimais.
type Ponto struct {
	Lat float64
	Lng float64
}

const raioDaTerraM = 6371000

// DistanciaM é a distância em linha reta (haversine), em metros.
func DistanciaM(origem, destino Ponto) float64 {
	const grausParaRad = math.Pi / 180
	dLat := (destino.Lat - origem.Lat) * grausParaRad
	dLng := (destino.Lng - origem.Lng) * grausParaRad
	haversine := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(origem.Lat*grausParaRad)*math.Cos(destino.Lat*grausParaRad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * raioDaTerraM * math.Asin(math.Sqrt(haversine))
}
