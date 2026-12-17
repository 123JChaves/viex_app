// Mapa da corrida (Android/iOS): rota, embarque, destino e o carro.
// Fica fora do index de @viex/ui porque precisa do módulo nativo
// react-native-maps: importe de '@viex/ui/src/MapaCorrida'.
import { useMemo } from 'react';
import { View } from 'react-native';
import MapView, { Marker, Polyline } from 'react-native-maps';
import { decodificarPolilinha, regiaoDosPontos, type Ponto } from '@viex/dominio';

import { abismo, mapa, marca, useTema, type Tema } from './tema';

export type PropsMapaCorrida = {
  origem: Ponto;
  destino: Ponto;
  /** Desenho da rota do Google; sem ele, uma linha reta tracejada. */
  polilinha?: string;
  /** Onde está o motorista agora (some quando não há posição). */
  motorista?: Ponto | null;
  /** Paradas no caminho, na ordem (corrida aberta pelo motorista). */
  paradas?: Ponto[];
  altura?: number;
};

const coordenada = (ponto: Ponto) => ({ latitude: ponto.lat, longitude: ponto.lng });

/** Mapa do Google no tema escuro (estilo "noite"), em tons do tema escuro do app. */
const ESTILO_ESCURO = [
  { elementType: 'geometry', stylers: [{ color: '#1D2126' }] },
  { elementType: 'labels.text.fill', stylers: [{ color: '#9AA4AF' }] },
  { elementType: 'labels.text.stroke', stylers: [{ color: '#121417' }] },
  { featureType: 'administrative', elementType: 'geometry', stylers: [{ color: '#2E343C' }] },
  { featureType: 'poi', elementType: 'geometry', stylers: [{ color: '#22272D' }] },
  { featureType: 'poi', elementType: 'labels.text.fill', stylers: [{ color: '#7D8792' }] },
  { featureType: 'poi.park', elementType: 'geometry', stylers: [{ color: '#1B2A22' }] },
  { featureType: 'road', elementType: 'geometry', stylers: [{ color: '#2C323A' }] },
  { featureType: 'road', elementType: 'geometry.stroke', stylers: [{ color: '#171A1E' }] },
  { featureType: 'road', elementType: 'labels.text.fill', stylers: [{ color: '#A9B2BC' }] },
  { featureType: 'road.highway', elementType: 'geometry', stylers: [{ color: '#3A414A' }] },
  { featureType: 'transit', elementType: 'geometry', stylers: [{ color: '#22272D' }] },
  { featureType: 'water', elementType: 'geometry', stylers: [{ color: '#0E1A24' }] },
  { featureType: 'water', elementType: 'labels.text.fill', stylers: [{ color: '#5B6B7A' }] },
];

/** Mapa do Google nos temas azuis: escuro com a água e as vias principais em azul. */
const ESTILO_AZUL = [
  { elementType: 'geometry', stylers: [{ color: '#070F1F' }] },
  { elementType: 'labels.text.fill', stylers: [{ color: '#93A7C6' }] },
  { elementType: 'labels.text.stroke', stylers: [{ color: '#050B17' }] },
  { featureType: 'administrative', elementType: 'geometry', stylers: [{ color: '#16223A' }] },
  { featureType: 'poi', elementType: 'geometry', stylers: [{ color: '#0B1529' }] },
  { featureType: 'poi', elementType: 'labels.text.fill', stylers: [{ color: '#7F90A8' }] },
  { featureType: 'poi.park', elementType: 'geometry', stylers: [{ color: '#0B1714' }] },
  { featureType: 'road', elementType: 'geometry', stylers: [{ color: '#0B1A33' }] },
  { featureType: 'road', elementType: 'geometry.stroke', stylers: [{ color: '#050B17' }] },
  { featureType: 'road', elementType: 'labels.text.fill', stylers: [{ color: '#B4C2D4' }] },
  { featureType: 'road.highway', elementType: 'geometry', stylers: [{ color: '#0F2346' }] },
  { featureType: 'transit', elementType: 'geometry', stylers: [{ color: '#0F1828' }] },
  { featureType: 'water', elementType: 'geometry', stylers: [{ color: '#061936' }] },
  { featureType: 'water', elementType: 'labels.text.fill', stylers: [{ color: '#6F8DB8' }] },
];

