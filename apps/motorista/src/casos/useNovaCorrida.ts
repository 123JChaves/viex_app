import { useEffect, useState } from 'react';
import { enderecos, motoristas, useAcao } from '@viex/api';
import { MAX_PARADAS, MAX_PASSAGEIROS, type Corrida, type Endereco, type FormaPagamento, type Ponto } from '@viex/dominio';

import { useMotorista } from './sessao';

/** Um ponto escolhido: onde fica e o texto do endereço. */
export type Local = { ponto: Ponto; texto: string };

/** Qual ponto o motorista está escolhendo agora. */
export type Escolhendo = 'origem' | 'destino' | number | null;

/**
 * Caso de uso "ligar a bandeira": o motorista marca origem (começa onde ele
 * está), destino e até 3 paradas, diz quantos passageiros (até 4) e como vão
 * pagar, e abre a corrida já em andamento.
 */
export function useNovaCorrida(posicao: Ponto) {
  const { id } = useMotorista();
  const [origem, setOrigem] = useState<Local>({ ponto: posicao, texto: 'Onde você está agora' });
  const [destino, setDestino] = useState<Local | null>(null);
  const [paradas, setParadas] = useState<Local[]>([]);
  const [passageiros, setPassageiros] = useState(1);
  const [forma, setForma] = useState<FormaPagamento>('pix_motorista');
  const [escolhendo, setEscolhendo] = useState<Escolhendo>(null);
  const acao = useAcao();

  // Troca "Onde você está agora" pelo endereço de verdade, quando o mapa responde.
  useEffect(() => {
    let ativo = true;
    enderecos.doPonto(posicao)
      .then((endereco) => { if (ativo && endereco?.texto) setOrigem((atual) => (atual.ponto === posicao ? { ponto: posicao, texto: endereco.texto } : atual)); })
      .catch(() => {});
    return () => { ativo = false; };
  }, [posicao]);

  /** Guarda o endereço escolhido no ponto que estava sendo escolhido. */
  const escolher = (endereco: Endereco) => {
    const local = { ponto: endereco.ponto, texto: endereco.texto };
    if (escolhendo === 'origem') setOrigem(local);
    else if (escolhendo === 'destino') setDestino(local);
    else if (typeof escolhendo === 'number') {
      setParadas((lista) => (escolhendo < lista.length ? lista.map((parada, indice) => (indice === escolhendo ? local : parada)) : [...lista, local]));
    }
    setEscolhendo(null);
  };

  const podeAdicionarParada = paradas.length < MAX_PARADAS;
  const removerParada = (indice: number) => setParadas((lista) => lista.filter((_, posicaoNaLista) => posicaoNaLista !== indice));

  /** Abre a corrida e devolve ela (ou undefined, com o erro em `erro`). */
  const abrir = async (): Promise<Corrida | undefined> => {
    if (!id || !destino) return undefined;
    const aberta = await acao.executar(() => motoristas.abrirCorrida(id, {
      origem: origem.ponto, destino: destino.ponto,
      paradas: paradas.map((parada) => ({ ponto: parada.ponto, endereco: parada.texto })),
      passageiros: Math.min(Math.max(passageiros, 1), MAX_PASSAGEIROS), formaPagamento: forma,
      enderecoOrigem: origem.texto, enderecoDestino: destino.texto,
    }));
    return aberta ?? undefined;
  };

  return {
    origem, destino, paradas, passageiros, setPassageiros, forma, setForma,
    escolhendo, setEscolhendo, escolher, podeAdicionarParada, removerParada,
    podeAbrir: !!destino && !acao.ocupado,
    abrir, abrindo: acao.ocupado, erro: acao.erro,
  };
}
