import { useCallback } from 'react';
import { corridas, motoristas, useAcao, useConsulta } from '@viex/api';
import type { Corrida } from '@viex/dominio';

import { useMotorista } from './sessao';

// As pendências valem 5 minutos a partir do pedido do passageiro (regra do servidor).
export const VALIDADE_PENDENCIA_MS = 5 * 60 * 1000;
const INTERVALO_MS = 5000;

/** Minutos que faltam para a chamada sair da lista (arredonda para cima). */
export const minutosRestantes = (corrida: Corrida, agora = Date.now()) =>
  Math.max(0, Math.ceil((new Date(corrida.criadaEm).getTime() + VALIDADE_PENDENCIA_MS - agora) / 60000));

/** Caso de uso "pendências": chamadas que o motorista não assumiu e ainda estão livres. */
export function usePendencias() {
  const { id } = useMotorista();
  const buscar = useCallback(async () => (id ? motoristas.pendencias(id) : null), [id]);
  const consulta = useConsulta(id ? buscar : null, INTERVALO_MS);
  const acao = useAcao();

  /** Assume a chamada; devolve true se deu certo (a corrida aparece na tela inicial). */
  const assumir = async (corridaId: string) => {
    const assumida = await acao.executar(() => corridas.acaoDoMotorista(corridaId, 'assumir'));
    await consulta.recarregar();
    return !!assumida;
  };

  return {
    pendencias: consulta.dados ?? [],
    carregando: consulta.dados === null && !consulta.erro,
    assumir,
    ocupado: acao.ocupado,
    erro: acao.erro ?? consulta.erro,
  };
}
