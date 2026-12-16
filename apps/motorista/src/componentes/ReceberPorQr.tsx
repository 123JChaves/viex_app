import { View } from 'react-native';
import { reais } from '@viex/dominio';
import { Botao, Campo, Cartao, QrPix, Texto, Titulo, useTema } from '@viex/ui';

import type { useCobranca } from '../casos/useCobranca';

type Cobranca = ReturnType<typeof useCobranca>;

export function ReceberPorQr({ cobranca, preco }: { cobranca: Cobranca; preco: number }) {
  const tema = useTema();
  return (
    <Cartao>
      <Titulo tamanho={17}>Receber por QR code</Titulo>
      <Texto suave>Mostre o QR ao passageiro. Se combinaram outro valor, edite e gere de novo.</Texto>
      <Campo rotulo="Valor a cobrar" prefixo="R$" teclado="decimal-pad" valor={cobranca.valorDigitado} onChange={cobranca.digitarValor} />
      {cobranca.valorEditado && <Texto tamanho={12} style={{ color: tema.dourado }}>Valor diferente do final da corrida ({reais(preco)}).</Texto>}
      <View style={{ flexDirection: 'row', gap: 10 }}>
        <View style={{ flex: 1 }}><Botao titulo="Valor da corrida" variante="contorno" onPress={cobranca.voltarAoValorDaCorrida} /></View>
        <View style={{ flex: 1 }}><Botao titulo="Gerar QR" onPress={cobranca.gerarComValorDigitado} desabilitado={!cobranca.valorValido} /></View>
      </View>
      {cobranca.codigo && <QrPix codigo={cobranca.codigo} />}
      <Texto suave tamanho={11}>O banco confirma o Pix no seu aplicativo bancário. A VIEX não recebe esse valor.</Texto>
      <Botao titulo="Fechar QR code" variante="contorno" onPress={cobranca.fecharQr} />
    </Cartao>
  );
}
