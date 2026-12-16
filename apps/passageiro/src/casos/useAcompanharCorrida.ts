import { useCallback, useState } from 'react';
import { corridas, useAcao, useConsulta } from '@viex/api';
import type { Corrida } from '@viex/dominio';

// Por enquanto o app consulta a cada 2 s; depois isto vira WebSocket.
const INTERVALO_MS = 2000;

/** Caso de uso "acompanhar corrida": status ao vivo, pagar por QR, avaliar e cancelar. */
export function useAcompanharCorrida(id: string) {
  const buscar = useCallback(() => corridas.consultar(id), [id]);
  const consulta = useConsulta(buscar, INTERVALO_MS);
  const [atualizada, setAtualizada] = useState<Corrida | null>(null);
  const [pix, setPix] = useState<string | null>(null);
  const acao = useAcao();

  // A resposta da última ação vale até a próxima consulta chegar.
  const corrida = consulta.dados ?? atualizada;

  const aplicar = async (f: () => Promise<Corrida | null>) => {
    const c = await acao.executar(f);
    if (c) setAtualizada(c);
    await consulta.recarregar();
  };

  /** O QR Pix só é gerado se o passageiro pedir. */
  const gerarPix = async () => {
    if (pix) return;
    const r = await acao.executar(() => corridas.pix(id));
    if (r) setPix(r.copiaECola);
  };

  return {
    corrida,
    pix, gerarPix,
    avaliar: (nota: number) => aplicar(() => corridas.avaliar(id, nota)),
    cancelar: () => aplicar(() => corridas.cancelar(id)),
    erro: acao.erro,
  };
}
