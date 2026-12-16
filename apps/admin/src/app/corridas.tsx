import { FlatList } from 'react-native';
import { useCorridasAdmin } from '@viex/casos-admin';
import { Cabecalho, Erro, Tela, Texto } from '@viex/ui';

import { CartaoCorrida } from '../componentes/CartaoCorrida';

export default function Corridas() {
  const corridas = useCorridasAdmin();
  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Corridas" />
      <Erro mensagem={corridas.erro} />
      <FlatList
        data={corridas.lista}
        keyExtractor={(corrida) => corrida.id}
        contentContainerStyle={{ gap: 10, paddingBottom: 24 }}
        ListEmptyComponent={corridas.carregado ? <Texto suave>Nenhuma corrida ainda.</Texto> : undefined}
        renderItem={({ item }) => <CartaoCorrida corrida={item} />}
      />
    </Tela>
  );
}
