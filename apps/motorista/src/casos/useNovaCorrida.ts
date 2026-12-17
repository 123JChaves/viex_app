import { useEffect, useState } from 'react';
import { motoristas, useAcao } from '@viex/api';
import { MAX_PARADAS, MAX_PASSAGEIROS, type Corrida, type Endereco, type FormaPagamento } from '@viex/dominio';

import { useMinhaLocalizacao } from './useMinhaLocalizacao';
import { useMotorista } from './sessao';

/** Um ponto escolhido: onde fica e o texto do endereço. */
export type Local = Endereco;

/** Destino mais até 3 endereços adicionais. */
const MAX_ENDERECOS = 1 + MAX_PARADAS;

/**
 * Caso de uso "abrir a maçaneta": a origem vem do GPS do celular; o motorista
 * digita o destino e, se quiser, até 3 endereços adicionais (a corrida passa
 * por eles na ordem da tela). Diz quantos passageiros (até 4) e como pagam.
 */
export function useNovaCorrida() {
  const { id } = useMotorista();
  const gps = useMinhaLocalizacao();
  const [origem, setOrigem] = useState<Local>(gps.local);
  const [origemTrocada, setOrigemTrocada] = useState(false);
  const [enderecos, setEnderecos] = useState<(Local | null)[]>([null]);
  const [passageiros, setPassageiros] = useState(1);
  const [forma, setForma] = useState<FormaPagamento>('pix_motorista');
  const acao = useAcao();

  // A origem acompanha o GPS até o motorista trocar à mão.
  useEffect(() => {
    if (!origemTrocada) setOrigem(gps.local);
  }, [gps.local, origemTrocada]);

  const trocarOrigem = (local: Local) => {
    setOrigem(local);
    setOrigemTrocada(true);
  };
  const definirEndereco = (indice: number, local: Local | null) =>
    setEnderecos((lista) => lista.map((atual, posicao) => (posicao === indice ? local : atual)));
  const podeAdicionar = enderecos.length < MAX_ENDERECOS;
  const adicionar = () => podeAdicionar && setEnderecos((lista) => [...lista, null]);
  const remover = (indice: number) => setEnderecos((lista) => lista.filter((_, posicao) => posicao !== indice));

  const escolhidos = enderecos.filter((local): local is Local => !!local);

  /** Abre a corrida e devolve ela (ou undefined, com o erro em `erro`). */
  const abrir = async (): Promise<Corrida | undefined> => {
    if (!id || escolhidos.length === 0) return undefined;
    const destino = escolhidos[escolhidos.length - 1];
    const paradas = escolhidos.slice(0, -1);
    const aberta = await acao.executar(() => motoristas.abrirCorrida(id, {
      origem: origem.ponto, destino: destino.ponto,
      paradas: paradas.map((parada) => ({ ponto: parada.ponto, endereco: parada.texto })),
      passageiros: Math.min(Math.max(passageiros, 1), MAX_PASSAGEIROS), formaPagamento: forma,
      enderecoOrigem: origem.texto, enderecoDestino: destino.texto,
    }));
    return aberta ?? undefined;
  };

  return {
    origem, trocarOrigem, usandoGps: gps.usandoGps,
    enderecos, definirEndereco, podeAdicionar, adicionar, remover,
    passageiros, setPassageiros, forma, setForma,
    podeAbrir: escolhidos.length > 0 && !acao.ocupado,
    abrir, abrindo: acao.ocupado, erro: acao.erro,
  };
}
