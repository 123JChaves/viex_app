import { Pressable, ScrollView, useWindowDimensions, View } from 'react-native';
import { router } from 'expo-router';
import { useResumo } from '@viex/casos-admin';
import { reais } from '@viex/dominio';
import { Botao, Erro, Marca, Rotulo, Tela, Texto, Titulo, useSessao } from '@viex/ui';

import { Indicador } from '../componentes/Indicador';

export default function VisaoGeral() {
  const { width } = useWindowDimensions();
  const { sair } = useSessao();
  const { dados: resumo, erro } = useResumo();
  const valor = (extrair: (doDia: NonNullable<typeof resumo>) => string) => (resumo ? extrair(resumo) : '…');

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
        <Marca />
        <Rotulo>Admin</Rotulo>
        <View style={{ flex: 1 }} />
        <Pressable accessibilityRole="button" onPress={sair} style={{ padding: 6 }}>
          <Texto suave tamanho={13}>Sair</Texto>
        </Pressable>
      </View>
      <ScrollView contentContainerStyle={{ gap: 16, paddingBottom: 24, maxWidth: 1100, width: '100%', alignSelf: 'center' }}>
        <View style={{ gap: 4 }}>
          <Rotulo>Campo Mourão · PR · hoje</Rotulo>
          <Titulo tamanho={width > 700 ? 30 : 26}>Visão geral</Titulo>
        </View>
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 12 }}>
          <Indicador rotulo="Corridas hoje" valor={valor((doDia) => String(doDia.corridasHoje))} />
          <Indicador rotulo="Em curso" valor={valor((doDia) => String(doDia.corridasEmCurso))} />
          <Indicador rotulo="Motoristas online" valor={valor((doDia) => String(doDia.motoristasOnline))} />
          <Indicador rotulo="Faturamento do dia" valor={valor((doDia) => reais(doDia.faturamentoHoje))} />
          <Indicador rotulo="Taxas VIEX do dia" valor={valor((doDia) => reais(doDia.taxasHoje))} />
          <Indicador rotulo="Cadastros para aprovar" valor={valor((doDia) => String(doDia.aprovacoesPendentes))} escuro />
        </View>
        <Erro mensagem={erro} />
        <View style={{ gap: 10 }}>
          <Botao titulo={resumo?.aprovacoesPendentes ? `Aprovar motoristas (${resumo.aprovacoesPendentes})` : 'Motoristas'} onPress={() => router.push('/motoristas')} />
          <Botao titulo="Corridas" variante="contorno" onPress={() => router.push('/corridas')} />
        </View>
        <Texto suave tamanho={12}>Atualiza a cada 5 segundos. Tarifas, repasses e suporte entram nas próximas etapas.</Texto>
      </ScrollView>
    </Tela>
  );
}
