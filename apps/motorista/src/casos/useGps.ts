import { useEffect, useRef, useState } from 'react';
import * as Location from 'expo-location';
import { motoristas } from '@viex/api';
import type { Ponto } from '@viex/dominio';

/** De quanto em quanto o app manda a posição enquanto o motorista está online. */
const INTERVALO_MS = 5000;
const DISTANCIA_MINIMA_M = 15;

/**
 * Caso de uso "posição do motorista": pede a permissão do GPS e, enquanto
 * online, manda a posição ao servidor (o passageiro vê o carro chegando e o
 * despacho acha o motorista mais perto). Sem permissão, devolve null.
 */
export function useGps(motoristaId: string | null, online: boolean) {
  const [posicao, setPosicao] = useState<Ponto | null>(null);
  const [negado, setNegado] = useState(false);
  const ultimaEnviada = useRef(0);

  useEffect(() => {
    let assinatura: Location.LocationSubscription | null = null;
    let ativo = true;
    (async () => {
      try {
        const permissao = await Location.requestForegroundPermissionsAsync();
        if (!ativo) return;
        if (!permissao.granted) {
          setNegado(true);
          return;
        }
        setNegado(false);
        assinatura = await Location.watchPositionAsync(
          { accuracy: Location.Accuracy.High, timeInterval: INTERVALO_MS, distanceInterval: DISTANCIA_MINIMA_M },
          (leitura) => {
            const ponto = { lat: leitura.coords.latitude, lng: leitura.coords.longitude };
            setPosicao(ponto);
            const agora = Date.now();
            if (online && motoristaId && agora - ultimaEnviada.current >= INTERVALO_MS) {
              ultimaEnviada.current = agora;
              motoristas.enviarLocalizacao(motoristaId, ponto).catch(() => undefined);
            }
          },
        );
        if (!ativo) assinatura.remove();
      } catch {
        // Sem GPS (ex.: navegador): segue sem posição.
      }
    })();
    return () => {
      ativo = false;
      assinatura?.remove();
    };
  }, [motoristaId, online]);

  return { posicao, negado };
}
