import { useSessao } from '@viex/ui';

/** Id do passageiro logado. */
export const usePassageiroId = () => useSessao().usuario.id;
