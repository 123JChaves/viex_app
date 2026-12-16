// Ganchos React genéricos para consultar a API e executar ações. Servem aos
// apps Expo e ao painel web (não dependem de React Native nem do DOM).
import { useCallback, useEffect, useState } from 'react';
import { ErroApi } from './http';

const MENSAGEM_SEM_SERVIDOR = 'Não foi possível falar com o servidor. Ele está rodando?';

/**
 * Busca dados e repete a cada `intervaloMs` (0 = busca uma vez só).
 * Passe `buscar` memorizado (useCallback): quando ele muda, busca de novo.
 * Com `buscar` null, espera (por exemplo, até saber o id do motorista).
 */
export function useConsulta<T>(buscar: (() => Promise<T | null>) | null, intervaloMs = 0) {
  const [dados, setDados] = useState<T | null>(null);
  const [erro, setErro] = useState<string | null>(null);
  const [atualizadoEm, setAtualizadoEm] = useState<Date | null>(null);

  const recarregar = useCallback(async () => {
    if (!buscar) return;
    try {
      setDados(await buscar());
      setErro(null);
      setAtualizadoEm(new Date());
    } catch (erro) {
      setErro(erro instanceof ErroApi ? erro.message : MENSAGEM_SEM_SERVIDOR);
    }
  }, [buscar]);

  useEffect(() => {
    recarregar();
    if (!buscar || !intervaloMs) return;
    const timer = setInterval(recarregar, intervaloMs);
    return () => clearInterval(timer);
  }, [buscar, recarregar, intervaloMs]);

  return { dados, erro, atualizadoEm, recarregar };
}

/** Executa ações que mudam algo, guardando "ocupado" e a mensagem de erro. */
export function useAcao() {
  const [ocupado, setOcupado] = useState(false);
  const [erro, setErro] = useState<string | null>(null);

  const executar = useCallback(async <T,>(acao: () => Promise<T>): Promise<T | undefined> => {
    setErro(null);
    setOcupado(true);
    try {
      return await acao();
    } catch (erro) {
      setErro((erro as Error).message);
      return undefined;
    } finally {
      setOcupado(false);
    }
  }, []);

  return { executar, ocupado, erro, limparErro: () => setErro(null) };
}