/** Props do MapView que seguem o tema (escuro no Android pelo estilo, no iPhone pelo modo). */
// No tema claro, o mapa padrão do Google (sem estilo). No tema Mapa, um
// estilo vazio: no Android isso mostra a paleta clássica do Google (chão
// bege, água azul-clara). A chave muda com o estilo para o mapa ser recriado:
// tirar o estilo de um mapa já aberto não volta para o padrão.
const estiloDoTema = (tema: Tema) =>
  tema.fundo === mapa.fundo ? 'classico'
    : !tema.escuro ? 'padrao'
      : tema.fundo === marca.navy || tema.fundo === abismo.fundo ? 'azul' : 'escuro';
const ESTILOS = { padrao: undefined, classico: [], escuro: ESTILO_ESCURO, azul: ESTILO_AZUL };
const doTema = (tema: Tema) => ({
  customMapStyle: ESTILOS[estiloDoTema(tema)],
  userInterfaceStyle: tema.escuro ? ('dark' as const) : ('light' as const),
});

export function MapaCorrida({ origem, destino, polilinha, motorista, paradas = [], altura = 220 }: PropsMapaCorrida) {
  const tema = useTema();
  const rota = useMemo(() => (polilinha ? decodificarPolilinha(polilinha) : []), [polilinha]);
  const linha = rota.length > 1 ? rota : [origem, ...paradas, destino];
  const regiao = regiaoDosPontos([...linha, ...(motorista ? [motorista] : [])]);

  return (
    <View style={{ height: altura, borderRadius: 16, overflow: 'hidden', borderWidth: 1, borderColor: tema.borda }}>
      <MapView key={estiloDoTema(tema)} style={{ flex: 1 }} region={regiao ?? undefined} toolbarEnabled={false} accessibilityLabel="Mapa da corrida" {...doTema(tema)}>
        <Polyline coordinates={linha.map(coordenada)} strokeColor={tema.dourado} strokeWidth={4} lineDashPattern={rota.length > 1 ? undefined : [8, 6]} />
        <Marker coordinate={coordenada(origem)} title="Embarque" pinColor="#0C3260" />
        {paradas.map((parada, indice) => (
          <Marker key={`parada-${indice}`} coordinate={coordenada(parada)} title={`Parada ${indice + 1}`} pinColor="#5B6B82" />
        ))}
        <Marker coordinate={coordenada(destino)} title="Destino" pinColor="#A18A54" />
        {motorista && <Marker coordinate={coordenada(motorista)} title="Motorista" pinColor="#166534" />}
      </MapView>
    </View>
  );
}

/** Mapa da tela inicial do motorista: onde ele está agora (sem corrida). Sem altura, ocupa o espaço todo. */
export function MapaPosicao({ posicao, altura }: { posicao: Ponto; altura?: number }) {
  const tema = useTema();
  const regiao = { latitude: posicao.lat, longitude: posicao.lng, latitudeDelta: 0.02, longitudeDelta: 0.02 };
  const tamanho = altura ? { height: altura, borderRadius: 16, borderWidth: 1, borderColor: tema.borda } : { flex: 1 };
  return (
    <View style={[{ overflow: 'hidden' }, tamanho]}>
      <MapView key={estiloDoTema(tema)} style={{ flex: 1 }} region={regiao} toolbarEnabled={false} accessibilityLabel="Mapa com a sua posição" {...doTema(tema)}>
        <Marker coordinate={coordenada(posicao)} title="Você" pinColor="#166534" />
      </MapView>
    </View>
  );
}
