import { ActivityIndicator, Pressable, StyleSheet, Text } from 'react-native';
import Svg, { Defs, LinearGradient, Rect, Stop } from 'react-native-svg';
import { fontes } from '@viex/ui';

/** Clareia (fator > 0) ou escurece (fator < 0) uma cor #RRGGBB. */
export function tom(cor: string, fator: number) {
  if (!/^#[0-9a-f]{6}$/i.test(cor)) return cor;
  const canal = (inicio: number) => {
    const valor = parseInt(cor.slice(inicio, inicio + 2), 16);
    const novo = fator > 0 ? valor + (255 - valor) * fator : valor * (1 + fator);
    return Math.round(novo).toString(16).padStart(2, '0');
  };
  return `#${canal(1)}${canal(3)}${canal(5)}`;
}

/** Botão de ficar online/offline: pílula com degradê, mais clara nas pontas e mais densa no centro. */
export function BotaoOnline({ texto, cor, ativo, ocupado, onPress }: {
  texto: string;
  cor: string;
  ativo: boolean;
  ocupado: boolean;
  onPress: () => void;
}) {
  return (
    <Pressable accessibilityRole="button" accessibilityState={{ disabled: !ativo }} disabled={!ativo} onPress={onPress}
      style={({ pressed }) => ({
        height: 60, borderRadius: 30, overflow: 'hidden', alignItems: 'center', justifyContent: 'center',
        opacity: ativo ? (pressed ? 0.9 : 1) : 0.6,
      })}>
      <Svg style={StyleSheet.absoluteFill}>
        <Defs>
          <LinearGradient id="fundo" x1="0" y1="0" x2="1" y2="0">
            <Stop offset="0" stopColor={tom(cor, 0.3)} />
            <Stop offset="0.5" stopColor={tom(cor, -0.15)} />
            <Stop offset="1" stopColor={tom(cor, 0.3)} />
          </LinearGradient>
        </Defs>
        <Rect width="100%" height="100%" fill="url(#fundo)" />
      </Svg>
      {ocupado
        ? <ActivityIndicator color="#fff" />
        : <Text style={{ fontFamily: fontes.textoForte, fontSize: 18, color: '#fff' }}>{texto}</Text>}
    </Pressable>
  );
}
