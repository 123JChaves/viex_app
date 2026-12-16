import { useEffect, useState } from 'react';
import * as Location from 'expo-location';
import { enderecos } from '@viex/api';
import { CAMPO_MOURAO, type Endereco } from '@viex/dominio';

/** Sem GPS (permissão negada ou no navegador), o embarque é o centro de Campo Mourão. */
const PADRAO: Endereco = { texto: 'Centro de Campo Mourão', ponto: CAMPO_MOURAO };

/** Caso de uso "onde estou": ponto do GPS e o endereço dele, para o embarque. */
export function useMinhaLocalizacao() {
  const [local, setLocal] = useState<Endereco>(PADRAO);
  const [usandoGps, setUsandoGps] = useState(false);

  useEffect(() => {
    let ativo = true;
    (async () => {
      try {
        const permissao = await Location.requestForegroundPermissionsAsync();
        if (!permissao.granted) return;
        const posicao = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
        const ponto = { lat: posicao.coords.latitude, lng: posicao.coords.longitude };
        if (!ativo) return;
        setLocal({ texto: 'Sua localização', ponto });
        setUsandoGps(true);
        const endereco = await enderecos.doPonto(ponto).catch(() => null);
        if (ativo && endereco?.texto) setLocal({ texto: endereco.texto, ponto });
      } catch {
        // Sem GPS: fica o padrão.
      }
    })();
    return () => { ativo = false; };
  }, []);

  return { local, usandoGps };
}
