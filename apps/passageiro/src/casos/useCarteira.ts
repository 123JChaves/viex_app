import { useCallback, useEffect, useState } from 'react';
import { passageiros, useAcao, useConsulta } from '@viex/api';
import { reais } from '@viex/dominio';

import { usePassageiroId } from './usePassageiroId';

export const VALORES_DE_RECARGA = [2000, 5000, 10000, 20000];
export type Bandeira = 'visa' | 'mastercard' | 'elo';

/** Caso de uso "carteira do passageiro": cartões, simulação e recarga do saldo. */
export function useCarteira() {
  const id = usePassageiroId();
  const buscar = useCallback(() => passageiros.consultar(id), [id]);
  const passageiro = useConsulta(buscar);
  const [cartaoId, setCartaoId] = useState('');
  const [valor, setValor] = useState(5000);
  const [aviso, setAviso] = useState<string | null>(null);
  const acao = useAcao();

  const buscarSimulacao = useCallback(() => passageiros.simularRecarga(valor), [valor]);
  const simulacao = useConsulta(buscarSimulacao);

  const cartoes = passageiro.dados?.cartoes ?? [];
  useEffect(() => {
    if (!cartaoId && cartoes.length) setCartaoId(cartoes[0].id);
  }, [cartaoId, cartoes]);

  // Protótipo: o cartão de verdade será digitado no componente seguro do
  // gateway, que devolve um token. O VIEX nunca recebe o número do cartão.
  const adicionarCartao = async (bandeira: Bandeira, final: string) => {
    setAviso(null);
    const cartao = await acao.executar(() => passageiros.adicionarCartao(id, { token: 'tok_teste_' + Date.now(), bandeira, final }));
    if (!cartao) return false;
    setCartaoId(cartao.id);
    await passageiro.recarregar();
    return true;
  };

  const recarregar = async () => {
    setAviso(null);
    const recarga = await acao.executar(() => passageiros.recarregar(id, cartaoId, valor));
    if (recarga) {
      setAviso(`Recarga feita: ${reais(recarga.creditado)} entraram no seu saldo.`);
      await passageiro.recarregar();
    }
  };

  return {
    carregando: passageiro.dados === null && !passageiro.erro,
    saldo: passageiro.dados?.carteira.saldo ?? null,
    cartoes, cartaoId, setCartaoId,
    valor, setValor, simulacao: simulacao.dados,
    adicionarCartao, recarregar,
    ocupado: acao.ocupado,
    aviso,
    erro: acao.erro ?? passageiro.erro,
  };
}
