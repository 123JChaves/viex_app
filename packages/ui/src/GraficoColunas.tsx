import Svg, { Line, Rect, Text as SvgText } from 'react-native-svg';

import { fontes, useTema } from './tema';

type Props = {
  valores: number[];
  rotulos: string[];
  /** Índice destacado (período atual). */
  atual?: number;
  largura?: number;
  altura?: number;
  rotuloAtual?: string;
};

/** Colunas simples: cada coluna é o ganho de um período; o atual fica em dourado forte. */
export function GraficoColunas({ valores, rotulos, atual = valores.length - 1, largura = 330, altura = 180, rotuloAtual }: Props) {
  const tema = useTema();
  const topo = 22;
  const base = altura - 4;
  const max = Math.max(1, ...valores) * 1.05;
  const passo = largura / Math.max(1, valores.length);
  const lc = Math.max(4, Math.min(26, passo * 0.62));
  return (
    <Svg width={largura} height={altura + 20} accessibilityLabel="Gráfico de colunas dos ganhos">
      {[0, 1, 2, 3, 4].map((divisao) => {
        const posicaoY = topo + ((base - topo) * divisao) / 4;
        return <Line key={divisao} x1={0} x2={largura} y1={posicaoY} y2={posicaoY} stroke={tema.escuro ? 'rgba(248,245,238,0.10)' : '#EBE6DA'} strokeWidth={1} />;
      })}
      {valores.map((valor, indice) => {
        const altura = (valor / max) * (base - topo);
        const cx = passo * indice + passo / 2;
        return (
          <Rect key={indice} x={cx - lc / 2} y={base - altura} width={lc} height={altura} rx={Math.min(6, lc / 2)} fill={indice === atual ? tema.colunaAtual : tema.coluna} />
        );
      })}
      {rotuloAtual && valores[atual] !== undefined && (
        <SvgText
          x={Math.min(Math.max(passo * atual + passo / 2, 24), largura - 24)}
          y={base - (valores[atual] / max) * (base - topo) - 7}
          fontSize={10}
          fontFamily={fontes.textoForte}
          fill={tema.texto}
          textAnchor="middle"
        >
          {rotuloAtual}
        </SvgText>
      )}
      {rotulos.map((rotulo, indice) =>
        rotulo ? (
          <SvgText key={indice} x={passo * indice + passo / 2} y={altura + 14} fontSize={10} fontFamily={fontes.texto} fill={tema.textoSuave} textAnchor="middle">
            {rotulo}
          </SvgText>
        ) : null,
      )}
    </Svg>
  );
}
