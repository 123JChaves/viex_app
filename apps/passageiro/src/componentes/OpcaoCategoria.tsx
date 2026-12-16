import { Pressable, View } from 'react-native';
import { descricaoCategoria, nomeCategoria, reais, type Estimativa } from '@viex/dominio';
import { Rotulo, Texto, Titulo, useTema } from '@viex/ui';

export function OpcaoCategoria({ estimativa, selecionada, onPress }: { estimativa: Estimativa; selecionada: boolean; onPress: () => void }) {
  const tema = useTema();
  return (
    <Pressable
      accessibilityRole="radio"
      accessibilityState={{ selected: selecionada }}
      onPress={onPress}
      style={{
        flexDirection: 'row', alignItems: 'center', padding: 14, borderRadius: 18, gap: 12,
        borderWidth: selecionada ? 1.5 : 1,
        borderColor: selecionada ? tema.dourado : tema.borda,
        backgroundColor: selecionada ? (tema.escuro ? tema.destaque : '#FFFFFF') : tema.superficie,
      }}
    >
      <View style={{ flex: 1, gap: 2 }}>
        <Titulo tamanho={16}>{nomeCategoria(estimativa.categoria)}</Titulo>
        <Texto suave tamanho={12}>{descricaoCategoria[estimativa.categoria]}</Texto>
        <Rotulo>{Math.round(estimativa.duracaoS / 60)} min de viagem</Rotulo>
      </View>
      <Titulo tamanho={15}>{reais(estimativa.preco)}</Titulo>
    </Pressable>
  );
}
