// Ajuda para desenhar a rota no mapa.
import type { Ponto } from './tipos';

/**
 * Lê o "encoded polyline" do Google (o desenho da rota que vem da API).
 * Formato: https://developers.google.com/maps/documentation/utilities/polylinealgorithm
 */
export function decodificarPolilinha(texto: string): Ponto[] {
  const pontos: Ponto[] = [];
  let indice = 0;
  let lat = 0;
  let lng = 0;
  const lerNumero = () => {
    let resultado = 0;
    let deslocamento = 0;
    let byte: number;
    do {
      if (indice >= texto.length) throw new Error('polilinha incompleta');
      byte = texto.charCodeAt(indice++) - 63;
      resultado |= (byte & 0x1f) << deslocamento;
      deslocamento += 5;
    } while (byte >= 0x20);
    return resultado & 1 ? ~(resultado >> 1) : resultado >> 1;
  };
  try {
    while (indice < texto.length) {
      lat += lerNumero();
      lng += lerNumero();
      pontos.push({ lat: lat / 1e5, lng: lng / 1e5 });
    }
  } catch {
    return [];
  }
  return pontos;
}

/** Retângulo que mostra todos os pontos, com folga; serve para enquadrar o mapa. */
export function regiaoDosPontos(pontos: Ponto[], folga = 1.4) {
  if (pontos.length === 0) return null;
  const lats = pontos.map((ponto) => ponto.lat);
  const lngs = pontos.map((ponto) => ponto.lng);
  const [minLat, maxLat, minLng, maxLng] = [Math.min(...lats), Math.max(...lats), Math.min(...lngs), Math.max(...lngs)];
  return {
    latitude: (minLat + maxLat) / 2,
    longitude: (minLng + maxLng) / 2,
    latitudeDelta: Math.max((maxLat - minLat) * folga, 0.01),
    longitudeDelta: Math.max((maxLng - minLng) * folga, 0.01),
  };
}
