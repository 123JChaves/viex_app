import { useSessao } from '@viex/ui';

/** Motorista logado (id e nome vêm do login). */
export function useMotorista() {
  const { usuario, sair } = useSessao();
  return { id: usuario.id, nome: usuario.nome, sair };
}
