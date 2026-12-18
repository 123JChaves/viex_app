// Abertura animada: a marca do VIEX surge sobre o fundo do tema, uma linha
// na cor de destaque do tema se abre embaixo dela, o nome aparece e a tela
// some, revelando o app. Nos temas claros o nome é o da logo oficial (VI
// azul-marinho, EX dourado); nos escuros ele vem na cor do texto do tema.
import { useEffect, useRef } from 'react';
import { Animated, Easing, Image, StyleSheet } from 'react-native';

import { usarDriverNativo } from './animacao';
import { useTema } from './tema';

const NOME = require('../assets/nome-viex.png');

export function AberturaViex({ aoTerminar }: { aoTerminar: () => void }) {
  const tema = useTema();
  const logo = useRef(new Animated.Value(0)).current;
  const linha = useRef(new Animated.Value(0)).current;
  const nome = useRef(new Animated.Value(0)).current;
  const saida = useRef(new Animated.Value(1)).current;

  useEffect(() => {
    const driverNativo = usarDriverNativo;
    const anim = Animated.sequence([
      Animated.timing(logo, { toValue: 1, duration: 700, easing: Easing.out(Easing.back(1.4)), useNativeDriver: driverNativo }),
      Animated.parallel([
        // A largura da linha não roda no driver nativo; a escala roda.
        Animated.timing(linha, { toValue: 1, duration: 500, easing: Easing.out(Easing.cubic), useNativeDriver: driverNativo }),
        Animated.timing(nome, { toValue: 1, duration: 500, delay: 120, easing: Easing.out(Easing.cubic), useNativeDriver: driverNativo }),
      ]),
      Animated.delay(450),
      Animated.timing(saida, { toValue: 0, duration: 380, easing: Easing.in(Easing.cubic), useNativeDriver: driverNativo }),
    ]);
    anim.start(({ finished }) => finished && aoTerminar());
    return () => anim.stop();
  }, [logo, linha, nome, saida, aoTerminar]);

  return (
    <Animated.View
      accessibilityLabel="VIEX"
      style={[StyleSheet.absoluteFill, {
        backgroundColor: tema.fundo, alignItems: 'center', justifyContent: 'center', gap: 18,
        opacity: saida,
        transform: [{ scale: saida.interpolate({ inputRange: [0, 1], outputRange: [1.06, 1] }) }],
      }]}
    >
      <Animated.View style={{
        opacity: logo,
        transform: [{ scale: logo.interpolate({ inputRange: [0, 1], outputRange: [0.7, 1] }) }],
      }}>
        <Image source={tema.marca} style={{ width: 128, height: 128 * (212 / 378) }} resizeMode="contain" />
      </Animated.View>
      <Animated.View style={{ width: 140, height: 2, borderRadius: 1, backgroundColor: tema.dourado, transform: [{ scaleX: linha }] }} />
      <Animated.View style={{
        opacity: nome,
        transform: [{ translateY: nome.interpolate({ inputRange: [0, 1], outputRange: [10, 0] }) }],
      }}>
        <Image source={NOME} style={{ width: 120, height: 120 * (136 / 378), tintColor: tema.escuro ? tema.texto : undefined }} resizeMode="contain" />
      </Animated.View>
    </Animated.View>
  );
}
