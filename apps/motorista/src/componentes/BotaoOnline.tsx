import { useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Animated, Easing, Pressable, StyleSheet, Text } from 'react-native';
import Svg, { Defs, LinearGradient, Rect, Stop } from 'react-native-svg';
import { fontes } from '@viex/ui';

/** Clareia (fator > 0) ou escurece (fator < 0) uma cor #RRGGBB. */
function tom(cor: string, fator: number) {
  if (!/^#[0-9a-f]{6}$/i.test(cor)) return cor;
  const canal = (inicio: number) => {
    const valor = parseInt(cor.slice(inicio, inicio + 2), 16);
    const novo = fator > 0 ? valor + (255 - valor) * fator : valor * (1 + fator);
    return Math.round(novo).toString(16).padStart(2, '0');
  };
  return `#${canal(1)}${canal(3)}${canal(5)}`;
}

/**
 * Botão de ficar online/offline: pílula com degradê, um reflexo claro em cima
 * e um brilho que passa de um lado ao outro de tempos em tempos.
 */
export function BotaoOnline({ texto, cor, ativo, ocupado, onPress }: {
  texto: string;
  cor: string;
  ativo: boolean;
  ocupado: boolean;
  onPress: () => void;
}) {
  const [largura, setLargura] = useState(0);
  const brilho = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    if (!ativo || !largura) return;
    const laco = Animated.loop(Animated.sequence([
      Animated.timing(brilho, { toValue: 1, duration: 1100, easing: Easing.inOut(Easing.quad), useNativeDriver: true }),
      Animated.delay(1800),
      Animated.timing(brilho, { toValue: 0, duration: 0, useNativeDriver: true }),
    ]));
    laco.start();
    return () => laco.stop();
  }, [ativo, largura, brilho]);

  const deslocamento = brilho.interpolate({ inputRange: [0, 1], outputRange: [-120, largura + 40] });

  return (
    <Pressable accessibilityRole="button" accessibilityState={{ disabled: !ativo }} disabled={!ativo} onPress={onPress}
      onLayout={(evento) => setLargura(evento.nativeEvent.layout.width)}
      style={({ pressed }) => ({
        height: 60, borderRadius: 30, overflow: 'hidden', alignItems: 'center', justifyContent: 'center',
        opacity: ativo ? 1 : 0.6, transform: [{ scale: pressed ? 0.98 : 1 }],
        shadowColor: cor, shadowOpacity: 0.55, shadowRadius: 12, shadowOffset: { width: 0, height: 4 }, elevation: 6,
      })}>
      <Svg style={StyleSheet.absoluteFill}>
        <Defs>
          <LinearGradient id="fundo" x1="0" y1="0" x2="0" y2="1">
            <Stop offset="0" stopColor={tom(cor, 0.22)} />
            <Stop offset="0.55" stopColor={cor} />
            <Stop offset="1" stopColor={tom(cor, -0.25)} />
          </LinearGradient>
          <LinearGradient id="reflexo" x1="0" y1="0" x2="0" y2="1">
            <Stop offset="0" stopColor="#fff" stopOpacity="0.35" />
            <Stop offset="1" stopColor="#fff" stopOpacity="0" />
          </LinearGradient>
        </Defs>
        <Rect width="100%" height="100%" fill="url(#fundo)" />
        <Rect x="4%" y="3" width="92%" height="45%" rx="22" fill="url(#reflexo)" />
      </Svg>
      {ativo && (
        <Animated.View pointerEvents="none" style={{ position: 'absolute', top: -10, bottom: -10, width: 60, transform: [{ translateX: deslocamento }, { rotate: '20deg' }], left: 0 }}>
          <Svg style={StyleSheet.absoluteFill}>
            <Defs>
              <LinearGradient id="faixa" x1="0" y1="0" x2="1" y2="0">
                <Stop offset="0" stopColor="#fff" stopOpacity="0" />
                <Stop offset="0.5" stopColor="#fff" stopOpacity="0.45" />
                <Stop offset="1" stopColor="#fff" stopOpacity="0" />
              </LinearGradient>
            </Defs>
            <Rect width="100%" height="100%" fill="url(#faixa)" />
          </Svg>
        </Animated.View>
      )}
      {ocupado
        ? <ActivityIndicator color="#fff" />
        : <Text style={{ fontFamily: fontes.textoForte, fontSize: 18, color: '#fff', textShadowColor: 'rgba(0,0,0,0.25)', textShadowRadius: 3, textShadowOffset: { width: 0, height: 1 } }}>{texto}</Text>}
    </Pressable>
  );
}
