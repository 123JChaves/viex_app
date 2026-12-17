import { View } from 'react-native';
import { nomeFormaPagamento, reais, type Corrida, type Ponto } from '@viex/dominio';
import { Botao, Cartao, Rotulo, Selo, Texto, Titulo } from '@viex/ui';
import { MapaCorrida } from '@viex/ui/src/MapaCorrida';

function FormaDePagamento({ corrida }: { corrida: Corrida }) {
  return (
    <View style={{ flexDirection: 'row' }}>
      <Selo tom="dourado" texto={nomeFormaPagamento[corrida.formaPagamento]} />
    </View>
  );
}

/** Embarque, paradas e destino em texto, quando escolhidos pelo app. */
function Enderecos({ corrida }: { corrida: Corrida }) {
  const paradas = corrida.paradas ?? [];
  if (!corrida.enderecoOrigem && !corrida.enderecoDestino && paradas.length === 0) return null;
  return (
    <View style={{ gap: 2 }}>
      {!!corrida.enderecoOrigem && <Texto suave tamanho={12}>Embarque: {corrida.enderecoOrigem}</Texto>}
      {paradas.map((parada, indice) => (
        <Texto key={`parada-${indice}`} suave tamanho={12}>Parada {indice + 1}: {parada.endereco || 'no mapa'}</Texto>
      ))}
      {!!corrida.enderecoDestino && <Texto suave tamanho={12}>Destino: {corrida.enderecoDestino}</Texto>}
    </View>
  );
}

const pontosDasParadas = (corrida: Corrida) => (corrida.paradas ?? []).map((parada) => parada.ponto);

export function CartaoOferta({ oferta, posicao, onAceitar, onRecusar }: { oferta: Corrida; posicao: Ponto | null; onAceitar: () => void; onRecusar: () => void }) {
  return (
    <Cartao destaque>
      <Rotulo>Nova corrida</Rotulo>
      <MapaCorrida origem={oferta.origem} destino={oferta.destino} polilinha={oferta.polilinha} motorista={posicao} altura={180} />
      <Enderecos corrida={oferta} />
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

export function CartaoCorridaAtual({ corrida, posicao, onCancelar, onIniciar, onFinalizar }: {
  corrida: Corrida;
  posicao: Ponto | null;
  onCancelar: () => void;
  onIniciar: () => void;
  onFinalizar: () => void;
}) {
  const indoBuscar = corrida.status === 'aceita';
  return (
    <Cartao destaque>
      <Rotulo>{indoBuscar ? 'Indo buscar o passageiro' : corrida.daRua ? 'Taxímetro ligado' : 'Em viagem'}</Rotulo>
      <MapaCorrida origem={corrida.origem} destino={corrida.destino} polilinha={corrida.polilinha} paradas={pontosDasParadas(corrida)} motorista={posicao} altura={200} />
      <Enderecos corrida={corrida} />
      <Titulo tamanho={28}>{reais(corrida.preco)}</Titulo>
      <FormaDePagamento corrida={corrida} />
      {corrida.daRua && <Texto suave>{(corrida.distanciaM / 1000).toFixed(1)} km</Texto>}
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

/** Chamada que o motorista deixou passar e ainda pode assumir. */
export function CartaoPendente({ corrida, minutosRestantes, onAssumir, ocupado }: {
  corrida: Corrida;
  minutosRestantes: number;
  onAssumir: () => void;
  ocupado: boolean;
}) {
  return (
    <Cartao>
      <Enderecos corrida={corrida} />
      <Titulo tamanho={24}>{reais(corrida.preco)}</Titulo>
      <FormaDePagamento corrida={corrida} />
      <Texto suave>{(corrida.distanciaM / 1000).toFixed(1)} km · cerca de {Math.round(corrida.duracaoS / 60)} min</Texto>
      <Texto suave tamanho={12}>{minutosRestantes <= 1 ? 'Sai da lista em menos de 1 min' : `Sai da lista em ${minutosRestantes} min`}</Texto>
      <Botao titulo="Assumir chamada" onPress={onAssumir} carregando={ocupado} />
    </Cartao>
  );
}
