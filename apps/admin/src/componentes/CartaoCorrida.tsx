import { View } from 'react-native';
import { nomeCategoria, nomeFormaPagamento, reais, textoStatus, tomDoStatus, type Corrida } from '@viex/dominio';
import { Cartao, Selo, Texto, Titulo } from '@viex/ui';

export function CartaoCorrida({ corrida: c }: { corrida: Corrida }) {
  return (
    <Cartao>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
        <Titulo tamanho={16}>{reais(c.preco)}</Titulo>
        <Selo texto={textoStatus[c.status]} tom={tomDoStatus(c.status)} />
      </View>
      <Texto suave tamanho={12}>
        {nomeCategoria(c.categoria)} · {(c.distanciaM / 1000).toFixed(1)} km · {nomeFormaPagamento[c.formaPagamento]} · taxa {reais(c.taxa)}
      </Texto>
      <Texto suave tamanho={12}>{new Date(c.criadaEm).toLocaleString('pt-BR')}{c.nota ? ` · nota ${c.nota}` : ''}</Texto>
    </Cartao>
  );
}
