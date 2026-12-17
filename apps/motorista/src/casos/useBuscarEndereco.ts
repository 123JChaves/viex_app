import { useEffect, useRef, useState } from 'react';
import { enderecos, useAcao } from '@viex/api';
import type { Endereco, Ponto, SugestaoEndereco } from '@viex/dominio';

/** Espera a pessoa parar de digitar antes de buscar (cada busca custa). */
const ESPERA_MS = 350;
const MINIMO_LETRAS = 3;

/** Texto aleatório que agrupa as buscas de um endereço (o Google cobra por sessão). */
const novaSessao = () => `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;

/** Caso de uso "buscar endereço": sugestões enquanto digita e o ponto do escolhido. */
export function useBuscarEndereco(perto: Ponto) {
  const [texto, setTexto] = useState('');
  const [sugestoes, setSugestoes] = useState<SugestaoEndereco[]>([]);
  const [buscando, setBuscando] = useState(false);
  const [erro, setErro] = useState<string | null>(null);
  const sessao = useRef(novaSessao());
  const ultimaBusca = useRef(0);
  const acao = useAcao();

  useEffect(() => {
    const termo = texto.trim();
    if (termo.length < MINIMO_LETRAS) {
      setSugestoes([]);
      setBuscando(false);
      return;
    }
    setBuscando(true);
    const numero = ++ultimaBusca.current;
    const espera = setTimeout(async () => {
      try {
        const lista = await enderecos.sugestoes(termo, perto, sessao.current);
        // Só vale a resposta da busca mais recente.
        if (numero === ultimaBusca.current) {
          setSugestoes(lista ?? []);
          setErro(null);
        }
      } catch (falha) {
        if (numero === ultimaBusca.current) setErro((falha as Error).message);
      } finally {
        if (numero === ultimaBusca.current) setBuscando(false);
      }
    }, ESPERA_MS);
    return () => clearTimeout(espera);
  }, [texto, perto.lat, perto.lng]);

  /** Busca o ponto exato da sugestão e fecha a sessão de busca. */
  const escolher = async (sugestao: SugestaoEndereco): Promise<Endereco | undefined> => {
    const endereco = await acao.executar(() => enderecos.detalhe(sugestao.id, sessao.current));
    sessao.current = novaSessao();
    return endereco ?? undefined;
  };

  return {
    texto, setTexto,
    sugestoes,
    buscando,
    poucasLetras: texto.trim().length > 0 && texto.trim().length < MINIMO_LETRAS,
    escolher,
    escolhendo: acao.ocupado,
    erro: acao.erro ?? erro,
  };
}
