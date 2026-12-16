import { View } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';
import { corridaEncerrada, nomeCategoria, nomeFormaPagamento, passageiroPodeCancelar, podePagarEmDinheiro, reais, type StatusCorrida } from '@viex/dominio';
import { Botao, Cartao, CartaoEsqueleto, Erro, Esqueleto, Marca, Rotulo, Selo, Surgir, Tela, Texto, Titulo } from '@viex/ui';
import { MapaCorrida } from '@viex/ui/src/MapaCorrida';

import { useAcompanharCorrida } from '../../casos/useAcompanharCorrida';
import { Avaliacao } from '../../componentes/Avaliacao';
import { PagamentoNoFim } from '../../componentes/PagamentoNoFim';

const titulo: Record<StatusCorrida, string> = {
  procurando: 'Procurando motorista',
  sem_motorista: 'Nenhum motorista disponível agora',
  aceita: 'Motorista a caminho',
  em_andamento: 'Em viagem',
  finalizada: 'Corrida finalizada',
  cancelada: 'Corrida cancelada',
};

export default function AcompanharCorrida() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { corrida: corridaAtual, motorista, pix, gerarPix, pagarEmDinheiro, avaliar, cancelar, erro } = useAcompanharCorrida(id);

  if (!corridaAtual) {
    return (
      <Tela>
        <Marca />
        <View style={{ gap: 8 }}>
          <Esqueleto largura="25%" altura={10} />
          <Esqueleto largura="75%" altura={28} raio={10} />
        </View>
        <CartaoEsqueleto destaque linhas={2} />
        <Erro mensagem={erro} />
      </Tela>
    );
  }
  const finalizada = corridaAtual.status === 'finalizada';

  return (
    <Tela>
      <Marca />
      <Surgir style={{ gap: 6 }}>
        <Rotulo>{nomeCategoria(corridaAtual.categoria)}</Rotulo>
        <Titulo>{titulo[corridaAtual.status]}</Titulo>
      </Surgir>
      {!corridaEncerrada(corridaAtual.status) && (
        <MapaCorrida origem={corridaAtual.origem} destino={corridaAtual.destino} polilinha={corridaAtual.polilinha} motorista={motorista} />
      )}
      <Cartao destaque>
        <Rotulo>Valor da corrida</Rotulo>
        <Titulo tamanho={30}>{reais(corridaAtual.preco)}</Titulo>
        <Texto suave>{(corridaAtual.distanciaM / 1000).toFixed(1)} km · cerca de {Math.round(corridaAtual.duracaoS / 60)} min</Texto>
        <View style={{ flexDirection: 'row' }}>
          <Selo texto={nomeFormaPagamento[corridaAtual.formaPagamento]} />
        </View>
      </Cartao>

      {finalizada && <PagamentoNoFim corrida={corridaAtual} pix={pix} gerarPix={gerarPix} />}
      {podePagarEmDinheiro(corridaAtual) && (
        <Botao titulo="Vou pagar em dinheiro" variante="contorno" onPress={pagarEmDinheiro} />
      )}
      {finalizada && !corridaAtual.nota && <Avaliacao onEnviar={avaliar} />}
      {finalizada && !!corridaAtual.nota && <Texto suave>Obrigado pela avaliação.</Texto>}

      <Erro mensagem={erro} />
      <View style={{ flex: 1 }} />
      {passageiroPodeCancelar(corridaAtual.status) && <Botao titulo="Cancelar corrida" variante="perigo" onPress={cancelar} />}
      {corridaEncerrada(corridaAtual.status) && <Botao titulo="Voltar ao início" onPress={() => router.replace('/')} />}
    </Tela>
  );
}
