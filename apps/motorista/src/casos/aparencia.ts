import { useState } from 'react';
import { abismo, claro, fixarTema, mapa, noite, type Tema } from '@viex/ui';
import { armazenamento } from '@viex/ui/src/armazenamento';

/** Aparência do app do motorista: clara (padrão, cores do site), escura, escura azul ou mapa (tons do mapa claro). */
export type Aparencia = 'clara' | 'escura' | 'azul' | 'mapa';

const TEMAS: Record<Aparencia, Tema> = { clara: claro, escura: noite, azul: abismo, mapa };

const CHAVE = 'viex_motorista_aparencia';
let atual: Aparencia = 'clara';

function aplicar(aparencia: Aparencia) {
  atual = aparencia;
  fixarTema(TEMAS[aparencia]);
}

/** Chamado uma vez ao abrir o app: começa claro e troca se o motorista escolheu outro tema. */
export function carregarAparencia() {
  aplicar('clara');
  armazenamento.ler(CHAVE).then((salva) => { if (salva === 'escura' || salva === 'azul' || salva === 'mapa') aplicar(salva); }).catch(() => {});
}

/** Caso de uso "Configurações > Aparência": mostra e troca o tema, e lembra a escolha. */
export function useAparencia() {
  const [aparencia, setAparencia] = useState<Aparencia>(atual);
  const escolher = (nova: Aparencia) => {
    setAparencia(nova);
    aplicar(nova);
    armazenamento.gravar(CHAVE, nova).catch(() => {});
  };
  return { aparencia, escolher };
}
