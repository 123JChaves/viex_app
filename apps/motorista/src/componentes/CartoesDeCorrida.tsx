import { View } from 'react-native';
import { nomeFormaPagamento, reais, type Corrida } from '@viex/dominio';
import { Botao, Cartao, Rotulo, Selo, Texto, Titulo } from '@viex/ui';

function FormaDePagamento({ corrida }: { corrida: Corrida }) {
  return (
    <View style={{ flexDirection: 'row' }}>
      <Selo tom="dourado" texto={nomeFormaPagamento[corrida.formaPagamento]} />
    </View>
  );
}

export function CartaoOferta({ oferta, onAceitar, onRecusar }: { oferta: Corrida; onAceitar: () => void; onRecusar: () => void }) {
  return (
    <Cartao destaque>
      <Rotulo>Nova corrida</Rotulo>
      <Titulo tamanho={28}>{reais(oferta.preco)}</Titulo>
      <FormaDePagamento corrida={oferta} />
      <Texto suave>{(oferta.distanciaM / 1000).toFixed(1)} km · cerca de {Math.round(oferta.duracaoS / 60)} min</Texto>
      <Texto suave tamanho={12}>Taxa VIEX descontada dos créditos: {reais(oferta.taxa)}</Texto>
      <View style={{ flexDirection: 'row', gap: 10, marginTop: 6 }}>
        <View style={{ flex: 1 }}><Botao titulo="Recusar" variante="contorno" onPress={onRecusar} /></View>
        <View style={{ flex: 2 }}><Botao titulo="Aceitar" onPress={onAceitar} /></View>
      </View>
    </Cartao>
  );
}

export function CartaoCorridaAtual({ corrida, onCancelar, onIniciar, onFinalizar }: {
  corrida: Corrida;
  onCancelar: () => void;
  onIniciar: () => void;
  onFinalizar: () => void;
}) {
  const indoBuscar = corrida.status === 'aceita';
  return (
    <Cartao destaque>
      <Rotulo>{indoBuscar ? 'Indo buscar o passageiro' : 'Em viagem'}</Rotulo>
      <Titulo tamanho={28}>{reais(corrida.preco)}</Titulo>
      <FormaDePagamento corrida={corrida} />
      {indoBuscar ? (
        <View style={{ flexDirection: 'row', gap: 10 }}>
          <View style={{ flex: 1 }}><Botao titulo="Cancelar" variante="perigo" onPress={onCancelar} /></View>
          <View style={{ flex: 2 }}><Botao titulo="Iniciar viagem" onPress={onIniciar} /></View>
        </View>
      ) : (
        <Botao titulo="Finalizar e receber" onPress={onFinalizar} />
      )}
    </Cartao>
  );
}
