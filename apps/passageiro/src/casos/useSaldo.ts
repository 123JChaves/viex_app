import { useCallback } from 'react';
import { passageiros, useConsulta } from '@viex/api';

import { usePassageiroId } from './usePassageiroId';

/** Saldo VIEX do passageiro (null enquanto carrega). */
export function useSaldo() {
  const id = usePassageiroId();
  const buscar = useCallback(() => passageiros.consultar(id), [id]);
  const { dados } = useConsulta(buscar);
  return dados ? dados.carteira.saldo : null;
}
