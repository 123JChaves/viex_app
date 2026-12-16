import { Pressable, ScrollView, View } from 'react-native';
import { router } from 'expo-router';
import { explicacaoFormaPagamento, FORMAS_DO_PASSAGEIRO, nomeCategoria, nomeFormaPagamento, reais } from '@viex/dominio';
import { Botao, Cabecalho, CartaoEsqueleto, Erro, Opcoes, Rotulo, Surgir, Tela, Texto, useTema } from '@viex/ui';

import { usePedirCorrida } from '../casos/usePedirCorrida';
import { OpcaoCategoria } from '../componentes/OpcaoCategoria';

export default function EscolherCategoria() {
  const tema = useTema();
  const pedido = usePedirCorrida();

  async function confirmar() {
    const id = await pedido.confirmar();
    if (id) router.replace({ pathname: '/corrida/[id]', params: { id } });
  }

  const rotuloDaForma = (forma: (typeof FORMAS_DO_PASSAGEIRO)[number]) =>
    forma === 'saldo' ? `Saldo VIEX (${reais(pedido.saldo)})` : nomeFormaPagamento[forma];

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
            ? [0, 1, 2].map((indice) => <CartaoEsqueleto key={indice} valor={false} linhas={2} />)
            : pedido.estimativas.map((estimativaAtual, indice) => (
              <Surgir key={estimativaAtual.categoria} atraso={indice * 70}>
                <OpcaoCategoria estimativa={estimativaAtual} selecionada={estimativaAtual.categoria === pedido.categoria} onPress={() => pedido.setCategoria(estimativaAtual.categoria)} />
              </Surgir>
            ))}
        </View>

        <View style={{ gap: 10 }}>
          <Rotulo cor={tema.textoSuave}>Forma de pagamento</Rotulo>
          <Opcoes opcoes={FORMAS_DO_PASSAGEIRO.map((forma) => ({ valor: forma, rotulo: rotuloDaForma(forma) }))} valor={pedido.forma} onChange={pedido.setForma} />
          <Texto suave tamanho={12}>{explicacaoFormaPagamento[pedido.forma]}</Texto>
          {pedido.saldoInsuficiente && (
            <Pressable accessibilityRole="link" onPress={() => router.push('/carteira')}>
              <Texto forte style={{ color: tema.alerta }}>Saldo insuficiente. Toque para recarregar.</Texto>
            </Pressable>
          )}
        </View>
        <Erro mensagem={pedido.erro} />
        <Botao titulo={`Confirmar ${nomeCategoria(pedido.categoria)}`} onPress={confirmar} carregando={pedido.enviando} desabilitado={!pedido.podeConfirmar} />
      </ScrollView>
    </Tela>
  );
}
