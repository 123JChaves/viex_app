import { useState } from 'react';
import { Pressable, View } from 'react-native';
import { Botao, Texto, Titulo, useTema } from '@viex/ui';

const ESTRELAS = [1, 2, 3, 4, 5];

export function Avaliacao({ onEnviar }: { onEnviar: (nota: number) => void }) {
  const t = useTema();
  const [nota, setNota] = useState(5);
  return (
    <View style={{ gap: 10 }}>
      <Titulo tamanho={17}>Como foi a viagem?</Titulo>
      <View style={{ flexDirection: 'row', gap: 6 }}>
        {ESTRELAS.map((i) => (
          <Pressable key={i} accessibilityRole="button" accessibilityLabel={`${i} estrelas`} onPress={() => setNota(i)}>
            <Texto tamanho={32} style={{ color: i <= nota ? t.dourado : t.trilho }}>★</Texto>
          </Pressable>
        ))}
      </View>
      <Botao titulo="Enviar avaliação" onPress={() => onEnviar(nota)} />
    </View>
  );
}
