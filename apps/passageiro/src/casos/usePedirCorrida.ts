import { useCallback, useState } from 'react';
import { corridas, useAcao, useConsulta } from '@viex/api';
import { CAMPO_MOURAO, saldoCobre, type Categoria, type FormaPagamento, type Ponto } from '@viex/dominio';

import { useSaldo } from './useSaldo';

// Até termos busca de endereço (Google Places), origem e destino são fixos.
const ORIGEM = CAMPO_MOURAO;
const DESTINO_DEMO: Ponto = { lat: -24.06, lng: -52.39 };
const ENDERECO_ORIGEM = 'Centro de Campo Mourão';
const ENDERECO_DESTINO_DEMO = 'Ponto de demonstração';

/** Caso de uso "pedir corrida": estimar preços, escolher categoria e forma de pagamento, confirmar. */
export function usePedirCorrida() {
  const buscarEstimativas = useCallback(() => corridas.estimar(ORIGEM, DESTINO_DEMO), []);
  const estimativas = useConsulta(buscarEstimativas);
  const saldo = useSaldo() ?? 0;
  const [categoria, setCategoria] = useState<Categoria>('executivo');
  const [forma, setForma] = useState<FormaPagamento>('pix_motorista');
  const acao = useAcao();

  const lista = estimativas.dados ?? [];
  const preco = lista.find((estimativa) => estimativa.categoria === categoria)?.preco ?? 0;
  const saldoInsuficiente = !saldoCobre(forma, saldo, preco);

  /** Pede a corrida e devolve o id dela (ou undefined se falhou). */
  const confirmar = async () => {
    const criada = await acao.executar(() =>
      corridas.solicitar({
        categoria, origem: ORIGEM, destino: DESTINO_DEMO, formaPagamento: forma,
        enderecoOrigem: ENDERECO_ORIGEM, enderecoDestino: ENDERECO_DESTINO_DEMO,
      }),
    );
    return criada?.id;
  };

  return {
    carregando: estimativas.dados === null && !estimativas.erro,
    estimativas: lista,
    categoria, setCategoria,
    forma, setForma,
    saldo, saldoInsuficiente,
    podeConfirmar: lista.length > 0 && !saldoInsuficiente,
    confirmar,
    enviando: acao.ocupado,
    erro: acao.erro ?? estimativas.erro,
  };
}
