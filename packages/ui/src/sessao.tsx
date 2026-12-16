import { createContext, ReactNode, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { acesso, definirToken, ErroApi, quandoPerderAcesso, type Acesso, type Papel, type Usuario } from '@viex/api';

import { armazenamento } from './armazenamento';

type Sessao = {
  /** Quem está logado; null = precisa entrar. */
  usuario: Usuario | null;
  /** true enquanto lê o login salvo no celular. */
  carregando: boolean;
  papel: Papel;
  entrou: (a: Acesso) => Promise<void>;
  sair: () => Promise<void>;
};

const Contexto = createContext<Sessao | null>(null);

/** Quem está usando o app. Só vale dentro do RaizViex com `papel`. */
export function useSessao(): Sessao & { usuario: Usuario } {
  const s = useContext(Contexto);
  if (!s?.usuario) throw new Error('useSessao fora de uma tela logada');
  return s as Sessao & { usuario: Usuario };
}

export function useSessaoOpcional() {
  return useContext(Contexto);
}

/**
 * Lê o login salvo, confere com a API e mantém o token no cliente HTTP.
 * Se a API recusar o token (vencido), volta para a tela de entrar.
 */
export function ProvedorSessao({ papel, children }: { papel: Papel; children: ReactNode }) {
  const chave = `viex.${papel}.token`;
  const [usuario, setUsuario] = useState<Usuario | null>(null);
  const [carregando, setCarregando] = useState(true);

  const sair = useCallback(async () => {
    definirToken(null);
    setUsuario(null);
    await armazenamento.apagar(chave).catch(() => undefined);
  }, [chave]);

  const entrou = useCallback(async (a: Acesso) => {
    definirToken(a.token);
    setUsuario({ papel: a.papel, id: a.id, nome: a.nome });
    await armazenamento.gravar(chave, JSON.stringify(a)).catch(() => undefined);
  }, [chave]);

  useEffect(() => {
    quandoPerderAcesso(() => void sair());
    let ativo = true;
    (async () => {
      const salvo = lerAcesso(await armazenamento.ler(chave).catch(() => null));
      if (!salvo || salvo.papel !== papel) return;
      definirToken(salvo.token);
      try {
        const eu = await acesso.eu();
        if (ativo && eu) setUsuario(eu);
      } catch (e) {
        // Token recusado: volta para o login. Sem internet: entra com o login salvo.
        if (e instanceof ErroApi && e.status === 401) await sair();
        else if (ativo) setUsuario({ papel: salvo.papel, id: salvo.id, nome: salvo.nome });
      }
    })().finally(() => ativo && setCarregando(false));
    return () => {
      ativo = false;
      quandoPerderAcesso(null);
    };
  }, [chave, papel, sair]);

  const valor = useMemo(() => ({ usuario, carregando, papel, entrou, sair }), [usuario, carregando, papel, entrou, sair]);
  return <Contexto.Provider value={valor}>{children}</Contexto.Provider>;
}

function lerAcesso(texto: string | null): Acesso | null {
  try {
    const a = texto ? (JSON.parse(texto) as Acesso) : null;
    return a?.token && a.id ? a : null;
  } catch {
    return null;
  }
}
