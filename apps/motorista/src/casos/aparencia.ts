import { useState } from 'react';
import { fixarTema, gelo, noite } from '@viex/ui';
import { armazenamento } from '@viex/ui/src/armazenamento';

/** Aparência do app do motorista: clara (branco e gelo, padrão) ou escura. */
export type Aparencia = 'clara' | 'escura';

const CHAVE = 'viex_motorista_aparencia';
let atual: Aparencia = 'clara';

function aplicar(aparencia: Aparencia) {
  atual = aparencia;
  fixarTema(aparencia === 'escura' ? noite : gelo);
}

/** Chamado uma vez ao abrir o app: começa claro e troca se o motorista escolheu o escuro. */
export function carregarAparencia() {
  aplicar('clara');
  armazenamento.ler(CHAVE).then((salva) => { if (salva === 'escura') aplicar('escura'); }).catch(() => {});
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
