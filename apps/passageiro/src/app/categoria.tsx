import { Pressable, ScrollView, View } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';
import { explicacaoFormaPagamento, FORMAS_DO_PASSAGEIRO, nomeCategoria, nomeFormaPagamento, reais, CAMPO_MOURAO, type Endereco } from '@viex/dominio';
import { Botao, Cabecalho, CartaoEsqueleto, Erro, Opcoes, Rotulo, Surgir, Tela, Texto, useTema } from '@viex/ui';

import { usePedirCorrida } from '../casos/usePedirCorrida';
import { OpcaoCategoria } from '../componentes/OpcaoCategoria';

type Parametros = Record<'origemLat' | 'origemLng' | 'origemTexto' | 'destinoLat' | 'destinoLng' | 'destinoTexto', string | undefined>;

/** Endereço vindo da tela de busca; sem ele (link antigo), o padrão. */
function enderecoDosParametros(lat: string | undefined, lng: string | undefined, texto: string | undefined, padrao: Endereco): Endereco {
  const ponto = { lat: Number(lat), lng: Number(lng) };
  if (!lat || !lng || !Number.isFinite(ponto.lat) || !Number.isFinite(ponto.lng)) return padrao;
  return { texto: texto || padrao.texto, ponto };
}

export default function EscolherCategoria() {
  const tema = useTema();
  const parametros = useLocalSearchParams<Parametros>();
  const origem = enderecoDosParametros(parametros.origemLat, parametros.origemLng, parametros.origemTexto, { texto: 'Centro de Campo Mourão', ponto: CAMPO_MOURAO });
  const destino = enderecoDosParametros(parametros.destinoLat, parametros.destinoLng, parametros.destinoTexto, { texto: 'Ponto de demonstração', ponto: { lat: -24.06, lng: -52.39 } });
  const pedido = usePedirCorrida(origem, destino);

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
          <Texto suave>Embarque: {origem.texto}</Texto>
          <Texto suave>Destino: {destino.texto}</Texto>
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
