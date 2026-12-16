import { createContext, ReactNode, useCallback, useContext, useEffect, useState } from 'react';
import { acesso, definirToken, quandoPerderAcesso, type Acesso } from '@viex/api';

// O login do admin fica só nesta aba do navegador (sessionStorage): fechou, sai.
const CHAVE = 'viex.admin.token';

type Sessao = { nome: string | null; carregando: boolean; entrou: (acesso: Acesso) => void; sair: () => void };
const Contexto = createContext<Sessao>({ nome: null, carregando: true, entrou: () => {}, sair: () => {} });

export const useSessao = () => useContext(Contexto);

export function ProvedorSessao({ children }: { children: ReactNode }) {
  const [nome, setNome] = useState<string | null>(null);
  const [carregando, setCarregando] = useState(true);

  const sair = useCallback(() => {
    definirToken(null);
    sessionStorage.removeItem(CHAVE);
    setNome(null);
  }, []);

  const entrou = useCallback((acesso: Acesso) => {
    definirToken(acesso.token);
    sessionStorage.setItem(CHAVE, acesso.token);
    setNome(acesso.nome);
  }, []);

  useEffect(() => {
    quandoPerderAcesso(sair);
    const salvo = sessionStorage.getItem(CHAVE);
    if (!salvo) {
      setCarregando(false);
      return;
    }
    definirToken(salvo);
    acesso.eu()
      .then((eu) => (eu?.papel === 'admin' ? setNome(eu.nome) : sair()))
      .catch(() => sair())
      .finally(() => setCarregando(false));
  }, [sair]);

  return <Contexto.Provider value={{ nome, carregando, entrou, sair }}>{children}</Contexto.Provider>;
}
