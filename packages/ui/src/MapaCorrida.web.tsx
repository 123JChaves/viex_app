// No navegador (expo web) não há mapa nativo: mostra só o resumo da rota.
import { View } from 'react-native';

import { Texto } from './componentes';
import { useTema } from './tema';
import type { PropsMapaCorrida } from './MapaCorrida';

export type { PropsMapaCorrida };

export function MapaCorrida({ motorista, altura = 120 }: PropsMapaCorrida) {
  const tema = useTema();
  return (
    <View style={{ height: altura, borderRadius: 16, borderWidth: 1, borderColor: tema.borda, alignItems: 'center', justifyContent: 'center', padding: 12 }}>
      <Texto suave>O mapa aparece no celular.</Texto>
      {motorista && <Texto suave tamanho={12}>Motorista em {motorista.lat.toFixed(4)}, {motorista.lng.toFixed(4)}</Texto>}
    </View>
  );
}

export function MapaPosicao({ altura }: { posicao: unknown; altura?: number }) {
  const tema = useTema();
  return (
    <View style={{ ...(altura ? { height: altura } : { flex: 1 }), borderRadius: 16, borderWidth: 1, borderColor: tema.borda, alignItems: 'center', justifyContent: 'center', padding: 12 }}>
      <Texto suave>O mapa aparece no celular.</Texto>
    </View>
  );
}
