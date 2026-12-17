import { View } from 'react-native';
import { router } from 'expo-router';
import { Cabecalho, CartaoEsqueleto, Erro, Tela, Texto } from '@viex/ui';

import { minutosRestantes, usePendencias } from '../casos/usePendencias';
import { CartaoPendente } from '../componentes/CartoesDeCorrida';

/** Chamadas que o motorista não assumiu: ficam aqui por 5 minutos. */
export default function Pendencias() {
  const { pendencias, carregando, assumir, ocupado, erro } = usePendencias();

  async function assumirEVoltar(id: string) {
    if (await assumir(id)) router.back();
  }

  return (
    <Tela>
      <Cabecalho titulo="Chamadas pendentes" />
      <Texto suave>Chamadas que você não assumiu e que ainda estão sem motorista. Cada uma fica aqui por 5 minutos.</Texto>
      {erro && <Erro mensagem={erro} />}
      {carregando ? (
        <CartaoEsqueleto linhas={3} />
      ) : pendencias.length === 0 ? (
        <Texto suave>Nenhuma chamada pendente agora.</Texto>
      ) : (
        <View style={{ gap: 14 }}>
          {pendencias.map((corrida) => (
            <CartaoPendente key={corrida.id} corrida={corrida} minutosRestantes={minutosRestantes(corrida)} ocupado={ocupado} onAssumir={() => assumirEVoltar(corrida.id)} />
          ))}
        </View>
      )}
    </Tela>
  );
}
