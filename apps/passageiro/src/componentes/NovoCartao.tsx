import { useState } from 'react';
import { Botao, Campo, Cartao, Opcoes, Texto } from '@viex/ui';

import type { Bandeira } from '../casos/useCarteira';

const bandeiras: { valor: Bandeira; rotulo: string }[] = [
  { valor: 'visa', rotulo: 'Visa' },
  { valor: 'mastercard', rotulo: 'Mastercard' },
  { valor: 'elo', rotulo: 'Elo' },
];

/** Protótipo do cadastro de cartão: depois entra o formulário seguro do gateway. */
export function NovoCartao({ onAdicionar }: { onAdicionar: (bandeira: Bandeira, final: string) => Promise<boolean> }) {
  const [bandeira, setBandeira] = useState<Bandeira>('visa');
  const [final, setFinal] = useState('');
  return (
    <Cartao>
      <Opcoes opcoes={bandeiras} valor={bandeira} onChange={setBandeira} />
      <Campo rotulo="4 últimos dígitos do cartão" placeholder="4 últimos dígitos (teste)" teclado="number-pad"
        valor={final} onChange={(texto) => setFinal(texto.replace(/\D/g, '').slice(0, 4))} />
      <Texto suave tamanho={11}>
        Protótipo: aqui entrará o formulário seguro do gateway de pagamento. O app nunca guarda o número do cartão.
      </Texto>
      <Botao titulo="Adicionar cartão" variante="contorno" desabilitado={final.length !== 4}
        onPress={async () => { if (await onAdicionar(bandeira, final)) setFinal(''); }} />
    </Cartao>
  );
}
