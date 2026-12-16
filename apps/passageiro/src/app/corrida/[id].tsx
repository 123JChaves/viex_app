import { View } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';
import { corridaEncerrada, nomeCategoria, nomeFormaPagamento, passageiroPodeCancelar, reais, type StatusCorrida } from '@viex/dominio';
import { Botao, Cartao, CartaoEsqueleto, Erro, Esqueleto, Marca, Rotulo, Selo, Surgir, Tela, Texto, Titulo } from '@viex/ui';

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
  const { corrida: c, pix, gerarPix, avaliar, cancelar, erro } = useAcompanharCorrida(id);

  if (!c) {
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
  const finalizada = c.status === 'finalizada';

  return (
    <Tela>
      <Marca />
      <Surgir style={{ gap: 6 }}>
        <Rotulo>{nomeCategoria(c.categoria)}</Rotulo>
        <Titulo>{titulo[c.status]}</Titulo>
      </Surgir>
      <Cartao destaque>
        <Rotulo>Valor da corrida</Rotulo>
        <Titulo tamanho={30}>{reais(c.preco)}</Titulo>
        <Texto suave>{(c.distanciaM / 1000).toFixed(1)} km · cerca de {Math.round(c.duracaoS / 60)} min</Texto>
        <View style={{ flexDirection: 'row' }}>
          <Selo texto={nomeFormaPagamento[c.formaPagamento]} />
        </View>
      </Cartao>

      {finalizada && <PagamentoNoFim corrida={c} pix={pix} gerarPix={gerarPix} />}
      {finalizada && !c.nota && <Avaliacao onEnviar={avaliar} />}
      {finalizada && !!c.nota && <Texto suave>Obrigado pela avaliação.</Texto>}

      <Erro mensagem={erro} />
      <View style={{ flex: 1 }} />
      {passageiroPodeCancelar(c.status) && <Botao titulo="Cancelar corrida" variante="perigo" onPress={cancelar} />}
      {corridaEncerrada(c.status) && <Botao titulo="Voltar ao início" onPress={() => router.replace('/')} />}
    </Tela>
  );
}
