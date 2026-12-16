import { ScrollView } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';
import { nomeFormaPagamento, reais } from '@viex/dominio';
import { Botao, Cabecalho, Cartao, CartaoEsqueleto, Erro, Rotulo, Tela, Texto, Titulo } from '@viex/ui';

import { useCobranca } from '../../casos/useCobranca';
import { ComoReceber } from '../../componentes/ComoReceber';
import { ReceberPorQr } from '../../componentes/ReceberPorQr';

export default function Cobrar() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const c = useCobranca(id);
  const corrida = c.corrida;

  if (!corrida) {
    return (
      <Tela>
        <Cabecalho titulo="Receber" />
        <CartaoEsqueleto destaque linhas={2} />
        <CartaoEsqueleto valor={false} linhas={3} />
        <Erro mensagem={c.erro} />
      </Tela>
    );
  }

  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Receber do passageiro" />
      <ScrollView contentContainerStyle={{ gap: 14, paddingBottom: 20 }}>
        <Cartao destaque>
          <Rotulo>{nomeFormaPagamento[corrida.formaPagamento]}</Rotulo>
          <Titulo tamanho={30}>{reais(corrida.preco)}</Titulo>
          <Texto suave tamanho={12}>Valor final da corrida. Taxa VIEX de {reais(corrida.taxa)} já descontada dos seus créditos.</Texto>
        </Cartao>

        {c.comQr ? <ReceberPorQr c={c} preco={corrida.preco} /> : <ComoReceber corrida={corrida} />}

        <Erro mensagem={c.erro} />
        {c.podeReceberPorQr && !c.comQr && <Botao titulo="Receber por QR code" variante="contorno" onPress={c.abrirQr} />}
        <Botao titulo="Concluir" onPress={() => router.replace('/')} />
      </ScrollView>
    </Tela>
  );
}
