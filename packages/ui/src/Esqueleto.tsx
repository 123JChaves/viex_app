// Caixas de carregamento com brilho animado ("skeleton"): aparecem no lugar
// do conteúdo enquanto os dados chegam, com a mesma forma do que vai surgir.
import { ReactNode, useEffect, useId, useRef, useState } from 'react';
import { Animated, Easing, StyleProp, View, ViewStyle } from 'react-native';
import Svg, { Defs, LinearGradient, Rect, Stop } from 'react-native-svg';

import { usarDriverNativo } from './animacao';
import { useTema } from './tema';

const DURACAO_MS = 1300;

/** Uma caixa com o brilho passando da esquerda para a direita. */
export function Esqueleto({ largura = '100%', altura = 14, raio = 8, style }: {
  largura?: number | `${number}%`;
  altura?: number;
  raio?: number;
  style?: StyleProp<ViewStyle>;
}) {
  const t = useTema();
  const id = 'brilho' + useId().replace(/[^a-zA-Z0-9]/g, '');
  const [w, setW] = useState(0);
  const x = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    if (!w) return;
    const laco = Animated.loop(
      Animated.timing(x, { toValue: 1, duration: DURACAO_MS, easing: Easing.inOut(Easing.ease), useNativeDriver: usarDriverNativo }),
    );
    laco.start();
    return () => laco.stop();
  }, [w, x]);

  const faixa = Math.max(80, w * 0.6);
  const base = t.escuro ? 'rgba(230,211,163,0.12)' : 'rgba(161,138,84,0.18)';
  const brilho = t.escuro ? '#E6D3A3' : '#FFFFFF';

  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      onLayout={(e) => setW(e.nativeEvent.layout.width)}
      style={[{ width: largura, height: altura, borderRadius: raio, backgroundColor: base, overflow: 'hidden' }, style]}
    >
      {w > 0 && (
        <Animated.View
          style={{
            position: 'absolute', top: 0, bottom: 0, width: faixa,
            transform: [{ translateX: x.interpolate({ inputRange: [0, 1], outputRange: [-faixa, w] }) }],
          }}
        >
          <Svg width="100%" height="100%">
            <Defs>
              <LinearGradient id={id} x1="0" y1="0" x2="1" y2="0">
                <Stop offset="0" stopColor={brilho} stopOpacity={0} />
                <Stop offset="0.5" stopColor={brilho} stopOpacity={t.escuro ? 0.16 : 0.75} />
                <Stop offset="1" stopColor={brilho} stopOpacity={0} />
              </LinearGradient>
            </Defs>
            <Rect x="0" y="0" width="100%" height="100%" fill={`url(#${id})`} />
          </Svg>
        </Animated.View>
      )}
    </View>
  );
}

/** Um cartão vazio com rótulo, valor e linhas de texto, no formato dos cartões do app. */
export function CartaoEsqueleto({ linhas = 1, valor = true, destaque, altura, style }: {
  linhas?: number;
  valor?: boolean;
  destaque?: boolean;
  altura?: number;
  style?: StyleProp<ViewStyle>;
}) {
  const t = useTema();
  return (
    <View style={[{ backgroundColor: destaque ? t.destaque : t.superficie, borderRadius: 16, padding: 16, gap: 10, minHeight: altura }, style]}>
      <Esqueleto largura="35%" altura={10} />
      {valor && <Esqueleto largura="55%" altura={26} raio={10} />}
      {Array.from({ length: linhas }, (_, i) => (
        <Esqueleto key={i} largura={i === linhas - 1 ? '70%' : '100%'} altura={11} />
      ))}
    </View>
  );
}

/** Mostra o esqueleto enquanto `pronto` é falso e faz o conteúdo surgir suavemente. */
export function Carregando({ pronto, esqueleto, children }: { pronto: boolean; esqueleto: ReactNode; children: ReactNode }) {
  return pronto ? <Surgir>{children}</Surgir> : <>{esqueleto}</>;
}

/** Entrada suave: o conteúdo aparece subindo um pouco, sem "piscar". */
export function Surgir({ children, atraso = 0, style }: { children: ReactNode; atraso?: number; style?: StyleProp<ViewStyle> }) {
  const v = useRef(new Animated.Value(0)).current;
  useEffect(() => {
    Animated.timing(v, { toValue: 1, duration: 320, delay: atraso, easing: Easing.out(Easing.cubic), useNativeDriver: usarDriverNativo }).start();
  }, [v, atraso]);
  return (
    <Animated.View style={[{ opacity: v, transform: [{ translateY: v.interpolate({ inputRange: [0, 1], outputRange: [8, 0] }) }] }, style]}>
      {children}
    </Animated.View>
  );
}
