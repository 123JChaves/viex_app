import { useState } from 'react';
import { Pressable, View, useWindowDimensions } from 'react-native';
import { Cabecalho, Cartao, GraficoColunas, Linha, Rotulo, Tela, Texto, Titulo, fontes, useTema } from '@viex/ui';

import { extratoIlustrativo, PERIODOS, type Periodo } from '../casos/extratoIlustrativo';

export default function Extrato() {
  const t = useTema();
  const { width } = useWindowDimensions();
  const [aba, setAba] = useState<Periodo>('semana');
  const d = extratoIlustrativo[aba];
  return (
    <Tela>
      <Cabecalho titulo="Extrato de ganhos" />
      <View accessibilityRole="tablist" style={{ flexDirection: 'row', gap: 4, padding: 4, borderRadius: 22, borderWidth: 1, borderColor: t.borda, backgroundColor: t.superficie }}>
        {PERIODOS.map((a) => {
          const sel = a.periodo === aba;
          return (
            <Pressable key={a.periodo} accessibilityRole="tab" accessibilityState={{ selected: sel }} onPress={() => setAba(a.periodo)}
              style={{ flex: 1, height: 36, borderRadius: 18, alignItems: 'center', justifyContent: 'center', backgroundColor: sel ? t.botao : 'transparent' }}>
              <Texto style={{ fontFamily: fontes.textoForte, fontSize: 13, color: sel ? t.botaoTexto : t.textoSuave }}>{a.nome}</Texto>
            </Pressable>
          );
        })}
      </View>
      <View style={{ gap: 4 }}>
        <Rotulo>{d.titulo}</Rotulo>
        <Titulo tamanho={30}>R$ [valor]</Titulo>
      </View>
      <Cartao style={{ alignItems: 'center', paddingHorizontal: 0 }}>
        <GraficoColunas valores={d.valores} rotulos={d.rotulos} largura={Math.min(width - 60, 360)} rotuloAtual="R$ [v]" />
        <Texto suave tamanho={11}>{d.legenda}</Texto>
      </Cartao>
      <Cartao>
        <Linha rotulo="Corridas faturadas (crédito)" valor="R$ [valor]" />
        <Linha rotulo="Créditos consumidos" valor="− R$ [valor]" />
        <Linha rotulo="Bonificações" valor="+ R$ [valor]" cor={t.dourado} />
      </Cartao>
      <Texto suave tamanho={11} style={{ textAlign: 'center' }}>Gráficos com dados ilustrativos.</Texto>
    </Tela>
  );
}
