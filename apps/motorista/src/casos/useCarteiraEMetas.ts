import { useCallback, useEffect, useState } from 'react';
import { motoristas, useAcao, useConsulta } from '@viex/api';
import { totaisDoExtrato } from '@viex/dominio';

import { useMotorista } from './sessao';

// Protótipo: recarga fixa de R$ 50. Depois vira Pix pelo gateway.
const RECARGA_PADRAO = 5000;

/** Caso de uso "carteira e metas": créditos, extrato, chave Pix e metas de bonificação. */
export function useCarteiraEMetas() {
  const { id } = useMotorista();
  const buscar = useCallback(async () => {
    if (!id) return null;
    const [metas, carteira, motorista] = await Promise.all([motoristas.metas(id), motoristas.carteira(id), motoristas.consultar(id)]);
    return { metas, carteira, chavePix: motorista?.chavePix ?? '' };
  }, [id]);
  const dados = useConsulta(id ? buscar : null);
  const [chave, setChave] = useState('');
  const acao = useAcao();

  const chaveSalva = dados.dados?.chavePix ?? '';
  useEffect(() => { setChave(chaveSalva); }, [chaveSalva]);

  const recarregarCreditos = async () => {
    if (!id) return;
    await acao.executar(() => motoristas.recarregarCreditos(id, RECARGA_PADRAO));
    await dados.recarregar();
  };

  const salvarChavePix = async () => {
    if (!id) return;
    await acao.executar(() => motoristas.definirChavePix(id, chave.trim()));
    await dados.recarregar();
  };

  return {
    metas: dados.dados?.metas ?? null,
    totais: totaisDoExtrato(dados.dados?.carteira?.lancamentos ?? null),
    chave, setChave,
    chaveJaSalva: chave.trim() !== '' && chave.trim() === chaveSalva,
    salvarChavePix, recarregarCreditos,
    erro: acao.erro ?? dados.erro,
  };
}
