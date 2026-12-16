import { useCallback, useState } from 'react';
import { corridas, useAcao, useConsulta } from '@viex/api';
import type { Corrida } from '@viex/dominio';

// Por enquanto o app consulta a cada 2 s; depois isto vira WebSocket.
const INTERVALO_MS = 2000;

/** Caso de uso "acompanhar corrida": status ao vivo, pagar por QR ou em dinheiro, avaliar e cancelar. */
export function useAcompanharCorrida(id: string) {
  const buscar = useCallback(() => corridas.consultar(id), [id]);
  const consulta = useConsulta(buscar, INTERVALO_MS);
  const [atualizada, setAtualizada] = useState<Corrida | null>(null);
  const [pix, setPix] = useState<string | null>(null);
  const acao = useAcao();

  // A resposta da última ação vale até a próxima consulta chegar.
  const corrida = consulta.dados ?? atualizada;

  const aplicar = async (tarefa: () => Promise<Corrida | null>) => {
    const atualizada = await acao.executar(tarefa);
    if (atualizada) setAtualizada(atualizada);
    await consulta.recarregar();
  };

  /** O QR Pix só é gerado se o passageiro pedir. */
  const gerarPix = async () => {
    if (pix) return;
    const pixGerado = await acao.executar(() => corridas.pix(id));
    if (pixGerado) setPix(pixGerado.copiaECola);
  };

  // Onde está o motorista: só enquanto ele vem buscar ou está em viagem.
  const emCurso = corrida?.status === 'aceita' || corrida?.status === 'em_andamento';
  const buscarPosicao = useCallback(() => corridas.posicaoDoMotorista(id), [id]);
  const posicao = useConsulta(emCurso ? buscarPosicao : null, INTERVALO_MS);

  return {
    corrida,
    motorista: emCurso ? posicao.dados : null,
    pix, gerarPix,
    /** Passa a forma para dinheiro: durante a corrida ou, se pagaria ao motorista, no fim. */
    pagarEmDinheiro: () => aplicar(() => corridas.pagarEmDinheiro(id)),
    avaliar: (nota: number) => aplicar(() => corridas.avaliar(id, nota)),
    cancelar: () => aplicar(() => corridas.cancelar(id)),
    erro: acao.erro,
  };
}
