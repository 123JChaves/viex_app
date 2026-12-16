import { useCallback, useState } from 'react';
import { corridas, useAcao, useConsulta } from '@viex/api';
import { saldoCobre, type Categoria, type Endereco, type FormaPagamento } from '@viex/dominio';

import { useSaldo } from './useSaldo';

/** Caso de uso "pedir corrida": estimar preços, escolher categoria e forma de pagamento, confirmar. */
export function usePedirCorrida(origem: Endereco, destino: Endereco) {
  const { lat, lng } = destino.ponto;
  const { lat: origemLat, lng: origemLng } = origem.ponto;
  const buscarEstimativas = useCallback(
    () => corridas.estimar({ lat: origemLat, lng: origemLng }, { lat, lng }),
    [origemLat, origemLng, lat, lng],
  );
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
        categoria, origem: { lat: origemLat, lng: origemLng }, destino: { lat, lng }, formaPagamento: forma,
        enderecoOrigem: origem.texto.slice(0, 200), enderecoDestino: destino.texto.slice(0, 200),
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
