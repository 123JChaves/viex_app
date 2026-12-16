import { useCallback, useState } from 'react';
import { corridas, motoristas, useAcao, useConsulta, type AcaoDoMotorista } from '@viex/api';
import { CAMPO_MOURAO, type Corrida, type Metas, type Motorista } from '@viex/dominio';

import { useGps } from './useGps';
import { useMotorista } from './sessao';

// Por enquanto o app consulta a cada 2 s; depois isto vira WebSocket.
const INTERVALO_MS = 2000;

type Painel = { corrida: Corrida | null; metas: Metas | null; motorista: Motorista | null };

/** Caso de uso "trabalhar": ficar online, receber ofertas e conduzir a corrida. */
export function usePainel() {
  const { id, sair } = useMotorista();
  const buscar = useCallback(async (): Promise<Painel | null> => {
    if (!id) return null;
    const [corrida, metas, motorista] = await Promise.all([motoristas.corridaAtual(id), motoristas.metas(id), motoristas.consultar(id)]);
    return { corrida, metas, motorista };
  }, [id]);
  const painel = useConsulta(id ? buscar : null, INTERVALO_MS);
  // Enquanto não sabe o que o servidor diz, segue o que veio dele; depois, o que o motorista escolheu.
  const [escolha, setEscolha] = useState<boolean | null>(null);
  const online = escolha ?? painel.dados?.motorista?.online ?? false;
  const acao = useAcao();
  const gps = useGps(id, online);

  const corrida = painel.dados?.corrida ?? null;
  const executar = async (tarefa: () => Promise<unknown>) => {
    await acao.executar(tarefa);
    await painel.recarregar();
  };

  const agir = (acaoEscolhida: AcaoDoMotorista) => corrida && id && executar(() => corridas.acaoDoMotorista(corrida.id, acaoEscolhida));

  /** Finaliza e devolve o id da corrida, para abrir a tela de cobrança. */
  const finalizar = async () => {
    if (!corrida || !id) return undefined;
    const finalizada = await acao.executar(() => corridas.acaoDoMotorista(corrida.id, 'finalizar'));
    await painel.recarregar();
    return finalizada?.id;
  };

  const alternarOnline = () =>
    id && executar(async () => {
      // Sem GPS ainda, o centro de Campo Mourão (a posição chega em seguida).
      await motoristas.definirOnline(id, !online, gps.posicao ?? CAMPO_MOURAO);
      setEscolha(!online);
    });

  return {
    pronto: !!painel.dados?.motorista?.aprovado,
    motorista: painel.dados?.motorista ?? null,
    sair,
    carregando: painel.dados === null,
    online, alternarOnline,
    posicao: gps.posicao,
    gpsNegado: gps.negado,
    metas: painel.dados?.metas ?? null,
    oferta: corrida?.status === 'procurando' ? corrida : null,
    atual: corrida && corrida.status !== 'procurando' ? corrida : null,
    aceitar: () => agir('aceitar'),
    recusar: () => agir('rejeitar'),
    cancelar: () => agir('cancelar-motorista'),
    iniciar: () => agir('iniciar'),
    finalizar,
    ocupado: acao.ocupado,
    recarregar: painel.recarregar,
    erro: acao.erro ?? painel.erro,
  };
}
