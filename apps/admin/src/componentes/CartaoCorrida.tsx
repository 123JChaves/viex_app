import { View } from 'react-native';
import { nomeCategoria, nomeFormaPagamento, reais, textoStatus, tomDoStatus, type Corrida } from '@viex/dominio';
import { Cartao, Selo, Texto, Titulo } from '@viex/ui';

export function CartaoCorrida({ corrida }: { corrida: Corrida }) {
  return (
    <Cartao>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
        <Titulo tamanho={16}>{reais(corrida.preco)}</Titulo>
        <Selo texto={textoStatus[corrida.status]} tom={tomDoStatus(corrida.status)} />
      </View>
      <Texto suave tamanho={12}>
        {nomeCategoria(corrida.categoria)} · {(corrida.distanciaM / 1000).toFixed(1)} km · {nomeFormaPagamento[corrida.formaPagamento]} · taxa {reais(corrida.taxa)}
      </Texto>
      <Texto suave tamanho={12}>{new Date(corrida.criadaEm).toLocaleString('pt-BR')}{corrida.nota ? ` · nota ${corrida.nota}` : ''}</Texto>
    </Cartao>
  );
}
