import { Pressable, Text, View } from 'react-native';
import Svg, { Circle, Path } from 'react-native-svg';
import { abismo, claro, fontes, gelo, mapa, useTema, type Tema } from '@viex/ui';

/** Círculo dos ícones do topo da tela inicial: creme e dourado no Claro; azul no Escuro azul; branco no Mapa; gelo nos outros. */
export const coresDoIcone = (tema: Tema) => tema.fundo === abismo.fundo
  ? { fundo: '#0E2550', borda: '#163A7A', traco: '#FFFFFF' }
  : tema.fundo === mapa.fundo
    ? { fundo: '#FFFFFF', borda: '#DADCE0', traco: '#5F6368' }
    : tema === claro
      ? { fundo: claro.superficie, borda: claro.borda, traco: claro.dourado }
      : { fundo: gelo.superficie, borda: gelo.borda, traco: gelo.textoSuave };

/** Carrinho visto de frente: abre as chamadas pendentes. Mostra quantas há. */
export function IconePendencias({ quantas, onPress }: { quantas: number; onPress: () => void }) {
  const tema = useTema();
  const cores = coresDoIcone(tema);
  return (
    <Pressable accessibilityRole="button" accessibilityLabel={quantas ? `Chamadas pendentes, ${quantas}` : 'Chamadas pendentes'} onPress={onPress}
      style={{ width: 44, height: 44, borderRadius: 22, alignItems: 'center', justifyContent: 'center', backgroundColor: cores.fundo, borderWidth: 1, borderColor: cores.borda }}>
      <Svg width={22} height={22} viewBox="0 0 24 24" fill="none" stroke={cores.traco} strokeWidth={1.8} strokeLinecap="round" strokeLinejoin="round">
        <Path d="M5 11l1.5-4.1A2 2 0 0 1 8.4 5.5h7.2a2 2 0 0 1 1.9 1.4L19 11" />
        <Path d="M3 13a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v4H3z" />
        <Path d="M5 17v2.5h2.5V17" />
        <Path d="M16.5 17v2.5H19V17" />
        <Circle cx={7} cy={14} r={1} />
        <Circle cx={17} cy={14} r={1} />
        <Path d="M10 15h4" />
      </Svg>
      {quantas > 0 && (
        <View style={{ position: 'absolute', top: 2, right: 0, minWidth: 18, height: 18, paddingHorizontal: 4, borderRadius: 9, alignItems: 'center', justifyContent: 'center', backgroundColor: '#E5484D', borderWidth: 1.5, borderColor: tema.fundo }}>
          <Text style={{ color: '#FFFFFF', fontSize: 10, fontFamily: fontes.textoForte }}>{quantas > 9 ? '9+' : quantas}</Text>
        </View>
      )}
    </Pressable>
  );
}
