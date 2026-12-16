// Mapa da corrida (Android/iOS): rota, embarque, destino e o carro.
// Fica fora do index de @viex/ui porque precisa do módulo nativo
// react-native-maps: importe de '@viex/ui/src/MapaCorrida'.
import { useMemo } from 'react';
import { View } from 'react-native';
import MapView, { Marker, Polyline } from 'react-native-maps';
import { decodificarPolilinha, regiaoDosPontos, type Ponto } from '@viex/dominio';

import { useTema } from './tema';

export type PropsMapaCorrida = {
  origem: Ponto;
  destino: Ponto;
  /** Desenho da rota do Google; sem ele, uma linha reta tracejada. */
  polilinha?: string;
  /** Onde está o motorista agora (some quando não há posição). */
  motorista?: Ponto | null;
  altura?: number;
};

const coordenada = (ponto: Ponto) => ({ latitude: ponto.lat, longitude: ponto.lng });

export function MapaCorrida({ origem, destino, polilinha, motorista, altura = 220 }: PropsMapaCorrida) {
  const tema = useTema();
  const rota = useMemo(() => (polilinha ? decodificarPolilinha(polilinha) : []), [polilinha]);
  const linha = rota.length > 1 ? rota : [origem, destino];
  const regiao = regiaoDosPontos([...linha, ...(motorista ? [motorista] : [])]);

  return (
    <View style={{ height: altura, borderRadius: 16, overflow: 'hidden', borderWidth: 1, borderColor: tema.borda }}>
      <MapView style={{ flex: 1 }} region={regiao ?? undefined} toolbarEnabled={false} accessibilityLabel="Mapa da corrida">
        <Polyline coordinates={linha.map(coordenada)} strokeColor={tema.dourado} strokeWidth={4} lineDashPattern={rota.length > 1 ? undefined : [8, 6]} />
        <Marker coordinate={coordenada(origem)} title="Embarque" pinColor="#0C3260" />
        <Marker coordinate={coordenada(destino)} title="Destino" pinColor="#A18A54" />
        {motorista && <Marker coordinate={coordenada(motorista)} title="Motorista" pinColor="#166534" />}
      </MapView>
    </View>
  );
}
