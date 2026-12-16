import { Cartao, Rotulo, Titulo, useTema } from '@viex/ui';

/** Um número do dia, com destaque escuro para o que pede ação. */
export function Indicador({ rotulo, valor, escuro }: { rotulo: string; valor: string; escuro?: boolean }) {
  const t = useTema();
  return (
    <Cartao style={[
      { flexGrow: 1, flexBasis: 150, gap: 4, borderTopWidth: 3, borderTopColor: t.dourado },
      escuro && { backgroundColor: t.escuro ? t.destaque : '#001B38' },
    ]}>
      <Rotulo cor={escuro ? '#E6D3A3' : t.textoSuave}>{rotulo}</Rotulo>
      <Titulo tamanho={26} style={escuro ? { color: '#F8F5EE' } : undefined}>{valor}</Titulo>
    </Cartao>
  );
}
