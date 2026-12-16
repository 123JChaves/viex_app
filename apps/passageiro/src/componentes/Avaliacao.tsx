import { useState } from 'react';
import { Pressable, View } from 'react-native';
import { Botao, Texto, Titulo, useTema } from '@viex/ui';

const ESTRELAS = [1, 2, 3, 4, 5];

export function Avaliacao({ onEnviar }: { onEnviar: (nota: number) => void }) {
  const tema = useTema();
  const [nota, setNota] = useState(5);
  return (
    <View style={{ gap: 10 }}>
      <Titulo tamanho={17}>Como foi a viagem?</Titulo>
      <View style={{ flexDirection: 'row', gap: 6 }}>
        {ESTRELAS.map((indice) => (
          <Pressable key={indice} accessibilityRole="button" accessibilityLabel={`${indice} estrelas`} onPress={() => setNota(indice)}>
            <Texto tamanho={32} style={{ color: indice <= nota ? tema.dourado : tema.trilho }}>★</Texto>
          </Pressable>
        ))}
      </View>
      <Botao titulo="Enviar avaliação" onPress={() => onEnviar(nota)} />
    </View>
  );
}
