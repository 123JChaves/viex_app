import { Cabecalho, Cartao, Opcoes, Rotulo, Tela, Texto } from '@viex/ui';

import { useAparencia, type Aparencia } from '../casos/aparencia';

const APARENCIAS: { valor: Aparencia; rotulo: string }[] = [
  { valor: 'clara', rotulo: 'Claro' },
  { valor: 'escura', rotulo: 'Escuro' },
  { valor: 'azul', rotulo: 'Escuro azul' },
  { valor: 'mapa', rotulo: 'Mapa' },
];

/** Configurações do app do motorista (entrada pelo menu). */
export default function Configuracoes() {
  const { aparencia, escolher } = useAparencia();
  return (
    <Tela>
      <Cabecalho titulo="Configurações" />
      <Cartao>
        <Rotulo>Tema</Rotulo>
        <Opcoes opcoes={APARENCIAS} valor={aparencia} onChange={escolher} />
        <Texto suave tamanho={12}>O app lembra a sua escolha.</Texto>
      </Cartao>
    </Tela>
  );
}
