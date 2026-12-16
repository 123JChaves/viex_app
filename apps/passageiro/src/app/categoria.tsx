import { Pressable, ScrollView, View } from 'react-native';
import { router } from 'expo-router';
import { explicacaoFormaPagamento, FORMAS_DO_PASSAGEIRO, nomeCategoria, nomeFormaPagamento, reais } from '@viex/dominio';
import { Botao, Cabecalho, CartaoEsqueleto, Erro, Opcoes, Rotulo, Surgir, Tela, Texto, useTema } from '@viex/ui';

import { usePedirCorrida } from '../casos/usePedirCorrida';
import { OpcaoCategoria } from '../componentes/OpcaoCategoria';

export default function EscolherCategoria() {
  const t = useTema();
  const pedido = usePedirCorrida();

  async function confirmar() {
    const id = await pedido.confirmar();
    if (id) router.replace({ pathname: '/corrida/[id]', params: { id } });
  }

  const rotuloDaForma = (f: (typeof FORMAS_DO_PASSAGEIRO)[number]) =>
    f === 'saldo' ? `Saldo VIEX (${reais(pedido.saldo)})` : nomeFormaPagamento[f];

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Escolha como viajar" />
      <ScrollView contentContainerStyle={{ gap: 14, paddingBottom: 20 }}>
        <View style={{ gap: 4 }}>
          <Texto suave>Origem: sua localização (centro de Campo Mourão)</Texto>
          <Texto suave>Destino: ponto de demonstração</Texto>
        </View>
        <View style={{ gap: 10 }}>
          {pedido.carregando
            ? [0, 1, 2].map((i) => <CartaoEsqueleto key={i} valor={false} linhas={2} />)
            : pedido.estimativas.map((e, i) => (
              <Surgir key={e.categoria} atraso={i * 70}>
                <OpcaoCategoria estimativa={e} selecionada={e.categoria === pedido.categoria} onPress={() => pedido.setCategoria(e.categoria)} />
              </Surgir>
            ))}
        </View>

        <View style={{ gap: 10 }}>
          <Rotulo cor={t.textoSuave}>Forma de pagamento</Rotulo>
          <Opcoes opcoes={FORMAS_DO_PASSAGEIRO.map((f) => ({ valor: f, rotulo: rotuloDaForma(f) }))} valor={pedido.forma} onChange={pedido.setForma} />
          <Texto suave tamanho={12}>{explicacaoFormaPagamento[pedido.forma]}</Texto>
          {pedido.saldoInsuficiente && (
            <Pressable accessibilityRole="link" onPress={() => router.push('/carteira')}>
              <Texto forte style={{ color: t.alerta }}>Saldo insuficiente. Toque para recarregar.</Texto>
            </Pressable>
          )}
        </View>
        <Erro mensagem={pedido.erro} />
        <Botao titulo={`Confirmar ${nomeCategoria(pedido.categoria)}`} onPress={confirmar} carregando={pedido.enviando} desabilitado={!pedido.podeConfirmar} />
      </ScrollView>
    </Tela>
  );
}
