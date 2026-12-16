import { ActivityIndicator, Pressable, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { Texto, useTema } from '@viex/ui';

const TAMANHO = 76;

/** Botão redondo de ligar/desligar (ícone de energia), cor lisa, com a legenda embaixo. */
export function BotaoLigar({ legenda, cor, ativo, ocupado, onPress }: {
  legenda: string;
  cor: string;
  ativo: boolean;
  ocupado: boolean;
  onPress: () => void;
}) {
  const tema = useTema();
  return (
    <View style={{ alignItems: 'center', gap: 6 }}>
      <Pressable accessibilityRole="button" accessibilityLabel={legenda} accessibilityState={{ disabled: !ativo }} disabled={!ativo} onPress={onPress}
        style={({ pressed }) => ({
          width: TAMANHO, height: TAMANHO, borderRadius: TAMANHO / 2, overflow: 'hidden', alignItems: 'center', justifyContent: 'center',
          backgroundColor: cor, opacity: ativo ? (pressed ? 0.9 : 1) : 0.6, borderWidth: 3, borderColor: tema.fundo,
        })}>
        {ocupado ? <ActivityIndicator color="#fff" /> : (
          <Svg width={34} height={34} viewBox="0 0 24 24" fill="none" stroke="#fff" strokeWidth={2.4} strokeLinecap="round">
            <Path d="M12 3v8" />
            <Path d="M6.3 6.8a8 8 0 1 0 11.4 0" />
          </Svg>
        )}
      </Pressable>
      <View style={{ backgroundColor: tema.fundo, borderRadius: 12, paddingHorizontal: 10, paddingVertical: 3 }}>
        <Texto forte tamanho={13}>{legenda}</Texto>
      </View>
    </View>
  );
}
