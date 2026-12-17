import { Pressable, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { Texto, useTema } from '@viex/ui';

const TAMANHO = 52;

/** Botão "Abrir corrida": liga o taxímetro com o passageiro já no carro. */
export function BotaoBandeira({ onPress }: { onPress: () => void }) {
  const tema = useTema();
  return (
    <View style={{ alignItems: 'center', gap: 6 }}>
      <Pressable accessibilityRole="button" accessibilityLabel="Abrir corrida" onPress={onPress}
        style={({ pressed }) => ({
          width: TAMANHO, height: TAMANHO, borderRadius: TAMANHO / 2, alignItems: 'center', justifyContent: 'center',
          backgroundColor: tema.botao, opacity: pressed ? 0.9 : 1, borderWidth: 3, borderColor: tema.fundo,
        })}>
        {/* Bandeira do taxímetro */}
        <Svg width={22} height={22} viewBox="0 0 24 24" fill="none" stroke={tema.botaoTexto} strokeWidth={2.2} strokeLinecap="round" strokeLinejoin="round">
          <Path d="M5 21V4" />
          <Path d="M5 4h11l-2 4 2 4H5" />
        </Svg>
      </Pressable>
      <View style={{ backgroundColor: tema.fundo, borderRadius: 12, paddingHorizontal: 10, paddingVertical: 3 }}>
        <Texto forte tamanho={13}>Abrir corrida</Texto>
      </View>
    </View>
  );
}
