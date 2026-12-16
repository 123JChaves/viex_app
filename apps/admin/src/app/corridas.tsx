import { FlatList } from 'react-native';
import { useCorridasAdmin } from '@viex/casos-admin';
import { Cabecalho, Erro, Tela, Texto } from '@viex/ui';

import { CartaoCorrida } from '../componentes/CartaoCorrida';

export default function Corridas() {
  const c = useCorridasAdmin();
  return (
    <Tela style={{ paddingBottom: 0 }}>
      <Cabecalho titulo="Corridas" />
      <Erro mensagem={c.erro} />
      <FlatList
        data={c.lista}
        keyExtractor={(x) => x.id}
        contentContainerStyle={{ gap: 10, paddingBottom: 24 }}
        ListEmptyComponent={c.carregado ? <Texto suave>Nenhuma corrida ainda.</Texto> : undefined}
        renderItem={({ item }) => <CartaoCorrida corrida={item} />}
      />
    </Tela>
  );
}
